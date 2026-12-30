package service

import (
	"context"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// GiftSourceReviewRow reconciles one gift source (register | invite | lottery | admin_manual)
// across full lifecycle identity AND dual time perspectives (grant-date vs consume-date).
type GiftSourceReviewRow struct {
	SourceType                   string  `json:"source_type"`
	IsMarketing                  bool    `json:"is_marketing"`
	GrantedUSD                   float64 `json:"granted_usd"`
	ConsumedUSD                  float64 `json:"consumed_usd"`
	ExpiredUSD                   float64 `json:"expired_usd"`
	ReversedUSD                  float64 `json:"reversed_usd"`
	ActiveRemainingUSD           float64 `json:"active_remaining_usd"`
	IdentityDiffUSD              float64 `json:"identity_diff_usd"`
	IdentityBalanced             bool    `json:"identity_balanced"`
	GrantWindowFaceUSD           float64 `json:"grant_window_face_usd"`
	ConsumeWindowGiftDeductedUSD float64 `json:"consume_window_gift_deducted_usd"`
	ConsumeWindowGiftOffsetUSD   float64 `json:"consume_window_gift_offset_usd"`
	ConsumeWindowUpstreamCostUSD float64 `json:"consume_window_upstream_cost_usd"`
	ConsumeWindowRequests        int64   `json:"consume_window_requests"`
}

type CampaignReviewSummaryRow struct {
	CampaignID            int64   `json:"campaign_id"`
	CampaignKey           string  `json:"campaign_key"`
	Name                  string  `json:"name"`
	Status                string  `json:"status"`
	QualifiedNewcomers    int64   `json:"qualified_newcomers"`
	ApprovedCount         int64   `json:"approved_count"`
	FirstCallUsers        int64   `json:"first_call_users"`
	PaidConvertedUsers    int64   `json:"paid_converted_users"`
	GrantedUSD            float64 `json:"granted_usd"`
	ReservedUSD           float64 `json:"reserved_usd"`
	ActiveRemainingUSD    float64 `json:"active_remaining_usd"`
	WindowGrantedUSD      float64 `json:"window_granted_usd"`
	WindowConsumedGiftUSD float64 `json:"window_consumed_gift_usd"`
	WindowUpstreamCostUSD float64 `json:"window_upstream_cost_usd"`
}

type LotteryReviewSummaryRow struct {
	LotteryID             int64   `json:"lottery_id"`
	CampaignKey           string  `json:"campaign_key"`
	Name                  string  `json:"name"`
	LotteryMode           string  `json:"lottery_mode"`
	Status                string  `json:"status"`
	TotalDraws            int64   `json:"total_draws"`
	WinningDraws          int64   `json:"winning_draws"`
	UniqueUsers           int64   `json:"unique_users"`
	TotalInitialStock     int64   `json:"total_initial_stock"`
	TotalRemainingStock   int64   `json:"total_remaining_stock"`
	GrantedUSD            float64 `json:"granted_usd"`
	ActiveRemainingUSD    float64 `json:"active_remaining_usd"`
	WindowGrantedUSD      float64 `json:"window_granted_usd"`
	WindowConsumedGiftUSD float64 `json:"window_consumed_gift_usd"`
	WindowUpstreamCostUSD float64 `json:"window_upstream_cost_usd"`
}

// GiftOperationsReviewReport is the unified Phase 4 finance & operations reconciliation report.
type GiftOperationsReviewReport struct {
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`

	// Global lifecycle identity across ALL gift_wallet_lots:
	// GlobalGrantedUSD == GlobalConsumedUSD + GlobalExpiredUSD + GlobalReversedUSD + GlobalActiveRemainingUSD
	GlobalGrantedUSD         float64 `json:"global_granted_usd"`
	GlobalConsumedUSD        float64 `json:"global_consumed_usd"`
	GlobalExpiredUSD         float64 `json:"global_expired_usd"`
	GlobalReversedUSD        float64 `json:"global_reversed_usd"`
	GlobalActiveRemainingUSD float64 `json:"global_active_remaining_usd"`
	GlobalReservedUSD        float64 `json:"global_reserved_usd"`
	GlobalIdentityDiffUSD    float64 `json:"global_identity_diff_usd"`
	GlobalIdentityBalanced   bool    `json:"global_identity_balanced"`

	// Dual time perspective totals in [StartDate, EndDate]:
	TotalGrantWindowFaceUSD           float64 `json:"total_grant_window_face_usd"`
	TotalConsumeWindowGiftDeductedUSD float64 `json:"total_consume_window_gift_deducted_usd"`
	TotalConsumeWindowGiftOffsetUSD   float64 `json:"total_consume_window_gift_offset_usd"`
	TotalConsumeWindowUpstreamCostUSD float64 `json:"total_consume_window_upstream_cost_usd"`

	// Strict separation between marketing campaigns (register + invite + lottery) and admin_manual:
	MarketingGrantedWindowUSD      float64 `json:"marketing_granted_window_usd"`
	MarketingConsumedGiftWindowUSD float64 `json:"marketing_consumed_gift_window_usd"`
	MarketingOffsetWindowUSD       float64 `json:"marketing_offset_window_usd"`
	MarketingUpstreamCostWindowUSD float64 `json:"marketing_upstream_cost_window_usd"`

	ManualGrantedWindowUSD      float64 `json:"manual_granted_window_usd"`
	ManualConsumedGiftWindowUSD float64 `json:"manual_consumed_gift_window_usd"`
	ManualOffsetWindowUSD       float64 `json:"manual_offset_window_usd"`
	ManualUpstreamCostWindowUSD float64 `json:"manual_upstream_cost_window_usd"`

	// Cross-source multi-lot cost sum vs direct usage_logs gift subsidy cost check:
	SumSourceUpstreamCostUSD        float64 `json:"sum_source_upstream_cost_usd"`
	TotalUsageLogGiftSubsidyCostUSD float64 `json:"total_usage_log_gift_subsidy_cost_usd"`
	CostReconciliationDiffUSD       float64 `json:"cost_reconciliation_diff_usd"`
	CostReconciled                  bool    `json:"cost_reconciled"`

	Sources                 []GiftSourceReviewRow      `json:"sources"`
	RegisterInviteCampaigns []CampaignReviewSummaryRow `json:"register_invite_campaigns"`
	LotteryCampaigns        []LotteryReviewSummaryRow  `json:"lottery_campaigns"`
}

// RecomputeReconciliation computes every lifecycle identity, marketing-vs-manual split,
// and multi-lot upstream cost reconciliation check using exact decimal arithmetic.
func (r *GiftOperationsReviewReport) RecomputeReconciliation() {
	var (
		globGrant, globConsume, globExpire, globReverse, globRemain decimal.Decimal
		totGrantWin, totConsGift, totConsOff, totConsCost           decimal.Decimal
		mktGrantWin, mktConsGift, mktConsOff, mktConsCost           decimal.Decimal
		manGrantWin, manConsGift, manConsOff, manConsCost           decimal.Decimal
	)
	epsIdentity := decimal.NewFromFloat(1e-6)
	epsCost := decimal.NewFromFloat(1e-4)

	for i := range r.Sources {
		row := &r.Sources[i]
		row.IsMarketing = row.SourceType != GiftSourceAdminManual

		g := decimal.NewFromFloat(row.GrantedUSD)
		c := decimal.NewFromFloat(row.ConsumedUSD)
		e := decimal.NewFromFloat(row.ExpiredUSD)
		rev := decimal.NewFromFloat(row.ReversedUSD)
		rem := decimal.NewFromFloat(row.ActiveRemainingUSD)

		diff := g.Sub(c.Add(e).Add(rev).Add(rem)).Round(UsageBillingMonetaryScale)
		row.IdentityDiffUSD, _ = diff.Float64()
		row.IdentityBalanced = diff.Abs().LessThanOrEqual(epsIdentity)

		globGrant = globGrant.Add(g)
		globConsume = globConsume.Add(c)
		globExpire = globExpire.Add(e)
		globReverse = globReverse.Add(rev)
		globRemain = globRemain.Add(rem)

		gw := decimal.NewFromFloat(row.GrantWindowFaceUSD)
		cg := decimal.NewFromFloat(row.ConsumeWindowGiftDeductedUSD)
		co := decimal.NewFromFloat(row.ConsumeWindowGiftOffsetUSD)
		cc := decimal.NewFromFloat(row.ConsumeWindowUpstreamCostUSD)

		totGrantWin = totGrantWin.Add(gw)
		totConsGift = totConsGift.Add(cg)
		totConsOff = totConsOff.Add(co)
		totConsCost = totConsCost.Add(cc)

		if row.IsMarketing {
			mktGrantWin = mktGrantWin.Add(gw)
			mktConsGift = mktConsGift.Add(cg)
			mktConsOff = mktConsOff.Add(co)
			mktConsCost = mktConsCost.Add(cc)
		} else {
			manGrantWin = manGrantWin.Add(gw)
			manConsGift = manConsGift.Add(cg)
			manConsOff = manConsOff.Add(co)
			manConsCost = manConsCost.Add(cc)
		}
	}

	r.GlobalGrantedUSD, _ = globGrant.Round(UsageBillingMonetaryScale).Float64()
	r.GlobalConsumedUSD, _ = globConsume.Round(UsageBillingMonetaryScale).Float64()
	r.GlobalExpiredUSD, _ = globExpire.Round(UsageBillingMonetaryScale).Float64()
	r.GlobalReversedUSD, _ = globReverse.Round(UsageBillingMonetaryScale).Float64()
	r.GlobalActiveRemainingUSD, _ = globRemain.Round(UsageBillingMonetaryScale).Float64()

	globDiff := globGrant.Sub(globConsume.Add(globExpire).Add(globReverse).Add(globRemain)).Round(UsageBillingMonetaryScale)
	r.GlobalIdentityDiffUSD, _ = globDiff.Float64()
	r.GlobalIdentityBalanced = globDiff.Abs().LessThanOrEqual(epsIdentity)

	r.TotalGrantWindowFaceUSD, _ = totGrantWin.Round(UsageBillingMonetaryScale).Float64()
	r.TotalConsumeWindowGiftDeductedUSD, _ = totConsGift.Round(UsageBillingMonetaryScale).Float64()
	r.TotalConsumeWindowGiftOffsetUSD, _ = totConsOff.Round(UsageBillingMonetaryScale).Float64()
	r.TotalConsumeWindowUpstreamCostUSD, _ = totConsCost.Round(UsageBillingMonetaryScale).Float64()

	r.MarketingGrantedWindowUSD, _ = mktGrantWin.Round(UsageBillingMonetaryScale).Float64()
	r.MarketingConsumedGiftWindowUSD, _ = mktConsGift.Round(UsageBillingMonetaryScale).Float64()
	r.MarketingOffsetWindowUSD, _ = mktConsOff.Round(UsageBillingMonetaryScale).Float64()
	r.MarketingUpstreamCostWindowUSD, _ = mktConsCost.Round(UsageBillingMonetaryScale).Float64()

	r.ManualGrantedWindowUSD, _ = manGrantWin.Round(UsageBillingMonetaryScale).Float64()
	r.ManualConsumedGiftWindowUSD, _ = manConsGift.Round(UsageBillingMonetaryScale).Float64()
	r.ManualOffsetWindowUSD, _ = manConsOff.Round(UsageBillingMonetaryScale).Float64()
	r.ManualUpstreamCostWindowUSD, _ = manConsCost.Round(UsageBillingMonetaryScale).Float64()

	r.SumSourceUpstreamCostUSD, _ = totConsCost.Round(UsageBillingMonetaryScale).Float64()
	costDiff := decimal.NewFromFloat(r.TotalUsageLogGiftSubsidyCostUSD).Sub(totConsCost).Round(UsageBillingMonetaryScale)
	r.CostReconciliationDiffUSD, _ = costDiff.Float64()
	r.CostReconciled = costDiff.Abs().LessThanOrEqual(epsCost)
}

func (s *GiftLotteryService) GetOperationsReviewReport(ctx context.Context, startDateStr, endDateStr string) (*GiftOperationsReviewReport, error) {
	if s == nil || s.isSimpleMode() {
		return nil, ErrGiftWalletDisabled
	}
	if s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	now := s.now().UTC()
	endDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, 1)
	startDay := endDay.AddDate(0, 0, -30)

	if strings.TrimSpace(startDateStr) != "" {
		if t, err := time.Parse("2006-01-02", strings.TrimSpace(startDateStr)); err == nil {
			startDay = t.UTC()
		}
	}
	if strings.TrimSpace(endDateStr) != "" {
		if t, err := time.Parse("2006-01-02", strings.TrimSpace(endDateStr)); err == nil {
			endDay = t.UTC().AddDate(0, 0, 1)
		}
	}
	if !endDay.After(startDay) {
		endDay = startDay.AddDate(0, 0, 1)
	}
	report, err := s.repo.GetOperationsReviewReport(ctx, startDay, endDay, now)
	if err != nil {
		return nil, err
	}
	report.StartDate = startDay.Format("2006-01-02")
	report.EndDate = endDay.AddDate(0, 0, -1).Format("2006-01-02")
	report.RecomputeReconciliation()
	return report, nil
}
