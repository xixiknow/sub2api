//go:build unit

package service

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/qqbot"
	"github.com/stretchr/testify/require"
)

type stubGiftCampaignRepo struct {
	campaigns        map[int64]*GiftCampaign
	activeMain       *GiftCampaign
	prePauseCampaign *GiftCampaign
	hasAny           bool
	activeLots       []GiftActiveLotRef
	settledOnQQ      []int64
	settledOnApprove []int64
	settledBaseOnly  []int64
	releasedCalls    []struct {
		id     int64
		status string
	}
	updateCalls int
}

func (r *stubGiftCampaignRepo) ExpireEndedCampaigns(_ context.Context, _ time.Time) (int64, error) {
	return 0, nil
}
func (r *stubGiftCampaignRepo) ListCampaigns(_ context.Context, _ string, _ pagination.PaginationParams) ([]GiftCampaign, *pagination.PaginationResult, error) {
	out := make([]GiftCampaign, 0, len(r.campaigns))
	for _, c := range r.campaigns {
		out = append(out, *c)
	}
	return out, &pagination.PaginationResult{Total: int64(len(out)), Page: 1, PageSize: 20}, nil
}
func (r *stubGiftCampaignRepo) GetByID(_ context.Context, id int64) (*GiftCampaign, error) {
	if r.campaigns == nil {
		return nil, nil
	}
	c := r.campaigns[id]
	if c == nil {
		return nil, nil
	}
	cp := *c
	return &cp, nil
}
func (r *stubGiftCampaignRepo) GetActiveMainCampaign(_ context.Context, at time.Time) (*GiftCampaign, error) {
	if r.activeMain != nil && r.activeMain.Status == GiftCampaignStatusActive && r.activeMain.ContainsSignupTime(at) {
		cp := *r.activeMain
		return &cp, nil
	}
	return nil, nil
}
func (r *stubGiftCampaignRepo) HasAnyMainCampaign(_ context.Context) (bool, error) {
	return r.hasAny || len(r.campaigns) > 0, nil
}
func (r *stubGiftCampaignRepo) FindPrePauseCampaignForSignup(_ context.Context, _ time.Time) (*GiftCampaign, error) {
	if r.prePauseCampaign != nil {
		cp := *r.prePauseCampaign
		return &cp, nil
	}
	return nil, nil
}
func (r *stubGiftCampaignRepo) CreateCampaign(_ context.Context, c *GiftCampaign, _ int64, _ string, _ time.Time) (*GiftCampaign, error) {
	if r.campaigns == nil {
		r.campaigns = map[int64]*GiftCampaign{}
	}
	cp := *c
	cp.ID = int64(len(r.campaigns) + 1)
	r.campaigns[cp.ID] = &cp
	return &cp, nil
}
func (r *stubGiftCampaignRepo) UpdateCampaign(_ context.Context, c *GiftCampaign, _ int64, _ string, _ time.Time) (*GiftCampaign, error) {
	r.updateCalls++
	cp := *c
	r.campaigns[cp.ID] = &cp
	return &cp, nil
}
func (r *stubGiftCampaignRepo) SetCampaignStatus(_ context.Context, id int64, nextStatus string, _ int64, _ string, _ time.Time) (*GiftCampaign, error) {
	c := r.campaigns[id]
	if c == nil {
		return nil, ErrGiftCampaignNotFound
	}
	c.Status = nextStatus
	cp := *c
	return &cp, nil
}
func (r *stubGiftCampaignRepo) ListConfigAudit(_ context.Context, _ int64, _ pagination.PaginationParams) ([]GiftCampaignConfigAudit, *pagination.PaginationResult, error) {
	return nil, &pagination.PaginationResult{}, nil
}
func (r *stubGiftCampaignRepo) SettleOnQQActivated(_ context.Context, activationID int64, _ bool, _ time.Time) (*GiftCampaignSettlementResult, error) {
	r.settledOnQQ = append(r.settledOnQQ, activationID)
	return &GiftCampaignSettlementResult{
		Activation:      &GiftNewcomerActivation{ID: activationID, Status: GiftActivationStatusApproved, BaseRewardStatus: GiftRewardStatusGranted},
		InvalidatedUIDs: []int64{10},
	}, nil
}
func (r *stubGiftCampaignRepo) SettleOnApproved(_ context.Context, activationID int64, _ bool, _ time.Time) (*GiftCampaignSettlementResult, error) {
	r.settledOnApprove = append(r.settledOnApprove, activationID)
	return &GiftCampaignSettlementResult{
		Activation:      &GiftNewcomerActivation{ID: activationID, Status: GiftActivationStatusApproved, BaseRewardStatus: GiftRewardStatusGranted},
		InvalidatedUIDs: []int64{10},
	}, nil
}
func (r *stubGiftCampaignRepo) SettleBaseOnlyKeepInviteReserved(_ context.Context, activationID int64, _ bool, _ time.Time) (*GiftCampaignSettlementResult, error) {
	r.settledBaseOnly = append(r.settledBaseOnly, activationID)
	return &GiftCampaignSettlementResult{
		Activation: &GiftNewcomerActivation{
			ID:                 activationID,
			Status:             GiftActivationStatusPendingReview,
			BaseRewardStatus:   GiftRewardStatusGranted,
			InviteRewardStatus: GiftRewardStatusReserved,
		},
		InvalidatedUIDs: []int64{10},
	}, nil
}
func (r *stubGiftCampaignRepo) DecideInviteReward(_ context.Context, activationID, _ int64, approve bool, _ string, _ bool, _ time.Time) (*GiftCampaignSettlementResult, error) {
	st := GiftRewardStatusRejected
	if approve {
		st = GiftRewardStatusGranted
	}
	return &GiftCampaignSettlementResult{
		Activation: &GiftNewcomerActivation{
			ID:                 activationID,
			Status:             GiftActivationStatusApproved,
			BaseRewardStatus:   GiftRewardStatusGranted,
			InviteRewardStatus: st,
		},
	}, nil
}
func (r *stubGiftCampaignRepo) ReleaseOnRejectedOrExpired(_ context.Context, activationID int64, finalStatus string, _ time.Time) (*GiftCampaignSettlementResult, error) {
	r.releasedCalls = append(r.releasedCalls, struct {
		id     int64
		status string
	}{id: activationID, status: finalStatus})
	return &GiftCampaignSettlementResult{}, nil
}
func (r *stubGiftCampaignRepo) GetInviterUsage(_ context.Context, _, _ int64, _ string) (int, int, error) {
	return 2, 7, nil
}
func (r *stubGiftCampaignRepo) ListInviterProgress(_ context.Context, _ int64, _ *int64, _ int) ([]UserInviteProgressItem, float64, float64, error) {
	return []UserInviteProgressItem{}, 200, 100, nil
}
func (r *stubGiftCampaignRepo) GetCampaignReport(_ context.Context, campaignID int64, _, _, _ time.Time) (*GiftCampaignReport, error) {
	c := r.campaigns[campaignID]
	return &GiftCampaignReport{Campaign: *c}, nil
}
func (r *stubGiftCampaignRepo) ListConsumptionAbuseAlerts(_ context.Context, _, _ int, _ time.Time) ([]ConsumptionAbuseAlert, error) {
	return []ConsumptionAbuseAlert{}, nil
}
func (r *stubGiftCampaignRepo) ListActiveLotsForUsers(_ context.Context, _ []int64, _ time.Time) ([]GiftActiveLotRef, error) {
	return r.activeLots, nil
}

type stubReverseOnlyGiftWalletRepo struct {
	GiftWalletRepository
	reversed []struct {
		lotID  int64
		amount *float64
		reason string
	}
	lotUsers map[int64]int64
}

func (r *stubReverseOnlyGiftWalletRepo) ReverseLot(_ context.Context, lotID int64, amount *float64, reason string, _ int64) (*GiftWalletLot, error) {
	r.reversed = append(r.reversed, struct {
		lotID  int64
		amount *float64
		reason string
	}{lotID: lotID, amount: amount, reason: reason})
	return &GiftWalletLot{
		ID:              lotID,
		UserID:          r.lotUsers[lotID],
		RemainingAmount: 0,
		Status:          GiftLotStatusReversed,
	}, nil
}

func TestGiftCampaign_EffectiveInviterCaps_DefaultsAndOverrides(t *testing.T) {
	// 1. Default nil caps -> unlimited (0, 0).
	c := GiftCampaign{}
	d, tot := c.EffectiveInviterCaps(42)
	require.Equal(t, 0, d)
	require.Equal(t, 0, tot)

	// 2. Conservative default caps (5/day, 20/total), with promoter overrides.
	c.InviterDailyCap = intPtr(5)
	c.InviterTotalCap = intPtr(20)
	c.InviterOverrides = map[string]InviterQuotaOverride{
		"100": {DailyCap: intPtr(50), TotalCap: intPtr(500)}, // relaxed promoter
		"200": {DailyCap: intPtr(0), TotalCap: intPtr(0)},    // unlimited promoter
		"300": {DailyCap: intPtr(15)},                        // only daily overridden, total inherits 20
	}

	d, tot = c.EffectiveInviterCaps(99)
	require.Equal(t, 5, d)
	require.Equal(t, 20, tot)

	d, tot = c.EffectiveInviterCaps(100)
	require.Equal(t, 50, d)
	require.Equal(t, 500, tot)

	d, tot = c.EffectiveInviterCaps(200)
	require.Equal(t, 0, d)
	require.Equal(t, 0, tot)

	d, tot = c.EffectiveInviterCaps(300)
	require.Equal(t, 15, d)
	require.Equal(t, 20, tot)
}

func TestGiftCampaignReport_LifecycleIdentityAndDailyAlerts(t *testing.T) {
	report := GiftCampaignReport{
		Campaign: GiftCampaign{
			DailyGrantAlertUSD:   float64Ptr(1000),
			DailyConsumeAlertUSD: float64Ptr(500),
		},
		GrantedUSD:           1200,
		ConsumedUSD:          450.25,
		ExpiredUSD:           149.75,
		ReversedUSD:          100,
		ActiveRemainingUSD:   500,
		TodayGrantedUSD:      1050,
		TodayConsumedGiftUSD: 499.99,
		ApprovedCount:        20,
		FirstCallUsers:       15,
		PaidConvertedUsers:   4,
	}
	report.RecomputeDerivedMetrics()
	require.True(t, report.IdentityBalanced)
	require.InDelta(t, 0.0, report.IdentityDiffUSD, 1e-8)
	require.True(t, report.DailyGrantAlertTriggered)
	require.False(t, report.DailyConsumeAlertTriggered)
	require.InDelta(t, 0.75, report.FirstCallRate, 1e-6)
	require.InDelta(t, 0.20, report.PaidConversionRate, 1e-6)

	// Drift detection when numbers do not reconcile.
	report.ActiveRemainingUSD = 490
	report.RecomputeDerivedMetrics()
	require.False(t, report.IdentityBalanced)
	require.InDelta(t, 10.0, report.IdentityDiffUSD, 1e-6)
}

func TestGiftCampaignService_PauseBlocksNewSignupAllowsPreQualified(t *testing.T) {
	startsAt := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	pausedCamp := &GiftCampaign{
		ID:               1,
		CampaignKey:      "launch-2026",
		Name:             "Launch Promo",
		CampaignType:     GiftCampaignTypeRegisterInvite,
		Status:           GiftCampaignStatusPaused,
		StartsAt:         startsAt,
		RegisterBonusUSD: 50,
		InviteeBonusUSD:  50,
		InviterBonusUSD:  100,
	}
	repo := &stubGiftCampaignRepo{
		campaigns: map[int64]*GiftCampaign{1: pausedCamp},
		hasAny:    true,
	}
	svc := NewGiftCampaignService(repo, nil, &config.Config{RunMode: config.RunModeStandard})

	// 1. Pre-qualified user who already had campaign_id bound can still finish after pause.
	existingID := int64(1)
	c, err := svc.ResolveCampaignForUser(context.Background(), startsAt.Add(time.Hour), &existingID)
	require.NoError(t, err)
	require.NotNil(t, c)
	require.Equal(t, int64(1), c.ID)

	// 2. New signup after pause (no existing campaign_id, no pre-pause audit match) is blocked.
	_, err = svc.ResolveCampaignForUser(context.Background(), startsAt.Add(48*time.Hour), nil)
	require.ErrorIs(t, err, ErrGiftCampaignNotActive)

	// 3. Updating caps requires a non-empty audit reason and preserves granted/reserved running totals.
	pausedCamp.GrantedTotalUSD = 1500
	pausedCamp.ReservedTotalUSD = 200
	_, err = svc.UpdateCampaign(context.Background(), 1, 99, GiftCampaignUpsertInput{
		Name:             "Launch Promo",
		StartsAt:         startsAt,
		RegisterBonusUSD: 50,
		Reason:           "",
	})
	require.ErrorIs(t, err, ErrGiftCampaignReasonRequired)

	updated, err := svc.UpdateCampaign(context.Background(), 1, 99, GiftCampaignUpsertInput{
		Name:             "Launch Promo Updated",
		StartsAt:         startsAt,
		RegisterBonusUSD: 50,
		InviteeBonusUSD:  50,
		InviterBonusUSD:  100,
		TotalBudgetUSD:   float64Ptr(5000),
		Reason:           "add budget cap after traffic surge",
	})
	require.NoError(t, err)
	require.Equal(t, 1500.0, updated.GrantedTotalUSD)
	require.Equal(t, 200.0, updated.ReservedTotalUSD)
	require.Equal(t, 1, repo.updateCalls)
}

func TestGiftCampaignService_ReverseAbuseUsersUnusedGift_OnlyTouchesGiftLots(t *testing.T) {
	campRepo := &stubGiftCampaignRepo{
		activeLots: []GiftActiveLotRef{
			{ID: 101, RemainingAmount: 35.5},
			{ID: 102, RemainingAmount: 50.0},
		},
	}
	gwRepo := &stubReverseOnlyGiftWalletRepo{
		lotUsers: map[int64]int64{101: 11, 102: 12},
	}
	gwSvc := NewGiftWalletService(gwRepo, nil, nil, nil, nil, &config.Config{RunMode: config.RunModeStandard})
	campSvc := NewGiftCampaignService(campRepo, gwSvc, &config.Config{RunMode: config.RunModeStandard})

	// Missing reason must fail.
	_, err := campSvc.ReverseAbuseUsersUnusedGift(context.Background(), 1, ReverseAbuseUnusedGiftInput{
		UserIDs: []int64{11, 12},
		Reason:  "",
	})
	require.ErrorIs(t, err, ErrGiftCampaignReasonRequired)

	// Reverses ONLY unused gift lots (Amount=nil -> remaining_amount only), never touches recharge wallet.
	res, err := campSvc.ReverseAbuseUsersUnusedGift(context.Background(), 1, ReverseAbuseUnusedGiftInput{
		UserIDs: []int64{11, 12, 11},
		Reason:  "shared exit IP proxy drain",
	})
	require.NoError(t, err)
	require.Equal(t, 2, res.ReversedLots)
	require.InDelta(t, 85.5, res.ReversedAmountUSD, 1e-8)
	require.ElementsMatch(t, []int64{11, 12}, res.AffectedUsers)
	require.Len(t, gwRepo.reversed, 2)
	require.Nil(t, gwRepo.reversed[0].amount)
	require.Contains(t, gwRepo.reversed[0].reason, "shared exit IP proxy drain")
}

func TestGiftActivationService_TriggersPhase3SettlementAndReleaseHooks(t *testing.T) {
	startAt := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	actCfg := CampaignActivationConfig{
		Enabled:                  true,
		CampaignStartAt:          &startAt,
		RequireQQGroupActivation: true,
		WhitelistedGroups: []QQWhitelistGroup{
			{GroupOpenID: "G1", GroupNumber: "10001", Name: "Official", Active: true},
		},
		ActivationWindowHours: 72,
	}
	rawCfg, _ := json.Marshal(actCfg)
	settingRepo := &stubActivationSettingRepo{values: map[string]string{
		SettingKeyGiftActivationConfig: string(rawCfg),
	}}

	actRepo := &stubGiftActivationRepo{
		byUser: map[int64]*GiftNewcomerActivation{
			10: {
				ID:              55,
				UserID:          10,
				Status:          GiftActivationStatusPendingCaptcha,
				WindowExpiresAt: now.Add(24 * time.Hour),
			},
		},
		redeemFn: func(_ context.Context, _ GiftActivationRedeemParams) (*GiftNewcomerActivation, error) {
			return &GiftNewcomerActivation{ID: 55, UserID: 10, Status: GiftActivationStatusApproved}, nil
		},
		captchaFn: func(_ context.Context, userID int64, fp string, _ time.Time) (*GiftNewcomerActivation, error) {
			// Captcha passed, transitions to pending_review for invite relation review -> should grant base only!
			return &GiftNewcomerActivation{ID: 55, UserID: userID, Status: GiftActivationStatusPendingReview, CaptchaFingerprint: fp}, nil
		},
	}
	campRepo := &stubGiftCampaignRepo{}
	campSvc := NewGiftCampaignService(campRepo, nil, &config.Config{RunMode: config.RunModeStandard})

	actSvc := NewGiftActivationService(actRepo, settingRepo, nil, &config.Config{RunMode: config.RunModeStandard})
	actSvc.captchaVerifier = &stubGiftCaptchaVerifier{fp: "cap-fp-1"}
	actSvc.now = func() time.Time { return now }
	actSvc.SetCampaignService(campSvc)

	// 1. QQ activation triggers SettleOnQQActivated.
	_, err := actSvc.RedeemQQGroupActivation(context.Background(), "APP1", qqbot.SceneGroup, "G1", "QQ1", "", "ABCD2345")
	require.NoError(t, err)
	require.Equal(t, []int64{55}, campRepo.settledOnQQ)

	// 2. Secondary captcha passing into pending_review triggers SettleBaseOnlyKeepInviteReserved.
	u := &User{ID: 10, Email: "u10@example.com", CreatedAt: startAt.Add(time.Hour)}
	_, err = actSvc.VerifySecondaryCaptcha(context.Background(), u, CaptchaProof{TurnstileToken: "ok"}, "1.2.3.4")
	require.NoError(t, err)
	require.Equal(t, []int64{55}, campRepo.settledBaseOnly)
}
