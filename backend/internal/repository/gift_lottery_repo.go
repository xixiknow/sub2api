package repository

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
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
	id, campaign_key, name, description, lottery_mode, draw_mode, status, starts_at, ends_at, settled_at,
	draw_limit_mode, max_draws_per_period, pool_mode,
	task_type, task_threshold::double precision, task_grant_mode, visual_style, audience_filter,
	chance_buffer_hours, validity_days,
	total_budget_usd::double precision, granted_total_usd::double precision, reserved_chances,
	created_by, updated_by, created_at, updated_at
`

type giftLotteryScanner interface {
	Scan(dest ...any) error
}

func scanGiftLottery(sc giftLotteryScanner) (*service.GiftLotteryCampaign, error) {
	var (
		c           service.GiftLotteryCampaign
		settledAt   sql.NullTime
		totalBudget sql.NullFloat64
		createdBy   sql.NullInt64
		updatedBy   sql.NullInt64
	)
	if err := sc.Scan(
		&c.ID, &c.CampaignKey, &c.Name, &c.Description, &c.LotteryMode, &c.DrawMode, &c.Status, &c.StartsAt, &c.EndsAt, &settledAt,
		&c.DrawLimitMode, &c.MaxDrawsPerPeriod, &c.PoolMode,
		&c.TaskType, &c.TaskThreshold, &c.TaskGrantMode, &c.VisualStyle, &c.AudienceFilter,
		&c.ChanceBufferHours, &c.ValidityDays,
		&totalBudget, &c.GrantedTotalUSD, &c.ReservedChances,
		&createdBy, &updatedBy, &c.CreatedAt, &c.UpdatedAt,
	); err != nil {
		return nil, err
	}
	if strings.TrimSpace(c.DrawMode) == "" {
		c.DrawMode = service.GiftLotteryDrawModeInstant
	}
	if settledAt.Valid {
		t := settledAt.Time
		c.SettledAt = &t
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
	case "uq_gift_lottery_draws_captcha_fp", "uq_gift_lottery_entries_captcha_fp":
		return service.ErrGiftLotteryCaptchaReplayed
	case "uq_gift_lottery_entries_user":
		return service.ErrGiftLotteryAlreadyEnrolled
	default:
		return err
	}
}

func marshalPrizeConfig(cfg service.GiftLotteryPrizeConfig) []byte {
	b, err := json.Marshal(cfg)
	if err != nil {
		return []byte("{}")
	}
	return b
}

func unmarshalPrizeConfig(raw []byte) service.GiftLotteryPrizeConfig {
	var cfg service.GiftLotteryPrizeConfig
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &cfg)
	}
	return cfg
}

func marshalFulfillmentPayload(p service.GiftLotteryFulfillmentPayload) []byte {
	b, err := json.Marshal(p)
	if err != nil {
		return []byte("{}")
	}
	return b
}

func unmarshalFulfillmentPayload(raw []byte) service.GiftLotteryFulfillmentPayload {
	var p service.GiftLotteryFulfillmentPayload
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &p)
	}
	return p
}

// generateLotteryRedeemCode generates a 27-char human-readable crypto-random code
// guaranteed to fit within redeem_codes.code VARCHAR(32).
func generateLotteryRedeemCode() (string, error) {
	b := make([]byte, 10)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	h := strings.ToUpper(hex.EncodeToString(b)) // 20 hex chars
	return fmt.Sprintf("LT-%s-%s-%s-%s-%s", h[0:4], h[4:8], h[8:12], h[12:16], h[16:20]), nil
}

func (r *giftLotteryRepository) loadPrizesWithStock(ctx context.Context, lottery *service.GiftLotteryCampaign, now time.Time) error {
	poolDate := lottery.PoolDateFor(now)
	rows, err := r.db.QueryContext(ctx, `
		SELECT p.id, p.lottery_id, p.name, p.prize_type, p.prize_config,
		       p.amount_usd::double precision, p.initial_stock,
		       COALESCE(s.remaining_stock, p.initial_stock) AS remaining_stock,
		       p.sort_order,
		       COALESCE(ic.avail_count, 0) AS available_pool_items
		FROM gift_lottery_prizes p
		LEFT JOIN gift_lottery_prize_stock s
		       ON s.lottery_id = p.lottery_id AND s.prize_id = p.id AND s.pool_date = $2::date
		LEFT JOIN (
		       SELECT prize_id, COUNT(*) AS avail_count
		       FROM gift_lottery_prize_items
		       WHERE lottery_id = $1 AND status = 'available'
		       GROUP BY prize_id
		) ic ON ic.prize_id = p.id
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
		var (
			p      service.GiftLotteryPrize
			rawCfg []byte
		)
		if err := rows.Scan(
			&p.ID, &p.LotteryID, &p.Name, &p.PrizeType, &rawCfg,
			&p.AmountUSD, &p.InitialStock, &p.RemainingStock, &p.SortOrder, &p.AvailablePoolItems,
		); err != nil {
			return err
		}
		p.PrizeConfig = unmarshalPrizeConfig(rawCfg)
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

func (r *giftLotteryRepository) loadPendingFulfillmentCounts(ctx context.Context, items []service.GiftLotteryCampaign) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.ID)
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT lottery_id, COUNT(*)
		FROM gift_lottery_draws
		WHERE lottery_id = ANY($1) AND fulfillment_status = 'pending'
		GROUP BY lottery_id
	`, pq.Array(ids))
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()

	counts := make(map[int64]int, len(items))
	for rows.Next() {
		var lid int64
		var cnt int
		if err := rows.Scan(&lid, &cnt); err != nil {
			return err
		}
		counts[lid] = cnt
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range items {
		items[i].PendingFulfillments = counts[items[i].ID]
	}
	return nil
}

func (r *giftLotteryRepository) loadEntryCounts(ctx context.Context, items []service.GiftLotteryCampaign) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.ID)
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT lottery_id,
		       COUNT(*) AS total_entries,
		       COUNT(*) FILTER (WHERE status = 'won') AS winner_count
		FROM gift_lottery_entries
		WHERE lottery_id = ANY($1)
		GROUP BY lottery_id
	`, pq.Array(ids))
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()

	type pair struct{ total, won int }
	counts := make(map[int64]pair, len(items))
	for rows.Next() {
		var lid int64
		var p pair
		if err := rows.Scan(&lid, &p.total, &p.won); err != nil {
			return err
		}
		counts[lid] = p
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range items {
		p := counts[items[i].ID]
		items[i].EntryCount = p.total
		items[i].WinnerCount = p.won
	}
	return nil
}

func (r *giftLotteryRepository) ExpireEndedInstantLotteries(ctx context.Context, now time.Time) (int64, error) {
	if r == nil || r.db == nil {
		return 0, nil
	}
	res, err := r.db.ExecContext(ctx, `
		UPDATE gift_lottery_campaigns
		SET status = 'ended', updated_at = $1
		WHERE draw_mode = 'instant'
		  AND status IN ('active', 'paused')
		  AND ends_at <= $1
	`, now)
	if err != nil {
		return 0, err
	}
	endedCount, _ := res.RowsAffected()

	// Expire stale task-threshold chances and keep reserved_chances synced.
	_, _ = r.db.ExecContext(ctx, `
		WITH expired AS (
			UPDATE gift_lottery_chances
			SET status = 'expired'
			WHERE status = 'available' AND expires_at <= $1
			RETURNING lottery_id
		), counts AS (
			SELECT lottery_id, COUNT(*) AS cnt FROM expired GROUP BY lottery_id
		)
		UPDATE gift_lottery_campaigns c
		SET reserved_chances = GREATEST(0, c.reserved_chances - counts.cnt),
		    updated_at = $1
		FROM counts
		WHERE c.id = counts.lottery_id
	`, now)
	return endedCount, nil
}

func (r *giftLotteryRepository) ListDueScheduledLotteryIDs(ctx context.Context, now time.Time) ([]int64, error) {
	if r == nil || r.db == nil {
		return nil, nil
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id
		FROM gift_lottery_campaigns
		WHERE draw_mode = 'scheduled'
		  AND status = 'active'
		  AND settled_at IS NULL
		  AND ends_at <= $1
		ORDER BY ends_at ASC, id ASC
	`, now)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	ids := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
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
	if err := r.loadPendingFulfillmentCounts(ctx, items); err != nil {
		return nil, nil, err
	}
	if err := r.loadEntryCounts(ctx, items); err != nil {
		return nil, nil, err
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
	var pending int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM gift_lottery_draws WHERE lottery_id = $1 AND fulfillment_status = 'pending'`, c.ID).Scan(&pending); err == nil {
		c.PendingFulfillments = pending
	}
	var entryCnt, winCnt int
	if err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*), COUNT(*) FILTER (WHERE status = 'won')
		FROM gift_lottery_entries WHERE lottery_id = $1
	`, c.ID).Scan(&entryCnt, &winCnt); err == nil {
		c.EntryCount = entryCnt
		c.WinnerCount = winCnt
	}
	return c, nil
}

func insertPrizeItemsTx(ctx context.Context, tx *sql.Tx, lotteryID, prizeID int64, items []service.GiftLotteryPrizeItemInput, opPtr *int64, now time.Time) (int, error) {
	inserted := 0
	for _, it := range items {
		payload := strings.TrimSpace(it.ItemPayload)
		if payload == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO gift_lottery_prize_items (lottery_id, prize_id, item_label, item_payload, status, created_by, created_at, updated_at)
			VALUES ($1, $2, $3, $4, 'available', $5, $6, $6)
		`, lotteryID, prizeID, strings.TrimSpace(it.ItemLabel), payload, opPtr, now); err != nil {
			return inserted, err
		}
		inserted++
	}
	return inserted, nil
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
			campaign_key, name, description, lottery_mode, draw_mode, status, starts_at, ends_at,
			draw_limit_mode, max_draws_per_period, pool_mode,
			task_type, task_threshold, task_grant_mode, visual_style, audience_filter,
			chance_buffer_hours, validity_days, total_budget_usd,
			created_by, updated_by, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8,
			$9, $10, $11,
			$12, $13, $14, $15, $16,
			$17, $18, $19,
			$20, $20, $21, $21
		)
		RETURNING `+giftLotterySelectCols,
		c.CampaignKey, c.Name, c.Description, c.LotteryMode, c.DrawMode, c.Status, c.StartsAt, c.EndsAt,
		c.DrawLimitMode, c.MaxDrawsPerPeriod, c.PoolMode,
		c.TaskType, c.TaskThreshold, c.TaskGrantMode, c.VisualStyle, c.AudienceFilter,
		c.ChanceBufferHours, c.ValidityDays, c.TotalBudgetUSD,
		opPtr, now,
	))
	if err != nil {
		return nil, mapGiftLotteryPQErr(err)
	}

	poolDate := created.PoolDateFor(now)
	for _, p := range c.Prizes {
		var prizeID int64
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO gift_lottery_prizes (lottery_id, name, prize_type, prize_config, amount_usd, initial_stock, sort_order, created_at, updated_at)
			VALUES ($1, $2, $3, $4::jsonb, $5, $6, $7, $8, $8)
			RETURNING id
		`, created.ID, p.Name, p.PrizeType, string(marshalPrizeConfig(p.PrizeConfig)), p.AmountUSD, p.InitialStock, p.SortOrder, now).Scan(&prizeID); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO gift_lottery_prize_stock (lottery_id, prize_id, pool_date, initial_stock, remaining_stock, updated_at)
			VALUES ($1, $2, $3::date, $4, $4, $5)
			ON CONFLICT (lottery_id, prize_id, pool_date) DO NOTHING
		`, created.ID, prizeID, poolDate, p.InitialStock, now); err != nil {
			return nil, err
		}
		if p.UsesItemPool() && len(p.InitialItems) > 0 {
			if _, err := insertPrizeItemsTx(ctx, tx, created.ID, prizeID, p.InitialItems, opPtr, now); err != nil {
				return nil, err
			}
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
		    draw_mode = $5,
		    starts_at = $6,
		    ends_at = $7,
		    draw_limit_mode = $8,
		    max_draws_per_period = $9,
		    pool_mode = $10,
		    task_type = $11,
		    task_threshold = $12,
		    task_grant_mode = $13,
		    visual_style = $14,
		    audience_filter = $15,
		    chance_buffer_hours = $16,
		    validity_days = $17,
		    total_budget_usd = $18,
		    updated_by = $19,
		    updated_at = $20
		WHERE id = $1
		RETURNING `+giftLotterySelectCols,
		c.ID, c.Name, c.Description, c.LotteryMode, c.DrawMode, c.StartsAt, c.EndsAt,
		c.DrawLimitMode, c.MaxDrawsPerPeriod, c.PoolMode,
		c.TaskType, c.TaskThreshold, c.TaskGrantMode, c.VisualStyle, c.AudienceFilter,
		c.ChanceBufferHours, c.ValidityDays, c.TotalBudgetUSD,
		opPtr, now,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrGiftLotteryNotFound
	}
	if err != nil {
		return nil, mapGiftLotteryPQErr(err)
	}

	if replacePrizes {
		// Preserve existing prize IDs (and their imported prize_items!) when editing a draft lottery.
		existingRows, err := tx.QueryContext(ctx, `SELECT id FROM gift_lottery_prizes WHERE lottery_id = $1`, updated.ID)
		if err != nil {
			return nil, err
		}
		existingSet := make(map[int64]struct{})
		for existingRows.Next() {
			var pid int64
			if err := existingRows.Scan(&pid); err != nil {
				_ = existingRows.Close()
				return nil, err
			}
			existingSet[pid] = struct{}{}
		}
		_ = existingRows.Close()
		if err := existingRows.Err(); err != nil {
			return nil, err
		}

		keepIDs := make(map[int64]struct{})
		poolDate := updated.PoolDateFor(now)

		for _, p := range c.Prizes {
			cfgJSON := string(marshalPrizeConfig(p.PrizeConfig))
			if p.ID > 0 {
				if _, ok := existingSet[p.ID]; ok {
					keepIDs[p.ID] = struct{}{}
					if _, err := tx.ExecContext(ctx, `
						UPDATE gift_lottery_prizes
						SET name = $3, prize_type = $4, prize_config = $5::jsonb,
						    amount_usd = $6, initial_stock = $7, sort_order = $8, updated_at = $9
						WHERE id = $1 AND lottery_id = $2
					`, p.ID, updated.ID, p.Name, p.PrizeType, cfgJSON, p.AmountUSD, p.InitialStock, p.SortOrder, now); err != nil {
						return nil, err
					}
					if _, err := tx.ExecContext(ctx, `
						INSERT INTO gift_lottery_prize_stock (lottery_id, prize_id, pool_date, initial_stock, remaining_stock, updated_at)
						VALUES ($1, $2, $3::date, $4, $4, $5)
						ON CONFLICT (lottery_id, prize_id, pool_date)
						DO UPDATE SET initial_stock = EXCLUDED.initial_stock, remaining_stock = EXCLUDED.remaining_stock, updated_at = EXCLUDED.updated_at
					`, updated.ID, p.ID, poolDate, p.InitialStock, now); err != nil {
						return nil, err
					}
					if p.UsesItemPool() && len(p.InitialItems) > 0 {
						if _, err := insertPrizeItemsTx(ctx, tx, updated.ID, p.ID, p.InitialItems, opPtr, now); err != nil {
							return nil, err
						}
					}
					continue
				}
			}

			var prizeID int64
			if err := tx.QueryRowContext(ctx, `
				INSERT INTO gift_lottery_prizes (lottery_id, name, prize_type, prize_config, amount_usd, initial_stock, sort_order, created_at, updated_at)
				VALUES ($1, $2, $3, $4::jsonb, $5, $6, $7, $8, $8)
				RETURNING id
			`, updated.ID, p.Name, p.PrizeType, cfgJSON, p.AmountUSD, p.InitialStock, p.SortOrder, now).Scan(&prizeID); err != nil {
				return nil, err
			}
			keepIDs[prizeID] = struct{}{}
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO gift_lottery_prize_stock (lottery_id, prize_id, pool_date, initial_stock, remaining_stock, updated_at)
				VALUES ($1, $2, $3::date, $4, $4, $5)
				ON CONFLICT (lottery_id, prize_id, pool_date) DO NOTHING
			`, updated.ID, prizeID, poolDate, p.InitialStock, now); err != nil {
				return nil, err
			}
			if p.UsesItemPool() && len(p.InitialItems) > 0 {
				if _, err := insertPrizeItemsTx(ctx, tx, updated.ID, prizeID, p.InitialItems, opPtr, now); err != nil {
					return nil, err
				}
			}
		}

		// Delete removed draft prizes.
		for oldID := range existingSet {
			if _, kept := keepIDs[oldID]; !kept {
				if _, err := tx.ExecContext(ctx, `DELETE FROM gift_lottery_prizes WHERE id = $1 AND lottery_id = $2`, oldID, updated.ID); err != nil {
					return nil, err
				}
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

func restockPrizeInTx(ctx context.Context, tx *sql.Tx, lottery *service.GiftLotteryCampaign, prizeID int64, delta int, now time.Time) error {
	if delta <= 0 {
		return nil
	}
	poolDate := lottery.PoolDateFor(now)
	// Ensure stock row exists BEFORE incrementing initial_stock on gift_lottery_prizes to avoid double-adding.
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO gift_lottery_prize_stock (lottery_id, prize_id, pool_date, initial_stock, remaining_stock, updated_at)
		SELECT p.lottery_id, p.id, $3::date, p.initial_stock, p.initial_stock, $4
		FROM gift_lottery_prizes p
		WHERE p.lottery_id = $1 AND p.id = $2
		ON CONFLICT (lottery_id, prize_id, pool_date) DO NOTHING
	`, lottery.ID, prizeID, poolDate, now); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `
		UPDATE gift_lottery_prizes
		SET initial_stock = initial_stock + $3, updated_at = $4
		WHERE lottery_id = $1 AND id = $2
	`, lottery.ID, prizeID, delta, now)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return service.ErrGiftLotteryPrizeNotFound
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE gift_lottery_prize_stock
		SET initial_stock = initial_stock + $4,
		    remaining_stock = remaining_stock + $4,
		    updated_at = $5
		WHERE lottery_id = $1 AND prize_id = $2 AND pool_date = $3::date
	`, lottery.ID, prizeID, poolDate, delta, now); err != nil {
		return err
	}
	return nil
}

func (r *giftLotteryRepository) RestockPrize(ctx context.Context, lotteryID, prizeID int64, delta int, operatorID int64, now time.Time) (*service.GiftLotteryCampaign, error) {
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
	if lottery.Status == service.GiftCampaignStatusEnded {
		return nil, service.ErrGiftLotteryRestockEnded
	}
	if err := restockPrizeInTx(ctx, tx, lottery, prizeID, delta, now); err != nil {
		return nil, err
	}
	var opPtr *int64
	if operatorID > 0 {
		opPtr = &operatorID
	}
	if _, err := tx.ExecContext(ctx, `UPDATE gift_lottery_campaigns SET updated_by = $2, updated_at = $3 WHERE id = $1`, lotteryID, opPtr, now); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetAdminLottery(ctx, lotteryID, now)
}

func (r *giftLotteryRepository) ListPrizeItems(ctx context.Context, lotteryID, prizeID int64, status string, params pagination.PaginationParams) ([]service.GiftLotteryPrizeItem, *pagination.PaginationResult, error) {
	if r == nil || r.db == nil {
		return []service.GiftLotteryPrizeItem{}, &pagination.PaginationResult{}, nil
	}
	where := []string{"i.lottery_id = $1", "i.prize_id = $2"}
	args := []any{lotteryID, prizeID}
	idx := 3
	if status != "" {
		where = append(where, fmt.Sprintf("i.status = $%d", idx))
		args = append(args, status)
		idx++
	}
	whereSQL := "WHERE " + joinAND(where)

	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM gift_lottery_prize_items i "+whereSQL, args...).Scan(&total); err != nil {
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
		SELECT i.id, i.lottery_id, i.prize_id, i.item_label, i.item_payload, i.status,
		       i.assigned_user_id, COALESCE(u.email, ''), i.draw_id, i.assigned_at,
		       i.created_by, i.created_at, i.updated_at
		FROM gift_lottery_prize_items i
		LEFT JOIN users u ON u.id = i.assigned_user_id
		%s
		ORDER BY CASE WHEN i.status = 'available' THEN 0 WHEN i.status = 'assigned' THEN 1 ELSE 2 END,
		         i.id ASC
		LIMIT $%d OFFSET $%d
	`, whereSQL, idx, idx+1), args...)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.GiftLotteryPrizeItem, 0)
	for rows.Next() {
		var (
			it         service.GiftLotteryPrizeItem
			assignedBy sql.NullInt64
			drawID     sql.NullInt64
			assignedAt sql.NullTime
			createdBy  sql.NullInt64
		)
		if err := rows.Scan(
			&it.ID, &it.LotteryID, &it.PrizeID, &it.ItemLabel, &it.ItemPayload, &it.Status,
			&assignedBy, &it.AssignedUserEmail, &drawID, &assignedAt,
			&createdBy, &it.CreatedAt, &it.UpdatedAt,
		); err != nil {
			return nil, nil, err
		}
		if assignedBy.Valid {
			v := assignedBy.Int64
			it.AssignedUserID = &v
		}
		if drawID.Valid {
			v := drawID.Int64
			it.DrawID = &v
		}
		if assignedAt.Valid {
			v := assignedAt.Time
			it.AssignedAt = &v
		}
		if createdBy.Valid {
			v := createdBy.Int64
			it.CreatedBy = &v
		}
		items = append(items, it)
	}
	return items, buildGiftPaginationResult(total, page, pageSize), rows.Err()
}

func (r *giftLotteryRepository) ImportPrizeItems(ctx context.Context, lotteryID, prizeID int64, items []service.GiftLotteryPrizeItemInput, syncStock bool, operatorID int64, now time.Time) (*service.GiftLotteryImportItemsResult, error) {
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

	var (
		prize  service.GiftLotteryPrize
		rawCfg []byte
	)
	err = tx.QueryRowContext(ctx, `
		SELECT id, lottery_id, name, prize_type, prize_config, amount_usd::double precision, initial_stock, sort_order
		FROM gift_lottery_prizes
		WHERE id = $1 AND lottery_id = $2
	`, prizeID, lotteryID).Scan(&prize.ID, &prize.LotteryID, &prize.Name, &prize.PrizeType, &rawCfg, &prize.AmountUSD, &prize.InitialStock, &prize.SortOrder)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrGiftLotteryPrizeNotFound
	}
	if err != nil {
		return nil, err
	}
	prize.PrizeConfig = unmarshalPrizeConfig(rawCfg)
	if !prize.UsesItemPool() {
		return nil, service.ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "prize_type"})
	}

	var opPtr *int64
	if operatorID > 0 {
		opPtr = &operatorID
	}

	imported, err := insertPrizeItemsTx(ctx, tx, lotteryID, prizeID, items, opPtr, now)
	if err != nil {
		return nil, err
	}

	stockAdded := 0
	if syncStock && imported > 0 && lottery.Status != service.GiftCampaignStatusEnded {
		perWin := max(1, prize.ItemsNeededPerWin())
		stockAdded = imported / perWin
		if stockAdded > 0 {
			if err := restockPrizeInTx(ctx, tx, lottery, prizeID, stockAdded, now); err != nil {
				return nil, err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &service.GiftLotteryImportItemsResult{
		ImportedCount: imported,
		StockAdded:    stockAdded,
	}, nil
}

func (r *giftLotteryRepository) DeletePrizeItem(ctx context.Context, lotteryID, prizeID, itemID, operatorID int64, now time.Time) error {
	res, err := r.db.ExecContext(ctx, `
		DELETE FROM gift_lottery_prize_items
		WHERE id = $1 AND lottery_id = $2 AND prize_id = $3 AND status = 'available'
	`, itemID, lotteryID, prizeID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return service.ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "item_id"})
	}
	return nil
}

func (r *giftLotteryRepository) FulfillDraw(ctx context.Context, drawID, operatorID int64, input service.GiftLotteryFulfillDrawInput, now time.Time) (*service.GiftLotteryDrawRecord, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		rawPayload []byte
		currentSt  string
	)
	err = tx.QueryRowContext(ctx, `
		SELECT fulfillment_status, fulfillment_payload
		FROM gift_lottery_draws
		WHERE id = $1
		FOR UPDATE
	`, drawID).Scan(&currentSt, &rawPayload)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrGiftLotteryDrawNotFound
	}
	if err != nil {
		return nil, err
	}

	payload := unmarshalFulfillmentPayload(rawPayload)
	if input.DeliveredPayload != "" {
		payload.DeliveredPayload = input.DeliveredPayload
	}

	var opPtr *int64
	if operatorID > 0 {
		opPtr = &operatorID
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE gift_lottery_draws
		SET fulfillment_status = $2,
		    fulfillment_payload = $3::jsonb,
		    fulfilled_by = $4,
		    fulfilled_at = $5,
		    fulfillment_note = $6
		WHERE id = $1
	`, drawID, input.Status, string(marshalFulfillmentPayload(payload)), opPtr, now, input.Note); err != nil {
		return nil, err
	}

	rec, err := scanDrawByID(ctx, tx, drawID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return rec, nil
}

func scanDrawByID(ctx context.Context, q interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}, drawID int64) (*service.GiftLotteryDrawRecord, error) {
	var (
		rec         service.GiftLotteryDrawRecord
		lotID       sql.NullInt64
		chanceID    sql.NullInt64
		rawPayload  []byte
		fulfilledBy sql.NullInt64
		fulfilledAt sql.NullTime
	)
	err := q.QueryRowContext(ctx, `
		SELECT d.id, d.lottery_id, COALESCE(c.name, ''), d.user_id, COALESCE(u.email, ''),
		       to_char(d.period_date, 'YYYY-MM-DD'), to_char(d.pool_date, 'YYYY-MM-DD'),
		       d.prize_id, d.prize_name, d.prize_type, d.amount_usd::double precision, d.won,
		       d.lot_id, d.chance_id, d.fulfillment_status, d.fulfillment_payload,
		       d.fulfilled_by, d.fulfilled_at, d.fulfillment_note,
		       d.idempotency_key, d.created_at
		FROM gift_lottery_draws d
		LEFT JOIN gift_lottery_campaigns c ON c.id = d.lottery_id
		LEFT JOIN users u ON u.id = d.user_id
		WHERE d.id = $1
	`, drawID).Scan(
		&rec.ID, &rec.LotteryID, &rec.LotteryName, &rec.UserID, &rec.UserEmail,
		&rec.PeriodDate, &rec.PoolDate,
		&rec.PrizeID, &rec.PrizeName, &rec.PrizeType, &rec.AmountUSD, &rec.Won,
		&lotID, &chanceID, &rec.FulfillmentStatus, &rawPayload,
		&fulfilledBy, &fulfilledAt, &rec.FulfillmentNote,
		&rec.IdempotencyKey, &rec.CreatedAt,
	)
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
	if fulfilledBy.Valid {
		v := fulfilledBy.Int64
		rec.FulfilledBy = &v
	}
	if fulfilledAt.Valid {
		v := fulfilledAt.Time
		rec.FulfilledAt = &v
	}
	rec.FulfillmentPayload = unmarshalFulfillmentPayload(rawPayload)
	return &rec, nil
}

func (r *giftLotteryRepository) ListDraws(ctx context.Context, lotteryID *int64, userID *int64, fulfillmentStatus string, params pagination.PaginationParams) ([]service.GiftLotteryDrawRecord, *pagination.PaginationResult, error) {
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
	if fulfillmentStatus != "" {
		where = append(where, fmt.Sprintf("d.fulfillment_status = $%d", idx))
		args = append(args, fulfillmentStatus)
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
		       d.prize_id, d.prize_name, d.prize_type, d.amount_usd::double precision, d.won,
		       d.lot_id, d.chance_id, d.fulfillment_status, d.fulfillment_payload,
		       d.fulfilled_by, d.fulfilled_at, d.fulfillment_note,
		       d.idempotency_key, d.created_at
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
			rec         service.GiftLotteryDrawRecord
			lotID       sql.NullInt64
			chanceID    sql.NullInt64
			rawPayload  []byte
			fulfilledBy sql.NullInt64
			fulfilledAt sql.NullTime
		)
		if err := rows.Scan(
			&rec.ID, &rec.LotteryID, &rec.LotteryName, &rec.UserID, &rec.UserEmail,
			&rec.PeriodDate, &rec.PoolDate,
			&rec.PrizeID, &rec.PrizeName, &rec.PrizeType, &rec.AmountUSD, &rec.Won,
			&lotID, &chanceID, &rec.FulfillmentStatus, &rawPayload,
			&fulfilledBy, &fulfilledAt, &rec.FulfillmentNote,
			&rec.IdempotencyKey, &rec.CreatedAt,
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
		if fulfilledBy.Valid {
			v := fulfilledBy.Int64
			rec.FulfilledBy = &v
		}
		if fulfilledAt.Valid {
			v := fulfilledAt.Time
			rec.FulfilledAt = &v
		}
		rec.FulfillmentPayload = unmarshalFulfillmentPayload(rawPayload)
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

func (r *giftLotteryRepository) HasActiveLottery(ctx context.Context, now time.Time, giftWalletEnabled bool) (bool, error) {
	if r == nil || r.db == nil {
		return false, nil
	}
	var exists bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM gift_lottery_campaigns c
			WHERE (
				(c.status = 'active' AND c.starts_at <= $1 AND c.ends_at > $1)
				OR (c.draw_mode = 'scheduled' AND c.settled_at IS NOT NULL AND c.settled_at > $1 - INTERVAL '3 days')
			)
			  AND (
			      $2::boolean = TRUE
			      OR (c.draw_mode = 'scheduled' AND c.settled_at IS NOT NULL)
			      OR NOT EXISTS (
			          SELECT 1 FROM gift_lottery_prizes p
			          WHERE p.lottery_id = c.id
			            AND p.prize_type = 'gift_wallet'
			            AND p.amount_usd > 0
			      )
			  )
		)
	`, now, giftWalletEnabled).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func (r *giftLotteryRepository) HasUserRecharged(ctx context.Context, userID int64) (bool, error) {
	if r == nil || r.db == nil || userID <= 0 {
		return false, nil
	}
	return checkUserRechargedQuery(ctx, r.db, userID)
}

func checkUserRechargedQuery(ctx context.Context, q interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}, userID int64) (bool, error) {
	var recharged bool
	err := q.QueryRowContext(ctx, `
		SELECT COALESCE(total_recharged, 0) > 0
		FROM users
		WHERE id = $1 AND deleted_at IS NULL
	`, userID).Scan(&recharged)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return recharged, err
}

func (r *giftLotteryRepository) ListVisibleLotteriesForUser(ctx context.Context, userID int64, now time.Time) ([]service.GiftLotteryCampaign, error) {
	if r == nil || r.db == nil {
		return []service.GiftLotteryCampaign{}, nil
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT `+giftLotterySelectCols+`
		FROM gift_lottery_campaigns c
		WHERE (c.status = 'active' AND c.starts_at <= $1 AND c.ends_at > $1)
		   OR (c.draw_mode = 'scheduled' AND c.settled_at IS NOT NULL AND c.settled_at > $1 - INTERVAL '7 days')
		   OR (c.draw_mode = 'scheduled' AND EXISTS (
		       SELECT 1 FROM gift_lottery_entries e
		       WHERE e.lottery_id = c.id AND e.user_id = $2
		         AND (e.settled_at IS NULL OR e.settled_at > $1 - INTERVAL '30 days')
		   ))
		   OR EXISTS (
		       SELECT 1 FROM gift_lottery_chances ch
		       WHERE ch.lottery_id = c.id AND ch.user_id = $2
		         AND ch.status = 'available' AND ch.expires_at > $1
		   )
		ORDER BY CASE WHEN c.status = 'active' AND c.settled_at IS NULL THEN 0 ELSE 1 END,
		         c.starts_at DESC, c.id DESC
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
	if err := r.loadEntryCounts(ctx, items); err != nil {
		return nil, err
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
		SELECT p.id, p.lottery_id, p.name, p.prize_type, p.prize_config,
		       p.amount_usd::double precision, p.initial_stock,
		       s.remaining_stock, p.sort_order,
		       COALESCE((
		           SELECT COUNT(*) FROM gift_lottery_prize_items i
		           WHERE i.prize_id = p.id AND i.status = 'available'
		       ), 0) AS available_pool_items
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
		var (
			p      service.GiftLotteryPrize
			rawCfg []byte
		)
		if err := rows.Scan(
			&p.ID, &p.LotteryID, &p.Name, &p.PrizeType, &rawCfg,
			&p.AmountUSD, &p.InitialStock, &p.RemainingStock, &p.SortOrder, &p.AvailablePoolItems,
		); err != nil {
			return nil, err
		}
		p.PrizeConfig = unmarshalPrizeConfig(rawCfg)
		prizes = append(prizes, p)
	}
	return prizes, rows.Err()
}

func checkAudienceInTx(ctx context.Context, tx *sql.Tx, lottery *service.GiftLotteryCampaign, userID int64, userCreatedAt time.Time) error {
	switch lottery.AudienceFilter {
	case "", service.GiftLotteryAudienceAll:
		return nil
	case service.GiftLotteryAudiencePaidUsers:
		ok, err := checkUserRechargedQuery(ctx, tx, userID)
		if err != nil {
			return err
		}
		if !ok {
			return service.ErrGiftLotteryAudienceNotEligible
		}
		return nil
	case service.GiftLotteryAudienceNewUsers:
		if userCreatedAt.IsZero() || userCreatedAt.Before(lottery.StartsAt) {
			return service.ErrGiftLotteryAudienceNotEligible
		}
		return nil
	default:
		return nil
	}
}

func (r *giftLotteryRepository) ClaimTaskChanceAtomic(ctx context.Context, lotteryID, userID int64, userCreatedAt time.Time, giftGrantEnabled bool, now time.Time) (*service.GiftLotteryChance, error) {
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
	if err := checkAudienceInTx(ctx, tx, lottery, userID, userCreatedAt); err != nil {
		return nil, err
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
	// Step-wise vs once semantics: prevents claiming all max_draws_per_period chances after completing task only once.
	earnedChances := lottery.ComputeTaskEarnedChances(progress)
	if claimedCount >= earnedChances {
		return nil, service.ErrGiftLotteryTaskNotMet
	}

	// Lock stock and ensure gift-wallet precondition & unreserved remaining inventory > 0.
	prizes, err := ensureAndLockLotteryStockTx(ctx, tx, lottery.ID, lottery.PoolDateFor(now), now)
	if err != nil {
		return nil, err
	}
	totalRem := 0
	for _, p := range prizes {
		if p.RemainingStock > 0 && p.UsesGiftWallet() && !giftGrantEnabled {
			return nil, service.ErrGiftLotteryGiftWalletRequired
		}
		if p.RemainingStock > 0 && (!p.UsesItemPool() || p.AvailablePoolItems >= p.ItemsNeededPerWin()) {
			totalRem += p.RemainingStock
		}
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
		rec         service.GiftLotteryDrawRecord
		lotID       sql.NullInt64
		chanceID    sql.NullInt64
		rawPayload  []byte
		fulfilledBy sql.NullInt64
		fulfilledAt sql.NullTime
	)
	err := q.QueryRowContext(ctx, `
		SELECT d.id, d.lottery_id, COALESCE(c.name, ''), d.user_id,
		       to_char(d.period_date, 'YYYY-MM-DD'), to_char(d.pool_date, 'YYYY-MM-DD'),
		       d.prize_id, d.prize_name, d.prize_type, d.amount_usd::double precision, d.won,
		       d.lot_id, d.chance_id, d.fulfillment_status, d.fulfillment_payload,
		       d.fulfilled_by, d.fulfilled_at, d.fulfillment_note,
		       d.idempotency_key, d.created_at
		FROM gift_lottery_draws d
		LEFT JOIN gift_lottery_campaigns c ON c.id = d.lottery_id
		WHERE d.lottery_id = $1 AND d.user_id = $2 AND d.idempotency_key = $3
	`, lotteryID, userID, key).Scan(
		&rec.ID, &rec.LotteryID, &rec.LotteryName, &rec.UserID,
		&rec.PeriodDate, &rec.PoolDate,
		&rec.PrizeID, &rec.PrizeName, &rec.PrizeType, &rec.AmountUSD, &rec.Won,
		&lotID, &chanceID, &rec.FulfillmentStatus, &rawPayload,
		&fulfilledBy, &fulfilledAt, &rec.FulfillmentNote,
		&rec.IdempotencyKey, &rec.CreatedAt,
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
	if fulfilledBy.Valid {
		v := fulfilledBy.Int64
		rec.FulfilledBy = &v
	}
	if fulfilledAt.Valid {
		v := fulfilledAt.Time
		rec.FulfilledAt = &v
	}
	rec.FulfillmentPayload = unmarshalFulfillmentPayload(rawPayload)
	return &rec, nil
}

// claimPrizePoolItemsTx atomically pops N available pool items using FOR UPDATE SKIP LOCKED.
func claimPrizePoolItemsTx(ctx context.Context, tx *sql.Tx, prizeID, userID, drawID int64, count int, now time.Time) ([]service.GiftLotteryDeliveredItem, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT id, item_label, item_payload
		FROM gift_lottery_prize_items
		WHERE prize_id = $1 AND status = 'available'
		ORDER BY id ASC
		LIMIT $2
		FOR UPDATE SKIP LOCKED
	`, prizeID, count)
	if err != nil {
		return nil, err
	}
	items := make([]service.GiftLotteryDeliveredItem, 0, count)
	ids := make([]int64, 0, count)
	for rows.Next() {
		var it service.GiftLotteryDeliveredItem
		if err := rows.Scan(&it.ItemID, &it.Label, &it.Payload); err != nil {
			_ = rows.Close()
			return nil, err
		}
		items = append(items, it)
		ids = append(ids, it.ItemID)
	}
	_ = rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(items) < count {
		return nil, service.ErrGiftLotteryPrizeItemPoolEmpty
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE gift_lottery_prize_items
		SET status = 'assigned',
		    assigned_user_id = $2,
		    draw_id = $3,
		    assigned_at = $4,
		    updated_at = $4
		WHERE id = ANY($1)
	`, pq.Array(ids), userID, drawID, now); err != nil {
		return nil, err
	}
	return items, nil
}

// grantSubscriptionInTx atomically assigns or extends a user subscription within the draw TX.
func grantSubscriptionInTx(ctx context.Context, tx *sql.Tx, userID, groupID int64, validityDays int, note string, now time.Time) (groupName string, expiresAt time.Time, err error) {
	var subType string
	err = tx.QueryRowContext(ctx, `
		SELECT name, subscription_type
		FROM groups
		WHERE id = $1 AND deleted_at IS NULL
	`, groupID).Scan(&groupName, &subType)
	if errors.Is(err, sql.ErrNoRows) {
		return "", time.Time{}, service.ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "group_id"})
	}
	if err != nil {
		return "", time.Time{}, err
	}
	if subType != service.SubscriptionTypeSubscription {
		return "", time.Time{}, service.ErrGroupNotSubscriptionType
	}
	if validityDays <= 0 {
		validityDays = 30
	}

	var (
		subID      int64
		curExpires time.Time
		curStatus  string
		curNotes   sql.NullString
	)
	err = tx.QueryRowContext(ctx, `
		SELECT id, expires_at, status, notes
		FROM user_subscriptions
		WHERE user_id = $1 AND group_id = $2 AND deleted_at IS NULL
		FOR UPDATE
	`, userID, groupID).Scan(&subID, &curExpires, &curStatus, &curNotes)
	if errors.Is(err, sql.ErrNoRows) {
		expiresAt = now.AddDate(0, 0, validityDays)
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO user_subscriptions (
				user_id, group_id, starts_at, expires_at, status,
				daily_usage_usd, weekly_usage_usd, monthly_usage_usd,
				assigned_at, notes, created_at, updated_at
			) VALUES ($1, $2, $3, $4, 'active', 0, 0, 0, $3, $5, $3, $3)
		`, userID, groupID, now, expiresAt, note); err != nil {
			return "", time.Time{}, err
		}
		return groupName, expiresAt, nil
	}
	if err != nil {
		return "", time.Time{}, err
	}

	isExpired := !curExpires.After(now)
	if isExpired {
		expiresAt = now.AddDate(0, 0, validityDays)
	} else {
		expiresAt = curExpires.AddDate(0, 0, validityDays)
	}
	nextNotes := strings.TrimSpace(curNotes.String)
	if note != "" {
		if nextNotes != "" {
			nextNotes += "\n" + note
		} else {
			nextNotes = note
		}
	}

	if isExpired {
		_, err = tx.ExecContext(ctx, `
			UPDATE user_subscriptions
			SET starts_at = $2,
			    expires_at = $3,
			    status = 'active',
			    daily_window_start = NULL,
			    weekly_window_start = NULL,
			    monthly_window_start = NULL,
			    daily_usage_usd = 0,
			    weekly_usage_usd = 0,
			    monthly_usage_usd = 0,
			    notes = $4,
			    updated_at = $2
			WHERE id = $1
		`, subID, now, expiresAt, nextNotes)
	} else {
		_, err = tx.ExecContext(ctx, `
			UPDATE user_subscriptions
			SET expires_at = $2,
			    status = 'active',
			    notes = $3,
			    updated_at = $4
			WHERE id = $1
		`, subID, expiresAt, nextNotes, now)
	}
	if err != nil {
		return "", time.Time{}, err
	}
	return groupName, expiresAt, nil
}

// ExecuteDrawAtomic performs eligibility check, pre-draw gift wallet & audience checks,
// chance/limit consumption, weighted finite stock decrement, draw persistence,
// and atomic multi-type fulfillment inside ONE PostgreSQL transaction.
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
	if lottery.DrawMode == service.GiftLotteryDrawModeScheduled {
		return nil, service.ErrGiftLotteryUseEnroll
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
		if err := checkAudienceInTx(ctx, tx, lottery, params.UserID, params.UserCreatedAt); err != nil {
			return nil, err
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

	// Pre-draw gate: if any remaining prize requires gift wallet grants while gift grants are disabled,
	// fail cleanly BEFORE drawing so users never burn draws on non-winning slots while wins roll back.
	for _, p := range prizes {
		if p.RemainingStock > 0 && p.UsesGiftWallet() && !params.GrantEnabled {
			return nil, service.ErrGiftLotteryGiftWalletRequired
		}
	}

	// Filter positive stocks respecting optional total_budget_usd cap and item pool stock.
	eligibleStocks := make([]int, len(prizes))
	hasRawStock := false
	hasBudgetEligible := false
	hasPoolShortfall := false
	grantedDec := decimal.NewFromFloat(lottery.GrantedTotalUSD)
	for i, p := range prizes {
		if p.RemainingStock <= 0 {
			continue
		}
		hasRawStock = true
		if cost := p.BudgetCostUSD(); lottery.TotalBudgetUSD != nil && *lottery.TotalBudgetUSD > 0 && cost > 0 {
			need := grantedDec.Add(decimal.NewFromFloat(cost))
			if need.GreaterThan(decimal.NewFromFloat(*lottery.TotalBudgetUSD)) {
				continue
			}
		}
		if p.UsesItemPool() && p.AvailablePoolItems < p.ItemsNeededPerWin() {
			hasPoolShortfall = true
			continue
		}
		eligibleStocks[i] = p.RemainingStock
		hasBudgetEligible = true
	}
	if !hasRawStock {
		return nil, service.ErrGiftLotteryOutOfStock
	}
	if !hasBudgetEligible {
		if hasPoolShortfall {
			return nil, service.ErrGiftLotteryPrizeItemPoolEmpty
		}
		return nil, service.ErrGiftLotteryBudgetExhausted
	}

	// 5. Weighted draw & atomic stock decrement (last prize cannot oversubscribe).
	pickedIdx, err := service.SelectWeightedLotteryPrizeIndex(eligibleStocks, params.RandInt)
	if err != nil {
		return nil, err
	}
	picked := prizes[pickedIdx]
	picked.Normalize()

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

	won := picked.IsWinning()
	fulfillmentStatus := service.GiftLotteryFulfillmentDelivered
	if picked.PrizeType == service.GiftLotteryPrizeTypeManual {
		fulfillmentStatus = service.GiftLotteryFulfillmentPending
	}

	// 6. Insert draw record (unique index enforces captcha fingerprint anti-replay & idempotency).
	var drawID int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO gift_lottery_draws (
			lottery_id, user_id, period_date, pool_date,
			prize_id, prize_name, prize_type, amount_usd, won,
			chance_id, fulfillment_status, idempotency_key, captcha_fingerprint, created_at
		) VALUES ($1, $2, $3::date, $4::date, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		RETURNING id
	`, lottery.ID, params.UserID, periodDate, poolDate,
		picked.ID, picked.Name, picked.PrizeType, picked.AmountUSD, won,
		chanceID, fulfillmentStatus, params.IdempotencyKey, params.CaptchaFingerprint, params.Now).Scan(&drawID)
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

	// 8. Atomic prize fulfillment dispatched by prize_type inside the SAME DB TX.
	lotIDPtr, payload, err := fulfillLotteryPrizeTx(ctx, tx, lottery, picked, params.UserID, drawID, params.Now)
	if err != nil {
		return nil, err
	}

	// Persist fulfillment_payload and lot_id on draw record.
	if _, err := tx.ExecContext(ctx, `
		UPDATE gift_lottery_draws
		SET lot_id = $2, fulfillment_payload = $3::jsonb
		WHERE id = $1
	`, drawID, lotIDPtr, string(marshalFulfillmentPayload(payload))); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &service.GiftLotteryDrawRecord{
		ID:                 drawID,
		LotteryID:          lottery.ID,
		LotteryName:        lottery.Name,
		UserID:             params.UserID,
		PeriodDate:         periodDate,
		PoolDate:           poolDate,
		PrizeID:            picked.ID,
		PrizeName:          picked.Name,
		PrizeType:          picked.PrizeType,
		AmountUSD:          picked.AmountUSD,
		Won:                won,
		LotID:              lotIDPtr,
		ChanceID:           chanceID,
		FulfillmentStatus:  fulfillmentStatus,
		FulfillmentPayload: payload,
		IdempotencyKey:     params.IdempotencyKey,
		Replayed:           false,
		CreatedAt:          params.Now,
	}, nil
}

// fulfillLotteryPrizeTx executes type-dispatched atomic prize fulfillment inside an active DB transaction.
// Shared between instant ExecuteDrawAtomic and scheduled SettleScheduledLotteryAtomic.
func fulfillLotteryPrizeTx(
	ctx context.Context,
	tx *sql.Tx,
	lottery *service.GiftLotteryCampaign,
	picked service.GiftLotteryPrize,
	userID, drawID int64,
	now time.Time,
) (*int64, service.GiftLotteryFulfillmentPayload, error) {
	var (
		lotIDPtr *int64
		payload  service.GiftLotteryFulfillmentPayload
	)

	switch picked.PrizeType {
	case service.GiftLotteryPrizeTypeNone:
		// Non-winning slot

	case service.GiftLotteryPrizeTypeGiftWallet:
		amtDec := decimal.NewFromFloat(picked.AmountUSD).Round(service.UsageBillingMonetaryScale)
		expiresAt := computeLotExpiry(lottery.ValidityDays, now)
		ref := fmt.Sprintf("lottery:draw:%d", drawID)
		lid, created, err := insertIdempotentGiftLotTx(
			ctx, tx, userID, service.GiftSourceLottery, lottery.ID, ref,
			amtDec, expiresAt, fmt.Sprintf("抽奖活动「%s」中奖：%s", lottery.Name, picked.Name), nil, now,
		)
		if err != nil {
			return nil, payload, err
		}
		lotIDPtr = &lid
		payload = service.GiftLotteryFulfillmentPayload{
			LotID:        &lid,
			AmountUSD:    picked.AmountUSD,
			ValidityDays: lottery.ValidityDays,
		}
		if created {
			amtF, _ := amtDec.Float64()
			if _, err := tx.ExecContext(ctx, `
				UPDATE gift_lottery_campaigns
				SET granted_total_usd = granted_total_usd + $2, updated_at = $3
				WHERE id = $1
			`, lottery.ID, amtF, now); err != nil {
				return nil, payload, err
			}
		}

	case service.GiftLotteryPrizeTypeMainBalance:
		amtDec := decimal.NewFromFloat(picked.AmountUSD).Round(service.UsageBillingMonetaryScale)
		amtF, _ := amtDec.Float64()
		if _, err := tx.ExecContext(ctx, `
			UPDATE users SET balance = balance + $2, updated_at = $3 WHERE id = $1
		`, userID, amtF, now); err != nil {
			return nil, payload, err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO redeem_codes (code, type, value, status, used_by, used_at, created_at, notes)
			VALUES ($1, 'lottery_balance', $2, 'used', $3, $4, $4, $5)
		`, fmt.Sprintf("LOTTERY-%d", drawID), amtF, userID, now, fmt.Sprintf("抽奖活动「%s」中奖：%s", lottery.Name, picked.Name)); err != nil {
			return nil, payload, err
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE gift_lottery_campaigns
			SET granted_total_usd = granted_total_usd + $2, updated_at = $3
			WHERE id = $1
		`, lottery.ID, amtF, now); err != nil {
			return nil, payload, err
		}
		payload = service.GiftLotteryFulfillmentPayload{
			AmountUSD: amtF,
		}

	case service.GiftLotteryPrizeTypeRedeemCode:
		if picked.PrizeConfig.RedeemMode == service.GiftLotteryRedeemModePool {
			items, err := claimPrizePoolItemsTx(ctx, tx, picked.ID, userID, drawID, picked.ItemsNeededPerWin(), now)
			if err != nil {
				return nil, payload, err
			}
			codes := make([]string, 0, len(items))
			for _, it := range items {
				codes = append(codes, it.Payload)
			}
			payload = service.GiftLotteryFulfillmentPayload{
				Codes: codes,
				Items: items,
			}
		} else {
			codeCount := max(1, picked.PrizeConfig.CodeCount)
			codes := make([]string, 0, codeCount)
			var codeExpiresAt *time.Time
			if picked.PrizeConfig.CodeExpiresDays > 0 {
				t := now.AddDate(0, 0, picked.PrizeConfig.CodeExpiresDays)
				codeExpiresAt = &t
			}
			rType := picked.PrizeConfig.RedeemType
			rVal := picked.PrizeConfig.RedeemValue
			if rType == service.RedeemTypeInvitation {
				rVal = 0
			}
			vDays := picked.PrizeConfig.ValidityDays
			if rType == service.RedeemTypeSubscription && vDays <= 0 {
				vDays = 30
			}
			notes := fmt.Sprintf("抽奖活动「%s」中奖发放 (%s #%d)", lottery.Name, picked.Name, drawID)
			for i := 0; i < codeCount; i++ {
				code, genErr := generateLotteryRedeemCode()
				if genErr != nil {
					return nil, payload, genErr
				}
				if _, err := tx.ExecContext(ctx, `
					INSERT INTO redeem_codes (code, type, value, status, group_id, validity_days, expires_at, notes, created_at)
					VALUES ($1, $2, $3, 'unused', $4, $5, $6, $7, $8)
				`, code, rType, rVal, picked.PrizeConfig.GroupID, vDays, codeExpiresAt, notes, now); err != nil {
					return nil, payload, err
				}
				codes = append(codes, code)
			}
			if budgetCost := picked.BudgetCostUSD(); budgetCost > 0 {
				if _, err := tx.ExecContext(ctx, `
					UPDATE gift_lottery_campaigns
					SET granted_total_usd = granted_total_usd + $2, updated_at = $3
					WHERE id = $1
				`, lottery.ID, budgetCost, now); err != nil {
					return nil, payload, err
				}
			}
			payload = service.GiftLotteryFulfillmentPayload{
				Codes:         codes,
				RedeemType:    rType,
				RedeemValue:   rVal,
				AutoGenerated: true,
				GroupID:       picked.PrizeConfig.GroupID,
				GroupName:     picked.PrizeConfig.GroupName,
				ValidityDays:  vDays,
			}
		}

	case service.GiftLotteryPrizeTypeExternalPool:
		items, err := claimPrizePoolItemsTx(ctx, tx, picked.ID, userID, drawID, picked.ItemsNeededPerWin(), now)
		if err != nil {
			return nil, payload, err
		}
		payload = service.GiftLotteryFulfillmentPayload{
			Items: items,
		}

	case service.GiftLotteryPrizeTypeSubscription:
		if picked.PrizeConfig.GroupID == nil || *picked.PrizeConfig.GroupID <= 0 {
			return nil, payload, service.ErrGiftLotteryInvalidConfig.WithMetadata(map[string]string{"field": "group_id"})
		}
		vDays := max(1, picked.PrizeConfig.ValidityDays)
		note := fmt.Sprintf("抽奖活动「%s」中奖发放 (%s #%d)", lottery.Name, picked.Name, drawID)
		gName, expAt, err := grantSubscriptionInTx(ctx, tx, userID, *picked.PrizeConfig.GroupID, vDays, note, now)
		if err != nil {
			return nil, payload, err
		}
		payload = service.GiftLotteryFulfillmentPayload{
			GroupID:      picked.PrizeConfig.GroupID,
			GroupName:    gName,
			ValidityDays: vDays,
			ExpiresAt:    &expAt,
		}

	case service.GiftLotteryPrizeTypeManual:
		payload = service.GiftLotteryFulfillmentPayload{
			Instructions: picked.PrizeConfig.Instructions,
		}
	}

	return lotIDPtr, payload, nil
}

// ---- Phase 6: Scheduled Batch Draw (Enroll, Atomic Settle, Entries & Public Winners) ----

func (r *giftLotteryRepository) EnrollScheduledLotteryAtomic(ctx context.Context, params service.GiftLotteryEnrollParams) (*service.GiftLotteryEntry, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	lottery, err := scanGiftLottery(tx.QueryRowContext(ctx, "SELECT "+giftLotterySelectCols+" FROM gift_lottery_campaigns WHERE id = $1 FOR UPDATE", params.LotteryID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrGiftLotteryNotFound
	}
	if err != nil {
		return nil, err
	}
	if lottery.DrawMode != service.GiftLotteryDrawModeScheduled {
		return nil, service.ErrGiftLotteryNotScheduled
	}
	if lottery.SettledAt != nil {
		return nil, service.ErrGiftLotteryAlreadySettled
	}
	if lottery.Status != service.GiftCampaignStatusActive || params.Now.Before(lottery.StartsAt) || !params.Now.Before(lottery.EndsAt) {
		return nil, service.ErrGiftLotteryNotActive
	}
	if err := checkAudienceInTx(ctx, tx, lottery, params.UserID, params.UserCreatedAt); err != nil {
		return nil, err
	}
	if lottery.LotteryMode == service.GiftLotteryModeTaskThreshold {
		progress, err := evaluateLotteryTaskProgressQuery(ctx, tx, lottery, params.UserID, params.Now)
		if err != nil {
			return nil, err
		}
		if progress+1e-9 < lottery.TaskThreshold {
			return nil, service.ErrGiftLotteryTaskNotMet
		}
	}

	var entry service.GiftLotteryEntry
	err = tx.QueryRowContext(ctx, `
		INSERT INTO gift_lottery_entries (lottery_id, user_id, status, captcha_fingerprint, created_at)
		VALUES ($1, $2, 'enrolled', $3, $4)
		RETURNING id, lottery_id, user_id, status, created_at
	`, lottery.ID, params.UserID, params.CaptchaFingerprint, params.Now).Scan(
		&entry.ID, &entry.LotteryID, &entry.UserID, &entry.Status, &entry.CreatedAt,
	)
	if err != nil {
		return nil, mapGiftLotteryPQErr(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &entry, nil
}

// SettleScheduledLotteryAtomic atomically draws winners from all enrolled entries using a
// cryptographically unbiased Fisher-Yates shuffle and delivers all rewards in ONE DB transaction.
func (r *giftLotteryRepository) SettleScheduledLotteryAtomic(
	ctx context.Context,
	lotteryID int64,
	grantEnabled bool,
	now time.Time,
	randInt func(n int64) (int64, error),
) (*service.GiftLotterySettleResult, error) {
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
	if lottery.DrawMode != service.GiftLotteryDrawModeScheduled {
		return nil, service.ErrGiftLotteryNotScheduled
	}
	if lottery.SettledAt != nil {
		return &service.GiftLotterySettleResult{
			LotteryID:      lottery.ID,
			AlreadySettled: true,
			SettledAt:      *lottery.SettledAt,
		}, nil
	}

	poolDate := service.GiftLotterySentinelDate
	prizes, err := ensureAndLockLotteryStockTx(ctx, tx, lottery.ID, poolDate, now)
	if err != nil {
		return nil, err
	}

	// Pre-settlement gate: if any winning prize requires gift wallet while disabled, fail cleanly before mutating anything.
	for _, p := range prizes {
		if p.RemainingStock > 0 && p.UsesGiftWallet() && !grantEnabled {
			return nil, service.ErrGiftLotteryGiftWalletRequired
		}
	}

	// Load and lock all enrolled participants.
	entryRows, err := tx.QueryContext(ctx, `
		SELECT id, user_id
		FROM gift_lottery_entries
		WHERE lottery_id = $1 AND status = 'enrolled'
		ORDER BY id ASC
		FOR UPDATE
	`, lottery.ID)
	if err != nil {
		return nil, err
	}
	type enrolledParticipant struct {
		entryID int64
		userID  int64
	}
	participants := make([]enrolledParticipant, 0)
	for entryRows.Next() {
		var p enrolledParticipant
		if err := entryRows.Scan(&p.entryID, &p.userID); err != nil {
			_ = entryRows.Close()
			return nil, err
		}
		participants = append(participants, p)
	}
	_ = entryRows.Close()
	if err := entryRows.Err(); err != nil {
		return nil, err
	}

	// Build winning prize slots in sort_order priority, respecting remaining stock, item pool capacity, and total_budget_usd.
	winningSlots := make([]service.GiftLotteryPrize, 0)
	grantedDec := decimal.NewFromFloat(lottery.GrantedTotalUSD)
	for _, p := range prizes {
		norm := p
		norm.Normalize()
		if !norm.IsWinning() || norm.RemainingStock <= 0 {
			continue
		}
		capCount := norm.RemainingStock
		if norm.UsesItemPool() {
			perWin := max(1, norm.ItemsNeededPerWin())
			poolCap := norm.AvailablePoolItems / perWin
			if poolCap < capCount {
				capCount = poolCap
			}
		}
		for s := 0; s < capCount; s++ {
			if cost := norm.BudgetCostUSD(); lottery.TotalBudgetUSD != nil && *lottery.TotalBudgetUSD > 0 && cost > 0 {
				nextGranted := grantedDec.Add(decimal.NewFromFloat(cost))
				if nextGranted.GreaterThan(decimal.NewFromFloat(*lottery.TotalBudgetUSD)) {
					break
				}
				grantedDec = nextGranted
			}
			winningSlots = append(winningSlots, norm)
		}
	}

	// Cryptographically fair shuffle of all enrolled participants.
	if err := service.ShuffleLotterySlice(participants, randInt); err != nil {
		return nil, err
	}

	result := &service.GiftLotterySettleResult{
		LotteryID:    lottery.ID,
		TotalEntries: len(participants),
		SettledAt:    now,
	}
	affectedSeen := make(map[int64]struct{})

	for idx, participant := range participants {
		if idx < len(winningSlots) {
			picked := winningSlots[idx]
			if _, err := tx.ExecContext(ctx, `
				UPDATE gift_lottery_prize_stock
				SET remaining_stock = remaining_stock - 1, updated_at = $4
				WHERE lottery_id = $1 AND prize_id = $2 AND pool_date = $3::date AND remaining_stock > 0
			`, lottery.ID, picked.ID, poolDate, now); err != nil {
				return nil, err
			}

			fulfillmentStatus := service.GiftLotteryFulfillmentDelivered
			if picked.PrizeType == service.GiftLotteryPrizeTypeManual {
				fulfillmentStatus = service.GiftLotteryFulfillmentPending
			}
			idemKey := fmt.Sprintf("scheduled:%d:%d", lottery.ID, participant.userID)
			var drawID int64
			if err := tx.QueryRowContext(ctx, `
				INSERT INTO gift_lottery_draws (
					lottery_id, user_id, period_date, pool_date,
					prize_id, prize_name, prize_type, amount_usd, won,
					fulfillment_status, idempotency_key, captcha_fingerprint, created_at
				) VALUES ($1, $2, $3::date, $4::date, $5, $6, $7, $8, TRUE, $9, $10, '', $11)
				RETURNING id
			`, lottery.ID, participant.userID, service.GiftLotterySentinelDate, poolDate,
				picked.ID, picked.Name, picked.PrizeType, picked.AmountUSD,
				fulfillmentStatus, idemKey, now).Scan(&drawID); err != nil {
				return nil, err
			}

			lotIDPtr, payload, err := fulfillLotteryPrizeTx(ctx, tx, lottery, picked, participant.userID, drawID, now)
			if err != nil {
				return nil, err
			}
			if _, err := tx.ExecContext(ctx, `
				UPDATE gift_lottery_draws
				SET lot_id = $2, fulfillment_payload = $3::jsonb
				WHERE id = $1
			`, drawID, lotIDPtr, string(marshalFulfillmentPayload(payload))); err != nil {
				return nil, err
			}
			if _, err := tx.ExecContext(ctx, `
				UPDATE gift_lottery_entries
				SET status = 'won',
				    draw_id = $2,
				    prize_id = $3,
				    prize_name = $4,
				    prize_type = $5,
				    settled_at = $6
				WHERE id = $1
			`, participant.entryID, drawID, picked.ID, picked.Name, picked.PrizeType, now); err != nil {
				return nil, err
			}

			result.WinnerCount++
			if _, ok := affectedSeen[participant.userID]; !ok {
				affectedSeen[participant.userID] = struct{}{}
				result.AffectedUserIDs = append(result.AffectedUserIDs, participant.userID)
			}
			if picked.PrizeType == service.GiftLotteryPrizeTypeSubscription && payload.GroupID != nil && *payload.GroupID > 0 {
				result.SubscriptionPairs = append(result.SubscriptionPairs, [2]int64{participant.userID, *payload.GroupID})
			}
			result.Draws = append(result.Draws, service.GiftLotteryDrawRecord{
				ID:                 drawID,
				LotteryID:          lottery.ID,
				LotteryName:        lottery.Name,
				UserID:             participant.userID,
				PrizeID:            picked.ID,
				PrizeName:          picked.Name,
				PrizeType:          picked.PrizeType,
				AmountUSD:          picked.AmountUSD,
				Won:                true,
				LotID:              lotIDPtr,
				FulfillmentStatus:  fulfillmentStatus,
				FulfillmentPayload: payload,
				IdempotencyKey:     idemKey,
				CreatedAt:          now,
			})
		} else {
			if _, err := tx.ExecContext(ctx, `
				UPDATE gift_lottery_entries
				SET status = 'lost', settled_at = $2
				WHERE id = $1
			`, participant.entryID, now); err != nil {
				return nil, err
			}
		}
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE gift_lottery_campaigns
		SET status = 'ended', settled_at = $2, updated_at = $2
		WHERE id = $1
	`, lottery.ID, now); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *giftLotteryRepository) ListEntries(ctx context.Context, lotteryID int64, status string, params pagination.PaginationParams) ([]service.GiftLotteryEntry, *pagination.PaginationResult, error) {
	if r == nil || r.db == nil || lotteryID <= 0 {
		return []service.GiftLotteryEntry{}, &pagination.PaginationResult{}, nil
	}
	where := []string{"e.lottery_id = $1"}
	args := []any{lotteryID}
	idx := 2
	if status != "" {
		where = append(where, fmt.Sprintf("e.status = $%d", idx))
		args = append(args, status)
		idx++
	}
	whereSQL := "WHERE " + joinAND(where)
	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM gift_lottery_entries e "+whereSQL, args...).Scan(&total); err != nil {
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
		SELECT e.id, e.lottery_id, e.user_id, COALESCE(u.email, ''),
		       e.status, e.draw_id, e.prize_id, e.prize_name, e.prize_type,
		       e.created_at, e.settled_at
		FROM gift_lottery_entries e
		LEFT JOIN users u ON u.id = e.user_id
		%s
		ORDER BY CASE WHEN e.status = 'won' THEN 0 WHEN e.status = 'enrolled' THEN 1 ELSE 2 END,
		         e.id ASC
		LIMIT $%d OFFSET $%d
	`, whereSQL, idx, idx+1), args...)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.GiftLotteryEntry, 0)
	for rows.Next() {
		var (
			ent       service.GiftLotteryEntry
			drawID    sql.NullInt64
			prizeID   sql.NullInt64
			settledAt sql.NullTime
		)
		if err := rows.Scan(
			&ent.ID, &ent.LotteryID, &ent.UserID, &ent.UserEmail,
			&ent.Status, &drawID, &prizeID, &ent.PrizeName, &ent.PrizeType,
			&ent.CreatedAt, &settledAt,
		); err != nil {
			return nil, nil, err
		}
		if drawID.Valid {
			v := drawID.Int64
			ent.DrawID = &v
		}
		if prizeID.Valid {
			v := prizeID.Int64
			ent.PrizeID = &v
		}
		if settledAt.Valid {
			t := settledAt.Time
			ent.SettledAt = &t
		}
		items = append(items, ent)
	}
	return items, buildGiftPaginationResult(total, page, pageSize), rows.Err()
}

func (r *giftLotteryRepository) GetUserEntryAndDraw(ctx context.Context, lotteryID, userID int64) (*service.GiftLotteryEntry, *service.GiftLotteryDrawRecord, error) {
	if r == nil || r.db == nil || lotteryID <= 0 || userID <= 0 {
		return nil, nil, nil
	}
	var (
		ent       service.GiftLotteryEntry
		drawID    sql.NullInt64
		prizeID   sql.NullInt64
		settledAt sql.NullTime
	)
	err := r.db.QueryRowContext(ctx, `
		SELECT id, lottery_id, user_id, status, draw_id, prize_id, prize_name, prize_type, created_at, settled_at
		FROM gift_lottery_entries
		WHERE lottery_id = $1 AND user_id = $2
	`, lotteryID, userID).Scan(
		&ent.ID, &ent.LotteryID, &ent.UserID, &ent.Status,
		&drawID, &prizeID, &ent.PrizeName, &ent.PrizeType, &ent.CreatedAt, &settledAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	if drawID.Valid {
		v := drawID.Int64
		ent.DrawID = &v
	}
	if prizeID.Valid {
		v := prizeID.Int64
		ent.PrizeID = &v
	}
	if settledAt.Valid {
		t := settledAt.Time
		ent.SettledAt = &t
	}
	var drawRec *service.GiftLotteryDrawRecord
	if ent.DrawID != nil && *ent.DrawID > 0 {
		var (
			rec         service.GiftLotteryDrawRecord
			lotID       sql.NullInt64
			chanceID    sql.NullInt64
			rawPayload  []byte
			fulfilledBy sql.NullInt64
			fulfilledAt sql.NullTime
		)
		dErr := r.db.QueryRowContext(ctx, `
			SELECT d.id, d.lottery_id, COALESCE(c.name, ''), d.user_id,
			       to_char(d.period_date, 'YYYY-MM-DD'), to_char(d.pool_date, 'YYYY-MM-DD'),
			       d.prize_id, d.prize_name, d.prize_type, d.amount_usd::double precision, d.won,
			       d.lot_id, d.chance_id, d.fulfillment_status, d.fulfillment_payload,
			       d.fulfilled_by, d.fulfilled_at, d.fulfillment_note,
			       d.idempotency_key, d.created_at
			FROM gift_lottery_draws d
			LEFT JOIN gift_lottery_campaigns c ON c.id = d.lottery_id
			WHERE d.id = $1
		`, *ent.DrawID).Scan(
			&rec.ID, &rec.LotteryID, &rec.LotteryName, &rec.UserID,
			&rec.PeriodDate, &rec.PoolDate,
			&rec.PrizeID, &rec.PrizeName, &rec.PrizeType, &rec.AmountUSD, &rec.Won,
			&lotID, &chanceID, &rec.FulfillmentStatus, &rawPayload,
			&fulfilledBy, &fulfilledAt, &rec.FulfillmentNote,
			&rec.IdempotencyKey, &rec.CreatedAt,
		)
		if dErr == nil {
			if lotID.Valid {
				v := lotID.Int64
				rec.LotID = &v
			}
			if chanceID.Valid {
				v := chanceID.Int64
				rec.ChanceID = &v
			}
			if fulfilledBy.Valid {
				v := fulfilledBy.Int64
				rec.FulfilledBy = &v
			}
			if fulfilledAt.Valid {
				v := fulfilledAt.Time
				rec.FulfilledAt = &v
			}
			rec.FulfillmentPayload = unmarshalFulfillmentPayload(rawPayload)
			drawRec = &rec
		}
	}
	return &ent, drawRec, nil
}

func (r *giftLotteryRepository) ListPublicWinners(ctx context.Context, lotteryID int64, limit int) ([]service.PublicLotteryWinner, error) {
	if r == nil || r.db == nil || lotteryID <= 0 {
		return nil, nil
	}
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT COALESCE(u.email, ''), d.prize_name, d.prize_type, d.amount_usd::double precision,
		       COALESCE(p.prize_config, '{}'::jsonb)
		FROM gift_lottery_draws d
		LEFT JOIN users u ON u.id = d.user_id
		LEFT JOIN gift_lottery_prizes p ON p.id = d.prize_id
		WHERE d.lottery_id = $1 AND d.won = TRUE
		ORDER BY COALESCE(p.sort_order, 9999) ASC, d.id ASC
		LIMIT $2
	`, lotteryID, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]service.PublicLotteryWinner, 0)
	for rows.Next() {
		var (
			email  string
			w      service.PublicLotteryWinner
			rawCfg []byte
		)
		if err := rows.Scan(&email, &w.PrizeName, &w.PrizeType, &w.AmountUSD, &rawCfg); err != nil {
			return nil, err
		}
		w.MaskedUser = service.MaskEmailForPublicWinner(email)
		tmp := service.GiftLotteryPrize{
			PrizeType:   w.PrizeType,
			AmountUSD:   w.AmountUSD,
			PrizeConfig: unmarshalPrizeConfig(rawCfg),
		}
		tmp.Normalize()
		w.SummaryHint = tmp.SummaryHint()
		out = append(out, w)
	}
	return out, rows.Err()
}
