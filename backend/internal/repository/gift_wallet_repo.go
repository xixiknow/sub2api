package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
)

type giftWalletRepository struct {
	db *sql.DB
}

func NewGiftWalletRepository(sqlDB *sql.DB) service.GiftWalletRepository {
	return &giftWalletRepository{db: sqlDB}
}

func (r *giftWalletRepository) GetAvailableBalance(ctx context.Context, userID int64, at time.Time) (float64, error) {
	if r == nil || r.db == nil || userID <= 0 {
		return 0, nil
	}
	var bal float64
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(remaining_amount), 0)::double precision
		FROM gift_wallet_lots
		WHERE user_id = $1
		  AND status = 'active'
		  AND remaining_amount > 0
		  AND (expires_at IS NULL OR expires_at > $2)
	`, userID, at).Scan(&bal)
	return bal, err
}

func (r *giftWalletRepository) GetUserSummary(ctx context.Context, userID int64, at time.Time) (*service.GiftWalletSummary, error) {
	if r == nil || r.db == nil || userID <= 0 {
		return &service.GiftWalletSummary{EligibleGroups: []service.GiftEligibleGroupInfo{}}, nil
	}
	expiringCutoff := at.Add(7 * 24 * time.Hour)
	out := &service.GiftWalletSummary{EligibleGroups: []service.GiftEligibleGroupInfo{}}
	err := r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN status = 'active' AND remaining_amount > 0 AND (expires_at IS NULL OR expires_at > $2) THEN remaining_amount ELSE 0 END), 0)::double precision,
			COUNT(*) FILTER (WHERE status = 'active' AND remaining_amount > 0 AND (expires_at IS NULL OR expires_at > $2)),
			COALESCE(SUM(CASE WHEN status = 'active' AND remaining_amount > 0 AND expires_at IS NOT NULL AND expires_at > $2 AND expires_at <= $3 THEN remaining_amount ELSE 0 END), 0)::double precision,
			COALESCE(SUM(initial_amount), 0)::double precision,
			COALESCE(SUM(
				GREATEST(
					initial_amount - remaining_amount - reversed_amount - expired_amount,
					0
				)
			), 0)::double precision,
			COALESCE(SUM(
				expired_amount + CASE WHEN status = 'active' AND remaining_amount > 0 AND expires_at IS NOT NULL AND expires_at <= $2 THEN remaining_amount ELSE 0 END
			), 0)::double precision,
			COALESCE(SUM(reversed_amount), 0)::double precision
		FROM gift_wallet_lots
		WHERE user_id = $1
	`, userID, at, expiringCutoff).Scan(
		&out.AvailableBalance,
		&out.ActiveLotCount,
		&out.ExpiringSoon,
		&out.TotalGranted,
		&out.TotalConsumed,
		&out.TotalExpired,
		&out.TotalReversed,
	)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *giftWalletRepository) GetActiveHoldersSummary(ctx context.Context, at time.Time) (*service.GiftWalletHoldersSummary, error) {
	if r == nil || r.db == nil {
		return &service.GiftWalletHoldersSummary{}, nil
	}
	out := &service.GiftWalletHoldersSummary{}
	err := r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(DISTINCT user_id),
			COUNT(*),
			COALESCE(SUM(remaining_amount), 0)::double precision
		FROM gift_wallet_lots
		WHERE status = 'active'
		  AND remaining_amount > 0
		  AND (expires_at IS NULL OR expires_at > $1)
	`, at).Scan(&out.ActiveUserCount, &out.ActiveLotCount, &out.TotalAvailable)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *giftWalletRepository) CreateGrant(ctx context.Context, input service.GiftWalletGrantParams) (*service.GiftWalletLot, error) {
	if r == nil || r.db == nil {
		return nil, errors.New("gift wallet repository db is nil")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() {
		if tx != nil {
			_ = tx.Rollback()
		}
	}()

	var lot service.GiftWalletLot
	err = tx.QueryRowContext(ctx, `
		INSERT INTO gift_wallet_lots (
			user_id, source_type, campaign_id, source_ref_id,
			initial_amount, remaining_amount, expires_at,
			status, reason, operator_id
		)
		VALUES ($1, $2, $3, $4, $5, $5, $6, 'active', $7, $8)
		RETURNING id, user_id, source_type, campaign_id, source_ref_id,
		          initial_amount::double precision, remaining_amount::double precision,
		          expires_at, expired_amount::double precision, reversed_amount::double precision,
		          status, reason, operator_id, created_at, updated_at
	`,
		input.UserID,
		input.SourceType,
		input.CampaignID,
		input.SourceRefID,
		input.Amount,
		input.ExpiresAt,
		nullableString(input.Reason),
		input.OperatorID,
	).Scan(
		&lot.ID, &lot.UserID, &lot.SourceType, &lot.CampaignID, &lot.SourceRefID,
		&lot.InitialAmount, &lot.RemainingAmount,
		&lot.ExpiresAt, &lot.ExpiredAmount, &lot.ReversedAmount,
		&lot.Status, &lot.Reason, &lot.OperatorID, &lot.CreatedAt, &lot.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO gift_wallet_ledger (
			user_id, lot_id, entry_type, amount, balance_after_lot,
			source_type, campaign_id, reason, operator_id
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`,
		lot.UserID, lot.ID, service.GiftLedgerEntryGrant,
		input.Amount, input.Amount,
		lot.SourceType, lot.CampaignID, nullableString(input.Reason), input.OperatorID,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	tx = nil
	return &lot, nil
}

func (r *giftWalletRepository) ReverseLot(ctx context.Context, lotID int64, amount *float64, reason string, operatorID int64) (*service.GiftWalletLot, error) {
	if r == nil || r.db == nil {
		return nil, errors.New("gift wallet repository db is nil")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() {
		if tx != nil {
			_ = tx.Rollback()
		}
	}()

	var (
		lot          service.GiftWalletLot
		remainingStr string
	)
	err = tx.QueryRowContext(ctx, `
		SELECT id, user_id, source_type, campaign_id, source_ref_id,
		       initial_amount::double precision, remaining_amount::text,
		       expires_at, expired_amount::double precision, reversed_amount::double precision,
		       status, reason, operator_id, created_at, updated_at
		FROM gift_wallet_lots
		WHERE id = $1
		FOR UPDATE
	`, lotID).Scan(
		&lot.ID, &lot.UserID, &lot.SourceType, &lot.CampaignID, &lot.SourceRefID,
		&lot.InitialAmount, &remainingStr,
		&lot.ExpiresAt, &lot.ExpiredAmount, &lot.ReversedAmount,
		&lot.Status, &lot.Reason, &lot.OperatorID, &lot.CreatedAt, &lot.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrGiftWalletLotNotFound
	}
	if err != nil {
		return nil, err
	}

	remainingDec, err := decimal.NewFromString(remainingStr)
	if err != nil {
		return nil, err
	}
	if remainingDec.LessThanOrEqual(decimal.Zero) {
		return nil, service.ErrGiftWalletInsufficientLotBalance
	}

	reverseDec := remainingDec
	if amount != nil {
		reqDec := decimal.NewFromFloat(*amount).Round(service.UsageBillingMonetaryScale)
		if reqDec.LessThanOrEqual(decimal.Zero) || reqDec.GreaterThan(remainingDec) {
			return nil, service.ErrGiftWalletInsufficientLotBalance
		}
		reverseDec = reqDec
	}

	newRemaining := remainingDec.Sub(reverseDec).Round(service.UsageBillingMonetaryScale)
	newStatus := lot.Status
	if newRemaining.LessThanOrEqual(decimal.Zero) {
		newRemaining = decimal.Zero
		newStatus = service.GiftLotStatusReversed
	}

	reverseF, _ := reverseDec.Float64()
	newRemainingF, _ := newRemaining.Float64()

	err = tx.QueryRowContext(ctx, `
		UPDATE gift_wallet_lots
		SET remaining_amount = $2,
		    reversed_amount = reversed_amount + $3,
		    status = $4,
		    updated_at = NOW()
		WHERE id = $1
		RETURNING remaining_amount::double precision, reversed_amount::double precision, status, updated_at
	`, lot.ID, newRemainingF, reverseF, newStatus).Scan(
		&lot.RemainingAmount, &lot.ReversedAmount, &lot.Status, &lot.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	opID := operatorID
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO gift_wallet_ledger (
			user_id, lot_id, entry_type, amount, balance_after_lot,
			source_type, campaign_id, reason, operator_id
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`,
		lot.UserID, lot.ID, service.GiftLedgerEntryReverse,
		-reverseF, newRemainingF,
		lot.SourceType, lot.CampaignID, nullableString(reason), &opID,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	tx = nil
	return &lot, nil
}

func (r *giftWalletRepository) BatchExtendExpiry(ctx context.Context, input service.GiftWalletBatchExtendParams) (*service.GiftWalletBatchExtendResult, error) {
	if r == nil || r.db == nil {
		return nil, errors.New("gift wallet repository db is nil")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() {
		if tx != nil {
			_ = tx.Rollback()
		}
	}()

	var where []string
	var args []any
	argIdx := 1
	where = append(where, "status = 'active'", "remaining_amount > 0", "expires_at IS NOT NULL")

	if len(input.LotIDs) > 0 {
		where = append(where, fmt.Sprintf("id = ANY($%d::bigint[])", argIdx))
		args = append(args, pq.Array(input.LotIDs))
		argIdx++
	}
	if input.CampaignID != nil {
		where = append(where, fmt.Sprintf("campaign_id = $%d", argIdx))
		args = append(args, *input.CampaignID)
		argIdx++
	}

	extendDaysArg := argIdx
	args = append(args, input.ExtendDays)
	argIdx++

	query := fmt.Sprintf(`
		UPDATE gift_wallet_lots
		SET expires_at = GREATEST(expires_at, NOW()) + make_interval(days => $%d),
		    updated_at = NOW()
		WHERE %s
		RETURNING id, user_id, remaining_amount::double precision, source_type, campaign_id
	`, extendDaysArg, strings.Join(where, " AND "))

	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	type updatedRow struct {
		id         int64
		userID     int64
		remaining  float64
		sourceType string
		campaignID *int64
	}
	var updated []updatedRow
	seenUsers := make(map[int64]struct{})
	var userIDs []int64
	for rows.Next() {
		var u updatedRow
		if err := rows.Scan(&u.id, &u.userID, &u.remaining, &u.sourceType, &u.campaignID); err != nil {
			_ = rows.Close()
			return nil, err
		}
		updated = append(updated, u)
		if _, ok := seenUsers[u.userID]; !ok {
			seenUsers[u.userID] = struct{}{}
			userIDs = append(userIDs, u.userID)
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	_ = rows.Close()

	opID := input.OperatorID
	reasonNote := fmt.Sprintf("+%d天: %s", input.ExtendDays, strings.TrimSpace(input.Reason))
	for _, u := range updated {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO gift_wallet_ledger (
				user_id, lot_id, entry_type, amount, balance_after_lot,
				source_type, campaign_id, reason, operator_id
			)
			VALUES ($1, $2, $3, 0, $4, $5, $6, $7, $8)
		`, u.userID, u.id, service.GiftLedgerEntryExtend, u.remaining, u.sourceType, u.campaignID, reasonNote, &opID); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	tx = nil
	return &service.GiftWalletBatchExtendResult{
		UpdatedLots:     int64(len(updated)),
		AffectedUserIDs: userIDs,
	}, nil
}

func (r *giftWalletRepository) ListLots(ctx context.Context, filter service.GiftWalletLotFilter, params pagination.PaginationParams) ([]service.GiftWalletLot, *pagination.PaginationResult, error) {
	if r == nil || r.db == nil {
		return []service.GiftWalletLot{}, &pagination.PaginationResult{}, nil
	}
	var where []string
	var args []any
	idx := 1
	if filter.UserID != nil && *filter.UserID > 0 {
		where = append(where, fmt.Sprintf("l.user_id = $%d", idx))
		args = append(args, *filter.UserID)
		idx++
	}
	if st := strings.TrimSpace(filter.SourceType); st != "" {
		where = append(where, fmt.Sprintf("l.source_type = $%d", idx))
		args = append(args, st)
		idx++
	}
	if status := strings.TrimSpace(filter.Status); status != "" {
		where = append(where, fmt.Sprintf("l.status = $%d", idx))
		args = append(args, status)
		idx++
	}
	if filter.CampaignID != nil {
		where = append(where, fmt.Sprintf("l.campaign_id = $%d", idx))
		args = append(args, *filter.CampaignID)
		idx++
	}
	whereSQL := ""
	if len(where) > 0 {
		whereSQL = "WHERE " + strings.Join(where, " AND ")
	}

	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM gift_wallet_lots l "+whereSQL, args...).Scan(&total); err != nil {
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
		SELECT l.id, l.user_id, COALESCE(u.email, ''), l.source_type, l.campaign_id, l.source_ref_id,
		       l.initial_amount::double precision, l.remaining_amount::double precision,
		       l.expires_at, l.expired_amount::double precision, l.reversed_amount::double precision,
		       CASE
		           WHEN l.status = 'active' AND l.remaining_amount > 0 AND l.expires_at IS NOT NULL AND l.expires_at <= NOW() THEN 'expired'
		           ELSE l.status
		       END AS effective_status,
		       l.reason, l.operator_id, l.created_at, l.updated_at
		FROM gift_wallet_lots l
		LEFT JOIN users u ON u.id = l.user_id
		%s
		ORDER BY l.created_at DESC, l.id DESC
		LIMIT $%d OFFSET $%d
	`, whereSQL, idx, idx+1), args...)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.GiftWalletLot, 0)
	for rows.Next() {
		var item service.GiftWalletLot
		if err := rows.Scan(
			&item.ID, &item.UserID, &item.UserEmail, &item.SourceType, &item.CampaignID, &item.SourceRefID,
			&item.InitialAmount, &item.RemainingAmount,
			&item.ExpiresAt, &item.ExpiredAmount, &item.ReversedAmount,
			&item.Status, &item.Reason, &item.OperatorID, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return items, buildGiftPaginationResult(total, page, pageSize), nil
}

func (r *giftWalletRepository) ListLedger(ctx context.Context, filter service.GiftWalletLedgerFilter, params pagination.PaginationParams) ([]service.GiftWalletLedgerEntry, *pagination.PaginationResult, error) {
	if r == nil || r.db == nil {
		return []service.GiftWalletLedgerEntry{}, &pagination.PaginationResult{}, nil
	}
	var where []string
	var args []any
	idx := 1
	if filter.UserID != nil && *filter.UserID > 0 {
		where = append(where, fmt.Sprintf("g.user_id = $%d", idx))
		args = append(args, *filter.UserID)
		idx++
	}
	if filter.LotID != nil && *filter.LotID > 0 {
		where = append(where, fmt.Sprintf("g.lot_id = $%d", idx))
		args = append(args, *filter.LotID)
		idx++
	}
	if et := strings.TrimSpace(filter.EntryType); et != "" {
		where = append(where, fmt.Sprintf("g.entry_type = $%d", idx))
		args = append(args, et)
		idx++
	}
	if st := strings.TrimSpace(filter.SourceType); st != "" {
		where = append(where, fmt.Sprintf("g.source_type = $%d", idx))
		args = append(args, st)
		idx++
	}
	if reqID := strings.TrimSpace(filter.RequestID); reqID != "" {
		where = append(where, fmt.Sprintf("g.request_id = $%d", idx))
		args = append(args, reqID)
		idx++
	}
	whereSQL := ""
	if len(where) > 0 {
		whereSQL = "WHERE " + strings.Join(where, " AND ")
	}

	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM gift_wallet_ledger g "+whereSQL, args...).Scan(&total); err != nil {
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
		SELECT g.id, g.user_id, COALESCE(u.email, ''), g.lot_id, g.entry_type,
		       g.amount::double precision, g.balance_after_lot::double precision,
		       g.request_id, g.api_key_id, g.usage_log_id,
		       g.gift_multiplier::double precision, g.gift_offset_cost::double precision,
		       g.source_type, g.campaign_id, g.reason, g.operator_id, g.created_at
		FROM gift_wallet_ledger g
		LEFT JOIN users u ON u.id = g.user_id
		%s
		ORDER BY g.created_at DESC, g.id DESC
		LIMIT $%d OFFSET $%d
	`, whereSQL, idx, idx+1), args...)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.GiftWalletLedgerEntry, 0)
	for rows.Next() {
		var item service.GiftWalletLedgerEntry
		if err := rows.Scan(
			&item.ID, &item.UserID, &item.UserEmail, &item.LotID, &item.EntryType,
			&item.Amount, &item.BalanceAfterLot,
			&item.RequestID, &item.APIKeyID, &item.UsageLogID,
			&item.GiftMultiplier, &item.GiftOffsetCost,
			&item.SourceType, &item.CampaignID, &item.Reason, &item.OperatorID, &item.CreatedAt,
		); err != nil {
			return nil, nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return items, buildGiftPaginationResult(total, page, pageSize), nil
}

func nullableString(s string) *string {
	t := strings.TrimSpace(s)
	if t == "" {
		return nil
	}
	return &t
}

func buildGiftPaginationResult(total int64, page, pageSize int) *pagination.PaginationResult {
	pages := 0
	if pageSize > 0 && total > 0 {
		pages = int((total + int64(pageSize) - 1) / int64(pageSize))
	}
	return &pagination.PaginationResult{
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Pages:    pages,
	}
}

// ---- Redis cache for per-user available gift wallet balance ----

const giftBalanceCacheKeyPrefix = "billing:gift_balance:"

type giftWalletBalanceCache struct {
	rdb *redis.Client
}

func NewGiftWalletBalanceCache(rdb *redis.Client) service.GiftWalletBalanceCache {
	if rdb == nil {
		return nil
	}
	return &giftWalletBalanceCache{rdb: rdb}
}

func giftBalanceCacheKey(userID int64) string {
	return giftBalanceCacheKeyPrefix + strconv.FormatInt(userID, 10)
}

func (c *giftWalletBalanceCache) GetUserGiftBalance(ctx context.Context, userID int64) (float64, bool, error) {
	if c == nil || c.rdb == nil {
		return 0, false, nil
	}
	raw, err := c.rdb.Get(ctx, giftBalanceCacheKey(userID)).Result()
	if errors.Is(err, redis.Nil) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, false, err
	}
	return v, true, nil
}

func (c *giftWalletBalanceCache) SetUserGiftBalance(ctx context.Context, userID int64, balance float64, ttl time.Duration) error {
	if c == nil || c.rdb == nil {
		return nil
	}
	return c.rdb.Set(ctx, giftBalanceCacheKey(userID), strconv.FormatFloat(balance, 'f', 8, 64), ttl).Err()
}

func (c *giftWalletBalanceCache) InvalidateUserGiftBalance(ctx context.Context, userID int64) error {
	if c == nil || c.rdb == nil {
		return nil
	}
	return c.rdb.Del(ctx, giftBalanceCacheKey(userID)).Err()
}
