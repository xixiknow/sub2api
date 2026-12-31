package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
	"github.com/shopspring/decimal"
)

type giftLotteryRepository struct {
	db *sql.DB
}

func NewGiftLotteryRepository(sqlDB *sql.DB) service.GiftLotteryRepository {
	return &giftLotteryRepository{db: sqlDB}
}

const giftLotterySelectCols = `
	id, campaign_key, name, description, lottery_mode, status, starts_at, ends_at,
	draw_limit_mode, max_draws_per_period, pool_mode,
	task_type, task_threshold::double precision, chance_buffer_hours, validity_days,
	total_budget_usd::double precision, granted_total_usd::double precision, reserved_chances,
	created_by, updated_by, created_at, updated_at
`

type giftLotteryScanner interface {
	Scan(dest ...any) error
}

func scanGiftLottery(sc giftLotteryScanner) (*service.GiftLotteryCampaign, error) {
	var (
		c           service.GiftLotteryCampaign
		totalBudget sql.NullFloat64
		createdBy   sql.NullInt64
		updatedBy   sql.NullInt64
	)
	if err := sc.Scan(
		&c.ID, &c.CampaignKey, &c.Name, &c.Description, &c.LotteryMode, &c.Status, &c.StartsAt, &c.EndsAt,
		&c.DrawLimitMode, &c.MaxDrawsPerPeriod, &c.PoolMode,
		&c.TaskType, &c.TaskThreshold, &c.ChanceBufferHours, &c.ValidityDays,
		&totalBudget, &c.GrantedTotalUSD, &c.ReservedChances,
		&createdBy, &updatedBy, &c.CreatedAt, &c.UpdatedAt,
	); err != nil {
		return nil, err
	}
	if totalBudget.Valid {
		v := totalBudget.Float64
		c.TotalBudgetUSD = &v
	}
	if createdBy.Valid {
		v := createdBy.Int64
		c.CreatedBy = &v
	}
	if updatedBy.Valid {
		v := updatedBy.Int64
		c.UpdatedBy = &v
	}
	c.Prizes = []service.GiftLotteryPrize{}
	return &c, nil
}

func mapGiftLotteryPQErr(err error) error {
	var pqErr *pq.Error
	if !errors.As(err, &pqErr) || pqErr.Code != "23505" {
		return err
	}
	switch pqErr.Constraint {
	case "gift_lottery_campaigns_campaign_key_key":
		return service.ErrGiftLotteryKeyConflict
	case "uq_gift_lottery_draws_captcha_fp":
		return service.ErrGiftLotteryCaptchaReplayed
	default:
		return err
	}
}

func (r *giftLotteryRepository) loadPrizesWithStock(ctx context.Context, lottery *service.GiftLotteryCampaign, now time.Time) error {
	poolDate := lottery.PoolDateFor(now)
	rows, err := r.db.QueryContext(ctx, `
		SELECT p.id, p.lottery_id, p.name, p.amount_usd::double precision, p.initial_stock,
		       COALESCE(s.remaining_stock, p.initial_stock) AS remaining_stock,
		       p.sort_order
		FROM gift_lottery_prizes p
		LEFT JOIN gift_lottery_prize_stock s
		       ON s.lottery_id = p.lottery_id AND s.prize_id = p.id AND s.pool_date = $2::date
		WHERE p.lottery_id = $1
		ORDER BY p.sort_order ASC, p.id ASC
	`, lottery.ID, poolDate)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()

	prizes := make([]service.GiftLotteryPrize, 0)
	totalInit := 0
	totalRem := 0
	for rows.Next() {
		var p service.GiftLotteryPrize
		if err := rows.Scan(&p.ID, &p.LotteryID, &p.Name, &p.AmountUSD, &p.InitialStock, &p.RemainingStock, &p.SortOrder); err != nil {
			return err
		}
		totalInit += p.InitialStock
		totalRem += p.RemainingStock
		prizes = append(prizes, p)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range prizes {
		if totalInit > 0 {
			prizes[i].InitialProbability = float64(prizes[i].InitialStock) / float64(totalInit)
		}
	}
	lottery.Prizes = prizes
	lottery.TotalInitialStock = totalInit
	lottery.TotalRemainingStock = totalRem
	return nil
}

func (r *giftLotteryRepository) ListAdminLotteries(ctx context.Context, status string, params pagination.PaginationParams, now time.Time) ([]service.GiftLotteryCampaign, *pagination.PaginationResult, error) {
	if r == nil || r.db == nil {
		return []service.GiftLotteryCampaign{}, &pagination.PaginationResult{}, nil
	}
	whereSQL := ""
	var args []any
	idx := 1
	if status != "" {
		whereSQL = fmt.Sprintf("WHERE status = $%d", idx)
		args = append(args, status)
		idx++
	}
	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM gift_lottery_campaigns "+whereSQL, args...).Scan(&total); err != nil {
		return nil, nil, err
	}
	page := params.Page
	if page < 1 {
		page = 1
	}
	pageSize := params.Limit()
	offset := params.Offset()
	args = append(args, pageSize, offset)

	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT %s
		FROM gift_lottery_campaigns
		%s
		ORDER BY CASE WHEN status = 'active' THEN 0 WHEN status = 'paused' THEN 1 WHEN status = 'draft' THEN 2 ELSE 3 END,
		         starts_at DESC, id DESC
		LIMIT $%d OFFSET $%d
	`, giftLotterySelectCols, whereSQL, idx, idx+1), args...)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.GiftLotteryCampaign, 0)
	for rows.Next() {
		c, err := scanGiftLottery(rows)
		if err != nil {
			return nil, nil, err
		}
		items = append(items, *c)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	for i := range items {
		if err := r.loadPrizesWithStock(ctx, &items[i], now); err != nil {
			return nil, nil, err
		}
	}
	return items, buildGiftPaginationResult(total, page, pageSize), nil
}

func (r *giftLotteryRepository) GetAdminLottery(ctx context.Context, id int64, now time.Time) (*service.GiftLotteryCampaign, error) {
	if r == nil || r.db == nil || id <= 0 {
		return nil, nil
	}
	c, err := scanGiftLottery(r.db.QueryRowContext(ctx, "SELECT "+giftLotterySelectCols+" FROM gift_lottery_campaigns WHERE id = $1", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := r.loadPrizesWithStock(ctx, c, now); err != nil {
		return nil, err
	}
	return c, nil
}

func (r *giftLotteryRepository) CreateLottery(ctx context.Context, c *service.GiftLotteryCampaign, operatorID int64, now time.Time) (*service.GiftLotteryCampaign, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var opPtr *int64
	if operatorID > 0 {
		opPtr = &operatorID
	}

	created, err := scanGiftLottery(tx.QueryRowContext(ctx, `
		INSERT INTO gift_lottery_campaigns (
			campaign_key, name, description, lottery_mode, status, starts_at, ends_at,
			draw_limit_mode, max_draws_per_period, pool_mode,
			task_type, task_threshold, chance_buffer_hours, validity_days, total_budget_usd,
			created_by, updated_by, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10,
			$11, $12, $13, $14, $15,
			$16, $16, $17, $17
		)
		RETURNING `+giftLotterySelectCols,
		c.CampaignKey, c.Name, c.Description, c.LotteryMode, c.Status, c.StartsAt, c.EndsAt,
		c.DrawLimitMode, c.MaxDrawsPerPeriod, c.PoolMode,
		c.TaskType, c.TaskThreshold, c.ChanceBufferHours, c.ValidityDays, c.TotalBudgetUSD,
		opPtr, now,
	))
	if err != nil {
		return nil, mapGiftLotteryPQErr(err)
	}

	poolDate := created.PoolDateFor(now)
	for _, p := range c.Prizes {
		var prizeID int64
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO gift_lottery_prizes (lottery_id, name, amount_usd, initial_stock, sort_order, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $6)
			RETURNING id
		`, created.ID, p.Name, p.AmountUSD, p.InitialStock, p.SortOrder, now).Scan(&prizeID); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO gift_lottery_prize_stock (lottery_id, prize_id, pool_date, initial_stock, remaining_stock, updated_at)
			VALUES ($1, $2, $3::date, $4, $4, $5)
			ON CONFLICT (lottery_id, prize_id, pool_date) DO NOTHING
		`, created.ID, prizeID, poolDate, p.InitialStock, now); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetAdminLottery(ctx, created.ID, now)
}

func (r *giftLotteryRepository) UpdateLottery(ctx context.Context, c *service.GiftLotteryCampaign, replacePrizes bool, operatorID int64, now time.Time) (*service.GiftLotteryCampaign, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var opPtr *int64
	if operatorID > 0 {
		opPtr = &operatorID
	}

	updated, err := scanGiftLottery(tx.QueryRowContext(ctx, `
		UPDATE gift_lottery_campaigns
		SET name = $2,
		    description = $3,
		    lottery_mode = $4,
		    starts_at = $5,
		    ends_at = $6,
		    draw_limit_mode = $7,
		    max_draws_per_period = $8,
		    pool_mode = $9,
		    task_type = $10,
		    task_threshold = $11,
		    chance_buffer_hours = $12,
		    validity_days = $13,
		    total_budget_usd = $14,
		    updated_by = $15,
		    updated_at = $16
		WHERE id = $1
		RETURNING `+giftLotterySelectCols,
		c.ID, c.Name, c.Description, c.LotteryMode, c.StartsAt, c.EndsAt,
		c.DrawLimitMode, c.MaxDrawsPerPeriod, c.PoolMode,
		c.TaskType, c.TaskThreshold, c.ChanceBufferHours, c.ValidityDays, c.TotalBudgetUSD,
		opPtr, now,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrGiftLotteryNotFound
	}
	if err != nil {
		return nil, mapGiftLotteryPQErr(err)
	}

	if replacePrizes {
		if _, err := tx.ExecContext(ctx, `DELETE FROM gift_lottery_prizes WHERE lottery_id = $1`, updated.ID); err != nil {
			return nil, err
		}
		poolDate := updated.PoolDateFor(now)
		for _, p := range c.Prizes {
			var prizeID int64
			if err := tx.QueryRowContext(ctx, `
				INSERT INTO gift_lottery_prizes (lottery_id, name, amount_usd, initial_stock, sort_order, created_at, updated_at)
				VALUES ($1, $2, $3, $4, $5, $6, $6)
				RETURNING id
			`, updated.ID, p.Name, p.AmountUSD, p.InitialStock, p.SortOrder, now).Scan(&prizeID); err != nil {
				return nil, err
			}
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO gift_lottery_prize_stock (lottery_id, prize_id, pool_date, initial_stock, remaining_stock, updated_at)
				VALUES ($1, $2, $3::date, $4, $4, $5)
				ON CONFLICT (lottery_id, prize_id, pool_date) DO NOTHING
			`, updated.ID, prizeID, poolDate, p.InitialStock, now); err != nil {
				return nil, err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetAdminLottery(ctx, updated.ID, now)
}

func (r *giftLotteryRepository) SetLotteryStatus(ctx context.Context, id int64, status string, operatorID int64, now time.Time) (*service.GiftLotteryCampaign, error) {
	var opPtr *int64
	if operatorID > 0 {
		opPtr = &operatorID
	}
	c, err := scanGiftLottery(r.db.QueryRowContext(ctx, `
		UPDATE gift_lottery_campaigns
		SET status = $2, updated_by = $3, updated_at = $4
		WHERE id = $1
		RETURNING `+giftLotterySelectCols,
		id, status, opPtr, now,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrGiftLotteryNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := r.loadPrizesWithStock(ctx, c, now); err != nil {
		return nil, err
	}
	return c, nil
}

func (r *giftLotteryRepository) ListDraws(ctx context.Context, lotteryID *int64, userID *int64, params pagination.PaginationParams) ([]service.GiftLotteryDrawRecord, *pagination.PaginationResult, error) {
	if r == nil || r.db == nil {
		return []service.GiftLotteryDrawRecord{}, &pagination.PaginationResult{}, nil
	}
	var where []string
	var args []any
	idx := 1
	if lotteryID != nil && *lotteryID > 0 {
		where = append(where, fmt.Sprintf("d.lottery_id = $%d", idx))
		args = append(args, *lotteryID)
		idx++
	}
	if userID != nil && *userID > 0 {
		where = append(where, fmt.Sprintf("d.user_id = $%d", idx))
		args = append(args, *userID)
		idx++
	}
	whereSQL := ""
	if len(where) > 0 {
		whereSQL = "WHERE " + joinAND(where)
	}
	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM gift_lottery_draws d "+whereSQL, args...).Scan(&total); err != nil {
		return nil, nil, err
	}
	page := params.Page
	if page < 1 {
		page = 1
	}
	pageSize := params.Limit()
	offset := params.Offset()
	args = append(args, pageSize, offset)

	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT d.id, d.lottery_id, COALESCE(c.name, ''), d.user_id, COALESCE(u.email, ''),
		       to_char(d.period_date, 'YYYY-MM-DD'), to_char(d.pool_date, 'YYYY-MM-DD'),
		       d.prize_id, d.prize_name, d.amount_usd::double precision, d.won,
		       d.lot_id, d.chance_id, d.idempotency_key, d.created_at
		FROM gift_lottery_draws d
		LEFT JOIN gift_lottery_campaigns c ON c.id = d.lottery_id
		LEFT JOIN users u ON u.id = d.user_id
		%s
		ORDER BY d.created_at DESC, d.id DESC
		LIMIT $%d OFFSET $%d
	`, whereSQL, idx, idx+1), args...)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.GiftLotteryDrawRecord, 0)
	for rows.Next() {
		var (
			rec      service.GiftLotteryDrawRecord
			lotID    sql.NullInt64
			chanceID sql.NullInt64
		)
		if err := rows.Scan(
			&rec.ID, &rec.LotteryID, &rec.LotteryName, &rec.UserID, &rec.UserEmail,
			&rec.PeriodDate, &rec.PoolDate,
			&rec.PrizeID, &rec.PrizeName, &rec.AmountUSD, &rec.Won,
			&lotID, &chanceID, &rec.IdempotencyKey, &rec.CreatedAt,
		); err != nil {
			return nil, nil, err
		}
		if lotID.Valid {
			v := lotID.Int64
			rec.LotID = &v
		}
		if chanceID.Valid {
			v := chanceID.Int64
			rec.ChanceID = &v
		}
		items = append(items, rec)
	}
	return items, buildGiftPaginationResult(total, page, pageSize), rows.Err()
}

func joinAND(conds []string) string {
	out := ""
	for i, c := range conds {
		if i > 0 {
			out += " AND "
		}
		out += c
	}
	return out
}

// ---- User-Facing Queries & Atomic Transactions ----

func (r *giftLotteryRepository) HasActiveLottery(ctx context.Context, now time.Time) (bool, error) {
	if r == nil || r.db == nil {
		return false, nil
	}
	var exists bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM gift_lottery_campaigns
			WHERE status = 'active' AND starts_at <= $1 AND ends_at > $1
		)
	`, now).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func (r *giftLotteryRepository) ListVisibleLotteriesForUser(ctx context.Context, userID int64, now time.Time) ([]service.GiftLotteryCampaign, error) {
	if r == nil || r.db == nil {
		return []service.GiftLotteryCampaign{}, nil
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT `+giftLotterySelectCols+`
		FROM gift_lottery_campaigns c
		WHERE (c.status = 'active' AND c.starts_at <= $1 AND c.ends_at > $1)
		   OR EXISTS (
		       SELECT 1 FROM gift_lottery_chances ch
		       WHERE ch.lottery_id = c.id AND ch.user_id = $2
		         AND ch.status = 'available' AND ch.expires_at > $1
		   )
		ORDER BY c.starts_at DESC, c.id DESC
	`, now, userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.GiftLotteryCampaign, 0)
	for rows.Next() {
		c, err := scanGiftLottery(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range items {
		if err := r.loadPrizesWithStock(ctx, &items[i], now); err != nil {
			return nil, err
		}
	}
	return items, nil
}

func (r *giftLotteryRepository) GetUserLotteryCounters(ctx context.Context, lottery *service.GiftLotteryCampaign, userID int64, now time.Time) (drawsUsedInPeriod, availChances, claimedTotal int, err error) {
	periodDate := lottery.PeriodDateFor(now)
	if err = r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM gift_lottery_draws
		WHERE lottery_id = $1 AND user_id = $2 AND period_date = $3::date
	`, lottery.ID, userID, periodDate).Scan(&drawsUsedInPeriod); err != nil {
		return 0, 0, 0, err
	}
	if lottery.LotteryMode == service.GiftLotteryModeTaskThreshold {
		if err = r.db.QueryRowContext(ctx, `
			SELECT
				COUNT(*) FILTER (WHERE status = 'available' AND expires_at > $3),
				COUNT(*)
			FROM gift_lottery_chances
			WHERE lottery_id = $1 AND user_id = $2
		`, lottery.ID, userID, now).Scan(&availChances, &claimedTotal); err != nil {
			return 0, 0, 0, err
		}
	}
	return drawsUsedInPeriod, availChances, claimedTotal, nil
}

// EvaluateTaskProgress evaluates ONLY post-starts_at user activity (never backfills pre-campaign history).
// For recharge_spend: counts recharge-wallet actual deductions while strictly excluding refunded / refund-requested orders (PRD §4 & §7).
func (r *giftLotteryRepository) EvaluateTaskProgress(ctx context.Context, lottery *service.GiftLotteryCampaign, userID int64, now time.Time) (float64, error) {
	return evaluateLotteryTaskProgressQuery(ctx, r.db, lottery, userID, now)
}

func evaluateLotteryTaskProgressQuery(
	ctx context.Context,
	q interface {
		QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	},
	lottery *service.GiftLotteryCampaign,
	userID int64,
	now time.Time,
) (float64, error) {
	endBound := lottery.EndsAt
	if now.Before(endBound) {
		endBound = now
	}
	switch lottery.TaskType {
	case service.GiftLotteryTaskInviteActivated:
		// Only invited newcomers activated & invite-approved during the lottery window qualify (PRD §3 & §4).
		var cnt float64
		err := q.QueryRowContext(ctx, `
			SELECT COUNT(*)::double precision
			FROM gift_newcomer_activations
			WHERE inviter_user_id = $1
			  AND status = 'approved'
			  AND invite_reward_status = 'granted'
			  AND activated_at IS NOT NULL
			  AND activated_at >= $2
			  AND activated_at < $3
		`, userID, lottery.StartsAt, endBound).Scan(&cnt)
		return cnt, err

	case service.GiftLotteryTaskFirstAPICall:
		var cnt float64
		err := q.QueryRowContext(ctx, `
			SELECT COUNT(*)::double precision
			FROM usage_logs
			WHERE user_id = $1 AND created_at >= $2 AND created_at < $3
		`, userID, lottery.StartsAt, endBound).Scan(&cnt)
		return cnt, err

	case service.GiftLotteryTaskActiveDays:
		var days float64
		err := q.QueryRowContext(ctx, `
			SELECT COUNT(DISTINCT (created_at AT TIME ZONE 'Asia/Shanghai')::date)::double precision
			FROM usage_logs
			WHERE user_id = $1 AND created_at >= $2 AND created_at < $3
		`, userID, lottery.StartsAt, endBound).Scan(&days)
		return days, err

	case service.GiftLotteryTaskRechargeSpend:
		// Recharge-wallet actual spend minus any refunded / refund-requested orders in the window (PRD §4 & §7).
		var spend, refunded float64
		if err := q.QueryRowContext(ctx, `
			SELECT COALESCE(SUM(CASE WHEN gift_wallet_split_recorded THEN balance_deducted ELSE actual_cost END), 0)::double precision
			FROM usage_logs
			WHERE user_id = $1
			  AND billing_type = 0
			  AND created_at >= $2
			  AND created_at < $3
		`, userID, lottery.StartsAt, endBound).Scan(&spend); err != nil {
			return 0, err
		}
		if err := q.QueryRowContext(ctx, `
			SELECT COALESCE(SUM(amount), 0)::double precision
			FROM payment_orders
			WHERE user_id = $1
			  AND created_at >= $2
			  AND created_at < $3
			  AND (
			      status IN ('REFUND_REQUESTED', 'REFUNDING', 'REFUND_PENDING', 'PARTIALLY_REFUNDED', 'REFUNDED')
			      OR refund_requested_at IS NOT NULL
			      OR refund_amount > 0
			  )
		`, userID, lottery.StartsAt, endBound).Scan(&refunded); err != nil {
			return 0, err
		}
		net := spend - refunded
		if net < 0 {
			net = 0
		}
		return net, nil

	default:
		return 0, nil
	}
}

func ensureAndLockLotteryStockTx(ctx context.Context, tx *sql.Tx, lotteryID int64, poolDate string, now time.Time) ([]service.GiftLotteryPrize, error) {
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO gift_lottery_prize_stock (lottery_id, prize_id, pool_date, initial_stock, remaining_stock, updated_at)
		SELECT p.lottery_id, p.id, $2::date, p.initial_stock, p.initial_stock, $3
		FROM gift_lottery_prizes p
		WHERE p.lottery_id = $1
		ON CONFLICT (lottery_id, prize_id, pool_date) DO NOTHING
	`, lotteryID, poolDate, now); err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT p.id, p.lottery_id, p.name, p.amount_usd::double precision, p.initial_stock,
		       s.remaining_stock, p.sort_order
		FROM gift_lottery_prizes p
		JOIN gift_lottery_prize_stock s
		  ON s.lottery_id = p.lottery_id AND s.prize_id = p.id AND s.pool_date = $2::date
		WHERE p.lottery_id = $1
		ORDER BY p.id ASC
		FOR UPDATE OF s
	`, lotteryID, poolDate)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	prizes := make([]service.GiftLotteryPrize, 0)
	for rows.Next() {
		var p service.GiftLotteryPrize
		if err := rows.Scan(&p.ID, &p.LotteryID, &p.Name, &p.AmountUSD, &p.InitialStock, &p.RemainingStock, &p.SortOrder); err != nil {
			return nil, err
		}
		prizes = append(prizes, p)
	}
	return prizes, rows.Err()
}

func (r *giftLotteryRepository) ClaimTaskChanceAtomic(ctx context.Context, lotteryID, userID int64, now time.Time) (*service.GiftLotteryChance, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	lottery, err := scanGiftLottery(tx.QueryRowContext(ctx, "SELECT "+giftLotterySelectCols+" FROM gift_lottery_campaigns WHERE id = $1 FOR UPDATE", lotteryID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrGiftLotteryNotFound
	}
	if err != nil {
		return nil, err
	}
	if lottery.LotteryMode != service.GiftLotteryModeTaskThreshold {
		return nil, service.ErrGiftLotteryInvalidConfig
	}
	if lottery.Status != service.GiftCampaignStatusActive || now.Before(lottery.StartsAt) || !now.Before(lottery.EndsAt) {
		return nil, service.ErrGiftLotteryNotActive
	}

	// Expire any stale chances first so reserved_chances is accurate.
	if res, expErr := tx.ExecContext(ctx, `
		UPDATE gift_lottery_chances
		SET status = 'expired'
		WHERE lottery_id = $1 AND status = 'available' AND expires_at <= $2
	`, lotteryID, now); expErr == nil {
		if n, _ := res.RowsAffected(); n > 0 {
			_, _ = tx.ExecContext(ctx, `
				UPDATE gift_lottery_campaigns
				SET reserved_chances = GREATEST(0, reserved_chances - $2), updated_at = $3
				WHERE id = $1
			`, lotteryID, n, now)
			lottery.ReservedChances = max(0, lottery.ReservedChances-int(n))
		}
	}

	var claimedCount int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM gift_lottery_chances WHERE lottery_id = $1 AND user_id = $2
	`, lotteryID, userID).Scan(&claimedCount); err != nil {
		return nil, err
	}
	if claimedCount >= lottery.MaxDrawsPerPeriod {
		return nil, service.ErrGiftLotteryChanceLimitReached
	}

	progress, err := evaluateLotteryTaskProgressQuery(ctx, tx, lottery, userID, now)
	if err != nil {
		return nil, err
	}
	if progress < lottery.TaskThreshold {
		return nil, service.ErrGiftLotteryTaskNotMet
	}

	// Lock stock and ensure unreserved remaining inventory > 0 (stops issuing new chances when exhausted while honoring promised ones).
	prizes, err := ensureAndLockLotteryStockTx(ctx, tx, lottery.ID, lottery.PoolDateFor(now), now)
	if err != nil {
		return nil, err
	}
	totalRem := 0
	for _, p := range prizes {
		totalRem += p.RemainingStock
	}
	if totalRem <= lottery.ReservedChances {
		return nil, service.ErrGiftLotteryOutOfStock
	}

	sourceKey := fmt.Sprintf("task:%d", claimedCount+1)
	expiresAt := lottery.EndsAt.Add(time.Duration(lottery.ChanceBufferHours) * time.Hour)
	var ch service.GiftLotteryChance
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO gift_lottery_chances (lottery_id, user_id, source_key, status, expires_at, created_at)
		VALUES ($1, $2, $3, 'available', $4, $5)
		RETURNING id, lottery_id, user_id, source_key, status, expires_at, created_at
	`, lottery.ID, userID, sourceKey, expiresAt, now).Scan(
		&ch.ID, &ch.LotteryID, &ch.UserID, &ch.SourceKey, &ch.Status, &ch.ExpiresAt, &ch.CreatedAt,
	); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE gift_lottery_campaigns
		SET reserved_chances = reserved_chances + 1, updated_at = $2
		WHERE id = $1
	`, lottery.ID, now); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &ch, nil
}

func (r *giftLotteryRepository) GetDrawByIdempotencyKey(ctx context.Context, lotteryID, userID int64, key string) (*service.GiftLotteryDrawRecord, error) {
	if r == nil || r.db == nil {
		return nil, nil
	}
	return scanSingleDrawByKey(ctx, r.db, lotteryID, userID, key)
}

func scanSingleDrawByKey(
	ctx context.Context,
	q interface {
		QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	},
	lotteryID, userID int64,
	key string,
) (*service.GiftLotteryDrawRecord, error) {
	var (
		rec      service.GiftLotteryDrawRecord
		lotID    sql.NullInt64
		chanceID sql.NullInt64
	)
	err := q.QueryRowContext(ctx, `
		SELECT d.id, d.lottery_id, COALESCE(c.name, ''), d.user_id,
		       to_char(d.period_date, 'YYYY-MM-DD'), to_char(d.pool_date, 'YYYY-MM-DD'),
		       d.prize_id, d.prize_name, d.amount_usd::double precision, d.won,
		       d.lot_id, d.chance_id, d.idempotency_key, d.created_at
		FROM gift_lottery_draws d
		LEFT JOIN gift_lottery_campaigns c ON c.id = d.lottery_id
		WHERE d.lottery_id = $1 AND d.user_id = $2 AND d.idempotency_key = $3
	`, lotteryID, userID, key).Scan(
		&rec.ID, &rec.LotteryID, &rec.LotteryName, &rec.UserID,
		&rec.PeriodDate, &rec.PoolDate,
		&rec.PrizeID, &rec.PrizeName, &rec.AmountUSD, &rec.Won,
		&lotID, &chanceID, &rec.IdempotencyKey, &rec.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if lotID.Valid {
		v := lotID.Int64
		rec.LotID = &v
	}
	if chanceID.Valid {
		v := chanceID.Int64
		rec.ChanceID = &v
	}
	return &rec, nil
}

// ExecuteDrawAtomic performs eligibility check, chance/limit consumption, weighted finite stock decrement,
// draw persistence, and idempotent gift wallet credit inside ONE atomic PostgreSQL transaction.
func (r *giftLotteryRepository) ExecuteDrawAtomic(ctx context.Context, params service.GiftLotteryDrawParams) (*service.GiftLotteryDrawRecord, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	// 1. Lock campaign row FIRST to serialize all stock / budget / chance mutations deterministically.
	lottery, err := scanGiftLottery(tx.QueryRowContext(ctx, "SELECT "+giftLotterySelectCols+" FROM gift_lottery_campaigns WHERE id = $1 FOR UPDATE", params.LotteryID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrGiftLotteryNotFound
	}
	if err != nil {
		return nil, err
	}

	// 2. Re-check idempotency inside the lock (concurrent duplicate retry returns original result).
	if existing, err := scanSingleDrawByKey(ctx, tx, params.LotteryID, params.UserID, params.IdempotencyKey); err == nil && existing != nil {
		existing.Replayed = true
		_ = tx.Commit()
		return existing, nil
	}

	periodDate := lottery.PeriodDateFor(params.Now)
	poolDate := lottery.PoolDateFor(params.Now)
	var chanceID *int64

	// 3. Enforce mode eligibility & draw count / promised chance consumption.
	if lottery.LotteryMode == service.GiftLotteryModeTaskThreshold {
		var cid int64
		err := tx.QueryRowContext(ctx, `
			SELECT id FROM gift_lottery_chances
			WHERE lottery_id = $1 AND user_id = $2
			  AND status = 'available' AND expires_at > $3
			ORDER BY expires_at ASC, id ASC
			LIMIT 1
			FOR UPDATE
		`, lottery.ID, params.UserID, params.Now).Scan(&cid)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrGiftLotteryNoAvailableChance
		}
		if err != nil {
			return nil, err
		}
		chanceID = &cid
	} else {
		if lottery.Status != service.GiftCampaignStatusActive || params.Now.Before(lottery.StartsAt) || !params.Now.Before(lottery.EndsAt) {
			return nil, service.ErrGiftLotteryNotActive
		}
		var usedInPeriod int
		if err := tx.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM gift_lottery_draws
			WHERE lottery_id = $1 AND user_id = $2 AND period_date = $3::date
		`, lottery.ID, params.UserID, periodDate).Scan(&usedInPeriod); err != nil {
			return nil, err
		}
		if usedInPeriod >= lottery.MaxDrawsPerPeriod {
			return nil, service.ErrGiftLotteryDrawLimitReached
		}
	}

	// 4. Lock finite pool stock rows deterministically.
	prizes, err := ensureAndLockLotteryStockTx(ctx, tx, lottery.ID, poolDate, params.Now)
	if err != nil {
		return nil, err
	}

	// Filter positive stocks respecting optional total_budget_usd cap.
	eligibleStocks := make([]int, len(prizes))
	hasRawStock := false
	hasBudgetEligible := false
	grantedDec := decimal.NewFromFloat(lottery.GrantedTotalUSD)
	for i, p := range prizes {
		if p.RemainingStock <= 0 {
			continue
		}
		hasRawStock = true
		if lottery.TotalBudgetUSD != nil && *lottery.TotalBudgetUSD > 0 && p.AmountUSD > 0 {
			need := grantedDec.Add(decimal.NewFromFloat(p.AmountUSD))
			if need.GreaterThan(decimal.NewFromFloat(*lottery.TotalBudgetUSD)) {
				continue
			}
		}
		eligibleStocks[i] = p.RemainingStock
		hasBudgetEligible = true
	}
	if !hasRawStock {
		return nil, service.ErrGiftLotteryOutOfStock
	}
	if !hasBudgetEligible {
		return nil, service.ErrGiftLotteryBudgetExhausted
	}

	// 5. Weighted draw & atomic stock decrement (last prize cannot oversubscribe).
	pickedIdx, err := service.SelectWeightedLotteryPrizeIndex(eligibleStocks, params.RandInt)
	if err != nil {
		return nil, err
	}
	picked := prizes[pickedIdx]

	res, err := tx.ExecContext(ctx, `
		UPDATE gift_lottery_prize_stock
		SET remaining_stock = remaining_stock - 1, updated_at = $4
		WHERE lottery_id = $1 AND prize_id = $2 AND pool_date = $3::date AND remaining_stock > 0
	`, lottery.ID, picked.ID, poolDate, params.Now)
	if err != nil {
		return nil, err
	}
	if rowsAff, _ := res.RowsAffected(); rowsAff == 0 {
		return nil, service.ErrGiftLotteryOutOfStock
	}

	won := picked.AmountUSD > 0
	if won && !params.GrantEnabled {
		return nil, service.ErrGiftWalletGrantDisabled
	}

	// 6. Insert draw record (unique index enforces captcha fingerprint anti-replay & idempotency).
	var drawID int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO gift_lottery_draws (
			lottery_id, user_id, period_date, pool_date,
			prize_id, prize_name, amount_usd, won,
			chance_id, idempotency_key, captcha_fingerprint, created_at
		) VALUES ($1, $2, $3::date, $4::date, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id
	`, lottery.ID, params.UserID, periodDate, poolDate,
		picked.ID, picked.Name, picked.AmountUSD, won,
		chanceID, params.IdempotencyKey, params.CaptchaFingerprint, params.Now).Scan(&drawID)
	if err != nil {
		return nil, mapGiftLotteryPQErr(err)
	}

	// 7. Consume reserved task chance if applicable.
	if chanceID != nil {
		if _, err := tx.ExecContext(ctx, `
			UPDATE gift_lottery_chances
			SET status = 'used', used_at = $2, draw_id = $3
			WHERE id = $1
		`, *chanceID, params.Now, drawID); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE gift_lottery_campaigns
			SET reserved_chances = GREATEST(0, reserved_chances - 1), updated_at = $2
			WHERE id = $1
		`, lottery.ID, params.Now); err != nil {
			return nil, err
		}
	}

	// 8. If won (amount_usd > 0), atomically credit idempotent lottery lot to gift wallet!
	var lotIDPtr *int64
	if won {
		amtDec := decimal.NewFromFloat(picked.AmountUSD).Round(service.UsageBillingMonetaryScale)
		expiresAt := computeLotExpiry(lottery.ValidityDays, params.Now)
		ref := fmt.Sprintf("lottery:draw:%d", drawID)
		lid, created, err := insertIdempotentGiftLotTx(
			ctx, tx, params.UserID, service.GiftSourceLottery, lottery.ID, ref,
			amtDec, expiresAt, fmt.Sprintf("抽奖活动「%s」中奖：%s", lottery.Name, picked.Name), nil, params.Now,
		)
		if err != nil {
			return nil, err
		}
		lotIDPtr = &lid
		if _, err := tx.ExecContext(ctx, `UPDATE gift_lottery_draws SET lot_id = $2 WHERE id = $1`, drawID, lid); err != nil {
			return nil, err
		}
		if created {
			amtF, _ := amtDec.Float64()
			if _, err := tx.ExecContext(ctx, `
				UPDATE gift_lottery_campaigns
				SET granted_total_usd = granted_total_usd + $2, updated_at = $3
				WHERE id = $1
			`, lottery.ID, amtF, params.Now); err != nil {
				return nil, err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &service.GiftLotteryDrawRecord{
		ID:             drawID,
		LotteryID:      lottery.ID,
		LotteryName:    lottery.Name,
		UserID:         params.UserID,
		PeriodDate:     periodDate,
		PoolDate:       poolDate,
		PrizeID:        picked.ID,
		PrizeName:      picked.Name,
		AmountUSD:      picked.AmountUSD,
		Won:            won,
		LotID:          lotIDPtr,
		ChanceID:       chanceID,
		IdempotencyKey: params.IdempotencyKey,
		Replayed:       false,
		CreatedAt:      params.Now,
	}, nil
}
