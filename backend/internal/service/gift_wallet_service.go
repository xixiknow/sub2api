package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
)

const giftWalletConfigCacheTTL = 5 * time.Second

// GiftWalletBalanceCache caches per-user available gift wallet balance (optional Redis layer).
type GiftWalletBalanceCache interface {
	GetUserGiftBalance(ctx context.Context, userID int64) (float64, bool, error)
	SetUserGiftBalance(ctx context.Context, userID int64, balance float64, ttl time.Duration) error
	InvalidateUserGiftBalance(ctx context.Context, userID int64) error
}

// GiftWalletRepository manages gift_wallet_lots and gift_wallet_ledger persistence.
type GiftWalletRepository interface {
	GetAvailableBalance(ctx context.Context, userID int64, at time.Time) (float64, error)
	GetUserSummary(ctx context.Context, userID int64, at time.Time) (*GiftWalletSummary, error)
	GetActiveHoldersSummary(ctx context.Context, at time.Time) (*GiftWalletHoldersSummary, error)
	CreateGrant(ctx context.Context, input GiftWalletGrantParams) (*GiftWalletLot, error)
	ReverseLot(ctx context.Context, lotID int64, amount *float64, reason string, operatorID int64) (*GiftWalletLot, error)
	BatchExtendExpiry(ctx context.Context, input GiftWalletBatchExtendParams) (*GiftWalletBatchExtendResult, error)
	ListLots(ctx context.Context, filter GiftWalletLotFilter, params pagination.PaginationParams) ([]GiftWalletLot, *pagination.PaginationResult, error)
	ListLedger(ctx context.Context, filter GiftWalletLedgerFilter, params pagination.PaginationParams) ([]GiftWalletLedgerEntry, *pagination.PaginationResult, error)
}

type GiftWalletGrantParams struct {
	UserID      int64
	SourceType  string
	CampaignID  *int64
	SourceRefID *string
	Amount      float64
	ExpiresAt   *time.Time
	Reason      string
	OperatorID  *int64
}

type GiftWalletBatchExtendParams struct {
	LotIDs     []int64
	CampaignID *int64
	ExtendDays int
	Reason     string
	OperatorID int64
}

type GiftWalletBatchExtendResult struct {
	UpdatedLots     int64   `json:"updated_lots"`
	AffectedUserIDs []int64 `json:"affected_user_ids"`
}

type GiftWalletLotFilter struct {
	UserID     *int64
	SourceType string
	Status     string
	CampaignID *int64
}

type GiftWalletLedgerFilter struct {
	UserID     *int64
	LotID      *int64
	EntryType  string
	SourceType string
	RequestID  string
}

type GiftWalletManualGrantInput struct {
	UserID       int64      `json:"user_id"`
	Amount       float64    `json:"amount"`
	ValidityDays *int       `json:"validity_days"`
	ExpiresAt    *time.Time `json:"expires_at"`
	Reason       string     `json:"reason"`
}

type GiftWalletReverseInput struct {
	LotID  int64    `json:"lot_id"`
	Amount *float64 `json:"amount"` // nil = reverse full remaining_amount
	Reason string   `json:"reason"`
}

type GiftWalletBatchExtendInput struct {
	LotIDs     []int64 `json:"lot_ids"`
	CampaignID *int64  `json:"campaign_id"`
	ExtendDays int     `json:"extend_days"`
	Reason     string  `json:"reason"`
}

type GiftWalletAdminConfigResponse struct {
	Config  GiftWalletConfig         `json:"config"`
	Holders GiftWalletHoldersSummary `json:"holders"`
}

// GiftWalletService provides gift wallet configuration, preflight checks, balance queries, and admin operations.
type GiftWalletService struct {
	repo        GiftWalletRepository
	settingRepo SettingRepository
	groupRepo   GroupRepository
	userRepo    UserRepository
	cache       GiftWalletBalanceCache
	cfg         *config.Config

	mu              sync.RWMutex
	cachedCfg       *GiftWalletConfig
	cachedUntil     time.Time
	now             func() time.Time
	onConfigUpdated func()
}

// SetOnConfigUpdated registers a hook called after gift_wallet_config is persisted
// (e.g. to invalidate embedded HTMLCache / public settings injection).
func (s *GiftWalletService) SetOnConfigUpdated(fn func()) {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.onConfigUpdated = fn
	s.mu.Unlock()
}

func NewGiftWalletService(
	repo GiftWalletRepository,
	settingRepo SettingRepository,
	groupRepo GroupRepository,
	userRepo UserRepository,
	cache GiftWalletBalanceCache,
	cfg *config.Config,
) *GiftWalletService {
	return &GiftWalletService{
		repo:        repo,
		settingRepo: settingRepo,
		groupRepo:   groupRepo,
		userRepo:    userRepo,
		cache:       cache,
		cfg:         cfg,
		now:         time.Now,
	}
}

func (s *GiftWalletService) isSimpleMode() bool {
	return s != nil && s.cfg != nil && s.cfg.RunMode == config.RunModeSimple
}

// IsEnabled returns whether the gift wallet feature is enabled (always false in Simple Mode).
func (s *GiftWalletService) IsEnabled(ctx context.Context) bool {
	if s == nil || s.isSimpleMode() {
		return false
	}
	cfg, err := s.GetConfig(ctx)
	if err != nil {
		return false
	}
	return cfg.Enabled
}

// GetConfig returns the real-time gift wallet configuration with short in-process caching.
func (s *GiftWalletService) GetConfig(ctx context.Context) (GiftWalletConfig, error) {
	if s == nil {
		return DefaultGiftWalletConfig(), nil
	}
	now := s.now()
	s.mu.RLock()
	if s.cachedCfg != nil && now.Before(s.cachedUntil) {
		cfg := *s.cachedCfg
		s.mu.RUnlock()
		return cfg, nil
	}
	s.mu.RUnlock()

	cfg := DefaultGiftWalletConfig()
	if s.settingRepo != nil {
		raw, err := s.settingRepo.GetValue(ctx, SettingKeyGiftWalletConfig)
		if err != nil && !errors.Is(err, ErrSettingNotFound) {
			return cfg, err
		}
		if strings.TrimSpace(raw) != "" {
			if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
				logger.LegacyPrintf("service.gift_wallet", "Warning: failed to unmarshal gift_wallet_config: %v", err)
				cfg = DefaultGiftWalletConfig()
			}
		}
	}
	cfg = cfg.Normalized()
	s.mu.Lock()
	copyCfg := cfg
	s.cachedCfg = &copyCfg
	s.cachedUntil = now.Add(giftWalletConfigCacheTTL)
	s.mu.Unlock()
	return cfg, nil
}

func (s *GiftWalletService) invalidateConfigCache() {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.cachedCfg = nil
	s.cachedUntil = time.Time{}
	s.mu.Unlock()
}

// GetAdminConfig returns current config along with active holders summary for admin safety checks.
func (s *GiftWalletService) GetAdminConfig(ctx context.Context) (*GiftWalletAdminConfigResponse, error) {
	if s.isSimpleMode() {
		return nil, ErrGiftWalletDisabled
	}
	cfg, err := s.GetConfig(ctx)
	if err != nil {
		return nil, err
	}
	holders := &GiftWalletHoldersSummary{}
	if s.repo != nil {
		if h, hErr := s.repo.GetActiveHoldersSummary(ctx, s.now()); hErr == nil && h != nil {
			holders = h
		}
	}
	return &GiftWalletAdminConfigResponse{
		Config:  cfg,
		Holders: *holders,
	}, nil
}

// UpdateConfig validates and persists real-time gift wallet policy.
func (s *GiftWalletService) UpdateConfig(ctx context.Context, in GiftWalletConfig) (*GiftWalletAdminConfigResponse, error) {
	if s.isSimpleMode() {
		return nil, ErrGiftWalletDisabled
	}
	if s.settingRepo == nil {
		return nil, ErrServiceUnavailable
	}
	if math.IsNaN(in.DefaultMultiplier) || math.IsInf(in.DefaultMultiplier, 0) || in.DefaultMultiplier < 0 {
		return nil, ErrGiftWalletInvalidConfig.WithMetadata(map[string]string{"field": "default_multiplier"})
	}
	if math.IsNaN(in.MaxOverdraftUSD) || math.IsInf(in.MaxOverdraftUSD, 0) || in.MaxOverdraftUSD < 0 {
		return nil, ErrGiftWalletInvalidConfig.WithMetadata(map[string]string{"field": "max_overdraft_usd"})
	}
	if in.DefaultValidityDays < 0 {
		return nil, ErrGiftWalletInvalidConfig.WithMetadata(map[string]string{"field": "default_validity_days"})
	}
	for platform, m := range in.PlatformMultipliers {
		if strings.EqualFold(strings.TrimSpace(platform), PlatformComposite) {
			return nil, ErrGiftWalletInvalidGroup
		}
		if math.IsNaN(m) || math.IsInf(m, 0) || m <= 0 {
			return nil, ErrGiftWalletInvalidConfig.WithMetadata(map[string]string{"field": "platform_multipliers"})
		}
	}
	for groupID, m := range in.GroupMultipliers {
		if groupID <= 0 || math.IsNaN(m) || math.IsInf(m, 0) || m <= 0 {
			return nil, ErrGiftWalletInvalidConfig.WithMetadata(map[string]string{"field": "group_multipliers"})
		}
	}

	normalized := in.Normalized()

	// Validate every allowed group is an active, non-composite, non-subscription group.
	if s.groupRepo != nil {
		for _, gid := range normalized.AllowedGroupIDs {
			g, err := s.groupRepo.GetByIDLite(ctx, gid)
			if err != nil || g == nil {
				return nil, ErrGiftWalletInvalidGroup.WithMetadata(map[string]string{"group_id": fmt.Sprintf("%d", gid)})
			}
			if g.IsSubscriptionType() || strings.EqualFold(strings.TrimSpace(g.Platform), PlatformComposite) {
				return nil, ErrGiftWalletInvalidGroup.WithMetadata(map[string]string{"group_id": fmt.Sprintf("%d", gid)})
			}
		}
		for gid := range normalized.GroupMultipliers {
			g, err := s.groupRepo.GetByIDLite(ctx, gid)
			if err != nil || g == nil || g.IsSubscriptionType() || strings.EqualFold(strings.TrimSpace(g.Platform), PlatformComposite) {
				return nil, ErrGiftWalletInvalidGroup.WithMetadata(map[string]string{"group_id": fmt.Sprintf("%d", gid)})
			}
		}
	}

	raw, err := json.Marshal(normalized)
	if err != nil {
		return nil, err
	}
	if err := s.settingRepo.Set(ctx, SettingKeyGiftWalletConfig, string(raw)); err != nil {
		return nil, err
	}
	s.invalidateConfigCache()
	s.mu.RLock()
	onUpdated := s.onConfigUpdated
	s.mu.RUnlock()
	if onUpdated != nil {
		onUpdated()
	}
	return s.GetAdminConfig(ctx)
}

// GetAvailableBalance returns a user's current usable (non-expired) gift wallet balance.
func (s *GiftWalletService) GetAvailableBalance(ctx context.Context, userID int64) (float64, error) {
	if s == nil || s.isSimpleMode() || userID <= 0 || s.repo == nil {
		return 0, nil
	}
	if s.cache != nil {
		if val, hit, err := s.cache.GetUserGiftBalance(ctx, userID); err == nil && hit {
			return val, nil
		}
	}
	bal, err := s.repo.GetAvailableBalance(ctx, userID, s.now())
	if err != nil {
		return 0, err
	}
	if s.cache != nil {
		_ = s.cache.SetUserGiftBalance(ctx, userID, bal, 2*time.Minute)
	}
	return bal, nil
}

// InvalidateUserBalance clears the cached available gift balance for a user.
func (s *GiftWalletService) InvalidateUserBalance(ctx context.Context, userID int64) {
	if s == nil || s.cache == nil || userID <= 0 {
		return
	}
	if err := s.cache.InvalidateUserGiftBalance(ctx, userID); err != nil {
		logger.LegacyPrintf("service.gift_wallet", "Warning: invalidate gift balance cache failed user=%d: %v", userID, err)
	}
}

// ResolveBillingSnapshot resolves the request-start real-time gift wallet eligibility and multiplier.
func (s *GiftWalletService) ResolveBillingSnapshot(ctx context.Context, group *Group) *GiftBillingSnapshot {
	now := s.now()
	if s == nil || s.isSimpleMode() {
		return &GiftBillingSnapshot{Eligible: false, LockedAt: now, MaxOverdraft: DefaultGiftWalletMaxOverdraftUSD}
	}
	cfg, err := s.GetConfig(ctx)
	if err != nil {
		return &GiftBillingSnapshot{Eligible: false, LockedAt: now, MaxOverdraft: DefaultGiftWalletMaxOverdraftUSD}
	}
	eligible, mult := cfg.IsGroupEligible(group)
	var gid int64
	var platform string
	groupRate := 1.0
	if group != nil {
		gid = group.ID
		platform = group.Platform
		if group.RateMultiplier > 0 {
			groupRate = group.RateMultiplier
		}
	}
	return &GiftBillingSnapshot{
		Eligible:            eligible,
		GroupID:             gid,
		Platform:            platform,
		GiftMultiplier:      mult,
		GroupRateMultiplier: groupRate,
		LockedAt:            now,
		MaxOverdraft:        cfg.MaxOverdraftUSD,
	}
}

// EvaluatePreflight checks whether a balance-mode request can proceed when considering both
// recharge balance and gift balance, returning distinct user-facing errors per spec §2.
//
// Returns (*GiftBillingSnapshot, error):
//   - nil error means request is allowed to proceed (snapshot carries locked multiplier & time).
//   - ErrGiftWalletOverdraftLimitExceeded when user has gift balance & recharge < -MaxOverdraftUSD.
//   - ErrGiftWalletGroupNotEligible when user has gift balance, recharge <= 0, and group/endpoint isn't eligible.
//   - ErrInsufficientBalance when user has neither sufficient recharge nor usable gift balance.
func (s *GiftWalletService) EvaluatePreflight(
	ctx context.Context,
	userID int64,
	rechargeBalance float64,
	minReserve float64,
	group *Group,
	isBatchImage bool,
) (*GiftBillingSnapshot, error) {
	snap := s.ResolveBillingSnapshot(ctx, group)
	if isBatchImage {
		snap.Eligible = false
	}

	rechargeSufficient := rechargeBalance > 0 && (minReserve <= 0 || rechargeBalance >= minReserve)

	if s == nil || s.isSimpleMode() || !s.IsEnabled(ctx) {
		if rechargeSufficient {
			return snap, nil
		}
		return snap, ErrInsufficientBalance
	}

	giftBalance, err := s.GetAvailableBalance(ctx, userID)
	if err != nil {
		// Fail back to recharge-only check on transient gift balance read error.
		if rechargeSufficient {
			return snap, nil
		}
		return snap, ErrInsufficientBalance
	}

	hasGift := giftBalance > 0

	// 1. Overdraft limit check: recharge < -MaxOverdraftUSD (default -$2.00) pauses gift usage.
	if hasGift && rechargeBalance < -snap.MaxOverdraft {
		return snap, ErrGiftWalletOverdraftLimitExceeded
	}

	// 2. If group is gift-eligible and user has gift balance (and recharge >= -MaxOverdraftUSD), allow.
	if hasGift && snap.Eligible {
		return snap, nil
	}

	// 3. Otherwise gift cannot be used for this request: rely on recharge wallet.
	if rechargeSufficient {
		return snap, nil
	}

	// 4. Recharge is insufficient AND user has available gift balance -> explain group ineligibility clearly.
	if hasGift && !snap.Eligible {
		return snap, ErrGiftWalletGroupNotEligible
	}

	return snap, ErrInsufficientBalance
}

// ComputeEffectiveAvailableUSD calculates total available USD spending power (in group-rate USD,
// matching EstimateInflightReservation and ReserveFixedCharge) for inflight reservation,
// returning (availableUSD, requireStrictEvenWhenFirst, rejectErrIfInsufficient).
//
// Since GiftMultiplier is an absolute multiplier against raw official cost (TotalCost),
// giftBalance covers up to (giftBalance / GiftMultiplier) in raw official USD, which corresponds to
// (giftBalance / GiftMultiplier) * GroupRateMultiplier in group-rate USD.
//
// When rechargeBalance <= 0 and snap.Eligible:
//   - Only giftCover can be spent (recharge cannot cover any shortfall or expand overdraft).
//   - requireStrictEvenWhenFirst = true so tiny residual gift balances (< estimate) are rejected cleanly with
//     ErrGiftWalletResidualInsufficient even when there are no other concurrent inflight requests.
func (s *GiftWalletService) ComputeEffectiveAvailableUSD(
	ctx context.Context,
	userID int64,
	rechargeBalance float64,
	snap *GiftBillingSnapshot,
) (availableUSD float64, requireStrictFirst bool, insufficientErr error) {
	if s == nil || s.isSimpleMode() || snap == nil || !snap.Eligible || snap.GiftMultiplier <= 0 {
		return rechargeBalance, false, ErrInsufficientBalance
	}
	giftBalance, err := s.GetAvailableBalance(ctx, userID)
	if err != nil || giftBalance <= 0 {
		return rechargeBalance, false, ErrInsufficientBalance
	}
	if rechargeBalance < -snap.MaxOverdraft {
		return 0, true, ErrGiftWalletOverdraftLimitExceeded
	}
	groupRate := snap.GroupRateMultiplier
	if groupRate <= 0 {
		groupRate = 1.0
	}
	giftCover := (giftBalance / snap.GiftMultiplier) * groupRate
	if rechargeBalance <= 0 {
		return giftCover, true, ErrGiftWalletResidualInsufficient
	}
	return giftCover + rechargeBalance, false, ErrInsufficientBalance
}

// GetUserSummary returns the user's gift wallet overview and eligible groups they have permission to use.
func (s *GiftWalletService) GetUserSummary(ctx context.Context, user *User) (*GiftWalletSummary, error) {
	if s == nil || user == nil || s.isSimpleMode() {
		return &GiftWalletSummary{Enabled: false, EligibleGroups: []GiftEligibleGroupInfo{}}, nil
	}
	cfg, err := s.GetConfig(ctx)
	if err != nil {
		return nil, err
	}
	if !cfg.Enabled {
		return &GiftWalletSummary{Enabled: false, EligibleGroups: []GiftEligibleGroupInfo{}}, nil
	}
	summary := &GiftWalletSummary{
		Enabled:        true,
		ConsumeEnabled: cfg.ConsumeEnabled,
		EligibleGroups: []GiftEligibleGroupInfo{},
	}
	if s.repo != nil {
		dbSummary, err := s.repo.GetUserSummary(ctx, user.ID, s.now())
		if err != nil {
			return nil, err
		}
		if dbSummary != nil {
			summary = dbSummary
			summary.Enabled = true
			summary.ConsumeEnabled = cfg.ConsumeEnabled
		}
	}
	summary.EligibleGroups = s.ListEligibleGroupsForUser(ctx, user, cfg)
	return summary, nil
}

// ListEligibleGroupsForUser returns gift-eligible groups that this user is allowed to bind.
func (s *GiftWalletService) ListEligibleGroupsForUser(ctx context.Context, user *User, cfg GiftWalletConfig) []GiftEligibleGroupInfo {
	out := []GiftEligibleGroupInfo{}
	if s == nil || s.groupRepo == nil || !cfg.Enabled || !cfg.ConsumeEnabled || len(cfg.AllowedGroupIDs) == 0 {
		return out
	}
	groups, err := s.groupRepo.ListActive(ctx)
	if err != nil {
		return out
	}
	for i := range groups {
		g := &groups[i]
		eligible, mult := cfg.IsGroupEligible(g)
		if !eligible {
			continue
		}
		if user != nil && !user.CanBindGroup(g.ID, g.IsExclusive) {
			continue
		}
		out = append(out, GiftEligibleGroupInfo{
			GroupID:        g.ID,
			GroupName:      g.Name,
			Platform:       g.Platform,
			GiftMultiplier: mult,
		})
	}
	return out
}

// ManualGrant issues an admin_manual gift lot with mandatory reason and cache invalidation.
func (s *GiftWalletService) ManualGrant(ctx context.Context, operatorID int64, in GiftWalletManualGrantInput) (*GiftWalletLot, error) {
	if s.isSimpleMode() {
		return nil, ErrGiftWalletDisabled
	}
	if s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	cfg, err := s.GetConfig(ctx)
	if err != nil {
		return nil, err
	}
	if !cfg.GrantEnabled {
		return nil, ErrGiftWalletGrantDisabled
	}
	if in.UserID <= 0 {
		return nil, ErrUserNotFound
	}
	if math.IsNaN(in.Amount) || math.IsInf(in.Amount, 0) || in.Amount <= 0 {
		return nil, ErrGiftWalletInvalidConfig.WithMetadata(map[string]string{"field": "amount"})
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		return nil, ErrGiftWalletReasonRequired
	}
	if s.userRepo != nil {
		if _, err := s.userRepo.GetByID(ctx, in.UserID); err != nil {
			return nil, err
		}
	}

	var expiresAt *time.Time
	if in.ExpiresAt != nil {
		t := in.ExpiresAt.UTC()
		expiresAt = &t
	} else {
		days := cfg.DefaultValidityDays
		if in.ValidityDays != nil {
			days = *in.ValidityDays
		}
		if days > 0 {
			t := s.now().UTC().AddDate(0, 0, days)
			expiresAt = &t
		}
	}

	opID := operatorID
	lot, err := s.repo.CreateGrant(ctx, GiftWalletGrantParams{
		UserID:     in.UserID,
		SourceType: GiftSourceAdminManual,
		Amount:     QuantizeUsageBillingAmount(in.Amount),
		ExpiresAt:  expiresAt,
		Reason:     reason,
		OperatorID: &opID,
	})
	if err != nil {
		return nil, err
	}
	s.InvalidateUserBalance(ctx, in.UserID)
	return lot, nil
}

// ReverseLot reverses unused balance on a specific lot (never goes negative) with mandatory reason.
func (s *GiftWalletService) ReverseLot(ctx context.Context, operatorID int64, in GiftWalletReverseInput) (*GiftWalletLot, error) {
	if s.isSimpleMode() {
		return nil, ErrGiftWalletDisabled
	}
	if s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	if in.LotID <= 0 {
		return nil, ErrGiftWalletLotNotFound
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		return nil, ErrGiftWalletReasonRequired
	}
	var amt *float64
	if in.Amount != nil {
		if math.IsNaN(*in.Amount) || math.IsInf(*in.Amount, 0) || *in.Amount <= 0 {
			return nil, ErrGiftWalletInvalidConfig.WithMetadata(map[string]string{"field": "amount"})
		}
		q := QuantizeUsageBillingAmount(*in.Amount)
		amt = &q
	}
	lot, err := s.repo.ReverseLot(ctx, in.LotID, amt, reason, operatorID)
	if err != nil {
		return nil, err
	}
	s.InvalidateUserBalance(ctx, lot.UserID)
	return lot, nil
}

// BatchExtendExpiry extends expires_at on active lots by extend_days (for incident compensation).
func (s *GiftWalletService) BatchExtendExpiry(ctx context.Context, operatorID int64, in GiftWalletBatchExtendInput) (*GiftWalletBatchExtendResult, error) {
	if s.isSimpleMode() {
		return nil, ErrGiftWalletDisabled
	}
	if s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	if in.ExtendDays <= 0 || in.ExtendDays > 3650 {
		return nil, ErrGiftWalletInvalidConfig.WithMetadata(map[string]string{"field": "extend_days"})
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		return nil, ErrGiftWalletReasonRequired
	}
	res, err := s.repo.BatchExtendExpiry(ctx, GiftWalletBatchExtendParams{
		LotIDs:     in.LotIDs,
		CampaignID: in.CampaignID,
		ExtendDays: in.ExtendDays,
		Reason:     reason,
		OperatorID: operatorID,
	})
	if err != nil {
		return nil, err
	}
	for _, uid := range res.AffectedUserIDs {
		s.InvalidateUserBalance(ctx, uid)
	}
	return res, nil
}

func (s *GiftWalletService) ListLots(ctx context.Context, filter GiftWalletLotFilter, params pagination.PaginationParams) ([]GiftWalletLot, *pagination.PaginationResult, error) {
	if s.isSimpleMode() {
		page := params.Page
		if page < 1 {
			page = 1
		}
		return []GiftWalletLot{}, &pagination.PaginationResult{Page: page, PageSize: params.Limit()}, nil
	}
	if s.repo == nil {
		return nil, nil, ErrServiceUnavailable
	}
	return s.repo.ListLots(ctx, filter, params)
}

func (s *GiftWalletService) ListLedger(ctx context.Context, filter GiftWalletLedgerFilter, params pagination.PaginationParams) ([]GiftWalletLedgerEntry, *pagination.PaginationResult, error) {
	if s.isSimpleMode() {
		page := params.Page
		if page < 1 {
			page = 1
		}
		return []GiftWalletLedgerEntry{}, &pagination.PaginationResult{Page: page, PageSize: params.Limit()}, nil
	}
	if s.repo == nil {
		return nil, nil, ErrServiceUnavailable
	}
	return s.repo.ListLedger(ctx, filter, params)
}
