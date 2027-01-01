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

var testLotteryCols = []string{
	"id", "campaign_key", "name", "description", "lottery_mode", "draw_mode", "status", "starts_at", "ends_at", "settled_at",
	"draw_limit_mode", "max_draws_per_period", "pool_mode",
	"task_type", "task_threshold", "task_grant_mode", "visual_style", "audience_filter",
	"chance_buffer_hours", "validity_days",
	"total_budget_usd", "granted_total_usd", "reserved_chances",
	"created_by", "updated_by", "created_at", "updated_at",
}

var testLotteryPrizeStockCols = []string{
	"id", "lottery_id", "name", "prize_type", "prize_config",
	"amount_usd", "initial_stock", "remaining_stock", "sort_order", "available_pool_items",
}

func makeLotteryRow(now time.Time, mode, status string, maxDraws int, reservedChances int) *sqlmock.Rows {
	return makeLotteryRowWithDrawMode(now, mode, service.GiftLotteryDrawModeInstant, status, maxDraws, reservedChances, nil)
}

func makeLotteryRowWithDrawMode(now time.Time, mode, drawMode, status string, maxDraws int, reservedChances int, settledAt *time.Time) *sqlmock.Rows {
	return sqlmock.NewRows(testLotteryCols).AddRow(
		int64(1), "ny-lottery", "New Year Draw", "desc", mode, drawMode, status, now.Add(-time.Hour), now.Add(24*time.Hour), settledAt,
		service.GiftLotteryDrawLimitCampaignTotal, maxDraws, service.GiftLotteryPoolModeCampaignTotal,
		service.GiftLotteryTaskRechargeSpend, 10.0, service.GiftLotteryTaskGrantStep, service.GiftLotteryVisualWheel, service.GiftLotteryAudienceAll,
		24, 30,
		nil, 0.0, reservedChances,
		nil, nil, now, now,
	)
}

func TestGiftLotteryRepo_TaskThreshold_ExcludesRefundedOrdersFromRechargeSpend(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := NewGiftLotteryRepository(db)
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	lottery := &service.GiftLotteryCampaign{
		ID:            1,
		LotteryMode:   service.GiftLotteryModeTaskThreshold,
		TaskType:      service.GiftLotteryTaskRechargeSpend,
		TaskThreshold: 20.0,
		StartsAt:      now.Add(-24 * time.Hour),
		EndsAt:        now.Add(24 * time.Hour),
	}

	mock.ExpectQuery("SELECT COALESCE\\(SUM\\(CASE WHEN gift_wallet_split_recorded").
		WithArgs(int64(10), lottery.StartsAt, now).
		WillReturnRows(sqlmock.NewRows([]string{"spend"}).AddRow(25.0))
	mock.ExpectQuery("FROM payment_orders").
		WithArgs(int64(10), lottery.StartsAt, now).
		WillReturnRows(sqlmock.NewRows([]string{"refunded"}).AddRow(20.0))

	val, err := repo.EvaluateTaskProgress(context.Background(), lottery, 10, now)
	require.NoError(t, err)
	require.InDelta(t, 5.0, val, 1e-8)
	require.Less(t, val, lottery.TaskThreshold)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGiftLotteryRepo_ClaimTaskChanceStepModePreventsMultiClaim(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := NewGiftLotteryRepository(db)
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

	mock.ExpectBegin()
	// task_threshold = $10, max_draws = 5, task_grant_mode = step; user spent $15 (1 step) and ALREADY claimed 1 chance!
	mock.ExpectQuery("SELECT .* FROM gift_lottery_campaigns WHERE id = \\$1 FOR UPDATE").
		WithArgs(int64(1)).
		WillReturnRows(makeLotteryRow(now, service.GiftLotteryModeTaskThreshold, service.GiftCampaignStatusActive, 5, 1))
	mock.ExpectExec("UPDATE gift_lottery_chances").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM gift_lottery_chances").
		WithArgs(int64(1), int64(22)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery("FROM usage_logs").WillReturnRows(sqlmock.NewRows([]string{"spend"}).AddRow(15.0))
	mock.ExpectQuery("FROM payment_orders").WillReturnRows(sqlmock.NewRows([]string{"refunded"}).AddRow(0.0))
	mock.ExpectRollback()

	_, err = repo.ClaimTaskChanceAtomic(context.Background(), 1, 22, now.Add(-48*time.Hour), true, now)
	require.ErrorIs(t, err, service.ErrGiftLotteryTaskNotMet)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGiftLotteryRepo_ClaimTaskChanceStopsWhenStockReservedOut(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := NewGiftLotteryRepository(db)
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .* FROM gift_lottery_campaigns WHERE id = \\$1 FOR UPDATE").
		WithArgs(int64(1)).
		WillReturnRows(makeLotteryRow(now, service.GiftLotteryModeTaskThreshold, service.GiftCampaignStatusActive, 1, 2))
	mock.ExpectExec("UPDATE gift_lottery_chances").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM gift_lottery_chances").
		WithArgs(int64(1), int64(22)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery("FROM usage_logs").WillReturnRows(sqlmock.NewRows([]string{"spend"}).AddRow(30.0))
	mock.ExpectQuery("FROM payment_orders").WillReturnRows(sqlmock.NewRows([]string{"refunded"}).AddRow(0.0))
	mock.ExpectExec("INSERT INTO gift_lottery_prize_stock").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("FROM gift_lottery_prizes p").
		WillReturnRows(sqlmock.NewRows(testLotteryPrizeStockCols).
			AddRow(int64(10), int64(1), "$50", service.GiftLotteryPrizeTypeGiftWallet, []byte("{}"), 50.0, 2, 2, 1, 0))
	mock.ExpectRollback()

	_, err = repo.ClaimTaskChanceAtomic(context.Background(), 1, 22, now.Add(-48*time.Hour), true, now)
	require.ErrorIs(t, err, service.ErrGiftLotteryOutOfStock)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGiftLotteryRepo_ExecuteDrawAtomic_PreDrawGiftWalletBlock(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := NewGiftLotteryRepository(db)
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .* FROM gift_lottery_campaigns WHERE id = \\$1 FOR UPDATE").
		WillReturnRows(makeLotteryRow(now, service.GiftLotteryModeNoThreshold, service.GiftCampaignStatusActive, 1, 0))
	mock.ExpectQuery("FROM gift_lottery_draws d").WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM gift_lottery_draws").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec("INSERT INTO gift_lottery_prize_stock").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("FROM gift_lottery_prizes p").
		WillReturnRows(sqlmock.NewRows(testLotteryPrizeStockCols).
			AddRow(int64(10), int64(1), "$50", service.GiftLotteryPrizeTypeGiftWallet, []byte("{}"), 50.0, 1, 1, 1, 0).
			AddRow(int64(11), int64(1), "Thanks", service.GiftLotteryPrizeTypeNone, []byte("{}"), 0.0, 10, 10, 2, 0))
	mock.ExpectRollback()

	// GrantEnabled = false MUST reject BEFORE decrementing any stock, even if "Thanks" slot exists!
	_, err = repo.ExecuteDrawAtomic(context.Background(), service.GiftLotteryDrawParams{
		LotteryID:          1,
		UserID:             7,
		IdempotencyKey:     "idem-blocked",
		CaptchaFingerprint: "fp-blocked",
		GrantEnabled:       false,
		Now:                now,
		RandInt:            func(_ int64) (int64, error) { return 5, nil },
	})
	require.ErrorIs(t, err, service.ErrGiftLotteryGiftWalletRequired)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGiftLotteryRepo_ExecuteDrawAtomic_MultipleAutoRedeemCodes(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := NewGiftLotteryRepository(db)
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .* FROM gift_lottery_campaigns WHERE id = \\$1 FOR UPDATE").
		WillReturnRows(makeLotteryRow(now, service.GiftLotteryModeNoThreshold, service.GiftCampaignStatusActive, 1, 0))
	mock.ExpectQuery("FROM gift_lottery_draws d").WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM gift_lottery_draws").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec("INSERT INTO gift_lottery_prize_stock").WillReturnResult(sqlmock.NewResult(0, 0))
	prizeCfg := []byte(`{"redeem_mode":"auto_generate","redeem_type":"balance","redeem_value":5,"code_count":3,"code_expires_days":30}`)
	mock.ExpectQuery("FROM gift_lottery_prizes p").
		WillReturnRows(sqlmock.NewRows(testLotteryPrizeStockCols).
			AddRow(int64(20), int64(1), "3x $5 Codes", service.GiftLotteryPrizeTypeRedeemCode, prizeCfg, 15.0, 5, 5, 1, 0))
	mock.ExpectExec("UPDATE gift_lottery_prize_stock").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("INSERT INTO gift_lottery_draws").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(700)))
	// Expect 3 distinct redeem_codes INSERTs!
	mock.ExpectExec("INSERT INTO redeem_codes").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("INSERT INTO redeem_codes").WillReturnResult(sqlmock.NewResult(2, 1))
	mock.ExpectExec("INSERT INTO redeem_codes").WillReturnResult(sqlmock.NewResult(3, 1))
	mock.ExpectExec("UPDATE gift_lottery_campaigns").WithArgs(int64(1), 15.0, now).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("UPDATE gift_lottery_draws").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	// Note: GrantEnabled = false works cleanly for non-gift-wallet prizes!
	rec, err := repo.ExecuteDrawAtomic(context.Background(), service.GiftLotteryDrawParams{
		LotteryID:          1,
		UserID:             7,
		IdempotencyKey:     "idem-codes",
		CaptchaFingerprint: "fp-codes",
		GrantEnabled:       false,
		Now:                now,
		RandInt:            func(_ int64) (int64, error) { return 0, nil },
	})
	require.NoError(t, err)
	require.True(t, rec.Won)
	require.Equal(t, service.GiftLotteryPrizeTypeRedeemCode, rec.PrizeType)
	require.Equal(t, service.GiftLotteryFulfillmentDelivered, rec.FulfillmentStatus)
	require.Len(t, rec.FulfillmentPayload.Codes, 3)
	require.True(t, rec.FulfillmentPayload.AutoGenerated)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGiftLotteryRepo_ExecuteDrawAtomic_ExternalPoolAndManualFulfill(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := NewGiftLotteryRepository(db)
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

	// 1. External account/CDKey pool issuing 2 items atomically
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .* FROM gift_lottery_campaigns WHERE id = \\$1 FOR UPDATE").
		WillReturnRows(makeLotteryRow(now, service.GiftLotteryModeNoThreshold, service.GiftCampaignStatusActive, 2, 0))
	mock.ExpectQuery("FROM gift_lottery_draws d").WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM gift_lottery_draws").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec("INSERT INTO gift_lottery_prize_stock").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("FROM gift_lottery_prizes p").
		WillReturnRows(sqlmock.NewRows(testLotteryPrizeStockCols).
			AddRow(int64(30), int64(1), "GPT Plus Pair", service.GiftLotteryPrizeTypeExternalPool, []byte(`{"items_per_win":2}`), 0.0, 2, 2, 1, 4))
	mock.ExpectExec("UPDATE gift_lottery_prize_stock").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("INSERT INTO gift_lottery_draws").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(701)))
	mock.ExpectQuery("FROM gift_lottery_prize_items").
		WithArgs(int64(30), 2).
		WillReturnRows(sqlmock.NewRows([]string{"id", "item_label", "item_payload"}).
			AddRow(int64(1), "Acct A", "a@example.com----passA").
			AddRow(int64(2), "Acct B", "b@example.com----passB"))
	mock.ExpectExec("UPDATE gift_lottery_prize_items").WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectExec("UPDATE gift_lottery_draws").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	rec, err := repo.ExecuteDrawAtomic(context.Background(), service.GiftLotteryDrawParams{
		LotteryID:          1,
		UserID:             7,
		IdempotencyKey:     "idem-ext",
		CaptchaFingerprint: "fp-ext",
		GrantEnabled:       false,
		Now:                now,
		RandInt:            func(_ int64) (int64, error) { return 0, nil },
	})
	require.NoError(t, err)
	require.True(t, rec.Won)
	require.Equal(t, service.GiftLotteryPrizeTypeExternalPool, rec.PrizeType)
	require.Len(t, rec.FulfillmentPayload.Items, 2)
	require.Equal(t, "a@example.com----passA", rec.FulfillmentPayload.Items[0].Payload)

	// 2. Manual fulfill prize creates a pending fulfillment record
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .* FROM gift_lottery_campaigns WHERE id = \\$1 FOR UPDATE").
		WillReturnRows(makeLotteryRow(now, service.GiftLotteryModeNoThreshold, service.GiftCampaignStatusActive, 2, 0))
	mock.ExpectQuery("FROM gift_lottery_draws d").WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM gift_lottery_draws").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectExec("INSERT INTO gift_lottery_prize_stock").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("FROM gift_lottery_prizes p").
		WillReturnRows(sqlmock.NewRows(testLotteryPrizeStockCols).
			AddRow(int64(31), int64(1), "Custom Team Seat", service.GiftLotteryPrizeTypeManual, []byte(`{"instructions":"DM admin"}`), 0.0, 2, 2, 1, 0))
	mock.ExpectExec("UPDATE gift_lottery_prize_stock").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("INSERT INTO gift_lottery_draws").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(702)))
	mock.ExpectExec("UPDATE gift_lottery_draws").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	rec2, err := repo.ExecuteDrawAtomic(context.Background(), service.GiftLotteryDrawParams{
		LotteryID:          1,
		UserID:             7,
		IdempotencyKey:     "idem-manual",
		CaptchaFingerprint: "fp-manual",
		GrantEnabled:       false,
		Now:                now,
		RandInt:            func(_ int64) (int64, error) { return 0, nil },
	})
	require.NoError(t, err)
	require.True(t, rec2.Won)
	require.Equal(t, service.GiftLotteryFulfillmentPending, rec2.FulfillmentStatus)
	require.Equal(t, "DM admin", rec2.FulfillmentPayload.Instructions)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGiftLotteryRepo_ExecuteDrawAtomic_LastPrizeAndWinningGrantAndCaptchaReplay(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := NewGiftLotteryRepository(db)
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

	// Case 1: Successful winning draw atomically decrements last prize and credits idempotent lottery lot.
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .* FROM gift_lottery_campaigns WHERE id = \\$1 FOR UPDATE").
		WithArgs(int64(1)).
		WillReturnRows(makeLotteryRow(now, service.GiftLotteryModeNoThreshold, service.GiftCampaignStatusActive, 1, 0))
	mock.ExpectQuery("FROM gift_lottery_draws d").
		WithArgs(int64(1), int64(7), "idem-1").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM gift_lottery_draws").
		WithArgs(int64(1), int64(7), service.GiftLotterySentinelDate).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec("INSERT INTO gift_lottery_prize_stock").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("FROM gift_lottery_prizes p").
		WillReturnRows(sqlmock.NewRows(testLotteryPrizeStockCols).
			AddRow(int64(10), int64(1), "$50 Grand", service.GiftLotteryPrizeTypeGiftWallet, []byte("{}"), 50.0, 1, 1, 1, 0))
	mock.ExpectExec("UPDATE gift_lottery_prize_stock").
		WithArgs(int64(1), int64(10), service.GiftLotterySentinelDate, now).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("INSERT INTO gift_lottery_draws").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(500)))
	mock.ExpectQuery("INSERT INTO gift_wallet_lots").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(9001)))
	mock.ExpectExec("INSERT INTO gift_wallet_ledger").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE gift_lottery_campaigns").
		WithArgs(int64(1), 50.0, now).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("UPDATE gift_lottery_draws").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	rec, err := repo.ExecuteDrawAtomic(context.Background(), service.GiftLotteryDrawParams{
		LotteryID:          1,
		UserID:             7,
		IdempotencyKey:     "idem-1",
		CaptchaFingerprint: "fp-1",
		GrantEnabled:       true,
		Now:                now,
		RandInt:            func(_ int64) (int64, error) { return 0, nil },
	})
	require.NoError(t, err)
	require.True(t, rec.Won)
	require.Equal(t, 50.0, rec.AmountUSD)
	require.NotNil(t, rec.LotID)
	require.Equal(t, int64(9001), *rec.LotID)

	// Case 2: Replayed captcha fingerprint rolls back cleanly with ErrGiftLotteryCaptchaReplayed.
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .* FROM gift_lottery_campaigns WHERE id = \\$1 FOR UPDATE").
		WillReturnRows(makeLotteryRow(now, service.GiftLotteryModeNoThreshold, service.GiftCampaignStatusActive, 2, 0))
	mock.ExpectQuery("FROM gift_lottery_draws d").WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM gift_lottery_draws").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec("INSERT INTO gift_lottery_prize_stock").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("FROM gift_lottery_prizes p").
		WillReturnRows(sqlmock.NewRows(testLotteryPrizeStockCols).
			AddRow(int64(10), int64(1), "$50 Grand", service.GiftLotteryPrizeTypeGiftWallet, []byte("{}"), 50.0, 5, 4, 1, 0))
	mock.ExpectExec("UPDATE gift_lottery_prize_stock").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("INSERT INTO gift_lottery_draws").
		WillReturnError(&pq.Error{Code: "23505", Constraint: "uq_gift_lottery_draws_captcha_fp"})
	mock.ExpectRollback()

	_, err = repo.ExecuteDrawAtomic(context.Background(), service.GiftLotteryDrawParams{
		LotteryID:          1,
		UserID:             8,
		IdempotencyKey:     "idem-2",
		CaptchaFingerprint: "fp-1",
		GrantEnabled:       true,
		Now:                now,
		RandInt:            func(_ int64) (int64, error) { return 0, nil },
	})
	require.ErrorIs(t, err, service.ErrGiftLotteryCaptchaReplayed)

	// Case 3: Last prize race (0 rows updated) fails safely without oversubscribing!
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .* FROM gift_lottery_campaigns WHERE id = \\$1 FOR UPDATE").
		WillReturnRows(makeLotteryRow(now, service.GiftLotteryModeNoThreshold, service.GiftCampaignStatusActive, 2, 0))
	mock.ExpectQuery("FROM gift_lottery_draws d").WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM gift_lottery_draws").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec("INSERT INTO gift_lottery_prize_stock").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("FROM gift_lottery_prizes p").
		WillReturnRows(sqlmock.NewRows(testLotteryPrizeStockCols).
			AddRow(int64(10), int64(1), "$50 Grand", service.GiftLotteryPrizeTypeGiftWallet, []byte("{}"), 50.0, 1, 1, 1, 0))
	mock.ExpectExec("UPDATE gift_lottery_prize_stock").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectRollback()

	_, err = repo.ExecuteDrawAtomic(context.Background(), service.GiftLotteryDrawParams{
		LotteryID:          1,
		UserID:             9,
		IdempotencyKey:     "idem-3",
		CaptchaFingerprint: "fp-3",
		GrantEnabled:       true,
		Now:                now,
		RandInt:            func(_ int64) (int64, error) { return 0, nil },
	})
	require.ErrorIs(t, err, service.ErrGiftLotteryOutOfStock)

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGiftLotteryRepo_ScheduledDraw_EnrollAndBatchSettle(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := NewGiftLotteryRepository(db)
	now := time.Date(2027, 1, 1, 15, 30, 0, 0, time.UTC)

	// 1. Instant ExecuteDrawAtomic rejects scheduled lottery with ErrGiftLotteryUseEnroll
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .* FROM gift_lottery_campaigns WHERE id = \\$1 FOR UPDATE").
		WillReturnRows(makeLotteryRowWithDrawMode(now, service.GiftLotteryModeNoThreshold, service.GiftLotteryDrawModeScheduled, service.GiftCampaignStatusActive, 1, 0, nil))
	mock.ExpectRollback()

	_, err = repo.ExecuteDrawAtomic(context.Background(), service.GiftLotteryDrawParams{
		LotteryID:          1,
		UserID:             7,
		IdempotencyKey:     "idem-sched",
		CaptchaFingerprint: "fp-sched",
		GrantEnabled:       true,
		Now:                now,
	})
	require.ErrorIs(t, err, service.ErrGiftLotteryUseEnroll)

	// 2. Enroll succeeds during active window
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .* FROM gift_lottery_campaigns WHERE id = \\$1 FOR UPDATE").
		WillReturnRows(makeLotteryRowWithDrawMode(now, service.GiftLotteryModeNoThreshold, service.GiftLotteryDrawModeScheduled, service.GiftCampaignStatusActive, 1, 0, nil))
	mock.ExpectQuery("INSERT INTO gift_lottery_entries").
		WillReturnRows(sqlmock.NewRows([]string{"id", "lottery_id", "user_id", "status", "created_at"}).
			AddRow(int64(11), int64(1), int64(101), service.GiftLotteryEntryStatusEnrolled, now))
	mock.ExpectCommit()

	ent, err := repo.EnrollScheduledLotteryAtomic(context.Background(), service.GiftLotteryEnrollParams{
		LotteryID:          1,
		UserID:             101,
		CaptchaFingerprint: "fp-enroll-1",
		Now:                now,
	})
	require.NoError(t, err)
	require.Equal(t, int64(11), ent.ID)
	require.Equal(t, service.GiftLotteryEntryStatusEnrolled, ent.Status)

	// 3. Batch settlement with 3 participants and 2 prizes -> 2 winners + 1 lost + status=ended + settled_at
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .* FROM gift_lottery_campaigns WHERE id = \\$1 FOR UPDATE").
		WillReturnRows(makeLotteryRowWithDrawMode(now, service.GiftLotteryModeNoThreshold, service.GiftLotteryDrawModeScheduled, service.GiftCampaignStatusActive, 1, 0, nil))
	mock.ExpectExec("INSERT INTO gift_lottery_prize_stock").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("FROM gift_lottery_prizes p").
		WillReturnRows(sqlmock.NewRows(testLotteryPrizeStockCols).
			AddRow(int64(40), int64(1), "$10 Balance", service.GiftLotteryPrizeTypeMainBalance, []byte("{}"), 10.0, 2, 2, 1, 0))
	mock.ExpectQuery("SELECT id, user_id\\s+FROM gift_lottery_entries").
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id"}).
			AddRow(int64(11), int64(101)).
			AddRow(int64(12), int64(102)).
			AddRow(int64(13), int64(103)))

	// Deterministic no-op shuffle (always picks last index i -> order stays [101, 102, 103])
	// Winner 1 (user 101)
	mock.ExpectExec("UPDATE gift_lottery_prize_stock").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("INSERT INTO gift_lottery_draws").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(801)))
	mock.ExpectExec("UPDATE users SET balance").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO redeem_codes").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE gift_lottery_campaigns").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("UPDATE gift_lottery_draws").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("UPDATE gift_lottery_entries").WillReturnResult(sqlmock.NewResult(0, 1))
	// Winner 2 (user 102)
	mock.ExpectExec("UPDATE gift_lottery_prize_stock").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("INSERT INTO gift_lottery_draws").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(802)))
	mock.ExpectExec("UPDATE users SET balance").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO redeem_codes").WillReturnResult(sqlmock.NewResult(2, 1))
	mock.ExpectExec("UPDATE gift_lottery_campaigns").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("UPDATE gift_lottery_draws").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("UPDATE gift_lottery_entries").WillReturnResult(sqlmock.NewResult(0, 1))
	// Loser (user 103)
	mock.ExpectExec("UPDATE gift_lottery_entries").WillReturnResult(sqlmock.NewResult(0, 1))
	// Mark campaign ended + settled_at
	mock.ExpectExec("UPDATE gift_lottery_campaigns").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	res, err := repo.SettleScheduledLotteryAtomic(context.Background(), 1, false, now, func(n int64) (int64, error) {
		return n - 1, nil
	})
	require.NoError(t, err)
	require.False(t, res.AlreadySettled)
	require.Equal(t, 3, res.TotalEntries)
	require.Equal(t, 2, res.WinnerCount)
	require.Len(t, res.Draws, 2)
	require.Equal(t, int64(101), res.Draws[0].UserID)
	require.Equal(t, int64(102), res.Draws[1].UserID)
	require.NoError(t, mock.ExpectationsWereMet())
}
