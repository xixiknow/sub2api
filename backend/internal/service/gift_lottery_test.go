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
	visible         []GiftLotteryCampaign
	existingByKey   map[string]*GiftLotteryDrawRecord
	drawAtomicCalls int
	lastDrawParams  GiftLotteryDrawParams
	drawReturn      *GiftLotteryDrawRecord
	drawErr         error
}

func (r *stubGiftLotteryRepo) ListAdminLotteries(_ context.Context, _ string, _ pagination.PaginationParams, _ time.Time) ([]GiftLotteryCampaign, *pagination.PaginationResult, error) {
	return nil, &pagination.PaginationResult{}, nil
}
func (r *stubGiftLotteryRepo) GetAdminLottery(_ context.Context, _ int64, _ time.Time) (*GiftLotteryCampaign, error) {
	return nil, nil
}
func (r *stubGiftLotteryRepo) CreateLottery(_ context.Context, c *GiftLotteryCampaign, _ int64, _ time.Time) (*GiftLotteryCampaign, error) {
	return c, nil
}
func (r *stubGiftLotteryRepo) UpdateLottery(_ context.Context, c *GiftLotteryCampaign, _ bool, _ int64, _ time.Time) (*GiftLotteryCampaign, error) {
	return c, nil
}
func (r *stubGiftLotteryRepo) SetLotteryStatus(_ context.Context, _ int64, _ string, _ int64, _ time.Time) (*GiftLotteryCampaign, error) {
	return nil, nil
}
func (r *stubGiftLotteryRepo) ListDraws(_ context.Context, _ *int64, _ *int64, _ pagination.PaginationParams) ([]GiftLotteryDrawRecord, *pagination.PaginationResult, error) {
	return nil, &pagination.PaginationResult{}, nil
}
func (r *stubGiftLotteryRepo) HasActiveLottery(_ context.Context, _ time.Time) (bool, error) {
	return len(r.visible) > 0, nil
}
func (r *stubGiftLotteryRepo) ListVisibleLotteriesForUser(_ context.Context, _ int64, _ time.Time) ([]GiftLotteryCampaign, error) {
	return r.visible, nil
}
func (r *stubGiftLotteryRepo) GetUserLotteryCounters(_ context.Context, _ *GiftLotteryCampaign, _ int64, _ time.Time) (int, int, int, error) {
	return 0, 1, 1, nil
}
func (r *stubGiftLotteryRepo) EvaluateTaskProgress(_ context.Context, _ *GiftLotteryCampaign, _ int64, _ time.Time) (float64, error) {
	return 1, nil
}
func (r *stubGiftLotteryRepo) ClaimTaskChanceAtomic(_ context.Context, _, _ int64, _ time.Time) (*GiftLotteryChance, error) {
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
	// Suppose 99 out of 100 consolation slots are gone and 1 grand prize remains:
	// Dynamic odds would surge to 50%, which MUST NEVER be leaked to users!
	prizes := []GiftLotteryPrize{
		{ID: 1, Name: "Grand $100", AmountUSD: 100, InitialStock: 1, RemainingStock: 1, SortOrder: 1},
		{ID: 2, Name: "Mid $20", AmountUSD: 20, InitialStock: 9, RemainingStock: 0, SortOrder: 2},
		{ID: 3, Name: "Try Again", AmountUSD: 0, InitialStock: 90, RemainingStock: 1, SortOrder: 3},
	}

	pub := BuildPublicLotteryPrizes(prizes)
	require.Len(t, pub, 3)

	// Fixed initial probabilities only (1%, 9%, 90%) — NOT 50% / 0% / 50%!
	require.InDelta(t, 0.01, pub[0].InitialProbability, 1e-6)
	require.Equal(t, GiftLotteryAvailabilityAvailable, pub[0].Availability)

	require.InDelta(t, 0.09, pub[1].InitialProbability, 1e-6)
	require.Equal(t, GiftLotteryAvailabilitySoldOut, pub[1].Availability)

	require.InDelta(t, 0.90, pub[2].InitialProbability, 1e-6)
	require.Equal(t, GiftLotteryAvailabilityAvailable, pub[2].Availability)

	// Serialized JSON MUST NOT contain remaining_stock or initial_stock fields.
	b, err := json.Marshal(pub)
	require.NoError(t, err)
	raw := string(b)
	require.False(t, strings.Contains(raw, "remaining_stock"), "anti-snipe JSON leaked remaining_stock: %s", raw)
	require.False(t, strings.Contains(raw, "initial_stock"), "anti-snipe JSON leaked initial_stock: %s", raw)
}

func TestLotteryPeriodAndPoolDates_SiteTimezone(t *testing.T) {
	// 2026-12-30 16:30 UTC == 2026-12-31 00:30 Asia/Shanghai!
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

	// 1. Existing idempotency key returns original draw immediately WITHOUT re-verifying captcha or drawing again.
	repo := &stubGiftLotteryRepo{
		existingByKey: map[string]*GiftLotteryDrawRecord{
			"idem-abc": {ID: 99, LotteryID: 1, UserID: 7, PrizeName: "$20 Gift", AmountUSD: 20, Won: true, IdempotencyKey: "idem-abc"},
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

	// 2. Fresh draw MUST verify captcha first; failed captcha aborts before touching stock.
	verifier.err = errors.New("captcha invalid")
	_, err = svc.ExecuteDraw(context.Background(), user, 1, "idem-new", CaptchaProof{}, "1.2.3.4")
	require.Error(t, err)
	require.Equal(t, 1, verifier.calls)
	require.Equal(t, 0, repo.drawAtomicCalls)

	// 3. Passing captcha executes atomic draw with fingerprint.
	verifier.err = nil
	repo.drawReturn = &GiftLotteryDrawRecord{ID: 100, LotteryID: 1, UserID: 7, PrizeName: "$10 Gift", AmountUSD: 10, Won: true}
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
				GrantWindowFaceUSD:           400, // cross-month: $200 granted last month, $400 this month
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

	// 1. Global identity balanced: 1500 == 475 + 70 + 75 + 880.
	require.True(t, report.GlobalIdentityBalanced)
	require.InDelta(t, 1500.0, report.GlobalGrantedUSD, 1e-8)
	require.InDelta(t, 0.0, report.GlobalIdentityDiffUSD, 1e-8)

	// 2. Strict marketing vs admin_manual isolation:
	// Marketing granted window = 500 + 400 + 300 = 1200 (excludes 100 admin_manual).
	require.InDelta(t, 1200.0, report.MarketingGrantedWindowUSD, 1e-8)
	require.InDelta(t, 17.75, report.MarketingUpstreamCostWindowUSD, 1e-8)
	require.InDelta(t, 100.0, report.ManualGrantedWindowUSD, 1e-8)
	require.InDelta(t, 1.0, report.ManualUpstreamCostWindowUSD, 1e-8)

	// 3. Cross-source apportioned upstream cost sum matches usage_logs total exactly (8 + 6 + 3.75 + 1 = 18.75).
	require.True(t, report.CostReconciled)
	require.InDelta(t, 18.75, report.SumSourceUpstreamCostUSD, 1e-8)
	require.InDelta(t, 0.0, report.CostReconciliationDiffUSD, 1e-8)
}
