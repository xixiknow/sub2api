package service

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/qqbot"
	"go.uber.org/zap"
)

const giftActivationConfigCacheTTL = 5 * time.Second

type GiftActivationFilter struct {
	UserID       *int64
	Status       string
	AppealStatus string
	RiskLevel    string
	Signal       string
	QQOpenID     string
	OverdueOnly  bool
	SLAHours     int
}

type QQBindingHistoryFilter struct {
	AppID    string
	UserID   *int64
	QQOpenID string
}

type GiftActivationRedeemParams struct {
	AppID        string
	CodeHash     string
	Scene        qqbot.Scene
	GroupOpenID  string
	QQOpenID     string
	UnionOpenID  string
	Config       CampaignActivationConfig
	Now          time.Time
	EvaluateRisk func(ctx context.Context, userID int64, inviterID *int64) GiftActivationRiskDecision
}

type GiftActivationRepository interface {
	GetByUserID(ctx context.Context, userID int64) (*GiftNewcomerActivation, error)
	GetByID(ctx context.Context, id int64) (*GiftNewcomerActivation, error)
	EnsurePendingForUser(ctx context.Context, user *User, inviterID *int64, windowExpiresAt time.Time, ruleVersion string, now time.Time) (*GiftNewcomerActivation, error)
	BindCampaignIfUnset(ctx context.Context, userID, campaignID int64, campaignKey string) error
	ReplaceActivationCode(ctx context.Context, appID string, userID int64, codeHash string, expiresAt, now time.Time) error
	RedeemActivationCode(ctx context.Context, params GiftActivationRedeemParams) (*GiftNewcomerActivation, error)
	CompleteSecondaryCaptcha(ctx context.Context, userID int64, fingerprint string, now time.Time) (*GiftNewcomerActivation, error)
	SubmitAppeal(ctx context.Context, userID int64, reason string, now time.Time) (*GiftNewcomerActivation, error)
	AdminDecide(ctx context.Context, activationID, operatorID int64, decision, note string, captchaWindowHours int, now time.Time) (*GiftNewcomerActivation, error)
	AdminResolveAppeal(ctx context.Context, activationID, operatorID int64, decision, note string, now time.Time) (*GiftNewcomerActivation, error)
	ExpireTimedOut(ctx context.Context, now time.Time) (int64, error)
	ExpireTimedOutIDs(ctx context.Context, now time.Time) ([]int64, error)
	ExpireTimedOutForUser(ctx context.Context, userID int64, now time.Time) error
	ExpireTimedOutForUserID(ctx context.Context, userID int64, now time.Time) (int64, error)
	ListActivations(ctx context.Context, filter GiftActivationFilter, params pagination.PaginationParams, now time.Time) ([]GiftNewcomerActivation, *pagination.PaginationResult, error)
	ListEvents(ctx context.Context, activationID int64) ([]GiftActivationEvent, error)
	AppendEvent(ctx context.Context, activationID, userID int64, eventType, actorType string, actorID *int64, detail map[string]any) error
	CollectRiskInput(ctx context.Context, userID int64, inviterID *int64, cfg CampaignActivationConfig, now time.Time) (GiftActivationRiskInput, error)
	GetUserInviterID(ctx context.Context, userID int64) (*int64, error)
	ListQQBindingHistory(ctx context.Context, filter QQBindingHistoryFilter, params pagination.PaginationParams) ([]QQBindingHistoryEntry, *pagination.PaginationResult, error)
}

type GiftActivationCaptchaVerifier interface {
	VerifyCheckinCaptcha(ctx context.Context, proof CaptchaProof, remoteIP string) (string, error)
}

type GiftActivationService struct {
	repo            GiftActivationRepository
	settingRepo     SettingRepository
	captchaVerifier GiftActivationCaptchaVerifier
	campaignService *GiftCampaignService
	cfg             *config.Config

	mu          sync.RWMutex
	cachedCfg   CampaignActivationConfig
	cachedUntil time.Time

	limiter *ttlCounter
	now     func() time.Time
}

func (s *GiftActivationService) SetCampaignService(svc *GiftCampaignService) {
	if s != nil {
		s.campaignService = svc
	}
}

func NewGiftActivationService(
	repo GiftActivationRepository,
	settingRepo SettingRepository,
	authService *AuthService,
	cfg *config.Config,
) *GiftActivationService {
	var verifier GiftActivationCaptchaVerifier
	if authService != nil {
		verifier = authService
	}
	return &GiftActivationService{
		repo:            repo,
		settingRepo:     settingRepo,
		captchaVerifier: verifier,
		cfg:             cfg,
		limiter:         newTTLCounter(time.Minute),
		now:             time.Now,
	}
}

func (s *GiftActivationService) isSimpleMode() bool {
	return s != nil && s.cfg != nil && s.cfg.RunMode == config.RunModeSimple
}

func (s *GiftActivationService) GetConfig(ctx context.Context) CampaignActivationConfig {
	def := DefaultCampaignActivationConfig()
	if s == nil || s.isSimpleMode() {
		return def
	}
	s.mu.RLock()
	if s.now().Before(s.cachedUntil) {
		cfg := s.cachedCfg
		s.mu.RUnlock()
		return cfg
	}
	s.mu.RUnlock()

	cfg := def
	if s.settingRepo != nil {
		if raw, err := s.settingRepo.GetValue(ctx, SettingKeyGiftActivationConfig); err == nil && strings.TrimSpace(raw) != "" {
			if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
				logger.L().Warn("gift_activation: failed to unmarshal config, falling back to defaults", zap.Error(err))
				cfg = def
			}
		}
	}
	cfg.Normalize()

	s.mu.Lock()
	s.cachedCfg = cfg
	s.cachedUntil = s.now().Add(giftActivationConfigCacheTTL)
	s.mu.Unlock()
	return cfg
}

func (s *GiftActivationService) IsActivationEnabled(ctx context.Context) bool {
	if s == nil || s.isSimpleMode() {
		return false
	}
	return s.GetConfig(ctx).Enabled
}

func (s *GiftActivationService) InvalidateConfigCache() {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.cachedUntil = time.Time{}
	s.mu.Unlock()
}

func (s *GiftActivationService) UpdateConfig(ctx context.Context, input CampaignActivationConfig) (*CampaignActivationConfig, error) {
	if s == nil || s.settingRepo == nil {
		return nil, ErrServiceUnavailable
	}
	if s.isSimpleMode() {
		return nil, ErrGiftActivationDisabled
	}
	input.Normalize()
	if input.Enabled && input.CampaignStartAt == nil {
		now := s.now().UTC()
		input.CampaignStartAt = &now
	}
	if input.Enabled && input.RequireQQGroupActivation && len(input.ActiveWhitelistedGroups()) == 0 {
		return nil, infraerrors.BadRequest("GIFT_ACTIVATION_INVALID_CONFIG", "启用 QQ 群激活前，请至少配置 1 个启用的官方活动群白名单")
	}
	raw, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}
	if err := s.settingRepo.Set(ctx, SettingKeyGiftActivationConfig, string(raw)); err != nil {
		return nil, err
	}
	s.InvalidateConfigCache()
	saved := s.GetConfig(ctx)
	return &saved, nil
}

func (s *GiftActivationService) loadQQBotAppID(ctx context.Context) (string, bool, error) {
	if s == nil || s.settingRepo == nil {
		return "", false, nil
	}
	v, err := s.settingRepo.GetMultiple(ctx, []string{
		SettingKeyQQBotEnabled, SettingKeyQQBotAppID, SettingKeyQQBotAppSecret,
	})
	if err != nil {
		return "", false, err
	}
	appID := strings.TrimSpace(v[SettingKeyQQBotAppID])
	ready := v[SettingKeyQQBotEnabled] == "true" && appID != "" && strings.TrimSpace(v[SettingKeyQQBotAppSecret]) != ""
	return appID, ready, nil
}

// CaptureSignupQualification eagerly freezes a newcomer's campaign_id and signup-time inviter
// right when the account is created, ensuring:
//  1. Post-signup inviter binding cannot retroactively claim campaign invite bonuses.
//  2. Pausing/ending the campaign later still lets pre-qualified newcomers finish within 72h.
func (s *GiftActivationService) CaptureSignupQualification(ctx context.Context, user *User) error {
	if s == nil || s.repo == nil || user == nil || user.ID <= 0 || s.isSimpleMode() {
		return nil
	}
	cfg := s.GetConfig(ctx)
	if !cfg.Enabled || cfg.IsLegacyUser(user.CreatedAt) {
		return nil
	}
	var camp *GiftCampaign
	if s.campaignService != nil {
		var err error
		camp, err = s.campaignService.ResolveCampaignForUser(ctx, user.CreatedAt, nil)
		if err != nil {
			if errors.Is(err, ErrGiftCampaignNotActive) {
				return nil
			}
			return err
		}
	}
	now := s.now().UTC()
	inviterID, _ := s.repo.GetUserInviterID(ctx, user.ID)
	winExp := user.CreatedAt.UTC().Add(time.Duration(cfg.ActivationWindowHours) * time.Hour)
	if _, err := s.repo.EnsurePendingForUser(ctx, user, inviterID, winExp, cfg.RuleVersion, now); err != nil {
		return err
	}
	if camp != nil {
		_ = s.repo.BindCampaignIfUnset(ctx, user.ID, camp.ID, camp.CampaignKey)
	}
	return nil
}

func (s *GiftActivationService) expireUserAndRelease(ctx context.Context, userID int64, now time.Time) {
	if s == nil || s.repo == nil || userID <= 0 {
		return
	}
	expiredID, err := s.repo.ExpireTimedOutForUserID(ctx, userID, now)
	if err == nil && expiredID > 0 && s.campaignService != nil {
		_ = s.campaignService.ReleaseOnRejectedOrExpired(ctx, expiredID, GiftRewardStatusExpired)
	}
}

func (s *GiftActivationService) GetUserActivationStatus(ctx context.Context, user *User) (*UserGiftActivationStatus, error) {
	if s == nil || user == nil || s.isSimpleMode() {
		return &UserGiftActivationStatus{
			Enabled:           false,
			Eligible:          false,
			WhitelistedGroups: []PublicQQWhitelistGroup{},
		}, nil
	}
	cfg := s.GetConfig(ctx)
	if !cfg.Enabled {
		return &UserGiftActivationStatus{
			Enabled:           false,
			Eligible:          false,
			WhitelistedGroups: []PublicQQWhitelistGroup{},
		}, nil
	}
	if cfg.IsLegacyUser(user.CreatedAt) {
		return &UserGiftActivationStatus{
			Enabled:           true,
			Eligible:          false,
			IsLegacyUser:      true,
			CampaignStartAt:   cfg.CampaignStartAt,
			WhitelistedGroups: []PublicQQWhitelistGroup{},
		}, nil
	}

	now := s.now().UTC()
	s.expireUserAndRelease(ctx, user.ID, now)

	var rec *GiftNewcomerActivation
	if s.repo != nil {
		var err error
		rec, err = s.repo.GetByUserID(ctx, user.ID)
		if err != nil {
			return nil, err
		}
	}

	// Resolve governing campaign (blocks post-pause new signups while allowing pre-qualified users to finish).
	var camp *GiftCampaign
	if s.campaignService != nil {
		var existingCampID *int64
		if rec != nil {
			existingCampID = rec.CampaignID
		}
		var err error
		camp, err = s.campaignService.ResolveCampaignForUser(ctx, user.CreatedAt, existingCampID)
		if err != nil {
			if errors.Is(err, ErrGiftCampaignNotActive) {
				return &UserGiftActivationStatus{
					Enabled:           true,
					Eligible:          false,
					IsLegacyUser:      false,
					CampaignStartAt:   cfg.CampaignStartAt,
					WhitelistedGroups: []PublicQQWhitelistGroup{},
				}, nil
			}
			return nil, err
		}
	}

	var hasInviter bool
	if rec != nil && rec.InviterUserID != nil && *rec.InviterUserID > 0 {
		hasInviter = true
	} else if rec == nil && s.repo != nil {
		if inv, _ := s.repo.GetUserInviterID(ctx, user.ID); inv != nil && *inv > 0 {
			hasInviter = true
		}
	}

	if rec == nil {
		winExp := user.CreatedAt.UTC().Add(time.Duration(cfg.ActivationWindowHours) * time.Hour)
		status := GiftActivationStatusPendingActivation
		if !winExp.After(now) {
			status = GiftActivationStatusExpired
		}
		campKey := "default"
		var campID *int64
		if camp != nil {
			campKey = camp.CampaignKey
			id := camp.ID
			campID = &id
		}
		rec = &GiftNewcomerActivation{
			CampaignID:         campID,
			CampaignKey:        campKey,
			UserID:             user.ID,
			Status:             status,
			BaseRewardStatus:   GiftRewardStatusNone,
			InviteRewardStatus: GiftRewardStatusNone,
			RiskLevel:          GiftRiskLevelNone,
			RiskSignals:        []string{},
			RiskFacts:          map[string]any{},
			RuleVersion:        cfg.RuleVersion,
			WindowExpiresAt:    winExp,
			AppealStatus:       GiftAppealStatusNone,
		}
	}
	if rec.QQOpenID != "" {
		rec.QQOpenIDMasked = maskMiddle(rec.QQOpenID)
	}

	canGenerate := rec.Status == GiftActivationStatusPendingActivation && rec.WindowExpiresAt.After(now)
	canCaptcha := rec.Status == GiftActivationStatusPendingCaptcha && rec.WindowExpiresAt.After(now)
	canAppeal := (rec.Status == GiftActivationStatusRejected || rec.Status == GiftActivationStatusPendingReview) &&
		rec.AppealStatus == GiftAppealStatusNone

	out := &UserGiftActivationStatus{
		Enabled:           true,
		Eligible:          true,
		IsLegacyUser:      false,
		CampaignStartAt:   cfg.CampaignStartAt,
		HasInviter:        hasInviter,
		WhitelistedGroups: cfg.PublicGroups(),
		Activation:        rec,
		CanGenerateCode:   canGenerate,
		CanVerifyCaptcha:  canCaptcha,
		CanAppeal:         canAppeal,
	}
	if camp != nil {
		cid := camp.ID
		out.CampaignID = &cid
		out.CampaignName = camp.Name
		out.CampaignStatus = camp.Status
		out.RegisterBonusUSD = camp.RegisterBonusUSD
		out.InviteeBonusUSD = camp.InviteeBonusUSD
		out.InviterBonusUSD = camp.InviterBonusUSD
		out.InviteRewardEnabled = camp.InviteRewardEnabled
	}
	return out, nil
}

func (s *GiftActivationService) CreateActivationCode(ctx context.Context, user *User) (*GiftActivationCode, error) {
	if s == nil || s.repo == nil || user == nil || s.isSimpleMode() {
		return nil, ErrGiftActivationDisabled
	}
	cfg := s.GetConfig(ctx)
	if !cfg.Enabled {
		return nil, ErrGiftActivationDisabled
	}
	if cfg.IsLegacyUser(user.CreatedAt) {
		return nil, ErrGiftActivationLegacyUser
	}
	appID, ready, err := s.loadQQBotAppID(ctx)
	if err != nil {
		return nil, err
	}
	if !ready {
		return nil, ErrQQBotDisabled
	}
	if s.limiter.incr("act-code:"+strconv.FormatInt(user.ID, 10)) > qqbotBindLimitPerMinute {
		return nil, ErrQQBotTooFrequent
	}

	now := s.now().UTC()
	s.expireUserAndRelease(ctx, user.ID, now)

	existing, err := s.repo.GetByUserID(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	var camp *GiftCampaign
	if s.campaignService != nil {
		var existingCampID *int64
		if existing != nil {
			existingCampID = existing.CampaignID
		}
		camp, err = s.campaignService.ResolveCampaignForUser(ctx, user.CreatedAt, existingCampID)
		if err != nil {
			return nil, err
		}
	}

	inviterID, _ := s.repo.GetUserInviterID(ctx, user.ID)
	winExp := user.CreatedAt.UTC().Add(time.Duration(cfg.ActivationWindowHours) * time.Hour)
	rec, err := s.repo.EnsurePendingForUser(ctx, user, inviterID, winExp, cfg.RuleVersion, now)
	if err != nil {
		return nil, err
	}
	if camp != nil {
		_ = s.repo.BindCampaignIfUnset(ctx, user.ID, camp.ID, camp.CampaignKey)
	}
	if rec.Status != GiftActivationStatusPendingActivation {
		return nil, ErrGiftActivationInvalidState
	}
	if !rec.WindowExpiresAt.After(now) {
		s.expireUserAndRelease(ctx, user.ID, now)
		return nil, ErrGiftActivationWindowExpired
	}

	code, err := newQQBotBindCode()
	if err != nil {
		return nil, err
	}
	expiresAt := now.Add(giftActivationCodeTTL)
	if err := s.repo.ReplaceActivationCode(ctx, appID, user.ID, giftActivationCodeHash(appID, code), expiresAt, now); err != nil {
		return nil, err
	}
	_ = s.repo.AppendEvent(ctx, rec.ID, user.ID, "code_issued", "user", &user.ID, map[string]any{
		"expires_at": expiresAt.Format(time.RFC3339),
	})
	return &GiftActivationCode{Code: code, ExpiresAt: expiresAt}, nil
}

// RedeemQQGroupActivation is invoked by QQBotService when a user sends "/激活 <code >".
// It enforces group-only whitelisted channel, permanent binding-history & QQ dedup,
// does NOT modify qqbot_bindings, and runs risk evaluation atomically.
func (s *GiftActivationService) RedeemQQGroupActivation(
	ctx context.Context,
	appID string,
	scene qqbot.Scene,
	groupOpenID string,
	qqOpenID string,
	unionOpenID string,
	rawCode string,
) (*GiftNewcomerActivation, error) {
	if s == nil || s.repo == nil || s.isSimpleMode() {
		return nil, ErrGiftActivationDisabled
	}
	cfg := s.GetConfig(ctx)
	if !cfg.Enabled {
		return nil, ErrGiftActivationDisabled
	}
	if scene != qqbot.SceneGroup {
		return nil, ErrGiftActivationGroupOnly
	}
	if !cfg.IsGroupWhitelisted(groupOpenID) {
		return nil, ErrGiftActivationGroupNotWhitelisted
	}
	code := normalizeQQBotBindCode(rawCode)
	if !validQQBotBindCode(code) {
		return nil, ErrGiftActivationCodeInvalid
	}
	if s.limiter.incr("act-qq:"+qqOpenID) > qqbotBindLimitPerMinute {
		return nil, ErrQQBotTooFrequent
	}

	// Multi-group cross-OpenID diagnostic log (PRD Section 1).
	if len(cfg.ActiveWhitelistedGroups()) > 1 {
		logger.L().Info("qqbot.activation.multi_group_identity_check",
			zap.String("app_id", appID),
			zap.String("group_openid", groupOpenID),
			zap.String("qq_openid_masked", maskMiddle(qqOpenID)),
			zap.Bool("has_union_openid", strings.TrimSpace(unionOpenID) != ""),
		)
	}

	now := s.now().UTC()
	rec, err := s.repo.RedeemActivationCode(ctx, GiftActivationRedeemParams{
		AppID:       appID,
		CodeHash:    giftActivationCodeHash(appID, code),
		Scene:       scene,
		GroupOpenID: strings.TrimSpace(groupOpenID),
		QQOpenID:    strings.TrimSpace(qqOpenID),
		UnionOpenID: strings.TrimSpace(unionOpenID),
		Config:      cfg,
		Now:         now,
		EvaluateRisk: func(evalCtx context.Context, userID int64, inviterID *int64) GiftActivationRiskDecision {
			riskInput, err := s.repo.CollectRiskInput(evalCtx, userID, inviterID, cfg, now)
			if err != nil {
				logger.L().Warn("gift_activation: collect risk input failed, using safe fallback", zap.Int64("user_id", userID), zap.Error(err))
			}
			return EvaluateGiftActivationRisk(cfg, riskInput)
		},
	})
	if err != nil {
		return nil, err
	}
	if s.campaignService != nil && rec != nil {
		settled, sErr := s.campaignService.SettleOnQQActivated(ctx, rec.ID)
		if sErr != nil {
			logger.L().Warn("gift_activation: campaign settlement on QQ activation failed",
				zap.Int64("activation_id", rec.ID), zap.Error(sErr))
		} else if settled != nil {
			rec = settled
		}
	}
	return rec, nil
}

func (s *GiftActivationService) VerifySecondaryCaptcha(ctx context.Context, user *User, proof CaptchaProof, remoteIP string) (*GiftNewcomerActivation, error) {
	if s == nil || s.repo == nil || user == nil || s.isSimpleMode() {
		return nil, ErrGiftActivationDisabled
	}
	cfg := s.GetConfig(ctx)
	if !cfg.Enabled {
		return nil, ErrGiftActivationDisabled
	}
	if cfg.IsLegacyUser(user.CreatedAt) {
		return nil, ErrGiftActivationLegacyUser
	}
	if s.captchaVerifier == nil {
		return nil, ErrServiceUnavailable
	}
	now := s.now().UTC()
	s.expireUserAndRelease(ctx, user.ID, now)

	rec, err := s.repo.GetByUserID(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	if rec == nil || rec.Status != GiftActivationStatusPendingCaptcha {
		return nil, ErrGiftActivationInvalidState
	}
	if !rec.WindowExpiresAt.After(now) {
		s.expireUserAndRelease(ctx, user.ID, now)
		return nil, ErrGiftActivationWindowExpired
	}

	fingerprint, err := s.captchaVerifier.VerifyCheckinCaptcha(ctx, proof, remoteIP)
	if err != nil {
		return nil, err
	}
	updated, err := s.repo.CompleteSecondaryCaptcha(ctx, user.ID, fingerprint, now)
	if err != nil {
		return nil, err
	}
	if s.campaignService != nil && updated != nil {
		switch updated.Status {
		case GiftActivationStatusApproved:
			if settled, sErr := s.campaignService.SettleOnApproved(ctx, updated.ID); sErr != nil {
				logger.L().Warn("gift_activation: campaign settle after captcha failed", zap.Int64("activation_id", updated.ID), zap.Error(sErr))
			} else if settled != nil {
				updated = settled
			}
		case GiftActivationStatusPendingReview:
			// Newcomer passed captcha; grant base reward now while invite bonus stays reserved for invite review (PRD §3).
			if settled, sErr := s.campaignService.SettleBaseOnlyKeepInviteReserved(ctx, updated.ID); sErr != nil {
				logger.L().Warn("gift_activation: base settle after captcha failed", zap.Int64("activation_id", updated.ID), zap.Error(sErr))
			} else if settled != nil {
				updated = settled
			}
		}
	}
	return updated, nil
}

func (s *GiftActivationService) SubmitAppeal(ctx context.Context, user *User, reason string) (*GiftNewcomerActivation, error) {
	if s == nil || s.repo == nil || user == nil || s.isSimpleMode() {
		return nil, ErrGiftActivationDisabled
	}
	cfg := s.GetConfig(ctx)
	if !cfg.Enabled {
		return nil, ErrGiftActivationDisabled
	}
	if cfg.IsLegacyUser(user.CreatedAt) {
		return nil, ErrGiftActivationLegacyUser
	}
	trimmed := strings.TrimSpace(reason)
	if trimmed == "" {
		return nil, ErrGiftActivationNoteRequired
	}
	if len([]rune(trimmed)) > 500 {
		trimmed = string([]rune(trimmed)[:500])
	}
	return s.repo.SubmitAppeal(ctx, user.ID, trimmed, s.now().UTC())
}

// ---- Admin APIs ----

func (s *GiftActivationService) ListActivations(ctx context.Context, filter GiftActivationFilter, params pagination.PaginationParams) ([]GiftNewcomerActivation, *pagination.PaginationResult, error) {
	if s == nil || s.repo == nil {
		return []GiftNewcomerActivation{}, &pagination.PaginationResult{}, nil
	}
	now := s.now().UTC()
	_, _ = s.ExpireTimedOutActivations(ctx)
	cfg := s.GetConfig(ctx)
	filter.SLAHours = cfg.ReviewSLAHours
	items, pag, err := s.repo.ListActivations(ctx, filter, params, now)
	if err != nil {
		return nil, nil, err
	}
	for i := range items {
		if items[i].QQOpenID != "" {
			items[i].QQOpenIDMasked = maskMiddle(items[i].QQOpenID)
		}
	}
	return items, pag, nil
}

func (s *GiftActivationService) GetActivationDetail(ctx context.Context, activationID int64) (*GiftActivationDetail, error) {
	if s == nil || s.repo == nil {
		return nil, ErrGiftActivationNotFound
	}
	rec, err := s.repo.GetByID(ctx, activationID)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		return nil, ErrGiftActivationNotFound
	}
	if rec.QQOpenID != "" {
		rec.QQOpenIDMasked = maskMiddle(rec.QQOpenID)
	}
	cfg := s.GetConfig(ctx)
	if rec.Status == GiftActivationStatusPendingReview && rec.ActivatedAt != nil &&
		s.now().UTC().Sub(*rec.ActivatedAt) > time.Duration(cfg.ReviewSLAHours)*time.Hour {
		rec.Overdue = true
	}
	events, err := s.repo.ListEvents(ctx, activationID)
	if err != nil {
		return nil, err
	}
	return &GiftActivationDetail{Activation: *rec, Events: events}, nil
}

func (s *GiftActivationService) AdminDecide(ctx context.Context, activationID, operatorID int64, decision, note string) (*GiftNewcomerActivation, error) {
	if s == nil || s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	decision = strings.TrimSpace(decision)
	note = strings.TrimSpace(note)
	if note == "" {
		return nil, ErrGiftActivationNoteRequired
	}
	if decision != GiftActivationDecisionApprove &&
		decision != GiftActivationDecisionReject &&
		decision != GiftActivationDecisionRequireCaptcha {
		return nil, ErrGiftActivationInvalidState
	}
	cfg := s.GetConfig(ctx)
	updated, err := s.repo.AdminDecide(ctx, activationID, operatorID, decision, note, cfg.CaptchaWindowHours, s.now().UTC())
	if err != nil {
		return nil, err
	}
	if s.campaignService != nil && updated != nil {
		switch decision {
		case GiftActivationDecisionApprove:
			if settled, sErr := s.campaignService.SettleOnApproved(ctx, updated.ID); sErr != nil {
				logger.L().Warn("gift_activation: settle on admin approve failed", zap.Int64("activation_id", updated.ID), zap.Error(sErr))
			} else if settled != nil {
				updated = settled
			}
		case GiftActivationDecisionReject:
			if rErr := s.campaignService.ReleaseOnRejectedOrExpired(ctx, updated.ID, GiftRewardStatusRejected); rErr != nil {
				logger.L().Warn("gift_activation: release on admin reject failed", zap.Int64("activation_id", updated.ID), zap.Error(rErr))
			} else if refreshed, gErr := s.repo.GetByID(ctx, updated.ID); gErr == nil && refreshed != nil {
				updated = refreshed
			}
		}
	}
	return updated, nil
}

func (s *GiftActivationService) AdminResolveAppeal(ctx context.Context, activationID, operatorID int64, decision, note string) (*GiftNewcomerActivation, error) {
	if s == nil || s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	decision = strings.TrimSpace(decision)
	note = strings.TrimSpace(note)
	if note == "" {
		return nil, ErrGiftActivationNoteRequired
	}
	if decision != GiftActivationDecisionApprove && decision != GiftActivationDecisionReject {
		return nil, ErrGiftActivationInvalidState
	}
	updated, err := s.repo.AdminResolveAppeal(ctx, activationID, operatorID, decision, note, s.now().UTC())
	if err != nil {
		return nil, err
	}
	if s.campaignService != nil && updated != nil && decision == GiftActivationDecisionApprove {
		if settled, sErr := s.campaignService.SettleOnApproved(ctx, updated.ID); sErr != nil {
			logger.L().Warn("gift_activation: settle on appeal approve failed", zap.Int64("activation_id", updated.ID), zap.Error(sErr))
		} else if settled != nil {
			updated = settled
		}
	}
	return updated, nil
}

func (s *GiftActivationService) ExpireTimedOutActivations(ctx context.Context) (int64, error) {
	if s == nil || s.repo == nil {
		return 0, nil
	}
	ids, err := s.repo.ExpireTimedOutIDs(ctx, s.now().UTC())
	if err != nil {
		return 0, err
	}
	if s.campaignService != nil {
		for _, id := range ids {
			if rErr := s.campaignService.ReleaseOnRejectedOrExpired(ctx, id, GiftRewardStatusExpired); rErr != nil {
				logger.L().Warn("gift_activation: release on timeout failed", zap.Int64("activation_id", id), zap.Error(rErr))
			}
		}
	}
	return int64(len(ids)), nil
}

func (s *GiftActivationService) ListQQBindingHistory(ctx context.Context, filter QQBindingHistoryFilter, params pagination.PaginationParams) ([]QQBindingHistoryEntry, *pagination.PaginationResult, error) {
	if s == nil || s.repo == nil {
		return []QQBindingHistoryEntry{}, &pagination.PaginationResult{}, nil
	}
	return s.repo.ListQQBindingHistory(ctx, filter, params)
}

func IsGiftActivationUniqueErr(err error) bool {
	return isUniqueViolation(err) || errors.Is(err, ErrGiftActivationQQAlreadyUsed) || errors.Is(err, ErrGiftActivationDuplicateIdentity)
}
