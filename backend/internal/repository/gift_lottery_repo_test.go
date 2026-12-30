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
	"id", "campaign_key", "name", "description", "lottery_mode", "status", "starts_at", "ends_at",
	"draw_limit_mode", "max_draws_per_period", "pool_mode",
	"task_type", "task_threshold", "chance_buffer_hours", "validity_days",
	"total_budget_usd", "granted_total_usd", "reserved_chances",
	"created_by", "updated_by", "created_at", "updated_at",
}

func makeLotteryRow(now time.Time, mode, status string, maxDraws int, reservedChances int) *sqlmock.Rows {
	return sqlmock.NewRows(testLotteryCols).AddRow(
		int64(1), "ny-lottery", "New Year Draw", "desc", mode, status, now.Add(-time.Hour), now.Add(24*time.Hour),
		service.GiftLotteryDrawLimitCampaignTotal, maxDraws, service.GiftLotteryPoolModeCampaignTotal,
		service.GiftLotteryTaskRechargeSpend, 10.0, 24, 30,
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

	// User spent $25 from balance, but requested/received refund on a $20 order -> net qualifying spend is $5 (< $20 threshold!).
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

func TestGiftLotteryRepo_ClaimTaskChanceStopsWhenStockReservedOut(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := NewGiftLotteryRepository(db)
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

	mock.ExpectBegin()
	// 2 remaining stock == 2 already reserved chances -> MUST reject new claims with OutOfStock while preserving promised chances!
	mock.ExpectQuery("SELECT .* FROM gift_lottery_campaigns WHERE id = \\$1 FOR UPDATE").
		WithArgs(int64(1)).
		WillReturnRows(makeLotteryRow(now, service.GiftLotteryModeTaskThreshold, service.GiftCampaignStatusActive, 1, 2))
	mock.ExpectExec("UPDATE gift_lottery_chances").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM gift_lottery_chances").
		WithArgs(int64(1), int64(22)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	// Task met ($30 spend, $0 refunded)
	mock.ExpectQuery("FROM usage_logs").WillReturnRows(sqlmock.NewRows([]string{"spend"}).AddRow(30.0))
	mock.ExpectQuery("FROM payment_orders").WillReturnRows(sqlmock.NewRows([]string{"refunded"}).AddRow(0.0))
	// Lock stock: total remaining = 2 == reserved_chances (2)
	mock.ExpectExec("INSERT INTO gift_lottery_prize_stock").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("FROM gift_lottery_prizes p").
		WillReturnRows(sqlmock.NewRows([]string{"id", "lottery_id", "name", "amount_usd", "initial_stock", "remaining_stock", "sort_order"}).
			AddRow(int64(10), int64(1), "$50", 50.0, 2, 2, 1))
	mock.ExpectRollback()

	_, err = repo.ClaimTaskChanceAtomic(context.Background(), 1, 22, now)
	require.ErrorIs(t, err, service.ErrGiftLotteryOutOfStock)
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
		WillReturnRows(sqlmock.NewRows([]string{"id", "lottery_id", "name", "amount_usd", "initial_stock", "remaining_stock", "sort_order"}).
			AddRow(int64(10), int64(1), "$50 Grand", 50.0, 1, 1, 1))
	mock.ExpectExec("UPDATE gift_lottery_prize_stock").
		WithArgs(int64(1), int64(10), service.GiftLotterySentinelDate, now).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("INSERT INTO gift_lottery_draws").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(500)))
	mock.ExpectQuery("INSERT INTO gift_wallet_lots").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(9001)))
	mock.ExpectExec("INSERT INTO gift_wallet_ledger").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE gift_lottery_draws SET lot_id").
		WithArgs(int64(500), int64(9001)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("UPDATE gift_lottery_campaigns").
		WithArgs(int64(1), 50.0, now).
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
		WillReturnRows(sqlmock.NewRows([]string{"id", "lottery_id", "name", "amount_usd", "initial_stock", "remaining_stock", "sort_order"}).
			AddRow(int64(10), int64(1), "$50 Grand", 50.0, 5, 4, 1))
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
		WillReturnRows(sqlmock.NewRows([]string{"id", "lottery_id", "name", "amount_usd", "initial_stock", "remaining_stock", "sort_order"}).
			AddRow(int64(10), int64(1), "$50 Grand", 50.0, 1, 1, 1))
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
