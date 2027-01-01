//go:build unit

package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/stretchr/testify/require"
)

type stubGiftLotteryRepo struct {
	visible               []GiftLotteryCampaign
	adminLottery          *GiftLotteryCampaign
	existingByKey         map[string]*GiftLotteryDrawRecord
	drawAtomicCalls       int
	lastDrawParams        GiftLotteryDrawParams
	drawReturn            *GiftLotteryDrawRecord
	drawErr               error
	lastHasActiveGiftFlag *bool
	hasRecharged          bool
	taskProgress          float64
	drawsUsed             int
	availChances          int
	claimedTotal          int
	expiredInstantCount   int64
	dueScheduledIDs       []int64
	settledCalls          []int64
	settleResult          *GiftLotterySettleResult
	enrolledEntry         *GiftLotteryEntry
	userEntry             *GiftLotteryEntry
	userDraw              *GiftLotteryDrawRecord
	publicWinners         []PublicLotteryWinner
}

func (r *stubGiftLotteryRepo) ListAdminLotteries(_ context.Context, _ string, _ pagination.PaginationParams, _ time.Time) ([]GiftLotteryCampaign, *pagination.PaginationResult, error) {
	return nil, &pagination.PaginationResult{}, nil
}
func (r *stubGiftLotteryRepo) GetAdminLottery(_ context.Context, _ int64, _ time.Time) (*GiftLotteryCampaign, error) {
	return r.adminLottery, nil
}
func (r *stubGiftLotteryRepo) CreateLottery(_ context.Context, c *GiftLotteryCampaign, _ int64, _ time.Time) (*GiftLotteryCampaign, error) {
	return c, nil
}
func (r *stubGiftLotteryRepo) UpdateLottery(_ context.Context, c *GiftLotteryCampaign, _ bool, _ int64, _ time.Time) (*GiftLotteryCampaign, error) {
	return c, nil
}
func (r *stubGiftLotteryRepo) SetLotteryStatus(_ context.Context, _ int64, status string, _ int64, _ time.Time) (*GiftLotteryCampaign, error) {
	if r.adminLottery != nil {
		cp := *r.adminLottery
		cp.Status = status
		return &cp, nil
	}
	return nil, nil
}
func (r *stubGiftLotteryRepo) RestockPrize(_ context.Context, _, _ int64, _ int, _ int64, _ time.Time) (*GiftLotteryCampaign, error) {
	return r.adminLottery, nil
}
func (r *stubGiftLotteryRepo) ListPrizeItems(_ context.Context, _, _ int64, _ string, _ pagination.PaginationParams) ([]GiftLotteryPrizeItem, *pagination.PaginationResult, error) {
	return []GiftLotteryPrizeItem{}, &pagination.PaginationResult{}, nil
}
func (r *stubGiftLotteryRepo) ImportPrizeItems(_ context.Context, _, _ int64, items []GiftLotteryPrizeItemInput, _ bool, _ int64, _ time.Time) (*GiftLotteryImportItemsResult, error) {
	return &GiftLotteryImportItemsResult{ImportedCount: len(items)}, nil
}
func (r *stubGiftLotteryRepo) DeletePrizeItem(_ context.Context, _, _, _, _ int64, _ time.Time) error {
	return nil
}
func (r *stubGiftLotteryRepo) FulfillDraw(_ context.Context, _ int64, _ int64, in GiftLotteryFulfillDrawInput, _ time.Time) (*GiftLotteryDrawRecord, error) {
	return &GiftLotteryDrawRecord{FulfillmentStatus: in.Status, FulfillmentNote: in.Note}, nil
}
func (r *stubGiftLotteryRepo) ListDraws(_ context.Context, _ *int64, _ *int64, _ string, _ pagination.PaginationParams) ([]GiftLotteryDrawRecord, *pagination.PaginationResult, error) {
	return nil, &pagination.PaginationResult{}, nil
}
func (r *stubGiftLotteryRepo) ExpireEndedInstantLotteries(_ context.Context, _ time.Time) (int64, error) {
	return r.expiredInstantCount, nil
}
func (r *stubGiftLotteryRepo) ListDueScheduledLotteryIDs(_ context.Context, _ time.Time) ([]int64, error) {
	return r.dueScheduledIDs, nil
}
func (r *stubGiftLotteryRepo) EnrollScheduledLotteryAtomic(_ context.Context, params GiftLotteryEnrollParams) (*GiftLotteryEntry, error) {
	if r.enrolledEntry != nil {
		return r.enrolledEntry, nil
	}
	return &GiftLotteryEntry{ID: 1, LotteryID: params.LotteryID, UserID: params.UserID, Status: GiftLotteryEntryStatusEnrolled, CreatedAt: params.Now}, nil
}
func (r *stubGiftLotteryRepo) SettleScheduledLotteryAtomic(_ context.Context, lotteryID int64, _ bool, now time.Time, _ func(n int64) (int64, error)) (*GiftLotterySettleResult, error) {
	r.settledCalls = append(r.settledCalls, lotteryID)
	if r.settleResult != nil {
		return r.settleResult, nil
	}
	return &GiftLotterySettleResult{LotteryID: lotteryID, TotalEntries: 2, WinnerCount: 1, SettledAt: now}, nil
}
func (r *stubGiftLotteryRepo) ListEntries(_ context.Context, _ int64, _ string, _ pagination.PaginationParams) ([]GiftLotteryEntry, *pagination.PaginationResult, error) {
	return []GiftLotteryEntry{}, &pagination.PaginationResult{}, nil
}
func (r *stubGiftLotteryRepo) GetUserEntryAndDraw(_ context.Context, _, _ int64) (*GiftLotteryEntry, *GiftLotteryDrawRecord, error) {
	return r.userEntry, r.userDraw, nil
}
func (r *stubGiftLotteryRepo) ListPublicWinners(_ context.Context, _ int64, _ int) ([]PublicLotteryWinner, error) {
	return r.publicWinners, nil
}
func (r *stubGiftLotteryRepo) HasActiveLottery(_ context.Context, _ time.Time, giftWalletEnabled bool) (bool, error) {
	v := giftWalletEnabled
	r.lastHasActiveGiftFlag = &v
	for _, c := range r.visible {
		if giftWalletEnabled || !c.HasGiftWalletPrizes() {
			return true, nil
		}
	}
	return false, nil
}
func (r *stubGiftLotteryRepo) HasUserRecharged(_ context.Context, _ int64) (bool, error) {
	return r.hasRecharged, nil
}
func (r *stubGiftLotteryRepo) ListVisibleLotteriesForUser(_ context.Context, _ int64, _ time.Time) ([]GiftLotteryCampaign, error) {
	return r.visible, nil
}
func (r *stubGiftLotteryRepo) GetUserLotteryCounters(_ context.Context, _ *GiftLotteryCampaign, _ int64, _ time.Time) (int, int, int, error) {
	return r.drawsUsed, r.availChances, r.claimedTotal, nil
}
func (r *stubGiftLotteryRepo) EvaluateTaskProgress(_ context.Context, _ *GiftLotteryCampaign, _ int64, _ time.Time) (float64, error) {
	return r.taskProgress, nil
}
func (r *stubGiftLotteryRepo) ClaimTaskChanceAtomic(_ context.Context, _, _ int64, _ time.Time, _ bool, _ time.Time) (*GiftLotteryChance, error) {
	return &GiftLotteryChance{ID: 1, Status: GiftLotteryChanceStatusAvailable}, nil
}
func (r *stubGiftLotteryRepo) GetDrawByIdempotencyKey(_ context.Context, _ int64, _ int64, key string) (*GiftLotteryDrawRecord, error) {
	if r.existingByKey == nil {
		return nil, nil
	}
	if rec, ok := r.existingByKey[key]; ok {
		cp := *rec
		return &cp, nil
	}
	return nil, nil
}
func (r *stubGiftLotteryRepo) ExecuteDrawAtomic(_ context.Context, params GiftLotteryDrawParams) (*GiftLotteryDrawRecord, error) {
	r.drawAtomicCalls++
	r.lastDrawParams = params
	if r.drawErr != nil {
		return nil, r.drawErr
	}
	return r.drawReturn, nil
}
func (r *stubGiftLotteryRepo) GetOperationsReviewReport(_ context.Context, _, _, _ time.Time) (*GiftOperationsReviewReport, error) {
	return &GiftOperationsReviewReport{}, nil
}

type stubLotterySettingRepo struct {
	SettingRepository
	vals map[string]string
}

func (s *stubLotterySettingRepo) GetValue(_ context.Context, key string) (string, error) {
	if v, ok := s.vals[key]; ok {
		return v, nil
	}
	return "", ErrSettingNotFound
}

type countingCaptchaVerifier struct {
	calls int
	fp    string
	err   error
}

func (v *countingCaptchaVerifier) VerifyCheckinCaptcha(_ context.Context, _ CaptchaProof, _ string) (string, error) {
	v.calls++
	return v.fp, v.err
}

func TestBuildPublicLotteryPrizes_AntiSnipeHidesExactStockAndSurgingOdds(t *testing.T) {
	prizes := []GiftLotteryPrize{
		{ID: 1, Name: "Grand $100", PrizeType: GiftLotteryPrizeTypeGiftWallet, AmountUSD: 100, InitialStock: 1, RemainingStock: 1, SortOrder: 1},
		{ID: 2, Name: "Mid $20", PrizeType: GiftLotteryPrizeTypeGiftWallet, AmountUSD: 20, InitialStock: 9, RemainingStock: 0, SortOrder: 2},
		{ID: 3, Name: "Try Again", PrizeType: GiftLotteryPrizeTypeNone, AmountUSD: 0, InitialStock: 90, RemainingStock: 1, SortOrder: 3},
	}

	pub := BuildPublicLotteryPrizes(prizes)
	require.Len(t, pub, 3)

	require.InDelta(t, 0.01, pub[0].InitialProbability, 1e-6)
	require.Equal(t, GiftLotteryAvailabilityAvailable, pub[0].Availability)

	require.InDelta(t, 0.09, pub[1].InitialProbability, 1e-6)
	require.Equal(t, GiftLotteryAvailabilitySoldOut, pub[1].Availability)

	require.InDelta(t, 0.90, pub[2].InitialProbability, 1e-6)
	require.Equal(t, GiftLotteryAvailabilityAvailable, pub[2].Availability)

	b, err := json.Marshal(pub)
	require.NoError(t, err)
	raw := string(b)
	require.False(t, strings.Contains(raw, "remaining_stock"), "anti-snipe JSON leaked remaining_stock: %s", raw)
	require.False(t, strings.Contains(raw, "initial_stock"), "anti-snipe JSON leaked initial_stock: %s", raw)
}

func TestGiftLotteryCampaign_TaskGrantStepVsOnce(t *testing.T) {
	stepCamp := GiftLotteryCampaign{
		LotteryMode:       GiftLotteryModeTaskThreshold,
		TaskType:          GiftLotteryTaskInviteActivated,
		TaskThreshold:     1,
		MaxDrawsPerPeriod: 5,
		TaskGrantMode:     GiftLotteryTaskGrantStep,
	}
	require.Equal(t, 0, stepCamp.ComputeTaskEarnedChances(0))
	require.Equal(t, 1, stepCamp.ComputeTaskEarnedChances(1))
	require.Equal(t, 2, stepCamp.ComputeTaskEarnedChances(2))
	require.Equal(t, 5, stepCamp.ComputeTaskEarnedChances(99))
	require.InDelta(t, 1.0, stepCamp.NextTaskThreshold(0), 1e-6)
	require.InDelta(t, 2.0, stepCamp.NextTaskThreshold(1), 1e-6)

	onceCamp := stepCamp
	onceCamp.TaskGrantMode = GiftLotteryTaskGrantOnce
	require.Equal(t, 0, onceCamp.ComputeTaskEarnedChances(0.5))
	require.Equal(t, 5, onceCamp.ComputeTaskEarnedChances(1))
}

func TestGiftLotteryService_DecoupledFromGiftWallet(t *testing.T) {
	now := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	disabledGiftSvc := NewGiftWalletService(nil, &stubLotterySettingRepo{
		vals: map[string]string{
			SettingKeyGiftWalletConfig: `{"enabled":false,"grant_enabled":true}`,
		},
	}, nil, nil, nil, &config.Config{RunMode: config.RunModeStandard})

	redeemLottery := GiftLotteryCampaign{
		ID:                  1,
		CampaignKey:         "redeem-drop",
		Name:                "Redeem Code Drop",
		LotteryMode:         GiftLotteryModeNoThreshold,
		Status:              GiftCampaignStatusActive,
		StartsAt:            now.Add(-time.Hour),
		EndsAt:              now.Add(24 * time.Hour),
		DrawLimitMode:       GiftLotteryDrawLimitCampaignTotal,
		MaxDrawsPerPeriod:   1,
		PoolMode:            GiftLotteryPoolModeCampaignTotal,
		TotalInitialStock:   10,
		TotalRemainingStock: 10,
		Prizes: []GiftLotteryPrize{
			{
				ID:             10,
				Name:           "3x $5 Redeem Codes",
				PrizeType:      GiftLotteryPrizeTypeRedeemCode,
				InitialStock:   10,
				RemainingStock: 10,
				PrizeConfig: GiftLotteryPrizeConfig{
					RedeemMode:  GiftLotteryRedeemModeAutoGenerate,
					RedeemType:  RedeemTypeBalance,
					RedeemValue: 5,
					CodeCount:   3,
				},
			},
		},
	}
	giftOnlyLottery := GiftLotteryCampaign{
		ID:                  2,
		CampaignKey:         "gift-only",
		Name:                "Gift Credits Only",
		LotteryMode:         GiftLotteryModeNoThreshold,
		Status:              GiftCampaignStatusActive,
		StartsAt:            now.Add(-time.Hour),
		EndsAt:              now.Add(24 * time.Hour),
		DrawLimitMode:       GiftLotteryDrawLimitCampaignTotal,
		MaxDrawsPerPeriod:   1,
		PoolMode:            GiftLotteryPoolModeCampaignTotal,
		TotalInitialStock:   5,
		TotalRemainingStock: 5,
		Prizes: []GiftLotteryPrize{
			{
				ID:             20,
				Name:           "$20 Gift",
				PrizeType:      GiftLotteryPrizeTypeGiftWallet,
				AmountUSD:      20,
				InitialStock:   5,
				RemainingStock: 5,
			},
		},
	}

	repo := &stubGiftLotteryRepo{
		visible:      []GiftLotteryCampaign{redeemLottery, giftOnlyLottery},
		adminLottery: &giftOnlyLottery,
	}
	svc := NewGiftLotteryService(repo, disabledGiftSvc, nil, &config.Config{RunMode: config.RunModeStandard})
	svc.now = func() time.Time { return now }

	// 1. HasActiveLottery returns true for redeem-code lottery even when Gift Wallet is disabled!
	require.True(t, svc.HasActiveLottery(context.Background()))
	require.NotNil(t, repo.lastHasActiveGiftFlag)
	require.False(t, *repo.lastHasActiveGiftFlag)

	// 2. ListUserLotteries returns ONLY the playable redeem-code lottery (filters out gift-only one).
	views, err := svc.ListUserLotteries(context.Background(), &User{ID: 7, Status: StatusActive})
	require.NoError(t, err)
	require.Len(t, views, 1)
	require.Equal(t, int64(1), views[0].ID)
	require.True(t, views[0].CanDraw)

	// 3. Activating a gift-wallet lottery while Gift Wallet is off MUST fail with ErrGiftLotteryGiftWalletRequired.
	_, err = svc.SetLotteryStatus(context.Background(), 2, 1, GiftCampaignStatusActive)
	require.ErrorIs(t, err, ErrGiftLotteryGiftWalletRequired)
}

func TestGiftLotteryPrize_ValidationAndBudgetSanity(t *testing.T) {
	now := time.Now().UTC()
	gid := int64(3)
	tooSmallBudget := 5.0

	c := GiftLotteryCampaign{
		CampaignKey:       "multi-test",
		Name:              "Multi Prize Test",
		LotteryMode:       GiftLotteryModeNoThreshold,
		StartsAt:          now,
		EndsAt:            now.Add(24 * time.Hour),
		DrawLimitMode:     GiftLotteryDrawLimitCampaignTotal,
		MaxDrawsPerPeriod: 1,
		PoolMode:          GiftLotteryPoolModeCampaignTotal,
		TotalBudgetUSD:    &tooSmallBudget,
		Prizes: []GiftLotteryPrize{
			{Name: "Main $10", PrizeType: GiftLotteryPrizeTypeMainBalance, AmountUSD: 10, InitialStock: 5},
			{Name: "Multi Codes", PrizeType: GiftLotteryPrizeTypeRedeemCode, InitialStock: 5, PrizeConfig: GiftLotteryPrizeConfig{
				RedeemMode: GiftLotteryRedeemModeAutoGenerate, RedeemType: RedeemTypeBalance, RedeemValue: 4, CodeCount: 3,
			}},
			{Name: "GPT Accounts", PrizeType: GiftLotteryPrizeTypeExternalPool, InitialStock: 5, PrizeConfig: GiftLotteryPrizeConfig{ItemsPerWin: 1}},
			{Name: "Pro 7d", PrizeType: GiftLotteryPrizeTypeSubscription, InitialStock: 5, PrizeConfig: GiftLotteryPrizeConfig{GroupID: &gid, ValidityDays: 7}},
			{Name: "Merch", PrizeType: GiftLotteryPrizeTypeManual, InitialStock: 2, PrizeConfig: GiftLotteryPrizeConfig{Instructions: "Contact support"}},
			{Name: "Thanks", PrizeType: GiftLotteryPrizeTypeNone, InitialStock: 10},
		},
	}
	c.Normalize()
	// Smallest positive budget cost is $10 (Main $10), while budget is $5 -> must fail!
	require.ErrorIs(t, c.Validate(true), ErrGiftLotteryInvalidConfig)

	okBudget := 100.0
	c.TotalBudgetUSD = &okBudget
	require.NoError(t, c.Validate(true))
	require.InDelta(t, 12.0, c.Prizes[1].BudgetCostUSD(), 1e-6)
}

func TestParsePrizePoolLines(t *testing.T) {
	items := ParsePrizePoolLines("GPT Plus | a@b.com----pass123\r\n\nPLAIN-CODE-001\n  ")
	require.Len(t, items, 2)
	require.Equal(t, "GPT Plus", items[0].ItemLabel)
	require.Equal(t, "a@b.com----pass123", items[0].ItemPayload)
	require.Equal(t, "", items[1].ItemLabel)
	require.Equal(t, "PLAIN-CODE-001", items[1].ItemPayload)
}

func TestLotteryPeriodAndPoolDates_SiteTimezone(t *testing.T) {
	utcTime := time.Date(2026, 12, 30, 16, 30, 0, 0, time.UTC)
	require.Equal(t, "2026-12-31", LotterySiteDate(utcTime))

	dailyCamp := GiftLotteryCampaign{
		DrawLimitMode: GiftLotteryDrawLimitDaily,
		PoolMode:      GiftLotteryPoolModeDailyReset,
	}
	require.Equal(t, "2026-12-31", dailyCamp.PeriodDateFor(utcTime))
	require.Equal(t, "2026-12-31", dailyCamp.PoolDateFor(utcTime))

	totalCamp := GiftLotteryCampaign{
		DrawLimitMode: GiftLotteryDrawLimitCampaignTotal,
		PoolMode:      GiftLotteryPoolModeCampaignTotal,
	}
	require.Equal(t, GiftLotterySentinelDate, totalCamp.PeriodDateFor(utcTime))
	require.Equal(t, GiftLotterySentinelDate, totalCamp.PoolDateFor(utcTime))
}

func TestGiftLotteryService_IdempotentRetryAndMandatoryCaptcha(t *testing.T) {
	user := &User{ID: 7, Status: StatusActive}

	repo := &stubGiftLotteryRepo{
		existingByKey: map[string]*GiftLotteryDrawRecord{
			"idem-abc": {ID: 99, LotteryID: 1, UserID: 7, PrizeName: "$20 Gift", PrizeType: GiftLotteryPrizeTypeGiftWallet, AmountUSD: 20, Won: true, IdempotencyKey: "idem-abc"},
		},
	}
	verifier := &countingCaptchaVerifier{fp: "fp-xyz"}
	svc := NewGiftLotteryService(repo, nil, nil, &config.Config{RunMode: config.RunModeStandard})
	svc.captchaVerifier = verifier

	rec, err := svc.ExecuteDraw(context.Background(), user, 1, "idem-abc", CaptchaProof{}, "1.2.3.4")
	require.NoError(t, err)
	require.True(t, rec.Replayed)
	require.Equal(t, int64(99), rec.ID)
	require.Equal(t, 0, verifier.calls)
	require.Equal(t, 0, repo.drawAtomicCalls)

	verifier.err = errors.New("captcha invalid")
	_, err = svc.ExecuteDraw(context.Background(), user, 1, "idem-new", CaptchaProof{}, "1.2.3.4")
	require.Error(t, err)
	require.Equal(t, 1, verifier.calls)
	require.Equal(t, 0, repo.drawAtomicCalls)

	verifier.err = nil
	repo.drawReturn = &GiftLotteryDrawRecord{ID: 100, LotteryID: 1, UserID: 7, PrizeName: "$10 Gift", PrizeType: GiftLotteryPrizeTypeGiftWallet, AmountUSD: 10, Won: true}
	rec, err = svc.ExecuteDraw(context.Background(), user, 1, "idem-new", CaptchaProof{TurnstileToken: "tok"}, "1.2.3.4")
	require.NoError(t, err)
	require.False(t, rec.Replayed)
	require.Equal(t, 1, repo.drawAtomicCalls)
	require.Equal(t, "fp-xyz", repo.lastDrawParams.CaptchaFingerprint)
}

func TestGiftOperationsReviewReport_IdentityAndDualDateCostReconciliation(t *testing.T) {
	report := GiftOperationsReviewReport{
		TotalUsageLogGiftSubsidyCostUSD: 18.75,
		GlobalReservedUSD:               200.0,
		Sources: []GiftSourceReviewRow{
			{
				SourceType:                   GiftSourceRegister,
				GrantedUSD:                   500,
				ConsumedUSD:                  200,
				ExpiredUSD:                   50,
				ReversedUSD:                  25,
				ActiveRemainingUSD:           225,
				GrantWindowFaceUSD:           500,
				ConsumeWindowGiftDeductedUSD: 200,
				ConsumeWindowGiftOffsetUSD:   40,
				ConsumeWindowUpstreamCostUSD: 8.0,
			},
			{
				SourceType:                   GiftSourceInvite,
				GrantedUSD:                   600,
				ConsumedUSD:                  150,
				ExpiredUSD:                   0,
				ReversedUSD:                  50,
				ActiveRemainingUSD:           400,
				GrantWindowFaceUSD:           400,
				ConsumeWindowGiftDeductedUSD: 150,
				ConsumeWindowGiftOffsetUSD:   30,
				ConsumeWindowUpstreamCostUSD: 6.0,
			},
			{
				SourceType:                   GiftSourceLottery,
				GrantedUSD:                   300,
				ConsumedUSD:                  100,
				ExpiredUSD:                   20,
				ReversedUSD:                  0,
				ActiveRemainingUSD:           180,
				GrantWindowFaceUSD:           300,
				ConsumeWindowGiftDeductedUSD: 100,
				ConsumeWindowGiftOffsetUSD:   20,
				ConsumeWindowUpstreamCostUSD: 3.75,
			},
			{
				SourceType:                   GiftSourceAdminManual,
				GrantedUSD:                   100,
				ConsumedUSD:                  25,
				ExpiredUSD:                   0,
				ReversedUSD:                  0,
				ActiveRemainingUSD:           75,
				GrantWindowFaceUSD:           100,
				ConsumeWindowGiftDeductedUSD: 25,
				ConsumeWindowGiftOffsetUSD:   5,
				ConsumeWindowUpstreamCostUSD: 1.0,
			},
		},
	}

	report.RecomputeReconciliation()

	require.True(t, report.GlobalIdentityBalanced)
	require.InDelta(t, 1500.0, report.GlobalGrantedUSD, 1e-8)
	require.InDelta(t, 0.0, report.GlobalIdentityDiffUSD, 1e-8)
	require.InDelta(t, 1200.0, report.MarketingGrantedWindowUSD, 1e-8)
	require.InDelta(t, 17.75, report.MarketingUpstreamCostWindowUSD, 1e-8)
	require.InDelta(t, 100.0, report.ManualGrantedWindowUSD, 1e-8)
	require.InDelta(t, 1.0, report.ManualUpstreamCostWindowUSD, 1e-8)
	require.True(t, report.CostReconciled)
	require.InDelta(t, 18.75, report.SumSourceUpstreamCostUSD, 1e-8)
	require.InDelta(t, 0.0, report.CostReconciliationDiffUSD, 1e-8)
}

func TestGiftLottery_ScheduledDraw_HelpersValidationAndAutoSweep(t *testing.T) {
	// 1. MaskEmailForPublicWinner
	require.Equal(t, "al***e@gmail.com", MaskEmailForPublicWinner("alice@gmail.com"))
	require.Equal(t, "a***@x.com", MaskEmailForPublicWinner("ab@x.com"))
	require.Equal(t, "User", MaskEmailForPublicWinner(""))

	// 2. ShuffleLotterySlice deterministic permutation
	items := []int{1, 2, 3, 4}
	err := ShuffleLotterySlice(items, func(_ int64) (int64, error) { return 0, nil })
	require.NoError(t, err)
	require.Equal(t, []int{2, 3, 4, 1}, items)

	// 3. Scheduled draw normalization & validation
	now := time.Now().UTC()
	c := GiftLotteryCampaign{
		CampaignKey:       "raffle-1",
		Name:              "Scheduled Raffle",
		LotteryMode:       GiftLotteryModeNoThreshold,
		DrawMode:          GiftLotteryDrawModeScheduled,
		StartsAt:          now,
		EndsAt:            now.Add(2 * time.Hour),
		VisualStyle:       GiftLotteryVisualWheel,
		MaxDrawsPerPeriod: 5,
		Prizes: []GiftLotteryPrize{
			{Name: "Only Thanks", PrizeType: GiftLotteryPrizeTypeNone, InitialStock: 10},
		},
	}
	c.Normalize()
	require.Equal(t, GiftLotteryVisualCards, c.VisualStyle)
	require.Equal(t, 1, c.MaxDrawsPerPeriod)
	require.ErrorIs(t, c.Validate(true), ErrGiftLotteryInvalidConfig)

	c.Prizes = []GiftLotteryPrize{
		{Name: "Grand Prize", PrizeType: GiftLotteryPrizeTypeMainBalance, AmountUSD: 10, InitialStock: 3},
	}
	c.Normalize()
	require.NoError(t, c.Validate(true))
	pub := BuildPublicLotteryPrizesForMode(c.Prizes, GiftLotteryDrawModeScheduled)
	require.Len(t, pub, 1)
	require.Equal(t, 3, pub[0].InitialStock)

	// 4. ProcessDueLotteries auto-ends expired instant lotteries, settles due scheduled lotteries, and notifies HTMLCache!
	repo := &stubGiftLotteryRepo{
		expiredInstantCount: 1,
		dueScheduledIDs:     []int64{42},
	}
	svc := NewGiftLotteryService(repo, nil, nil, &config.Config{RunMode: config.RunModeStandard})
	changedCalls := 0
	svc.SetOnLotteryChanged(func() { changedCalls++ })
	svc.ProcessDueLotteries(context.Background())

	require.Equal(t, []int64{42}, repo.settledCalls)
	require.Equal(t, 1, changedCalls)
}
