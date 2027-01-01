package service

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type GiftCampaignRepository interface {
	ExpireEndedCampaigns(ctx context.Context, now time.Time) (int64, error)
	ListCampaigns(ctx context.Context, status string, params pagination.PaginationParams) ([]GiftCampaign, *pagination.PaginationResult, error)
	GetByID(ctx context.Context, id int64) (*GiftCampaign, error)
	GetActiveMainCampaign(ctx context.Context, at time.Time) (*GiftCampaign, error)
	HasAnyMainCampaign(ctx context.Context) (bool, error)
	FindPrePauseCampaignForSignup(ctx context.Context, signupAt time.Time) (*GiftCampaign, error)
	CreateCampaign(ctx context.Context, campaign *GiftCampaign, operatorID int64, reason string, now time.Time) (*GiftCampaign, error)
	UpdateCampaign(ctx context.Context, campaign *GiftCampaign, operatorID int64, reason string, now time.Time) (*GiftCampaign, error)
	SetCampaignStatus(ctx context.Context, id int64, nextStatus string, operatorID int64, reason string, now time.Time) (*GiftCampaign, error)
	ListConfigAudit(ctx context.Context, campaignID int64, params pagination.PaginationParams) ([]GiftCampaignConfigAudit, *pagination.PaginationResult, error)

	// Atomic settlement & reservation lifecycle (uses PostgreSQL FOR UPDATE):
	SettleOnQQActivated(ctx context.Context, activationID int64, grantEnabled bool, now time.Time) (*GiftCampaignSettlementResult, error)
	SettleOnApproved(ctx context.Context, activationID int64, grantEnabled bool, now time.Time) (*GiftCampaignSettlementResult, error)
	SettleBaseOnlyKeepInviteReserved(ctx context.Context, activationID int64, grantEnabled bool, now time.Time) (*GiftCampaignSettlementResult, error)
	DecideInviteReward(ctx context.Context, activationID, operatorID int64, approve bool, note string, grantEnabled bool, now time.Time) (*GiftCampaignSettlementResult, error)
	ReleaseOnRejectedOrExpired(ctx context.Context, activationID int64, finalStatus string, now time.Time) (*GiftCampaignSettlementResult, error)

	// User invite progress & admin analytics / abuse monitoring:
	GetInviterUsage(ctx context.Context, campaignID, inviterUserID int64, statDate string) (dailyUsed int, totalUsed int, err error)
	ListInviterProgress(ctx context.Context, inviterUserID int64, campaignID *int64, limit int) ([]UserInviteProgressItem, float64, float64, error)
	GetCampaignReport(ctx context.Context, campaignID int64, startTime, endTime, now time.Time) (*GiftCampaignReport, error)
	ListConsumptionAbuseAlerts(ctx context.Context, lookbackHours, minUsers int, now time.Time) ([]ConsumptionAbuseAlert, error)
	ListActiveLotsForUsers(ctx context.Context, userIDs []int64, now time.Time) ([]GiftActiveLotRef, error)
}

type GiftActiveLotRef struct {
	ID              int64
	RemainingAmount float64
}

// GiftCampaignService manages register/invite campaigns, activation-time atomic quota/budget
// settlement, core analytics, and consumption-side abuse remediation.
type GiftCampaignService struct {
	repo              GiftCampaignRepository
	giftWalletService *GiftWalletService
	activationService *GiftActivationService
	cfg               *config.Config
	now               func() time.Time
}

func NewGiftCampaignService(
	repo GiftCampaignRepository,
	giftWalletService *GiftWalletService,
	cfg *config.Config,
) *GiftCampaignService {
	return &GiftCampaignService{
		repo:              repo,
		giftWalletService: giftWalletService,
		cfg:               cfg,
		now:               time.Now,
	}
}

func (s *GiftCampaignService) SetActivationService(svc *GiftActivationService) {
	if s != nil {
		s.activationService = svc
	}
}

func (s *GiftCampaignService) isSimpleMode() bool {
	return s != nil && s.cfg != nil && s.cfg.RunMode == config.RunModeSimple
}

func (s *GiftCampaignService) isGiftGrantEnabled(ctx context.Context) bool {
	if s == nil || s.giftWalletService == nil {
		return true
	}
	cfg, err := s.giftWalletService.GetConfig(ctx)
	if err != nil {
		return false
	}
	return cfg.Enabled && cfg.GrantEnabled
}

func (s *GiftCampaignService) invalidateUsers(ctx context.Context, uids []int64) {
	if s == nil || s.giftWalletService == nil {
		return
	}
	for _, uid := range uids {
		if uid > 0 {
			s.giftWalletService.InvalidateUserBalance(ctx, uid)
		}
	}
}

// ---- Admin Campaign CRUD & Audit ----

func (s *GiftCampaignService) ListCampaigns(ctx context.Context, status string, params pagination.PaginationParams) ([]GiftCampaign, *pagination.PaginationResult, error) {
	if s == nil || s.isSimpleMode() {
		return []GiftCampaign{}, &pagination.PaginationResult{Page: 1, PageSize: params.Limit()}, nil
	}
	if s.repo == nil {
		return nil, nil, ErrServiceUnavailable
	}
	_, _ = s.repo.ExpireEndedCampaigns(ctx, s.now().UTC())
	return s.repo.ListCampaigns(ctx, strings.TrimSpace(status), params)
}

func (s *GiftCampaignService) GetCampaign(ctx context.Context, id int64) (*GiftCampaign, error) {
	if s == nil || s.isSimpleMode() {
		return nil, ErrGiftCampaignNotFound
	}
	if s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	_, _ = s.repo.ExpireEndedCampaigns(ctx, s.now().UTC())
	c, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, ErrGiftCampaignNotFound
	}
	return c, nil
}

func (s *GiftCampaignService) CreateCampaign(ctx context.Context, operatorID int64, in GiftCampaignUpsertInput) (*GiftCampaign, error) {
	if s == nil || s.isSimpleMode() {
		return nil, ErrGiftWalletDisabled
	}
	if s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	status := strings.TrimSpace(in.Status)
	if status == "" {
		status = GiftCampaignStatusDraft
	}
	if status != GiftCampaignStatusDraft && status != GiftCampaignStatusActive {
		return nil, ErrGiftCampaignInvalidConfig.WithMetadata(map[string]string{"field": "status"})
	}
	c := &GiftCampaign{
		CampaignKey:          in.CampaignKey,
		Name:                 in.Name,
		CampaignType:         GiftCampaignTypeRegisterInvite,
		Status:               status,
		StartsAt:             in.StartsAt.UTC(),
		EndsAt:               normalizeOptionalUTC(in.EndsAt),
		RegisterBonusUSD:     QuantizeUsageBillingAmount(in.RegisterBonusUSD),
		InviteeBonusUSD:      QuantizeUsageBillingAmount(in.InviteeBonusUSD),
		InviterBonusUSD:      QuantizeUsageBillingAmount(in.InviterBonusUSD),
		InviteRewardEnabled:  in.InviteRewardEnabled,
		ValidityDays:         in.ValidityDays,
		TotalBudgetUSD:       quantizeOptionalPositive(in.TotalBudgetUSD),
		DailyGrantCapUSD:     quantizeOptionalPositive(in.DailyGrantCapUSD),
		InviterDailyCap:      in.InviterDailyCap,
		InviterTotalCap:      in.InviterTotalCap,
		InviterOverrides:     in.InviterOverrides,
		DailyGrantAlertUSD:   quantizeOptionalPositive(in.DailyGrantAlertUSD),
		DailyConsumeAlertUSD: quantizeOptionalPositive(in.DailyConsumeAlertUSD),
	}
	c.Normalize()
	if err := c.Validate(); err != nil {
		return nil, err
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		reason = "create campaign"
	}
	return s.repo.CreateCampaign(ctx, c, operatorID, reason, s.now().UTC())
}

// UpdateCampaign updates campaign rules/caps WITHOUT clearing running counters or revoking existing grants/reservations.
// Requires a mandatory audit reason (recorded in gift_campaign_config_audit with before/after snapshots).
func (s *GiftCampaignService) UpdateCampaign(ctx context.Context, id, operatorID int64, in GiftCampaignUpsertInput) (*GiftCampaign, error) {
	if s == nil || s.isSimpleMode() {
		return nil, ErrGiftWalletDisabled
	}
	if s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		return nil, ErrGiftCampaignReasonRequired
	}
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrGiftCampaignNotFound
	}
	updated := *existing
	if strings.TrimSpace(in.Name) != "" {
		updated.Name = in.Name
	}
	if !in.StartsAt.IsZero() {
		updated.StartsAt = in.StartsAt.UTC()
	}
	updated.EndsAt = normalizeOptionalUTC(in.EndsAt)
	updated.RegisterBonusUSD = QuantizeUsageBillingAmount(in.RegisterBonusUSD)
	updated.InviteeBonusUSD = QuantizeUsageBillingAmount(in.InviteeBonusUSD)
	updated.InviterBonusUSD = QuantizeUsageBillingAmount(in.InviterBonusUSD)
	updated.InviteRewardEnabled = in.InviteRewardEnabled
	updated.ValidityDays = in.ValidityDays
	updated.TotalBudgetUSD = quantizeOptionalPositive(in.TotalBudgetUSD)
	updated.DailyGrantCapUSD = quantizeOptionalPositive(in.DailyGrantCapUSD)
	updated.InviterDailyCap = in.InviterDailyCap
	updated.InviterTotalCap = in.InviterTotalCap
	if in.InviterOverrides != nil {
		updated.InviterOverrides = in.InviterOverrides
	}
	updated.DailyGrantAlertUSD = quantizeOptionalPositive(in.DailyGrantAlertUSD)
	updated.DailyConsumeAlertUSD = quantizeOptionalPositive(in.DailyConsumeAlertUSD)
	updated.Normalize()
	if err := updated.Validate(); err != nil {
		return nil, err
	}
	return s.repo.UpdateCampaign(ctx, &updated, operatorID, reason, s.now().UTC())
}

func (s *GiftCampaignService) SetCampaignStatus(ctx context.Context, id, operatorID int64, status, reason string) (*GiftCampaign, error) {
	if s == nil || s.isSimpleMode() {
		return nil, ErrGiftWalletDisabled
	}
	if s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	status = strings.TrimSpace(status)
	switch status {
	case GiftCampaignStatusActive, GiftCampaignStatusPaused, GiftCampaignStatusEnded:
	default:
		return nil, ErrGiftCampaignInvalidConfig.WithMetadata(map[string]string{"field": "status"})
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return nil, ErrGiftCampaignReasonRequired
	}
	return s.repo.SetCampaignStatus(ctx, id, status, operatorID, reason, s.now().UTC())
}

func (s *GiftCampaignService) ListConfigAudit(ctx context.Context, campaignID int64, params pagination.PaginationParams) ([]GiftCampaignConfigAudit, *pagination.PaginationResult, error) {
	if s == nil || s.isSimpleMode() || s.repo == nil {
		return []GiftCampaignConfigAudit{}, &pagination.PaginationResult{Page: 1, PageSize: params.Limit()}, nil
	}
	return s.repo.ListConfigAudit(ctx, campaignID, params)
}

// ---- Hooks Called by AuthService & GiftActivationService ----

// ShouldAllowSignupAffiliateBind returns true when an active campaign with invite rewards is running,
// ensuring fixed invite rewards can work even when legacy consumption rebate is switched off.
func (s *GiftCampaignService) ShouldAllowSignupAffiliateBind(ctx context.Context) bool {
	if s == nil || s.isSimpleMode() || s.repo == nil {
		return false
	}
	c, err := s.repo.GetActiveMainCampaign(ctx, s.now().UTC())
	return err == nil && c != nil && c.InviteRewardEnabled
}

// OnNewUserSignedUp captures the newcomer's campaign binding and signup-time inviter right at signup
// (fail-open so signup is never blocked by campaign telemetry/bookkeeping errors).
func (s *GiftCampaignService) OnNewUserSignedUp(ctx context.Context, user *User) {
	if s == nil || s.isSimpleMode() || user == nil || user.ID <= 0 || s.activationService == nil {
		return
	}
	if err := s.activationService.CaptureSignupQualification(ctx, user); err != nil {
		logger.L().Warn("gift_campaign: failed to capture signup qualification (fail-open)",
			zap.Int64("user_id", user.ID), zap.Error(err))
	}
}

// ResolveCampaignForUser resolves which campaign governs this user:
//  1. If activation already carries a campaign_id, load it (paused/ended campaigns still finish pre-qualified users).
//  2. Otherwise check currently active register_invite campaign covering userCreatedAt.
//  3. Otherwise check if user signed up during a campaign BEFORE it was paused/ended.
//  4. If campaigns exist in DB but none qualifies this user -> return ErrGiftCampaignNotActive (blocks new signups after pause/end).
//  5. If no campaigns exist at all -> return (nil, nil) for backward compatibility.
func (s *GiftCampaignService) ResolveCampaignForUser(ctx context.Context, userCreatedAt time.Time, existingCampaignID *int64) (*GiftCampaign, error) {
	if s == nil || s.isSimpleMode() || s.repo == nil {
		return nil, nil
	}
	if existingCampaignID != nil && *existingCampaignID > 0 {
		c, err := s.repo.GetByID(ctx, *existingCampaignID)
		if err != nil {
			return nil, err
		}
		if c != nil {
			return c, nil
		}
	}
	if active, err := s.repo.GetActiveMainCampaign(ctx, userCreatedAt.UTC()); err == nil && active != nil {
		return active, nil
	}
	if prePause, err := s.repo.FindPrePauseCampaignForSignup(ctx, userCreatedAt.UTC()); err == nil && prePause != nil {
		return prePause, nil
	}
	hasAny, err := s.repo.HasAnyMainCampaign(ctx)
	if err != nil {
		return nil, err
	}
	if hasAny {
		return nil, ErrGiftCampaignNotActive
	}
	return nil, nil
}

// SettleOnQQActivated atomically verifies quota/budget and grants or reserves rewards upon QQ group activation.
func (s *GiftCampaignService) SettleOnQQActivated(ctx context.Context, activationID int64) (*GiftNewcomerActivation, error) {
	if s == nil || s.isSimpleMode() || s.repo == nil || activationID <= 0 {
		return nil, nil
	}
	res, err := s.repo.SettleOnQQActivated(ctx, activationID, s.isGiftGrantEnabled(ctx), s.now().UTC())
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, nil
	}
	s.invalidateUsers(ctx, res.InvalidatedUIDs)
	return res.Activation, nil
}

// SettleOnApproved converts reserved base and/or invite rewards into idempotent lots (expiry starts NOW).
func (s *GiftCampaignService) SettleOnApproved(ctx context.Context, activationID int64) (*GiftNewcomerActivation, error) {
	if s == nil || s.isSimpleMode() || s.repo == nil || activationID <= 0 {
		return nil, nil
	}
	res, err := s.repo.SettleOnApproved(ctx, activationID, s.isGiftGrantEnabled(ctx), s.now().UTC())
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, nil
	}
	s.invalidateUsers(ctx, res.InvalidatedUIDs)
	return res.Activation, nil
}

// SettleBaseOnlyKeepInviteReserved grants the reserved base reward while leaving invite reward reserved for manual review.
func (s *GiftCampaignService) SettleBaseOnlyKeepInviteReserved(ctx context.Context, activationID int64) (*GiftNewcomerActivation, error) {
	if s == nil || s.isSimpleMode() || s.repo == nil || activationID <= 0 {
		return nil, nil
	}
	res, err := s.repo.SettleBaseOnlyKeepInviteReserved(ctx, activationID, s.isGiftGrantEnabled(ctx), s.now().UTC())
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, nil
	}
	s.invalidateUsers(ctx, res.InvalidatedUIDs)
	return res.Activation, nil
}

// DecideInviteReward allows an admin to separately approve or reject a reserved invite bonus ($50 invitee + $100 inviter)
// while keeping the newcomer's base $50 intact when invite is rejected.
func (s *GiftCampaignService) DecideInviteReward(ctx context.Context, activationID, operatorID int64, approve bool, note string) (*GiftNewcomerActivation, error) {
	if s == nil || s.isSimpleMode() {
		return nil, ErrGiftWalletDisabled
	}
	if s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	note = strings.TrimSpace(note)
	if note == "" {
		return nil, ErrGiftCampaignReasonRequired
	}
	res, err := s.repo.DecideInviteReward(ctx, activationID, operatorID, approve, note, s.isGiftGrantEnabled(ctx), s.now().UTC())
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, ErrGiftActivationNotFound
	}
	s.invalidateUsers(ctx, res.InvalidatedUIDs)
	return res.Activation, nil
}

// ReleaseOnRejectedOrExpired releases reserved campaign budget and inviter quota when an activation is rejected or times out.
func (s *GiftCampaignService) ReleaseOnRejectedOrExpired(ctx context.Context, activationID int64, finalStatus string) error {
	if s == nil || s.isSimpleMode() || s.repo == nil || activationID <= 0 {
		return nil
	}
	_, err := s.repo.ReleaseOnRejectedOrExpired(ctx, activationID, finalStatus, s.now().UTC())
	return err
}

// ---- Public & User Read APIs ----

// GetPublicActiveCampaign returns active register/invite campaign info for the registration page.
func (s *GiftCampaignService) GetPublicActiveCampaign(ctx context.Context) (*PublicActiveCampaign, error) {
	if s == nil || s.isSimpleMode() || s.repo == nil {
		return &PublicActiveCampaign{Active: false}, nil
	}
	now := s.now().UTC()
	_, _ = s.repo.ExpireEndedCampaigns(ctx, now)
	c, err := s.repo.GetActiveMainCampaign(ctx, now)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return &PublicActiveCampaign{Active: false}, nil
	}
	out := &PublicActiveCampaign{
		Active:              true,
		CampaignID:          c.ID,
		CampaignKey:         c.CampaignKey,
		Name:                c.Name,
		StartsAt:            &c.StartsAt,
		EndsAt:              c.EndsAt,
		RegisterBonusUSD:    c.RegisterBonusUSD,
		InviteeBonusUSD:     c.InviteeBonusUSD,
		InviterBonusUSD:     c.InviterBonusUSD,
		InviteRewardEnabled: c.InviteRewardEnabled,
		ValidityDays:        c.ValidityDays,
	}
	if s.activationService != nil {
		actCfg := s.activationService.GetConfig(ctx)
		out.RequireQQGroup = actCfg.Enabled && actCfg.RequireQQGroupActivation
		out.WhitelistedGroups = actCfg.PublicGroups()
	}
	if s.giftWalletService != nil {
		if gwCfg, err := s.giftWalletService.GetConfig(ctx); err == nil {
			out.DefaultMultiplier = gwCfg.DefaultMultiplier
			out.EligibleGroupCount = len(gwCfg.AllowedGroupIDs)
		}
	}
	return out, nil
}

// GetUserInviteProgress returns the current user's invite campaign progress (works for both legacy and newcomer inviters!).
func (s *GiftCampaignService) GetUserInviteProgress(ctx context.Context, user *User) (*UserInviteProgressResponse, error) {
	if s == nil || user == nil || s.isSimpleMode() || s.repo == nil {
		return &UserInviteProgressResponse{Enabled: false, Items: []UserInviteProgressItem{}}, nil
	}
	now := s.now().UTC()
	campaign, err := s.repo.GetActiveMainCampaign(ctx, now)
	if err != nil {
		return nil, err
	}
	// If no active campaign right now, fall back to most recent campaign so inviters can still track historical invitees.
	if campaign == nil {
		list, _, listErr := s.repo.ListCampaigns(ctx, "", pagination.PaginationParams{Page: 1, PageSize: 1})
		if listErr == nil && len(list) > 0 {
			c := list[0]
			campaign = &c
		}
	}
	if campaign == nil {
		return &UserInviteProgressResponse{Enabled: false, Items: []UserInviteProgressItem{}}, nil
	}

	statDate := now.Format("2006-01-02")
	dailyUsed, totalUsed, err := s.repo.GetInviterUsage(ctx, campaign.ID, user.ID, statDate)
	if err != nil {
		return nil, err
	}
	dailyCap, totalCap := campaign.EffectiveInviterCaps(user.ID)

	cid := campaign.ID
	items, totalEarned, totalPending, err := s.repo.ListInviterProgress(ctx, user.ID, &cid, 100)
	if err != nil {
		return nil, err
	}
	return &UserInviteProgressResponse{
		Enabled:             campaign.Status == GiftCampaignStatusActive || len(items) > 0,
		CampaignID:          campaign.ID,
		CampaignName:        campaign.Name,
		CampaignStatus:      campaign.Status,
		RegisterBonusUSD:    campaign.RegisterBonusUSD,
		InviteeBonusUSD:     campaign.InviteeBonusUSD,
		InviterBonusUSD:     campaign.InviterBonusUSD,
		InviteRewardEnabled: campaign.InviteRewardEnabled,
		InviterDailyUsed:    dailyUsed,
		InviterDailyCap:     dailyCap,
		InviterTotalUsed:    totalUsed,
		InviterTotalCap:     totalCap,
		TotalEarnedUSD:      totalEarned,
		TotalPendingUSD:     totalPending,
		Items:               items,
	}, nil
}

// ---- Admin Analytics & Consumption-Side Abuse Remediation ----

func (s *GiftCampaignService) GetCampaignReport(ctx context.Context, campaignID int64, startDateStr, endDateStr string) (*GiftCampaignReport, error) {
	if s == nil || s.isSimpleMode() {
		return nil, ErrGiftWalletDisabled
	}
	if s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	campaign, err := s.repo.GetByID(ctx, campaignID)
	if err != nil {
		return nil, err
	}
	if campaign == nil {
		return nil, ErrGiftCampaignNotFound
	}
	now := s.now().UTC()
	endDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, 1)
	startDay := time.Date(campaign.StartsAt.UTC().Year(), campaign.StartsAt.UTC().Month(), campaign.StartsAt.UTC().Day(), 0, 0, 0, 0, time.UTC)
	if strings.TrimSpace(startDateStr) != "" {
		if t, parseErr := time.Parse("2006-01-02", strings.TrimSpace(startDateStr)); parseErr == nil {
			startDay = t.UTC()
		}
	}
	if strings.TrimSpace(endDateStr) != "" {
		if t, parseErr := time.Parse("2006-01-02", strings.TrimSpace(endDateStr)); parseErr == nil {
			endDay = t.UTC().AddDate(0, 0, 1)
		}
	}
	if !endDay.After(startDay) {
		endDay = startDay.AddDate(0, 0, 1)
	}
	report, err := s.repo.GetCampaignReport(ctx, campaignID, startDay, endDay, now)
	if err != nil {
		return nil, err
	}
	report.StartDate = startDay.Format("2006-01-02")
	report.EndDate = endDay.AddDate(0, 0, -1).Format("2006-01-02")
	report.RecomputeDerivedMetrics()
	return report, nil
}

func (s *GiftCampaignService) ListConsumptionAbuseAlerts(ctx context.Context, lookbackHours, minUsers int) ([]ConsumptionAbuseAlert, error) {
	if s == nil || s.isSimpleMode() || s.repo == nil {
		return []ConsumptionAbuseAlert{}, nil
	}
	if lookbackHours <= 0 || lookbackHours > 720 {
		lookbackHours = 24
	}
	if minUsers <= 1 {
		minUsers = 3
	}
	return s.repo.ListConsumptionAbuseAlerts(ctx, lookbackHours, minUsers, s.now().UTC())
}

// ReverseAbuseUsersUnusedGift reverses ONLY unused active gift_wallet_lots for flagged abuse accounts.
// Recharge wallet (users.balance) is strictly never touched (PRD §3).
func (s *GiftCampaignService) ReverseAbuseUsersUnusedGift(ctx context.Context, operatorID int64, in ReverseAbuseUnusedGiftInput) (*ReverseAbuseUnusedGiftResult, error) {
	if s == nil || s.isSimpleMode() {
		return nil, ErrGiftWalletDisabled
	}
	if s.repo == nil || s.giftWalletService == nil {
		return nil, ErrServiceUnavailable
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		return nil, ErrGiftCampaignReasonRequired
	}
	cleaned := make([]int64, 0, len(in.UserIDs))
	seen := make(map[int64]struct{}, len(in.UserIDs))
	for _, uid := range in.UserIDs {
		if uid <= 0 {
			continue
		}
		if _, dup := seen[uid]; dup {
			continue
		}
		seen[uid] = struct{}{}
		cleaned = append(cleaned, uid)
	}
	if len(cleaned) == 0 {
		return &ReverseAbuseUnusedGiftResult{AffectedUsers: []int64{}}, nil
	}

	activeLots, err := s.repo.ListActiveLotsForUsers(ctx, cleaned, s.now().UTC())
	if err != nil {
		return nil, err
	}
	out := &ReverseAbuseUnusedGiftResult{AffectedUsers: []int64{}}
	affectedMap := make(map[int64]struct{})
	totalReversed := decimal.Zero
	for _, ref := range activeLots {
		// Pass nil Amount so ReverseLot reverses full remaining_amount only (never touches users.balance).
		lot, rErr := s.giftWalletService.ReverseLot(ctx, operatorID, GiftWalletReverseInput{
			LotID:  ref.ID,
			Amount: nil,
			Reason: "[消费风控冲正] " + reason,
		})
		if rErr != nil {
			if errors.Is(rErr, ErrGiftWalletInsufficientLotBalance) || errors.Is(rErr, ErrGiftWalletLotNotFound) {
				continue
			}
			return nil, rErr
		}
		out.ReversedLots++
		delta := decimal.NewFromFloat(ref.RemainingAmount).Sub(decimal.NewFromFloat(lot.RemainingAmount))
		if delta.GreaterThan(decimal.Zero) {
			totalReversed = totalReversed.Add(delta)
		}
		if _, ok := affectedMap[lot.UserID]; !ok {
			affectedMap[lot.UserID] = struct{}{}
			out.AffectedUsers = append(out.AffectedUsers, lot.UserID)
		}
	}
	out.ReversedAmountUSD, _ = totalReversed.Round(UsageBillingMonetaryScale).Float64()
	return out, nil
}

func normalizeOptionalUTC(t *time.Time) *time.Time {
	if t == nil || t.IsZero() {
		return nil
	}
	v := t.UTC()
	return &v
}

func quantizeOptionalPositive(v *float64) *float64 {
	if v == nil || math.IsNaN(*v) || math.IsInf(*v, 0) || *v <= 0 {
		return nil
	}
	q := QuantizeUsageBillingAmount(*v)
	return &q
}
