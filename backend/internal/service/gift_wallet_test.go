package service

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestComputeGiftWalletSplit_AcceptanceScenarios(t *testing.T) {
	t.Run("pure gift: $3 normal at 5x with $20 gift deducts $15", func(t *testing.T) {
		res := ComputeGiftWalletSplit(GiftSplitInput{
			StandardPayableCost: 3.0,
			UserPayableCost:     3.0,
			AvailableGift:       20.0,
			GiftMultiplier:      5.0,
		})
		require.True(t, res.GiftDeducted.Equal(decimal.RequireFromString("15")))
		require.True(t, res.GiftOffsetCost.Equal(decimal.RequireFromString("3")))
		require.True(t, res.BalanceDeducted.Equal(decimal.Zero))
		require.True(t, res.FinalActualCost.Equal(decimal.RequireFromString("15")))
	})

	t.Run("mixed: $3 normal at 5x with $10 gift deducts $10 gift + $1 recharge", func(t *testing.T) {
		res := ComputeGiftWalletSplit(GiftSplitInput{
			StandardPayableCost: 3.0,
			UserPayableCost:     3.0,
			AvailableGift:       10.0,
			GiftMultiplier:      5.0,
		})
		require.True(t, res.GiftDeducted.Equal(decimal.RequireFromString("10")))
		require.True(t, res.GiftOffsetCost.Equal(decimal.RequireFromString("2")))
		require.True(t, res.BalanceDeducted.Equal(decimal.RequireFromString("1")))
		require.True(t, res.FinalActualCost.Equal(decimal.RequireFromString("11")))
	})

	t.Run("repeating decimal 3x maintains exact 8-decimal invariant", func(t *testing.T) {
		res := ComputeGiftWalletSplit(GiftSplitInput{
			StandardPayableCost: 5.0,
			UserPayableCost:     5.0,
			AvailableGift:       10.0,
			GiftMultiplier:      3.0,
		})
		// 10 / 3 = 3.33333333 offset, recharge = 1.66666667, sum == 5.00000000 exactly
		require.True(t, res.GiftOffsetCost.Equal(decimal.RequireFromString("3.33333333")))
		require.True(t, res.BalanceDeducted.Equal(decimal.RequireFromString("1.66666667")))
		require.True(t, res.GiftOffsetCost.Add(res.BalanceDeducted).Equal(decimal.RequireFromString("5")))
		require.True(t, res.GiftDeducted.Equal(decimal.RequireFromString("10")))
	})

	t.Run("exclusive user discount is NOT stacked on gift deduction (pure gift)", func(t *testing.T) {
		// Group standard = $4, VIP user 0.5x = $2, gift mult = 5x, gift = $30
		res := ComputeGiftWalletSplit(GiftSplitInput{
			StandardPayableCost: 4.0,
			UserPayableCost:     2.0,
			AvailableGift:       30.0,
			GiftMultiplier:      5.0,
		})
		require.True(t, res.GiftDeducted.Equal(decimal.RequireFromString("20")))
		require.True(t, res.GiftOffsetCost.Equal(decimal.RequireFromString("4")))
		require.True(t, res.BalanceDeducted.Equal(decimal.Zero))
		require.True(t, res.FinalActualCost.Equal(decimal.RequireFromString("20")))
	})

	t.Run("exclusive user discount applies only to uncovered recharge fraction (mixed)", func(t *testing.T) {
		// Group standard = $4, VIP user 0.5x = $2, gift mult = 5x, gift = $10 -> covers $2/$4 = 50%
		// Remaining 50% charged at VIP rate -> $2 * 50% = $1 recharge
		res := ComputeGiftWalletSplit(GiftSplitInput{
			StandardPayableCost: 4.0,
			UserPayableCost:     2.0,
			AvailableGift:       10.0,
			GiftMultiplier:      5.0,
		})
		require.True(t, res.GiftDeducted.Equal(decimal.RequireFromString("10")))
		require.True(t, res.GiftOffsetCost.Equal(decimal.RequireFromString("2")))
		require.True(t, res.BalanceDeducted.Equal(decimal.RequireFromString("1")))
		require.True(t, res.FinalActualCost.Equal(decimal.RequireFromString("11")))
	})

	t.Run("sub-unit dust gift balance does not steal free calls", func(t *testing.T) {
		res := ComputeGiftWalletSplit(GiftSplitInput{
			StandardPayableCost: 1.0,
			UserPayableCost:     1.0,
			AvailableGift:       0.00000002,
			GiftMultiplier:      3.0,
		})
		require.True(t, res.GiftDeducted.Equal(decimal.Zero))
		require.True(t, res.GiftOffsetCost.Equal(decimal.Zero))
		require.True(t, res.BalanceDeducted.Equal(decimal.RequireFromString("1")))
	})

	t.Run("discounted group 0.065x with 1.0x absolute gift multiplier deducts raw official price (pure gift)", func(t *testing.T) {
		// Raw official = $0.30286120, Group rate = 0.065x -> StandardPayable = $0.01968598,
		// GiftMultiplier = 1.0x (against raw official price), AvailableGift = $50.00
		res := ComputeGiftWalletSplit(GiftSplitInput{
			GiftBaseCost:        0.30286120,
			StandardPayableCost: 0.01968598,
			UserPayableCost:     0.01968598,
			AvailableGift:       50.0,
			GiftMultiplier:      1.0,
		})
		require.True(t, res.GiftDeducted.Equal(decimal.RequireFromString("0.3028612")), "got %s", res.GiftDeducted)
		require.True(t, res.GiftOffsetCost.Equal(decimal.RequireFromString("0.01968598")), "got %s", res.GiftOffsetCost)
		require.True(t, res.BalanceDeducted.Equal(decimal.Zero), "got %s", res.BalanceDeducted)
		require.True(t, res.FinalActualCost.Equal(decimal.RequireFromString("0.3028612")), "got %s", res.FinalActualCost)
	})

	t.Run("discounted group 0.065x with 1.0x absolute gift multiplier mixed payment (normal and VIP)", func(t *testing.T) {
		// Raw official = $1.00, Group rate = 0.065x -> StandardPayable = $0.065,
		// GiftMultiplier = 1.0x, AvailableGift = $0.50 -> covers 50% of request
		normal := ComputeGiftWalletSplit(GiftSplitInput{
			GiftBaseCost:        1.0,
			StandardPayableCost: 0.065,
			UserPayableCost:     0.065,
			AvailableGift:       0.5,
			GiftMultiplier:      1.0,
		})
		require.True(t, normal.GiftDeducted.Equal(decimal.RequireFromString("0.5")), "got %s", normal.GiftDeducted)
		require.True(t, normal.GiftOffsetCost.Equal(decimal.RequireFromString("0.0325")), "got %s", normal.GiftOffsetCost)
		require.True(t, normal.BalanceDeducted.Equal(decimal.RequireFromString("0.0325")), "got %s", normal.BalanceDeducted)
		require.True(t, normal.FinalActualCost.Equal(decimal.RequireFromString("0.5325")), "got %s", normal.FinalActualCost)

		// VIP user 0.05x -> UserPayable = $0.05; uncovered 50% billed at VIP rate -> $0.025 recharge
		vip := ComputeGiftWalletSplit(GiftSplitInput{
			GiftBaseCost:        1.0,
			StandardPayableCost: 0.065,
			UserPayableCost:     0.05,
			AvailableGift:       0.5,
			GiftMultiplier:      1.0,
		})
		require.True(t, vip.GiftDeducted.Equal(decimal.RequireFromString("0.5")), "got %s", vip.GiftDeducted)
		require.True(t, vip.GiftOffsetCost.Equal(decimal.RequireFromString("0.0325")), "got %s", vip.GiftOffsetCost)
		require.True(t, vip.BalanceDeducted.Equal(decimal.RequireFromString("0.025")), "got %s", vip.BalanceDeducted)
		require.True(t, vip.FinalActualCost.Equal(decimal.RequireFromString("0.525")), "got %s", vip.FinalActualCost)
	})

	t.Run("discounted group 0.065x with promo gift multiplier 0.05x lower than group rate", func(t *testing.T) {
		res := ComputeGiftWalletSplit(GiftSplitInput{
			GiftBaseCost:        0.30286120,
			StandardPayableCost: 0.01968598,
			UserPayableCost:     0.01968598,
			AvailableGift:       1.0,
			GiftMultiplier:      0.05,
		})
		// 0.30286120 * 0.05 = 0.01514306
		require.True(t, res.GiftDeducted.Equal(decimal.RequireFromString("0.01514306")), "got %s", res.GiftDeducted)
		require.True(t, res.GiftOffsetCost.Equal(decimal.RequireFromString("0.01968598")), "got %s", res.GiftOffsetCost)
		require.True(t, res.BalanceDeducted.Equal(decimal.Zero))
	})

	t.Run("discounted group sub-unit dust gift balance does not burn gift for zero offset", func(t *testing.T) {
		// 0.065 * 0.00000010 / 1.0 = 0.0000000065 -> truncates to 0
		res := ComputeGiftWalletSplit(GiftSplitInput{
			GiftBaseCost:        1.0,
			StandardPayableCost: 0.065,
			UserPayableCost:     0.065,
			AvailableGift:       0.00000010,
			GiftMultiplier:      1.0,
		})
		require.True(t, res.GiftDeducted.Equal(decimal.Zero))
		require.True(t, res.GiftOffsetCost.Equal(decimal.Zero))
		require.True(t, res.BalanceDeducted.Equal(decimal.RequireFromString("0.065")))
	})
}

func TestAllocateGiftOffsetAcrossLots_ExactSum(t *testing.T) {
	allocs := []GiftLotAllocation{
		{LotID: 1, SourceType: GiftSourceRegister, GiftDeducted: 3.33333333},
		{LotID: 2, SourceType: GiftSourceLottery, GiftDeducted: 3.33333333},
		{LotID: 3, SourceType: GiftSourceAdminManual, GiftDeducted: 3.33333334},
	}
	totalDed := decimal.RequireFromString("10")
	totalOff := decimal.RequireFromString("3.33333333")
	out := AllocateGiftOffsetAcrossLots(allocs, totalDed, totalOff)

	sum := decimal.Zero
	for _, a := range out {
		sum = sum.Add(decimal.NewFromFloat(a.GiftOffsetCost))
	}
	require.True(t, sum.Equal(totalOff), "expected exact sum %s, got %s", totalOff, sum)
}

func TestGiftWalletConfig_MultiplierPriorityAndEligibility(t *testing.T) {
	cfg := GiftWalletConfig{
		Enabled:             true,
		ConsumeEnabled:      true,
		DefaultMultiplier:   5.0,
		PlatformMultipliers: map[string]float64{"openai": 4.0},
		GroupMultipliers:    map[int64]float64{10: 2.5},
		AllowedGroupIDs:     []int64{10, 11, 12, 13, 14},
	}.Normalized()

	// Priority: group > platform > default (no compounding)
	ok, m := cfg.IsGroupEligible(&Group{ID: 10, Platform: PlatformOpenAI, Status: StatusActive, SubscriptionType: SubscriptionTypeStandard})
	require.True(t, ok)
	require.Equal(t, 2.5, m)

	ok, m = cfg.IsGroupEligible(&Group{ID: 11, Platform: PlatformOpenAI, Status: StatusActive, SubscriptionType: SubscriptionTypeStandard})
	require.True(t, ok)
	require.Equal(t, 4.0, m)

	ok, m = cfg.IsGroupEligible(&Group{ID: 12, Platform: PlatformAnthropic, Status: StatusActive, SubscriptionType: SubscriptionTypeStandard})
	require.True(t, ok)
	require.Equal(t, 5.0, m)

	// Composite and subscription groups are always excluded
	ok, _ = cfg.IsGroupEligible(&Group{ID: 13, Platform: PlatformComposite, Status: StatusActive, SubscriptionType: SubscriptionTypeStandard})
	require.False(t, ok)

	ok, _ = cfg.IsGroupEligible(&Group{ID: 14, Platform: PlatformOpenAI, Status: StatusActive, SubscriptionType: SubscriptionTypeSubscription})
	require.False(t, ok)

	// Non-whitelisted group excluded
	ok, _ = cfg.IsGroupEligible(&Group{ID: 99, Platform: PlatformOpenAI, Status: StatusActive, SubscriptionType: SubscriptionTypeStandard})
	require.False(t, ok)
}

type stubGiftWalletRepo struct {
	avail float64
}

func (s *stubGiftWalletRepo) GetAvailableBalance(_ context.Context, _ int64, _ time.Time) (float64, error) {
	return s.avail, nil
}
func (s *stubGiftWalletRepo) GetUserSummary(_ context.Context, _ int64, _ time.Time) (*GiftWalletSummary, error) {
	return &GiftWalletSummary{AvailableBalance: s.avail}, nil
}
func (s *stubGiftWalletRepo) GetActiveHoldersSummary(_ context.Context, _ time.Time) (*GiftWalletHoldersSummary, error) {
	return &GiftWalletHoldersSummary{}, nil
}
func (s *stubGiftWalletRepo) CreateGrant(_ context.Context, in GiftWalletGrantParams) (*GiftWalletLot, error) {
	return &GiftWalletLot{ID: 1, UserID: in.UserID, SourceType: in.SourceType, InitialAmount: in.Amount, RemainingAmount: in.Amount, Status: GiftLotStatusActive}, nil
}
func (s *stubGiftWalletRepo) ReverseLot(_ context.Context, lotID int64, _ *float64, _ string, _ int64) (*GiftWalletLot, error) {
	return &GiftWalletLot{ID: lotID, Status: GiftLotStatusReversed}, nil
}
func (s *stubGiftWalletRepo) BatchExtendExpiry(_ context.Context, _ GiftWalletBatchExtendParams) (*GiftWalletBatchExtendResult, error) {
	return &GiftWalletBatchExtendResult{}, nil
}
func (s *stubGiftWalletRepo) ListLots(_ context.Context, _ GiftWalletLotFilter, _ pagination.PaginationParams) ([]GiftWalletLot, *pagination.PaginationResult, error) {
	return nil, &pagination.PaginationResult{}, nil
}
func (s *stubGiftWalletRepo) ListLedger(_ context.Context, _ GiftWalletLedgerFilter, _ pagination.PaginationParams) ([]GiftWalletLedgerEntry, *pagination.PaginationResult, error) {
	return nil, &pagination.PaginationResult{}, nil
}

type stubGiftSettingRepo struct {
	SettingRepository
	val string
}

func (s *stubGiftSettingRepo) GetValue(_ context.Context, key string) (string, error) {
	if key == SettingKeyGiftWalletConfig && s.val != "" {
		return s.val, nil
	}
	return "", ErrSettingNotFound
}
func (s *stubGiftSettingRepo) Set(_ context.Context, key, val string) error {
	if key == SettingKeyGiftWalletConfig {
		s.val = val
	}
	return nil
}

func TestGiftWalletService_PreflightAndOverdraftAndSimpleMode(t *testing.T) {
	ctx := context.Background()
	settingRepo := &stubGiftSettingRepo{
		val: `{"enabled":true,"grant_enabled":true,"consume_enabled":true,"default_multiplier":5,"allowed_group_ids":[10],"max_overdraft_usd":2}`,
	}
	eligibleGroup := &Group{ID: 10, Platform: PlatformAnthropic, Status: StatusActive, SubscriptionType: SubscriptionTypeStandard}
	otherGroup := &Group{ID: 20, Platform: PlatformOpenAI, Status: StatusActive, SubscriptionType: SubscriptionTypeStandard}
	compositeGroup := &Group{ID: 30, Platform: PlatformComposite, Status: StatusActive, SubscriptionType: SubscriptionTypeStandard}

	svc := NewGiftWalletService(&stubGiftWalletRepo{avail: 10.0}, settingRepo, nil, nil, nil, &config.Config{RunMode: config.RunModeStandard})

	// 1. Zero recharge + eligible group + gift -> allowed
	snap, err := svc.EvaluatePreflight(ctx, 1, 0, 0, eligibleGroup, false)
	require.NoError(t, err)
	require.True(t, snap.Eligible)
	require.Equal(t, 5.0, snap.GiftMultiplier)

	// 2. Overdraft within -$2.00 -> allowed
	_, err = svc.EvaluatePreflight(ctx, 1, -2.0, 0, eligibleGroup, false)
	require.NoError(t, err)

	// 3. Overdraft exceeding -$2.00 with gift balance -> explicit overdraft error
	_, err = svc.EvaluatePreflight(ctx, 1, -2.01, 0, eligibleGroup, false)
	require.ErrorIs(t, err, ErrGiftWalletOverdraftLimitExceeded)

	// 4. Non-eligible group with zero recharge + gift -> explicit group not eligible error
	_, err = svc.EvaluatePreflight(ctx, 1, 0, 0, otherGroup, false)
	require.ErrorIs(t, err, ErrGiftWalletGroupNotEligible)

	// 5. Composite group with zero recharge + gift -> explicit group not eligible error
	_, err = svc.EvaluatePreflight(ctx, 1, 0, 0, compositeGroup, false)
	require.ErrorIs(t, err, ErrGiftWalletGroupNotEligible)

	// 6. BatchImage request on otherwise eligible group -> explicit group not eligible error
	_, err = svc.EvaluatePreflight(ctx, 1, 0, 0, eligibleGroup, true)
	require.ErrorIs(t, err, ErrGiftWalletGroupNotEligible)

	// 7. Effective available USD for residual check when recharge <= 0
	avail, strict, insuffErr := svc.ComputeEffectiveAvailableUSD(ctx, 1, -1.0, snap)
	require.Equal(t, 2.0, avail) // $10 / 5x
	require.True(t, strict)
	require.ErrorIs(t, insuffErr, ErrGiftWalletResidualInsufficient)

	// 8. Combined available USD when recharge > 0
	avail, strict, insuffErr = svc.ComputeEffectiveAvailableUSD(ctx, 1, 5.0, snap)
	require.Equal(t, 7.0, avail) // $10/5x * 1.0 + $5
	require.False(t, strict)
	require.ErrorIs(t, insuffErr, ErrInsufficientBalance)

	// 8b. Effective available USD scales by Group.RateMultiplier to match group-rate inflight estimates
	discountedSettingRepo := &stubGiftSettingRepo{
		val: `{"enabled":true,"grant_enabled":true,"consume_enabled":true,"default_multiplier":1,"allowed_group_ids":[10],"max_overdraft_usd":2}`,
	}
	discountedGroup := &Group{ID: 10, Platform: PlatformAnthropic, Status: StatusActive, SubscriptionType: SubscriptionTypeStandard, RateMultiplier: 0.065}
	discountedSvc := NewGiftWalletService(&stubGiftWalletRepo{avail: 1.0}, discountedSettingRepo, nil, nil, nil, &config.Config{RunMode: config.RunModeStandard})
	discSnap, err := discountedSvc.EvaluatePreflight(ctx, 1, 0, 0, discountedGroup, false)
	require.NoError(t, err)
	require.Equal(t, 1.0, discSnap.GiftMultiplier)
	require.Equal(t, 0.065, discSnap.GroupRateMultiplier)
	// $1.00 gift at 1.0x official covers $1.00 official = $0.065 group-rate USD
	avail, strict, insuffErr = discountedSvc.ComputeEffectiveAvailableUSD(ctx, 1, 0, discSnap)
	require.InDelta(t, 0.065, avail, 1e-12)
	require.True(t, strict)
	require.ErrorIs(t, insuffErr, ErrGiftWalletResidualInsufficient)
	// With $0.10 recharge, combined group-rate cover is $0.065 + $0.10 = $0.165
	avail, strict, insuffErr = discountedSvc.ComputeEffectiveAvailableUSD(ctx, 1, 0.10, discSnap)
	require.InDelta(t, 0.165, avail, 1e-12)
	require.False(t, strict)
	require.ErrorIs(t, insuffErr, ErrInsufficientBalance)

	// 9. SimpleMode disables gift wallet completely
	simpleSvc := NewGiftWalletService(&stubGiftWalletRepo{avail: 10.0}, settingRepo, nil, nil, nil, &config.Config{RunMode: config.RunModeSimple})
	require.False(t, simpleSvc.IsEnabled(ctx))
	_, err = simpleSvc.GetAdminConfig(ctx)
	require.ErrorIs(t, err, ErrGiftWalletDisabled)
	_, err = simpleSvc.EvaluatePreflight(ctx, 1, 0, 0, eligibleGroup, false)
	require.ErrorIs(t, err, ErrInsufficientBalance)
}

func TestGiftWalletService_UpdateConfigNotifiesHook(t *testing.T) {
	ctx := context.Background()
	settingRepo := &stubGiftSettingRepo{}
	svc := NewGiftWalletService(&stubGiftWalletRepo{}, settingRepo, nil, nil, nil, &config.Config{RunMode: config.RunModeStandard})

	called := 0
	svc.SetOnConfigUpdated(func() {
		called++
	})

	// Invalid config must NOT trigger onConfigUpdated
	_, err := svc.UpdateConfig(ctx, GiftWalletConfig{
		Enabled:           true,
		DefaultMultiplier: -1,
	})
	require.ErrorIs(t, err, ErrGiftWalletInvalidConfig)
	require.Equal(t, 0, called)

	// Valid config persists and triggers onConfigUpdated (e.g. HTMLCache invalidation)
	resp, err := svc.UpdateConfig(ctx, GiftWalletConfig{
		Enabled:           true,
		GrantEnabled:      true,
		ConsumeEnabled:    true,
		DefaultMultiplier: 2,
		MaxOverdraftUSD:   2,
	})
	require.NoError(t, err)
	require.True(t, resp.Config.Enabled)
	require.Equal(t, 1, called)
	require.True(t, svc.IsEnabled(ctx))
}

func TestBuildUsageBillingCommand_GiftBaseCostAndFingerprintCompat(t *testing.T) {
	baseParams := &postUsageBillingParams{
		Cost: &CostBreakdown{
			TotalCost:  0.30286120,
			ActualCost: 0.01968598,
		},
		User:    &User{ID: 7},
		APIKey:  &APIKey{ID: 11},
		Account: &Account{ID: 19, Type: AccountTypeOAuth},
		GiftSnapshot: &GiftBillingSnapshot{
			Eligible:            true,
			GroupID:             3,
			Platform:            PlatformAnthropic,
			GiftMultiplier:      1.0,
			GroupRateMultiplier: 0.065,
			LockedAt:            time.Now(),
		},
		StandardPayableCost: 0.01968598,
	}

	cmdDefault := buildUsageBillingCommand("req-gift-1", nil, baseParams)
	require.NotNil(t, cmdDefault)
	require.True(t, cmdDefault.GiftEligible)
	require.InDelta(t, 0.30286120, cmdDefault.GiftBaseCost, 1e-12)
	require.InDelta(t, 0.01968598, cmdDefault.StandardPayableCost, 1e-12)

	// Explicit GiftBaseCost override (e.g. OpenAI Free Fast standard-tier TotalCost)
	// must be carried onto the command without altering idempotency RequestFingerprint.
	overrideParams := *baseParams
	overrideParams.GiftBaseCost = 0.15143060
	cmdOverride := buildUsageBillingCommand("req-gift-1", nil, &overrideParams)
	require.NotNil(t, cmdOverride)
	require.InDelta(t, 0.15143060, cmdOverride.GiftBaseCost, 1e-12)
	require.Equal(t, cmdDefault.RequestFingerprint, cmdOverride.RequestFingerprint)
}
