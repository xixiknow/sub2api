//go:build unit

package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

var testCampaignCols = []string{
	"id", "campaign_key", "name", "campaign_type", "status", "starts_at", "ends_at",
	"register_bonus_usd", "invitee_bonus_usd", "inviter_bonus_usd",
	"invite_reward_enabled", "validity_days",
	"total_budget_usd", "daily_grant_cap_usd",
	"inviter_daily_cap", "inviter_total_cap", "inviter_overrides",
	"daily_grant_alert_usd", "daily_consume_alert_usd",
	"granted_total_usd", "reserved_total_usd",
	"created_by", "updated_by", "created_at", "updated_at",
}

var testActivationFullCols = []string{
	"id", "campaign_id", "campaign_key", "user_id", "email", "username", "created_at",
	"email_hash", "oauth_identity_hash", "app_id", "qq_openid", "union_openid", "group_openid",
	"inviter_user_id", "status",
	"base_reward_usd", "invitee_reward_usd", "inviter_reward_usd",
	"base_reward_status", "invite_reward_status", "reserved_stat_date",
	"base_lot_id", "invitee_lot_id", "inviter_lot_id",
	"risk_level", "risk_signals", "risk_facts", "rule_version",
	"captcha_fingerprint", "captcha_verified_at", "activated_at", "window_expires_at",
	"reviewed_by", "reviewed_at", "review_note",
	"appeal_status", "appeal_reason", "appealed_at",
	"appeal_resolved_by", "appeal_resolved_at", "appeal_resolution_note",
	"created_at", "updated_at",
}

func makeCampaignRow(now time.Time, status string, totalBudget any, inviterDailyCap any, grantedTotal, reservedTotal float64) *sqlmock.Rows {
	return sqlmock.NewRows(testCampaignCols).AddRow(
		int64(1), "launch-2026", "Launch Campaign", "register_invite", status, now.Add(-24*time.Hour), nil,
		50.0, 50.0, 100.0,
		true, 30,
		totalBudget, nil,
		inviterDailyCap, nil, []byte(`{}`),
		nil, nil,
		grantedTotal, reservedTotal,
		nil, nil, now, now,
	)
}

func makeActivationGetRow(now time.Time, id, userID int64, status, baseSt, invSt string, baseAmt, inviteeAmt, inviterAmt float64) *sqlmock.Rows {
	return sqlmock.NewRows(testActivationFullCols).AddRow(
		id, int64(1), "launch-2026", userID, "u@example.com", "u", now.Add(-time.Hour),
		"eh", "", "APP1", "QQ1", "", "G1",
		int64(99), status,
		baseAmt, inviteeAmt, inviterAmt,
		baseSt, invSt, now.Format("2006-01-02"),
		int64(1001), nil, nil,
		"none", []byte(`[]`), []byte(`{}`), "v1",
		"", nil, now, now.Add(72*time.Hour),
		nil, nil, nil,
		"none", nil, nil,
		nil, nil, nil,
		now, now,
	)
}

func TestGiftCampaignRepo_SingleActiveMainCampaignConflict(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := NewGiftCampaignRepository(db)
	now := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .* FROM gift_campaigns WHERE id = \\$1 FOR UPDATE").
		WithArgs(int64(2)).
		WillReturnRows(makeCampaignRow(now, service.GiftCampaignStatusDraft, nil, nil, 0, 0))
	mock.ExpectQuery("UPDATE gift_campaigns").
		WillReturnError(&pq.Error{Code: "23505", Constraint: "uq_gift_campaigns_single_active_main"})
	mock.ExpectRollback()

	_, err = repo.SetCampaignStatus(context.Background(), 2, service.GiftCampaignStatusActive, 1, "activate", now)
	require.ErrorIs(t, err, service.ErrGiftCampaignActiveConflict)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGiftCampaignRepo_SettleInvitedSignup_ThreeLotsAndAutoPauseAtBudget(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := NewGiftCampaignRepository(db)
	now := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	statDate := "2026-12-02"

	// Peek campaign_id
	mock.ExpectQuery("SELECT a.campaign_id, u.created_at").
		WithArgs(int64(50)).
		WillReturnRows(sqlmock.NewRows([]string{"campaign_id", "created_at"}).AddRow(int64(1), now.Add(-time.Hour)))

	mock.ExpectBegin()
	// Campaign has exact $200 remaining budget ($800 granted of $1000 cap) -> this $200 grant triggers auto-pause!
	mock.ExpectQuery("SELECT .* FROM gift_campaigns WHERE id = \\$1 FOR UPDATE").
		WithArgs(int64(1)).
		WillReturnRows(makeCampaignRow(now, service.GiftCampaignStatusActive, 1000.0, 5, 800.0, 0.0))
	mock.ExpectQuery("SELECT a.id, a.campaign_id, a.user_id").
		WithArgs(int64(50)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "campaign_id", "user_id", "created_at", "inviter_user_id",
			"status", "risk_facts",
			"base_reward_usd", "invitee_reward_usd", "inviter_reward_usd",
			"base_reward_status", "invite_reward_status", "reserved_stat_date",
			"base_lot_id", "invitee_lot_id", "inviter_lot_id",
		}).AddRow(
			int64(50), int64(1), int64(20), now.Add(-time.Hour), int64(99),
			service.GiftActivationStatusApproved, []byte(`{}`),
			"0", "0", "0",
			service.GiftRewardStatusNone, service.GiftRewardStatusNone, nil,
			nil, nil, nil,
		))
	// Lock daily counter
	mock.ExpectExec("INSERT INTO gift_campaign_daily_counters").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery("SELECT reserved_usd::text, granted_usd::text").
		WillReturnRows(sqlmock.NewRows([]string{"reserved_usd", "granted_usd"}).AddRow("0", "0"))
	// Inviter eligibility check (old active inviter created before campaign start)
	mock.ExpectQuery("SELECT status, created_at FROM users").
		WithArgs(int64(99)).
		WillReturnRows(sqlmock.NewRows([]string{"status", "created_at"}).AddRow(service.StatusActive, now.Add(-72*time.Hour)))
	// Lock inviter quotas (total sentinel + daily)
	mock.ExpectExec("INSERT INTO gift_campaign_inviter_quotas").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("INSERT INTO gift_campaign_inviter_quotas").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery("SELECT reserved_count, granted_count").
		WithArgs(int64(1), int64(99), service.GiftCampaignTotalQuotaSentinelDate).
		WillReturnRows(sqlmock.NewRows([]string{"reserved_count", "granted_count"}).AddRow(0, 1))
	mock.ExpectQuery("SELECT reserved_count, granted_count").
		WithArgs(int64(1), int64(99), statDate).
		WillReturnRows(sqlmock.NewRows([]string{"reserved_count", "granted_count"}).AddRow(0, 1))

	// Three idempotent lots + ledger rows: $50 register + $50 invitee + $100 inviter = $200.
	mock.ExpectQuery("INSERT INTO gift_wallet_lots").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(1001)))
	mock.ExpectExec("INSERT INTO gift_wallet_ledger").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery("INSERT INTO gift_wallet_lots").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(1002)))
	mock.ExpectExec("INSERT INTO gift_wallet_ledger").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery("INSERT INTO gift_wallet_lots").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(1003)))
	mock.ExpectExec("INSERT INTO gift_wallet_ledger").WillReturnResult(sqlmock.NewResult(1, 1))

	// Update campaign totals (+200 granted), daily counters, inviter quotas (total & daily), activation row, event.
	mock.ExpectExec("UPDATE gift_campaigns").
		WithArgs(int64(1), 200.0, 0.0, now).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE gift_campaign_daily_counters").
		WithArgs(int64(1), statDate, 200.0, 0.0, now).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE gift_campaign_inviter_quotas").
		WithArgs(int64(1), int64(99), service.GiftCampaignTotalQuotaSentinelDate, 1, 0, now).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE gift_campaign_inviter_quotas").
		WithArgs(int64(1), int64(99), statDate, 1, 0, now).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE gift_newcomer_activations").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("INSERT INTO gift_activation_events").WillReturnResult(sqlmock.NewResult(1, 1))

	// Auto-pause at 100% hard total budget ($800 + $200 >= $1000) + audit entry.
	mock.ExpectExec("UPDATE gift_campaigns SET status = 'paused'").
		WithArgs(int64(1), now).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("INSERT INTO gift_campaign_config_audit").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	// Final reload of activation
	mock.ExpectQuery("SELECT .* FROM gift_newcomer_activations a").
		WithArgs(int64(50)).
		WillReturnRows(makeActivationGetRow(now, 50, 20, service.GiftActivationStatusApproved,
			service.GiftRewardStatusGranted, service.GiftRewardStatusGranted, 50, 50, 100))

	res, err := repo.SettleOnQQActivated(context.Background(), 50, true, now)
	require.NoError(t, err)
	require.True(t, res.AutoPaused)
	require.ElementsMatch(t, []int64{20, 99}, res.InvalidatedUIDs)
	require.Equal(t, service.GiftRewardStatusGranted, res.Activation.BaseRewardStatus)
	require.Equal(t, service.GiftRewardStatusGranted, res.Activation.InviteRewardStatus)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGiftCampaignRepo_LastInviterSlotExhausted_GrantsBaseOnlyNeverOversubscribes(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := NewGiftCampaignRepository(db)
	now := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	statDate := "2026-12-02"

	mock.ExpectQuery("SELECT a.campaign_id, u.created_at").
		WithArgs(int64(51)).
		WillReturnRows(sqlmock.NewRows([]string{"campaign_id", "created_at"}).AddRow(int64(1), now.Add(-time.Hour)))

	mock.ExpectBegin()
	// inviter_daily_cap = 1
	mock.ExpectQuery("SELECT .* FROM gift_campaigns WHERE id = \\$1 FOR UPDATE").
		WillReturnRows(makeCampaignRow(now, service.GiftCampaignStatusActive, nil, 1, 200.0, 0.0))
	mock.ExpectQuery("SELECT a.id, a.campaign_id, a.user_id").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "campaign_id", "user_id", "created_at", "inviter_user_id",
			"status", "risk_facts",
			"base_reward_usd", "invitee_reward_usd", "inviter_reward_usd",
			"base_reward_status", "invite_reward_status", "reserved_stat_date",
			"base_lot_id", "invitee_lot_id", "inviter_lot_id",
		}).AddRow(
			int64(51), int64(1), int64(21), now.Add(-time.Hour), int64(99),
			service.GiftActivationStatusApproved, []byte(`{}`),
			"0", "0", "0",
			service.GiftRewardStatusNone, service.GiftRewardStatusNone, nil,
			nil, nil, nil,
		))
	mock.ExpectExec("INSERT INTO gift_campaign_daily_counters").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery("SELECT reserved_usd::text, granted_usd::text").
		WillReturnRows(sqlmock.NewRows([]string{"reserved_usd", "granted_usd"}).AddRow("0", "200"))
	mock.ExpectQuery("SELECT status, created_at FROM users").
		WillReturnRows(sqlmock.NewRows([]string{"status", "created_at"}).AddRow(service.StatusActive, now.Add(-72*time.Hour)))
	mock.ExpectExec("INSERT INTO gift_campaign_inviter_quotas").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("INSERT INTO gift_campaign_inviter_quotas").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery("SELECT reserved_count, granted_count").
		WithArgs(int64(1), int64(99), service.GiftCampaignTotalQuotaSentinelDate).
		WillReturnRows(sqlmock.NewRows([]string{"reserved_count", "granted_count"}).AddRow(0, 1))
	// Daily quota already 1/1 -> last slot taken!
	mock.ExpectQuery("SELECT reserved_count, granted_count").
		WithArgs(int64(1), int64(99), statDate).
		WillReturnRows(sqlmock.NewRows([]string{"reserved_count", "granted_count"}).AddRow(0, 1))

	// ONLY base $50 lot is granted; inviter gets 0 and inviter quota is NOT incremented!
	mock.ExpectQuery("INSERT INTO gift_wallet_lots").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(2001)))
	mock.ExpectExec("INSERT INTO gift_wallet_ledger").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE gift_campaigns").WithArgs(int64(1), 50.0, 0.0, now).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE gift_campaign_daily_counters").WithArgs(int64(1), statDate, 50.0, 0.0, now).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE gift_newcomer_activations").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("INSERT INTO gift_activation_events").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	mock.ExpectQuery("SELECT .* FROM gift_newcomer_activations a").
		WithArgs(int64(51)).
		WillReturnRows(makeActivationGetRow(now, 51, 21, service.GiftActivationStatusApproved,
			service.GiftRewardStatusGranted, service.GiftRewardStatusSkipped, 50, 0, 0))

	res, err := repo.SettleOnQQActivated(context.Background(), 51, true, now)
	require.NoError(t, err)
	require.Equal(t, []int64{21}, res.InvalidatedUIDs)
	require.Equal(t, service.GiftRewardStatusGranted, res.Activation.BaseRewardStatus)
	require.Equal(t, service.GiftRewardStatusSkipped, res.Activation.InviteRewardStatus)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGiftCampaignRepo_InviteOnlyReviewAndSeparateRejectKeepsBase(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := NewGiftCampaignRepository(db)
	now := time.Date(2026, 12, 3, 15, 0, 0, 0, time.UTC)
	reservedDate := "2026-12-02"

	// Rejecting a reserved invite bonus ($50 + $100 = $150) releases $150 & 1 inviter slot on reserved_stat_date
	// while preserving the already-granted base $50 and closing the activation as approved!
	mock.ExpectQuery("SELECT a.campaign_id, u.created_at").
		WithArgs(int64(60)).
		WillReturnRows(sqlmock.NewRows([]string{"campaign_id", "created_at"}).AddRow(int64(1), now.Add(-24*time.Hour)))

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .* FROM gift_campaigns WHERE id = \\$1 FOR UPDATE").
		WillReturnRows(makeCampaignRow(now, service.GiftCampaignStatusActive, nil, 5, 50.0, 150.0))
	mock.ExpectQuery("SELECT a.id, a.campaign_id, a.user_id").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "campaign_id", "user_id", "created_at", "inviter_user_id",
			"status", "risk_facts",
			"base_reward_usd", "invitee_reward_usd", "inviter_reward_usd",
			"base_reward_status", "invite_reward_status", "reserved_stat_date",
			"base_lot_id", "invitee_lot_id", "inviter_lot_id",
		}).AddRow(
			int64(60), int64(1), int64(30), now.Add(-24*time.Hour), int64(99),
			service.GiftActivationStatusPendingReview, []byte(`{"invite_only_review":true}`),
			"50", "50", "100",
			service.GiftRewardStatusGranted, service.GiftRewardStatusReserved, reservedDate,
			int64(1001), nil, nil,
		))
	mock.ExpectExec("INSERT INTO gift_campaign_daily_counters").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery("SELECT reserved_usd::text, granted_usd::text").
		WithArgs(int64(1), reservedDate).
		WillReturnRows(sqlmock.NewRows([]string{"reserved_usd", "granted_usd"}).AddRow("150", "50"))
	mock.ExpectExec("INSERT INTO gift_campaign_inviter_quotas").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("INSERT INTO gift_campaign_inviter_quotas").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery("SELECT reserved_count, granted_count").
		WithArgs(int64(1), int64(99), service.GiftCampaignTotalQuotaSentinelDate).
		WillReturnRows(sqlmock.NewRows([]string{"reserved_count", "granted_count"}).AddRow(1, 0))
	mock.ExpectQuery("SELECT reserved_count, granted_count").
		WithArgs(int64(1), int64(99), reservedDate).
		WillReturnRows(sqlmock.NewRows([]string{"reserved_count", "granted_count"}).AddRow(1, 0))

	// Release $150 reserved on reservedDate + release inviter reserved_count on total & reservedDate.
	mock.ExpectExec("UPDATE gift_campaigns").WithArgs(int64(1), 150.0, 0.0, now).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE gift_campaign_daily_counters").WithArgs(int64(1), reservedDate, 150.0, 0.0, now).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE gift_campaign_inviter_quotas").
		WithArgs(int64(1), int64(99), service.GiftCampaignTotalQuotaSentinelDate, 0, now).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE gift_campaign_inviter_quotas").
		WithArgs(int64(1), int64(99), reservedDate, 0, now).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE gift_newcomer_activations").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("INSERT INTO gift_activation_events").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	mock.ExpectQuery("SELECT .* FROM gift_newcomer_activations a").
		WithArgs(int64(60)).
		WillReturnRows(makeActivationGetRow(now, 60, 30, service.GiftActivationStatusApproved,
			service.GiftRewardStatusGranted, service.GiftRewardStatusRejected, 50, 50, 100))

	res, err := repo.DecideInviteReward(context.Background(), 60, 1, false, "self-invite confirmed", true, now)
	require.NoError(t, err)
	require.Equal(t, service.GiftActivationStatusApproved, res.Activation.Status)
	require.Equal(t, service.GiftRewardStatusGranted, res.Activation.BaseRewardStatus)
	require.Equal(t, service.GiftRewardStatusRejected, res.Activation.InviteRewardStatus)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGiftCampaignRepo_ReleaseOnTimeout72hReleasesExactReservedDate(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := NewGiftCampaignRepository(db)
	now := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	reservedDate := "2026-12-02" // 72h earlier!

	mock.ExpectQuery("SELECT a.campaign_id, u.created_at").
		WithArgs(int64(70)).
		WillReturnRows(sqlmock.NewRows([]string{"campaign_id", "created_at"}).AddRow(int64(1), now.Add(-73*time.Hour)))
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .* FROM gift_campaigns WHERE id = \\$1 FOR UPDATE").
		WillReturnRows(makeCampaignRow(now, service.GiftCampaignStatusActive, nil, 5, 0.0, 200.0))
	mock.ExpectQuery("SELECT a.id, a.campaign_id, a.user_id").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "campaign_id", "user_id", "created_at", "inviter_user_id",
			"status", "risk_facts",
			"base_reward_usd", "invitee_reward_usd", "inviter_reward_usd",
			"base_reward_status", "invite_reward_status", "reserved_stat_date",
			"base_lot_id", "invitee_lot_id", "inviter_lot_id",
		}).AddRow(
			int64(70), int64(1), int64(40), now.Add(-73*time.Hour), int64(99),
			service.GiftActivationStatusExpired, []byte(`{}`),
			"50", "50", "100",
			service.GiftRewardStatusReserved, service.GiftRewardStatusReserved, reservedDate,
			nil, nil, nil,
		))
	mock.ExpectExec("INSERT INTO gift_campaign_daily_counters").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery("SELECT reserved_usd::text, granted_usd::text").
		WithArgs(int64(1), reservedDate).
		WillReturnRows(sqlmock.NewRows([]string{"reserved_usd", "granted_usd"}).AddRow("200", "0"))
	mock.ExpectExec("INSERT INTO gift_campaign_inviter_quotas").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("INSERT INTO gift_campaign_inviter_quotas").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery("SELECT reserved_count, granted_count").
		WithArgs(int64(1), int64(99), service.GiftCampaignTotalQuotaSentinelDate).
		WillReturnRows(sqlmock.NewRows([]string{"reserved_count", "granted_count"}).AddRow(1, 0))
	mock.ExpectQuery("SELECT reserved_count, granted_count").
		WithArgs(int64(1), int64(99), reservedDate).
		WillReturnRows(sqlmock.NewRows([]string{"reserved_count", "granted_count"}).AddRow(1, 0))

	mock.ExpectExec("UPDATE gift_campaigns").WithArgs(int64(1), 200.0, now).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE gift_campaign_daily_counters").WithArgs(int64(1), reservedDate, 200.0, now).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE gift_campaign_inviter_quotas").
		WithArgs(int64(1), int64(99), service.GiftCampaignTotalQuotaSentinelDate, now).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE gift_campaign_inviter_quotas").
		WithArgs(int64(1), int64(99), reservedDate, now).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE gift_newcomer_activations").
		WithArgs(int64(70), service.GiftRewardStatusExpired, service.GiftRewardStatusExpired, now).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("INSERT INTO gift_activation_events").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	_, err = repo.ReleaseOnRejectedOrExpired(context.Background(), 70, service.GiftRewardStatusExpired, now)
	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGiftActivationRepo_PostSignupInviterBindingNotRetroactive(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := NewGiftActivationRepository(db)
	// Query enforces ua.updated_at <= u.created_at + INTERVAL '5 minutes' -> post-signup bind returns ErrNoRows.
	mock.ExpectQuery("ua\\.updated_at <= u\\.created_at \\+ INTERVAL '5 minutes'").
		WithArgs(int64(88)).
		WillReturnError(sql.ErrNoRows)

	inv, err := repo.GetUserInviterID(context.Background(), 88)
	require.NoError(t, err)
	require.Nil(t, inv)
	require.NoError(t, mock.ExpectationsWereMet())
}
