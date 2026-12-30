package repository

import (
	"context"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func (r *giftLotteryRepository) GetOperationsReviewReport(ctx context.Context, startTime, endTime, now time.Time) (*service.GiftOperationsReviewReport, error) {
	report := &service.GiftOperationsReviewReport{
		Sources:                 []service.GiftSourceReviewRow{},
		RegisterInviteCampaigns: []service.CampaignReviewSummaryRow{},
		LotteryCampaigns:        []service.LotteryReviewSummaryRow{},
	}

	// 1. Seed canonical source order (register, invite, lottery, admin_manual).
	order := []string{
		service.GiftSourceRegister,
		service.GiftSourceInvite,
		service.GiftSourceLottery,
		service.GiftSourceAdminManual,
	}
	sourceMap := make(map[string]*service.GiftSourceReviewRow, len(order))
	for _, st := range order {
		sourceMap[st] = &service.GiftSourceReviewRow{
			SourceType:  st,
			IsMarketing: st != service.GiftSourceAdminManual,
		}
	}

	// 2. Per-source lifecycle identity & grant-date window face value from gift_wallet_lots.
	lotRows, err := r.db.QueryContext(ctx, `
		SELECT
			source_type,
			COALESCE(SUM(initial_amount), 0)::double precision,
			COALESCE(SUM(GREATEST(initial_amount - remaining_amount - reversed_amount - expired_amount, 0)), 0)::double precision,
			COALESCE(SUM(expired_amount + CASE WHEN status = 'active' AND remaining_amount > 0 AND expires_at IS NOT NULL AND expires_at <= $3 THEN remaining_amount ELSE 0 END), 0)::double precision,
			COALESCE(SUM(reversed_amount), 0)::double precision,
			COALESCE(SUM(CASE WHEN status = 'active' AND remaining_amount > 0 AND (expires_at IS NULL OR expires_at > $3) THEN remaining_amount ELSE 0 END), 0)::double precision,
			COALESCE(SUM(CASE WHEN created_at >= $1 AND created_at < $2 THEN initial_amount ELSE 0 END), 0)::double precision
		FROM gift_wallet_lots
		GROUP BY source_type
	`, startTime, endTime, now)
	if err != nil {
		return nil, err
	}
	for lotRows.Next() {
		var (
			st                                       string
			gr, cons, exp, rev, rem, grantWindowFace float64
		)
		if err := lotRows.Scan(&st, &gr, &cons, &exp, &rev, &rem, &grantWindowFace); err != nil {
			_ = lotRows.Close()
			return nil, err
		}
		row, ok := sourceMap[st]
		if !ok {
			row = &service.GiftSourceReviewRow{SourceType: st, IsMarketing: st != service.GiftSourceAdminManual}
			sourceMap[st] = row
			order = append(order, st)
		}
		row.GrantedUSD = gr
		row.ConsumedUSD = cons
		row.ExpiredUSD = exp
		row.ReversedUSD = rev
		row.ActiveRemainingUSD = rem
		row.GrantWindowFaceUSD = grantWindowFace
	}
	_ = lotRows.Close()
	if err := lotRows.Err(); err != nil {
		return nil, err
	}

	// 3. Per-source consume-date window apportioned offset & upstream procurement cost from usage_logs.gift_lot_allocations.
	lotShareUpstreamCostExpr := `CASE WHEN ul.gift_deducted > 0 THEN (` + profitGiftSubsidyCostExpr + `) * ((alloc->>'gift_deducted')::numeric / ul.gift_deducted) ELSE 0 END`
	consRows, err := r.db.QueryContext(ctx, `
		SELECT
			COALESCE(alloc->>'source_type', '') AS source_type,
			COALESCE(SUM((alloc->>'gift_deducted')::numeric), 0)::double precision,
			COALESCE(SUM((alloc->>'gift_offset_cost')::numeric), 0)::double precision,
			COALESCE(SUM(`+lotShareUpstreamCostExpr+`), 0)::double precision,
			COUNT(DISTINCT ul.id)
		FROM usage_logs ul
		LEFT JOIN accounts a ON a.id = ul.account_id
		CROSS JOIN LATERAL jsonb_array_elements(COALESCE(ul.gift_lot_allocations, '[]'::jsonb)) AS alloc
		WHERE ul.billing_type = 0
		  AND ul.gift_deducted > 0
		  AND ul.created_at >= $1 AND ul.created_at < $2
		GROUP BY 1
	`, startTime, endTime)
	if err != nil {
		return nil, err
	}
	for consRows.Next() {
		var (
			st                string
			gDed, gOff, uCost float64
			reqs              int64
		)
		if err := consRows.Scan(&st, &gDed, &gOff, &uCost, &reqs); err != nil {
			_ = consRows.Close()
			return nil, err
		}
		if st == "" {
			continue
		}
		row, ok := sourceMap[st]
		if !ok {
			row = &service.GiftSourceReviewRow{SourceType: st, IsMarketing: st != service.GiftSourceAdminManual}
			sourceMap[st] = row
			order = append(order, st)
		}
		row.ConsumeWindowGiftDeductedUSD = gDed
		row.ConsumeWindowGiftOffsetUSD = gOff
		row.ConsumeWindowUpstreamCostUSD = uCost
		row.ConsumeWindowRequests = reqs
	}
	_ = consRows.Close()
	if err := consRows.Err(); err != nil {
		return nil, err
	}

	for _, st := range order {
		report.Sources = append(report.Sources, *sourceMap[st])
	}

	// 4. Direct usage_logs total gift subsidy cost for cross-source cost sum reconciliation.
	if err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(`+profitGiftSubsidyCostExpr+`), 0)::double precision
		FROM usage_logs ul
		LEFT JOIN accounts a ON a.id = ul.account_id
		WHERE ul.billing_type = 0
		  AND ul.gift_deducted > 0
		  AND ul.created_at >= $1 AND ul.created_at < $2
	`, startTime, endTime).Scan(&report.TotalUsageLogGiftSubsidyCostUSD); err != nil {
		return nil, err
	}

	// 5. Total pending campaign reservations.
	if err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(reserved_total_usd), 0)::double precision FROM gift_campaigns
	`).Scan(&report.GlobalReservedUSD); err != nil {
		return nil, err
	}

	// 6. Per-register/invite campaign summary breakdown.
	campRows, err := r.db.QueryContext(ctx, `
		WITH camp_lots AS (
			SELECT
				campaign_id,
				COALESCE(SUM(initial_amount), 0)::double precision AS granted_usd,
				COALESCE(SUM(CASE WHEN status = 'active' AND remaining_amount > 0 AND (expires_at IS NULL OR expires_at > $3) THEN remaining_amount ELSE 0 END), 0)::double precision AS active_remaining_usd,
				COALESCE(SUM(CASE WHEN created_at >= $1 AND created_at < $2 THEN initial_amount ELSE 0 END), 0)::double precision AS window_granted_usd
			FROM gift_wallet_lots
			WHERE campaign_id IS NOT NULL AND source_type IN ('register', 'invite')
			GROUP BY campaign_id
		),
		camp_cons AS (
			SELECT
				(alloc->>'campaign_id')::bigint AS campaign_id,
				COALESCE(SUM((alloc->>'gift_deducted')::numeric), 0)::double precision AS window_consumed_gift_usd,
				COALESCE(SUM(`+lotShareUpstreamCostExpr+`), 0)::double precision AS window_upstream_cost_usd
			FROM usage_logs ul
			LEFT JOIN accounts a ON a.id = ul.account_id
			CROSS JOIN LATERAL jsonb_array_elements(COALESCE(ul.gift_lot_allocations, '[]'::jsonb)) AS alloc
			WHERE ul.billing_type = 0
			  AND ul.gift_deducted > 0
			  AND ul.created_at >= $1 AND ul.created_at < $2
			  AND (alloc->>'source_type') IN ('register', 'invite')
			  AND (alloc->>'campaign_id') ~ '^[0-9]+$'
			GROUP BY 1
		),
		camp_funnel AS (
			SELECT
				a.campaign_id,
				COUNT(*) AS qualified_newcomers,
				COUNT(*) FILTER (WHERE a.status = 'approved') AS approved_count,
				COUNT(*) FILTER (WHERE a.status = 'approved' AND EXISTS (SELECT 1 FROM usage_logs ul WHERE ul.user_id = a.user_id)) AS first_call_users,
				COUNT(*) FILTER (WHERE a.status = 'approved' AND COALESCE(u.total_recharged, 0) > 0) AS paid_converted_users
			FROM gift_newcomer_activations a
			LEFT JOIN users u ON u.id = a.user_id
			WHERE a.campaign_id IS NOT NULL
			GROUP BY a.campaign_id
		)
		SELECT
			c.id, c.campaign_key, c.name, c.status,
			COALESCE(f.qualified_newcomers, 0),
			COALESCE(f.approved_count, 0),
			COALESCE(f.first_call_users, 0),
			COALESCE(f.paid_converted_users, 0),
			COALESCE(l.granted_usd, 0),
			c.reserved_total_usd::double precision,
			COALESCE(l.active_remaining_usd, 0),
			COALESCE(l.window_granted_usd, 0),
			COALESCE(cc.window_consumed_gift_usd, 0),
			COALESCE(cc.window_upstream_cost_usd, 0)
		FROM gift_campaigns c
		LEFT JOIN camp_lots l ON l.campaign_id = c.id
		LEFT JOIN camp_cons cc ON cc.campaign_id = c.id
		LEFT JOIN camp_funnel f ON f.campaign_id = c.id
		ORDER BY c.starts_at DESC, c.id DESC
	`, startTime, endTime, now)
	if err != nil {
		return nil, err
	}
	for campRows.Next() {
		var row service.CampaignReviewSummaryRow
		if err := campRows.Scan(
			&row.CampaignID, &row.CampaignKey, &row.Name, &row.Status,
			&row.QualifiedNewcomers, &row.ApprovedCount, &row.FirstCallUsers, &row.PaidConvertedUsers,
			&row.GrantedUSD, &row.ReservedUSD, &row.ActiveRemainingUSD,
			&row.WindowGrantedUSD, &row.WindowConsumedGiftUSD, &row.WindowUpstreamCostUSD,
		); err != nil {
			_ = campRows.Close()
			return nil, err
		}
		report.RegisterInviteCampaigns = append(report.RegisterInviteCampaigns, row)
	}
	_ = campRows.Close()
	if err := campRows.Err(); err != nil {
		return nil, err
	}

	// 7. Per-lottery campaign summary breakdown.
	siteDate := service.LotterySiteDate(now)
	lotCampRows, err := r.db.QueryContext(ctx, `
		WITH lott_draws AS (
			SELECT
				lottery_id,
				COUNT(*) AS total_draws,
				COUNT(*) FILTER (WHERE won) AS winning_draws,
				COUNT(DISTINCT user_id) AS unique_users
			FROM gift_lottery_draws
			GROUP BY lottery_id
		),
		lott_stock AS (
			SELECT
				p.lottery_id,
				COALESCE(SUM(p.initial_stock), 0) AS total_initial_stock,
				COALESCE(SUM(COALESCE(s.remaining_stock, p.initial_stock)), 0) AS total_remaining_stock
			FROM gift_lottery_prizes p
			JOIN gift_lottery_campaigns lc ON lc.id = p.lottery_id
			LEFT JOIN gift_lottery_prize_stock s
			       ON s.lottery_id = p.lottery_id
			      AND s.prize_id = p.id
			      AND s.pool_date = CASE WHEN lc.pool_mode = 'daily_reset' THEN $4::date ELSE '1970-01-01'::date END
			GROUP BY p.lottery_id
		),
		lott_lots AS (
			SELECT
				campaign_id AS lottery_id,
				COALESCE(SUM(initial_amount), 0)::double precision AS granted_usd,
				COALESCE(SUM(CASE WHEN status = 'active' AND remaining_amount > 0 AND (expires_at IS NULL OR expires_at > $3) THEN remaining_amount ELSE 0 END), 0)::double precision AS active_remaining_usd,
				COALESCE(SUM(CASE WHEN created_at >= $1 AND created_at < $2 THEN initial_amount ELSE 0 END), 0)::double precision AS window_granted_usd
			FROM gift_wallet_lots
			WHERE campaign_id IS NOT NULL AND source_type = 'lottery'
			GROUP BY campaign_id
		),
		lott_cons AS (
			SELECT
				(alloc->>'campaign_id')::bigint AS lottery_id,
				COALESCE(SUM((alloc->>'gift_deducted')::numeric), 0)::double precision AS window_consumed_gift_usd,
				COALESCE(SUM(`+lotShareUpstreamCostExpr+`), 0)::double precision AS window_upstream_cost_usd
			FROM usage_logs ul
			LEFT JOIN accounts a ON a.id = ul.account_id
			CROSS JOIN LATERAL jsonb_array_elements(COALESCE(ul.gift_lot_allocations, '[]'::jsonb)) AS alloc
			WHERE ul.billing_type = 0
			  AND ul.gift_deducted > 0
			  AND ul.created_at >= $1 AND ul.created_at < $2
			  AND (alloc->>'source_type') = 'lottery'
			  AND (alloc->>'campaign_id') ~ '^[0-9]+$'
			GROUP BY 1
		)
		SELECT
			lc.id, lc.campaign_key, lc.name, lc.lottery_mode, lc.status,
			COALESCE(d.total_draws, 0),
			COALESCE(d.winning_draws, 0),
			COALESCE(d.unique_users, 0),
			COALESCE(st.total_initial_stock, 0),
			COALESCE(st.total_remaining_stock, 0),
			COALESCE(ll.granted_usd, 0),
			COALESCE(ll.active_remaining_usd, 0),
			COALESCE(ll.window_granted_usd, 0),
			COALESCE(lco.window_consumed_gift_usd, 0),
			COALESCE(lco.window_upstream_cost_usd, 0)
		FROM gift_lottery_campaigns lc
		LEFT JOIN lott_draws d ON d.lottery_id = lc.id
		LEFT JOIN lott_stock st ON st.lottery_id = lc.id
		LEFT JOIN lott_lots ll ON ll.lottery_id = lc.id
		LEFT JOIN lott_cons lco ON lco.lottery_id = lc.id
		ORDER BY lc.starts_at DESC, lc.id DESC
	`, startTime, endTime, now, siteDate)
	if err != nil {
		return nil, err
	}
	for lotCampRows.Next() {
		var row service.LotteryReviewSummaryRow
		if err := lotCampRows.Scan(
			&row.LotteryID, &row.CampaignKey, &row.Name, &row.LotteryMode, &row.Status,
			&row.TotalDraws, &row.WinningDraws, &row.UniqueUsers,
			&row.TotalInitialStock, &row.TotalRemainingStock,
			&row.GrantedUSD, &row.ActiveRemainingUSD,
			&row.WindowGrantedUSD, &row.WindowConsumedGiftUSD, &row.WindowUpstreamCostUSD,
		); err != nil {
			_ = lotCampRows.Close()
			return nil, err
		}
		report.LotteryCampaigns = append(report.LotteryCampaigns, row)
	}
	_ = lotCampRows.Close()
	return report, lotCampRows.Err()
}
