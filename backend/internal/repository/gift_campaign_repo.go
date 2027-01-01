package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
	"github.com/shopspring/decimal"
)

type giftCampaignRepository struct {
	db *sql.DB
}

func NewGiftCampaignRepository(sqlDB *sql.DB) service.GiftCampaignRepository {
	return &giftCampaignRepository{db: sqlDB}
}

const giftCampaignSelectCols = `
	id, campaign_key, name, campaign_type, status, starts_at, ends_at,
	register_bonus_usd::double precision, invitee_bonus_usd::double precision, inviter_bonus_usd::double precision,
	invite_reward_enabled, validity_days,
	total_budget_usd::double precision, daily_grant_cap_usd::double precision,
	inviter_daily_cap, inviter_total_cap, inviter_overrides,
	daily_grant_alert_usd::double precision, daily_consume_alert_usd::double precision,
	granted_total_usd::double precision, reserved_total_usd::double precision,
	created_by, updated_by, created_at, updated_at
`

type giftCampaignScanner interface {
	Scan(dest ...any) error
}

func scanGiftCampaign(sc giftCampaignScanner) (*service.GiftCampaign, error) {
	var (
		c                 service.GiftCampaign
		endsAt            sql.NullTime
		totalBudget       sql.NullFloat64
		dailyGrantCap     sql.NullFloat64
		inviterDailyCap   sql.NullInt64
		inviterTotalCap   sql.NullInt64
		overridesRaw      []byte
		dailyGrantAlert   sql.NullFloat64
		dailyConsumeAlert sql.NullFloat64
		createdBy         sql.NullInt64
		updatedBy         sql.NullInt64
	)
	if err := sc.Scan(
		&c.ID, &c.CampaignKey, &c.Name, &c.CampaignType, &c.Status, &c.StartsAt, &endsAt,
		&c.RegisterBonusUSD, &c.InviteeBonusUSD, &c.InviterBonusUSD,
		&c.InviteRewardEnabled, &c.ValidityDays,
		&totalBudget, &dailyGrantCap,
		&inviterDailyCap, &inviterTotalCap, &overridesRaw,
		&dailyGrantAlert, &dailyConsumeAlert,
		&c.GrantedTotalUSD, &c.ReservedTotalUSD,
		&createdBy, &updatedBy, &c.CreatedAt, &c.UpdatedAt,
	); err != nil {
		return nil, err
	}
	if endsAt.Valid {
		t := endsAt.Time
		c.EndsAt = &t
	}
	if totalBudget.Valid {
		v := totalBudget.Float64
		c.TotalBudgetUSD = &v
	}
	if dailyGrantCap.Valid {
		v := dailyGrantCap.Float64
		c.DailyGrantCapUSD = &v
	}
	if inviterDailyCap.Valid {
		v := int(inviterDailyCap.Int64)
		c.InviterDailyCap = &v
	}
	if inviterTotalCap.Valid {
		v := int(inviterTotalCap.Int64)
		c.InviterTotalCap = &v
	}
	c.InviterOverrides = map[string]service.InviterQuotaOverride{}
	if len(overridesRaw) > 0 {
		_ = json.Unmarshal(overridesRaw, &c.InviterOverrides)
	}
	if dailyGrantAlert.Valid {
		v := dailyGrantAlert.Float64
		c.DailyGrantAlertUSD = &v
	}
	if dailyConsumeAlert.Valid {
		v := dailyConsumeAlert.Float64
		c.DailyConsumeAlertUSD = &v
	}
	if createdBy.Valid {
		v := createdBy.Int64
		c.CreatedBy = &v
	}
	if updatedBy.Valid {
		v := updatedBy.Int64
		c.UpdatedBy = &v
	}
	return &c, nil
}

func mapGiftCampaignPQErr(err error) error {
	var pqErr *pq.Error
	if !errors.As(err, &pqErr) || pqErr.Code != "23505" {
		return err
	}
	switch pqErr.Constraint {
	case "uq_gift_campaigns_single_active_main":
		return service.ErrGiftCampaignActiveConflict
	case "gift_campaigns_campaign_key_key":
		return service.ErrGiftCampaignKeyConflict
	default:
		return err
	}
}

func (r *giftCampaignRepository) ExpireEndedCampaigns(ctx context.Context, now time.Time) (int64, error) {
	if r == nil || r.db == nil {
		return 0, nil
	}
	res, err := r.db.ExecContext(ctx, `
		UPDATE gift_campaigns
		SET status = 'ended', updated_at = $1
		WHERE status IN ('active', 'paused')
		  AND ends_at IS NOT NULL
		  AND ends_at <= $1
	`, now)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

func (r *giftCampaignRepository) ListCampaigns(ctx context.Context, status string, params pagination.PaginationParams) ([]service.GiftCampaign, *pagination.PaginationResult, error) {
	if r == nil || r.db == nil {
		return []service.GiftCampaign{}, &pagination.PaginationResult{}, nil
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
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM gift_campaigns "+whereSQL, args...).Scan(&total); err != nil {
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
		FROM gift_campaigns
		%s
		ORDER BY CASE WHEN status = 'active' THEN 0 WHEN status = 'paused' THEN 1 WHEN status = 'draft' THEN 2 ELSE 3 END,
		         starts_at DESC, id DESC
		LIMIT $%d OFFSET $%d
	`, giftCampaignSelectCols, whereSQL, idx, idx+1), args...)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.GiftCampaign, 0)
	for rows.Next() {
		item, err := scanGiftCampaign(rows)
		if err != nil {
			return nil, nil, err
		}
		items = append(items, *item)
	}
	return items, buildGiftPaginationResult(total, page, pageSize), rows.Err()
}

func (r *giftCampaignRepository) GetByID(ctx context.Context, id int64) (*service.GiftCampaign, error) {
	if r == nil || r.db == nil || id <= 0 {
		return nil, nil
	}
	row := r.db.QueryRowContext(ctx, "SELECT "+giftCampaignSelectCols+" FROM gift_campaigns WHERE id = $1", id)
	c, err := scanGiftCampaign(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return c, err
}

func (r *giftCampaignRepository) GetActiveMainCampaign(ctx context.Context, at time.Time) (*service.GiftCampaign, error) {
	if r == nil || r.db == nil {
		return nil, nil
	}
	row := r.db.QueryRowContext(ctx, `
		SELECT `+giftCampaignSelectCols+`
		FROM gift_campaigns
		WHERE campaign_type = $1
		  AND status = 'active'
		  AND starts_at <= $2
		  AND (ends_at IS NULL OR ends_at > $2)
		ORDER BY id DESC
		LIMIT 1
	`, service.GiftCampaignTypeRegisterInvite, at)
	c, err := scanGiftCampaign(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return c, err
}

func (r *giftCampaignRepository) HasAnyMainCampaign(ctx context.Context) (bool, error) {
	if r == nil || r.db == nil {
		return false, nil
	}
	var exists bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM gift_campaigns WHERE campaign_type = $1)
	`, service.GiftCampaignTypeRegisterInvite).Scan(&exists)
	return exists, err
}

func (r *giftCampaignRepository) FindPrePauseCampaignForSignup(ctx context.Context, signupAt time.Time) (*service.GiftCampaign, error) {
	if r == nil || r.db == nil {
		return nil, nil
	}
	row := r.db.QueryRowContext(ctx, `
		SELECT `+giftCampaignSelectCols+`
		FROM gift_campaigns c
		WHERE c.campaign_type = $1
		  AND c.status IN ('paused', 'ended')
		  AND c.starts_at <= $2
		  AND (c.ends_at IS NULL OR c.ends_at > $2)
		  AND EXISTS (
		      SELECT 1 FROM gift_campaign_config_audit a
		      WHERE a.campaign_id = c.id
		        AND a.action IN ('pause', 'end', 'auto_pause_budget')
		        AND a.effective_at > $2
		  )
		ORDER BY c.starts_at DESC, c.id DESC
		LIMIT 1
	`, service.GiftCampaignTypeRegisterInvite, signupAt)
	c, err := scanGiftCampaign(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return c, err
}

func insertCampaignConfigAuditTx(
	ctx context.Context,
	tx *sql.Tx,
	campaignID int64,
	operatorID *int64,
	action, reason string,
	beforeObj, afterObj any,
	now time.Time,
) error {
	beforeJSON := []byte("{}")
	if beforeObj != nil {
		if b, err := json.Marshal(beforeObj); err == nil {
			beforeJSON = b
		}
	}
	afterJSON := []byte("{}")
	if afterObj != nil {
		if b, err := json.Marshal(afterObj); err == nil {
			afterJSON = b
		}
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO gift_campaign_config_audit (
			campaign_id, operator_id, action, effective_at, reason, before_snapshot, after_snapshot, created_at
		) VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7::jsonb, $4)
	`, campaignID, operatorID, action, now, reason, string(beforeJSON), string(afterJSON))
	return err
}

func (r *giftCampaignRepository) CreateCampaign(ctx context.Context, c *service.GiftCampaign, operatorID int64, reason string, now time.Time) (*service.GiftCampaign, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	ovJSON, _ := json.Marshal(c.InviterOverrides)
	var opPtr *int64
	if operatorID > 0 {
		opPtr = &operatorID
	}

	row := tx.QueryRowContext(ctx, `
		INSERT INTO gift_campaigns (
			campaign_key, name, campaign_type, status, starts_at, ends_at,
			register_bonus_usd, invitee_bonus_usd, inviter_bonus_usd,
			invite_reward_enabled, validity_days,
			total_budget_usd, daily_grant_cap_usd,
			inviter_daily_cap, inviter_total_cap, inviter_overrides,
			daily_grant_alert_usd, daily_consume_alert_usd,
			created_by, updated_by, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9,
			$10, $11,
			$12, $13,
			$14, $15, $16::jsonb,
			$17, $18,
			$19, $19, $20, $20
		)
		RETURNING `+giftCampaignSelectCols,
		c.CampaignKey, c.Name, c.CampaignType, c.Status, c.StartsAt, c.EndsAt,
		c.RegisterBonusUSD, c.InviteeBonusUSD, c.InviterBonusUSD,
		c.InviteRewardEnabled, c.ValidityDays,
		c.TotalBudgetUSD, c.DailyGrantCapUSD,
		c.InviterDailyCap, c.InviterTotalCap, string(ovJSON),
		c.DailyGrantAlertUSD, c.DailyConsumeAlertUSD,
		opPtr, now,
	)
	created, err := scanGiftCampaign(row)
	if err != nil {
		return nil, mapGiftCampaignPQErr(err)
	}
	if err := insertCampaignConfigAuditTx(ctx, tx, created.ID, opPtr, "create", reason, nil, created, now); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return created, nil
}

func (r *giftCampaignRepository) UpdateCampaign(ctx context.Context, c *service.GiftCampaign, operatorID int64, reason string, now time.Time) (*service.GiftCampaign, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	beforeRow := tx.QueryRowContext(ctx, "SELECT "+giftCampaignSelectCols+" FROM gift_campaigns WHERE id = $1 FOR UPDATE", c.ID)
	before, err := scanGiftCampaign(beforeRow)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrGiftCampaignNotFound
	}
	if err != nil {
		return nil, err
	}

	ovJSON, _ := json.Marshal(c.InviterOverrides)
	var opPtr *int64
	if operatorID > 0 {
		opPtr = &operatorID
	}

	// Never clear granted_total_usd / reserved_total_usd or existing counters/lots on config updates.
	afterRow := tx.QueryRowContext(ctx, `
		UPDATE gift_campaigns
		SET name = $2,
		    starts_at = $3,
		    ends_at = $4,
		    register_bonus_usd = $5,
		    invitee_bonus_usd = $6,
		    inviter_bonus_usd = $7,
		    invite_reward_enabled = $8,
		    validity_days = $9,
		    total_budget_usd = $10,
		    daily_grant_cap_usd = $11,
		    inviter_daily_cap = $12,
		    inviter_total_cap = $13,
		    inviter_overrides = $14::jsonb,
		    daily_grant_alert_usd = $15,
		    daily_consume_alert_usd = $16,
		    updated_by = $17,
		    updated_at = $18
		WHERE id = $1
		RETURNING `+giftCampaignSelectCols,
		c.ID, c.Name, c.StartsAt, c.EndsAt,
		c.RegisterBonusUSD, c.InviteeBonusUSD, c.InviterBonusUSD,
		c.InviteRewardEnabled, c.ValidityDays,
		c.TotalBudgetUSD, c.DailyGrantCapUSD,
		c.InviterDailyCap, c.InviterTotalCap, string(ovJSON),
		c.DailyGrantAlertUSD, c.DailyConsumeAlertUSD,
		opPtr, now,
	)
	after, err := scanGiftCampaign(afterRow)
	if err != nil {
		return nil, mapGiftCampaignPQErr(err)
	}
	if err := insertCampaignConfigAuditTx(ctx, tx, after.ID, opPtr, "update", reason, before, after, now); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return after, nil
}

func (r *giftCampaignRepository) SetCampaignStatus(ctx context.Context, id int64, nextStatus string, operatorID int64, reason string, now time.Time) (*service.GiftCampaign, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	beforeRow := tx.QueryRowContext(ctx, "SELECT "+giftCampaignSelectCols+" FROM gift_campaigns WHERE id = $1 FOR UPDATE", id)
	before, err := scanGiftCampaign(beforeRow)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrGiftCampaignNotFound
	}
	if err != nil {
		return nil, err
	}
	if before.Status == service.GiftCampaignStatusEnded && nextStatus == service.GiftCampaignStatusActive {
		return nil, service.ErrGiftCampaignInvalidState
	}

	var opPtr *int64
	if operatorID > 0 {
		opPtr = &operatorID
	}

	afterRow := tx.QueryRowContext(ctx, `
		UPDATE gift_campaigns
		SET status = $2, updated_by = $3, updated_at = $4
		WHERE id = $1
		RETURNING `+giftCampaignSelectCols,
		id, nextStatus, opPtr, now,
	)
	after, err := scanGiftCampaign(afterRow)
	if err != nil {
		return nil, mapGiftCampaignPQErr(err)
	}

	action := "status_change"
	switch nextStatus {
	case service.GiftCampaignStatusActive:
		action = "activate"
	case service.GiftCampaignStatusPaused:
		action = "pause"
	case service.GiftCampaignStatusEnded:
		action = "end"
	}
	if err := insertCampaignConfigAuditTx(ctx, tx, after.ID, opPtr, action, reason, before, after, now); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return after, nil
}

func (r *giftCampaignRepository) ListConfigAudit(ctx context.Context, campaignID int64, params pagination.PaginationParams) ([]service.GiftCampaignConfigAudit, *pagination.PaginationResult, error) {
	if r == nil || r.db == nil {
		return []service.GiftCampaignConfigAudit{}, &pagination.PaginationResult{}, nil
	}
	var total int64
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM gift_campaign_config_audit WHERE campaign_id = $1`, campaignID).Scan(&total); err != nil {
		return nil, nil, err
	}
	page := params.Page
	if page < 1 {
		page = 1
	}
	pageSize := params.Limit()
	offset := params.Offset()

	rows, err := r.db.QueryContext(ctx, `
		SELECT a.id, a.campaign_id, a.operator_id, COALESCE(u.email, ''), a.action,
		       a.effective_at, a.reason, a.before_snapshot, a.after_snapshot, a.created_at
		FROM gift_campaign_config_audit a
		LEFT JOIN users u ON u.id = a.operator_id
		WHERE a.campaign_id = $1
		ORDER BY a.created_at DESC, a.id DESC
		LIMIT $2 OFFSET $3
	`, campaignID, pageSize, offset)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.GiftCampaignConfigAudit, 0)
	for rows.Next() {
		var (
			item      service.GiftCampaignConfigAudit
			opID      sql.NullInt64
			beforeRaw []byte
			afterRaw  []byte
		)
		if err := rows.Scan(
			&item.ID, &item.CampaignID, &opID, &item.OperatorEmail, &item.Action,
			&item.EffectiveAt, &item.Reason, &beforeRaw, &afterRaw, &item.CreatedAt,
		); err != nil {
			return nil, nil, err
		}
		if opID.Valid {
			v := opID.Int64
			item.OperatorID = &v
		}
		item.BeforeSnapshot = map[string]any{}
		if len(beforeRaw) > 0 {
			_ = json.Unmarshal(beforeRaw, &item.BeforeSnapshot)
		}
		item.AfterSnapshot = map[string]any{}
		if len(afterRaw) > 0 {
			_ = json.Unmarshal(afterRaw, &item.AfterSnapshot)
		}
		items = append(items, item)
	}
	return items, buildGiftPaginationResult(total, page, pageSize), rows.Err()
}

// ---- Atomic Settlement & Reservation Helpers ----

type lockedActivationRow struct {
	ID                 int64
	CampaignID         sql.NullInt64
	UserID             int64
	UserCreatedAt      time.Time
	InviterUserID      sql.NullInt64
	Status             string
	RiskFacts          map[string]any
	BaseRewardUSD      decimal.Decimal
	InviteeRewardUSD   decimal.Decimal
	InviterRewardUSD   decimal.Decimal
	BaseRewardStatus   string
	InviteRewardStatus string
	ReservedStatDate   sql.NullString
	BaseLotID          sql.NullInt64
	InviteeLotID       sql.NullInt64
	InviterLotID       sql.NullInt64
}

func loadActivationRowForUpdateTx(ctx context.Context, tx *sql.Tx, activationID int64) (*lockedActivationRow, error) {
	var (
		row        lockedActivationRow
		factsRaw   []byte
		baseStr    string
		inviteeStr string
		inviterStr string
	)
	err := tx.QueryRowContext(ctx, `
		SELECT a.id, a.campaign_id, a.user_id, u.created_at, a.inviter_user_id,
		       a.status, a.risk_facts,
		       a.base_reward_usd::text, a.invitee_reward_usd::text, a.inviter_reward_usd::text,
		       a.base_reward_status, a.invite_reward_status,
		       to_char(a.reserved_stat_date, 'YYYY-MM-DD'),
		       a.base_lot_id, a.invitee_lot_id, a.inviter_lot_id
		FROM gift_newcomer_activations a
		JOIN users u ON u.id = a.user_id
		WHERE a.id = $1
		FOR UPDATE OF a
	`, activationID).Scan(
		&row.ID, &row.CampaignID, &row.UserID, &row.UserCreatedAt, &row.InviterUserID,
		&row.Status, &factsRaw,
		&baseStr, &inviteeStr, &inviterStr,
		&row.BaseRewardStatus, &row.InviteRewardStatus,
		&row.ReservedStatDate,
		&row.BaseLotID, &row.InviteeLotID, &row.InviterLotID,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	row.RiskFacts = map[string]any{}
	if len(factsRaw) > 0 {
		_ = json.Unmarshal(factsRaw, &row.RiskFacts)
	}
	row.BaseRewardUSD, _ = decimal.NewFromString(baseStr)
	row.InviteeRewardUSD, _ = decimal.NewFromString(inviteeStr)
	row.InviterRewardUSD, _ = decimal.NewFromString(inviterStr)
	return &row, nil
}

func (r *giftCampaignRepository) peekCampaignIDForActivation(ctx context.Context, activationID int64) (int64, error) {
	var (
		cid           sql.NullInt64
		userCreatedAt time.Time
	)
	err := r.db.QueryRowContext(ctx, `
		SELECT a.campaign_id, u.created_at
		FROM gift_newcomer_activations a
		JOIN users u ON u.id = a.user_id
		WHERE a.id = $1
	`, activationID).Scan(&cid, &userCreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if cid.Valid && cid.Int64 > 0 {
		return cid.Int64, nil
	}
	if active, err := r.GetActiveMainCampaign(ctx, userCreatedAt.UTC()); err == nil && active != nil {
		return active.ID, nil
	}
	if prePause, err := r.FindPrePauseCampaignForSignup(ctx, userCreatedAt.UTC()); err == nil && prePause != nil {
		return prePause.ID, nil
	}
	return 0, nil
}

func lockDailyCounterTx(ctx context.Context, tx *sql.Tx, campaignID int64, statDate string, now time.Time) (reserved, granted decimal.Decimal, err error) {
	if _, err = tx.ExecContext(ctx, `
		INSERT INTO gift_campaign_daily_counters (campaign_id, stat_date, reserved_usd, granted_usd, updated_at)
		VALUES ($1, $2::date, 0, 0, $3)
		ON CONFLICT (campaign_id, stat_date) DO NOTHING
	`, campaignID, statDate, now); err != nil {
		return decimal.Zero, decimal.Zero, err
	}
	var resStr, grStr string
	if err = tx.QueryRowContext(ctx, `
		SELECT reserved_usd::text, granted_usd::text
		FROM gift_campaign_daily_counters
		WHERE campaign_id = $1 AND stat_date = $2::date
		FOR UPDATE
	`, campaignID, statDate).Scan(&resStr, &grStr); err != nil {
		return decimal.Zero, decimal.Zero, err
	}
	reserved, _ = decimal.NewFromString(resStr)
	granted, _ = decimal.NewFromString(grStr)
	return reserved, granted, nil
}

type inviterQuotaRow struct {
	Reserved int
	Granted  int
}

// lockInviterQuotasTx locks the campaign-total sentinel row ('1970-01-01') FIRST,
// then the daily statDate row, guaranteeing deterministic lock order.
func lockInviterQuotasTx(ctx context.Context, tx *sql.Tx, campaignID, inviterUserID int64, statDate string, now time.Time) (totalRow, dailyRow inviterQuotaRow, err error) {
	dates := []string{service.GiftCampaignTotalQuotaSentinelDate}
	if statDate != "" && statDate != service.GiftCampaignTotalQuotaSentinelDate {
		dates = append(dates, statDate)
	}
	for _, d := range dates {
		if _, err = tx.ExecContext(ctx, `
			INSERT INTO gift_campaign_inviter_quotas (campaign_id, inviter_user_id, stat_date, reserved_count, granted_count, updated_at)
			VALUES ($1, $2, $3::date, 0, 0, $4)
			ON CONFLICT (campaign_id, inviter_user_id, stat_date) DO NOTHING
		`, campaignID, inviterUserID, d, now); err != nil {
			return totalRow, dailyRow, err
		}
	}
	if err = tx.QueryRowContext(ctx, `
		SELECT reserved_count, granted_count
		FROM gift_campaign_inviter_quotas
		WHERE campaign_id = $1 AND inviter_user_id = $2 AND stat_date = $3::date
		FOR UPDATE
	`, campaignID, inviterUserID, service.GiftCampaignTotalQuotaSentinelDate).Scan(&totalRow.Reserved, &totalRow.Granted); err != nil {
		return totalRow, dailyRow, err
	}
	if statDate != "" && statDate != service.GiftCampaignTotalQuotaSentinelDate {
		if err = tx.QueryRowContext(ctx, `
			SELECT reserved_count, granted_count
			FROM gift_campaign_inviter_quotas
			WHERE campaign_id = $1 AND inviter_user_id = $2 AND stat_date = $3::date
			FOR UPDATE
		`, campaignID, inviterUserID, statDate).Scan(&dailyRow.Reserved, &dailyRow.Granted); err != nil {
			return totalRow, dailyRow, err
		}
	}
	return totalRow, dailyRow, nil
}

// insertIdempotentGiftLotTx inserts a gift_wallet_lots row keyed by (source_type, source_ref_id).
// On retry conflict, it returns the existing lot ID with created=false without double-crediting.
func insertIdempotentGiftLotTx(
	ctx context.Context,
	tx *sql.Tx,
	userID int64,
	sourceType string,
	campaignID int64,
	sourceRefID string,
	amount decimal.Decimal,
	expiresAt *time.Time,
	reason string,
	operatorID *int64,
	now time.Time,
) (lotID int64, created bool, err error) {
	if amount.LessThanOrEqual(decimal.Zero) {
		return 0, false, nil
	}
	amtF, _ := amount.Round(service.UsageBillingMonetaryScale).Float64()
	err = tx.QueryRowContext(ctx, `
		INSERT INTO gift_wallet_lots (
			user_id, source_type, campaign_id, source_ref_id,
			initial_amount, remaining_amount, expires_at,
			status, reason, operator_id, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $5, $6, 'active', $7, $8, $9, $9)
		ON CONFLICT (source_type, source_ref_id)
		WHERE source_ref_id IS NOT NULL AND source_ref_id <> ''
		DO NOTHING
		RETURNING id
	`, userID, sourceType, campaignID, sourceRefID, amtF, expiresAt, nullableString(reason), operatorID, now).Scan(&lotID)
	if err == nil {
		if _, lErr := tx.ExecContext(ctx, `
			INSERT INTO gift_wallet_ledger (
				user_id, lot_id, entry_type, amount, balance_after_lot,
				source_type, campaign_id, reason, operator_id, created_at
			) VALUES ($1, $2, $3, $4, $4, $5, $6, $7, $8, $9)
		`, userID, lotID, service.GiftLedgerEntryGrant, amtF, sourceType, campaignID, nullableString(reason), operatorID, now); lErr != nil {
			return 0, false, lErr
		}
		return lotID, true, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, false, err
	}
	// Idempotent replay: find existing lot ID.
	if err := tx.QueryRowContext(ctx, `
		SELECT id FROM gift_wallet_lots WHERE source_type = $1 AND source_ref_id = $2
	`, sourceType, sourceRefID).Scan(&lotID); err != nil {
		return 0, false, err
	}
	return lotID, false, nil
}

func computeLotExpiry(validityDays int, now time.Time) *time.Time {
	if validityDays <= 0 {
		return nil
	}
	t := now.UTC().AddDate(0, 0, validityDays)
	return &t
}

func isInviterEligibleTx(ctx context.Context, tx *sql.Tx, campaign *service.GiftCampaign, inviteeUserID, inviterUserID int64) (bool, string, error) {
	if !campaign.InviteRewardEnabled {
		return false, "invite_reward_disabled", nil
	}
	if inviterUserID <= 0 || inviterUserID == inviteeUserID {
		return false, "no_valid_inviter", nil
	}
	var (
		invStatus    string
		invCreatedAt time.Time
	)
	err := tx.QueryRowContext(ctx, `
		SELECT status, created_at FROM users WHERE id = $1 AND deleted_at IS NULL
	`, inviterUserID).Scan(&invStatus, &invCreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return false, "inviter_not_found", nil
	}
	if err != nil {
		return false, "", err
	}
	if invStatus != service.StatusActive {
		return false, "inviter_inactive", nil
	}
	// Per PRD §1: if inviter is themselves a campaign-era newcomer (>= starts_at),
	// the inviter must already be approved before earning invite bonuses.
	if !invCreatedAt.Before(campaign.StartsAt) {
		var invActStatus string
		err := tx.QueryRowContext(ctx, `
			SELECT status FROM gift_newcomer_activations WHERE user_id = $1
		`, inviterUserID).Scan(&invActStatus)
		if errors.Is(err, sql.ErrNoRows) || invActStatus != service.GiftActivationStatusApproved {
			return false, "inviter_not_activated", nil
		}
		if err != nil {
			return false, "", err
		}
	}
	return true, "", nil
}

func (r *giftCampaignRepository) SettleOnQQActivated(ctx context.Context, activationID int64, grantEnabled bool, now time.Time) (*service.GiftCampaignSettlementResult, error) {
	if r == nil || r.db == nil || activationID <= 0 {
		return nil, nil
	}
	campaignID, err := r.peekCampaignIDForActivation(ctx, activationID)
	if err != nil || campaignID <= 0 {
		return nil, err
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	// Lock order: 1) gift_campaigns -> 2) gift_newcomer_activations -> 3) daily_counters -> 4) inviter_quotas.
	campaign, err := scanGiftCampaign(tx.QueryRowContext(ctx, "SELECT "+giftCampaignSelectCols+" FROM gift_campaigns WHERE id = $1 FOR UPDATE", campaignID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	act, err := loadActivationRowForUpdateTx(ctx, tx, activationID)
	if err != nil || act == nil {
		return nil, err
	}
	// Idempotency guard: already settled once.
	if act.BaseRewardStatus != service.GiftRewardStatusNone {
		_ = tx.Commit()
		updated, getErr := (&giftActivationRepository{db: r.db}).GetByID(ctx, activationID)
		return &service.GiftCampaignSettlementResult{Activation: updated}, getErr
	}
	if !grantEnabled {
		_ = tx.Commit()
		updated, getErr := (&giftActivationRepository{db: r.db}).GetByID(ctx, activationID)
		return &service.GiftCampaignSettlementResult{Activation: updated}, getErr
	}

	statDate := now.UTC().Format("2006-01-02")
	dailyReserved, dailyGranted, err := lockDailyCounterTx(ctx, tx, campaign.ID, statDate, now)
	if err != nil {
		return nil, err
	}

	baseAmt := decimal.NewFromFloat(campaign.RegisterBonusUSD).Round(service.UsageBillingMonetaryScale)
	inviteeAmt := decimal.NewFromFloat(campaign.InviteeBonusUSD).Round(service.UsageBillingMonetaryScale)
	inviterAmt := decimal.NewFromFloat(campaign.InviterBonusUSD).Round(service.UsageBillingMonetaryScale)
	invitePairAmt := inviteeAmt.Add(inviterAmt)

	inviteEligible := false
	inviteSkipReason := ""
	var inviterID int64
	if act.InviterUserID.Valid && act.InviterUserID.Int64 > 0 {
		inviterID = act.InviterUserID.Int64
		ok, reason, err := isInviterEligibleTx(ctx, tx, campaign, act.UserID, inviterID)
		if err != nil {
			return nil, err
		}
		if ok {
			totalQ, dailyQ, err := lockInviterQuotasTx(ctx, tx, campaign.ID, inviterID, statDate, now)
			if err != nil {
				return nil, err
			}
			dailyCap, totalCap := campaign.EffectiveInviterCaps(inviterID)
			switch {
			case dailyCap > 0 && dailyQ.Reserved+dailyQ.Granted+1 > dailyCap:
				inviteSkipReason = "inviter_daily_cap_reached"
			case totalCap > 0 && totalQ.Reserved+totalQ.Granted+1 > totalCap:
				inviteSkipReason = "inviter_total_cap_reached"
			default:
				inviteEligible = invitePairAmt.GreaterThan(decimal.Zero)
			}
		} else {
			inviteSkipReason = reason
		}
	}

	// Check optional global budget & daily grant caps (nil/0 = unlimited).
	curCampCommitted := decimal.NewFromFloat(campaign.GrantedTotalUSD).Add(decimal.NewFromFloat(campaign.ReservedTotalUSD))
	curDailyCommitted := dailyReserved.Add(dailyGranted)
	canAfford := func(need decimal.Decimal) bool {
		if need.LessThanOrEqual(decimal.Zero) {
			return true
		}
		if campaign.TotalBudgetUSD != nil && *campaign.TotalBudgetUSD > 0 {
			capDec := decimal.NewFromFloat(*campaign.TotalBudgetUSD)
			if curCampCommitted.Add(need).GreaterThan(capDec) {
				return false
			}
		}
		if campaign.DailyGrantCapUSD != nil && *campaign.DailyGrantCapUSD > 0 {
			capDec := decimal.NewFromFloat(*campaign.DailyGrantCapUSD)
			if curDailyCommitted.Add(need).GreaterThan(capDec) {
				return false
			}
		}
		return true
	}

	baseEligible := baseAmt.GreaterThan(decimal.Zero)
	if inviteEligible {
		if !canAfford(baseAmt.Add(invitePairAmt)) {
			// Fall back to checking whether base reward alone fits remaining budget.
			inviteEligible = false
			inviteSkipReason = "campaign_budget_or_daily_cap_reached"
			if !canAfford(baseAmt) {
				baseEligible = false
			}
		}
	} else if baseEligible && !canAfford(baseAmt) {
		baseEligible = false
	}

	inviteOnlyReview, _ := act.RiskFacts["invite_only_review"].(bool)

	var (
		baseStatus        = service.GiftRewardStatusNone
		inviteStatus      = service.GiftRewardStatusNone
		finalBaseAmt      = decimal.Zero
		finalInviteeAmt   = decimal.Zero
		finalInviterAmt   = decimal.Zero
		addGranted        = decimal.Zero
		addReserved       = decimal.Zero
		inviterAddGrant   = 0
		inviterAddReserve = 0
		baseLotID         *int64
		inviteeLotID      *int64
		inviterLotID      *int64
		invalidatedUIDs   []int64
		eventType         = "rewards_settled"
	)

	if !baseEligible && baseAmt.GreaterThan(decimal.Zero) {
		baseStatus = service.GiftRewardStatusSkipped
	}
	if !inviteEligible && inviterID > 0 && inviteSkipReason != "" {
		inviteStatus = service.GiftRewardStatusSkipped
	}

	expiresAt := computeLotExpiry(campaign.ValidityDays, now)

	switch {
	case act.Status == service.GiftActivationStatusApproved:
		eventType = "rewards_granted"
		if baseEligible {
			ref := fmt.Sprintf("register:act:%d", act.ID)
			lid, created, err := insertIdempotentGiftLotTx(ctx, tx, act.UserID, service.GiftSourceRegister, campaign.ID, ref, baseAmt, expiresAt, "新人注册活动赠金", nil, now)
			if err != nil {
				return nil, err
			}
			baseLotID = &lid
			baseStatus = service.GiftRewardStatusGranted
			finalBaseAmt = baseAmt
			if created {
				addGranted = addGranted.Add(baseAmt)
				invalidatedUIDs = append(invalidatedUIDs, act.UserID)
			}
		}
		if inviteEligible {
			refInvitee := fmt.Sprintf("invite:act:%d:invitee", act.ID)
			lid2, created2, err := insertIdempotentGiftLotTx(ctx, tx, act.UserID, service.GiftSourceInvite, campaign.ID, refInvitee, inviteeAmt, expiresAt, "受邀新人加赠", nil, now)
			if err != nil {
				return nil, err
			}
			refInviter := fmt.Sprintf("invite:act:%d:inviter", act.ID)
			lid3, created3, err := insertIdempotentGiftLotTx(ctx, tx, inviterID, service.GiftSourceInvite, campaign.ID, refInviter, inviterAmt, expiresAt, "邀请好友活动奖励", nil, now)
			if err != nil {
				return nil, err
			}
			inviteeLotID = &lid2
			inviterLotID = &lid3
			inviteStatus = service.GiftRewardStatusGranted
			finalInviteeAmt = inviteeAmt
			finalInviterAmt = inviterAmt
			if created2 {
				addGranted = addGranted.Add(inviteeAmt)
				invalidatedUIDs = append(invalidatedUIDs, act.UserID)
			}
			if created3 {
				addGranted = addGranted.Add(inviterAmt)
				inviterAddGrant = 1
				invalidatedUIDs = append(invalidatedUIDs, inviterID)
			}
		}

	case act.Status == service.GiftActivationStatusPendingReview && inviteOnlyReview:
		eventType = "base_granted_invite_reserved"
		if baseEligible {
			ref := fmt.Sprintf("register:act:%d", act.ID)
			lid, created, err := insertIdempotentGiftLotTx(ctx, tx, act.UserID, service.GiftSourceRegister, campaign.ID, ref, baseAmt, expiresAt, "新人注册活动赠金", nil, now)
			if err != nil {
				return nil, err
			}
			baseLotID = &lid
			baseStatus = service.GiftRewardStatusGranted
			finalBaseAmt = baseAmt
			if created {
				addGranted = addGranted.Add(baseAmt)
				invalidatedUIDs = append(invalidatedUIDs, act.UserID)
			}
		}
		if inviteEligible {
			inviteStatus = service.GiftRewardStatusReserved
			finalInviteeAmt = inviteeAmt
			finalInviterAmt = inviterAmt
			addReserved = addReserved.Add(invitePairAmt)
			inviterAddReserve = 1
		}

	case act.Status == service.GiftActivationStatusPendingCaptcha || act.Status == service.GiftActivationStatusPendingReview:
		eventType = "rewards_reserved"
		if baseEligible {
			baseStatus = service.GiftRewardStatusReserved
			finalBaseAmt = baseAmt
			addReserved = addReserved.Add(baseAmt)
		}
		if inviteEligible {
			inviteStatus = service.GiftRewardStatusReserved
			finalInviteeAmt = inviteeAmt
			finalInviterAmt = inviterAmt
			addReserved = addReserved.Add(invitePairAmt)
			inviterAddReserve = 1
		}
	}

	addGrantedF, _ := addGranted.Round(service.UsageBillingMonetaryScale).Float64()
	addReservedF, _ := addReserved.Round(service.UsageBillingMonetaryScale).Float64()
	if addGrantedF > 0 || addReservedF > 0 {
		if _, err := tx.ExecContext(ctx, `
			UPDATE gift_campaigns
			SET granted_total_usd = granted_total_usd + $2,
			    reserved_total_usd = reserved_total_usd + $3,
			    updated_at = $4
			WHERE id = $1
		`, campaign.ID, addGrantedF, addReservedF, now); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE gift_campaign_daily_counters
			SET granted_usd = granted_usd + $3,
			    reserved_usd = reserved_usd + $4,
			    updated_at = $5
			WHERE campaign_id = $1 AND stat_date = $2::date
		`, campaign.ID, statDate, addGrantedF, addReservedF, now); err != nil {
			return nil, err
		}
	}

	if inviterID > 0 && (inviterAddGrant > 0 || inviterAddReserve > 0) {
		for _, d := range []string{service.GiftCampaignTotalQuotaSentinelDate, statDate} {
			if _, err := tx.ExecContext(ctx, `
				UPDATE gift_campaign_inviter_quotas
				SET granted_count = granted_count + $4,
				    reserved_count = reserved_count + $5,
				    updated_at = $6
				WHERE campaign_id = $1 AND inviter_user_id = $2 AND stat_date = $3::date
			`, campaign.ID, inviterID, d, inviterAddGrant, inviterAddReserve, now); err != nil {
				return nil, err
			}
		}
	}

	finalBaseF, _ := finalBaseAmt.Float64()
	finalInviteeF, _ := finalInviteeAmt.Float64()
	finalInviterF, _ := finalInviterAmt.Float64()
	if _, err := tx.ExecContext(ctx, `
		UPDATE gift_newcomer_activations
		SET campaign_id = $2,
		    campaign_key = $3,
		    base_reward_usd = $4,
		    invitee_reward_usd = $5,
		    inviter_reward_usd = $6,
		    base_reward_status = $7,
		    invite_reward_status = $8,
		    reserved_stat_date = $9::date,
		    base_lot_id = COALESCE($10, base_lot_id),
		    invitee_lot_id = COALESCE($11, invitee_lot_id),
		    inviter_lot_id = COALESCE($12, inviter_lot_id),
		    updated_at = $13
		WHERE id = $1
	`, act.ID, campaign.ID, campaign.CampaignKey,
		finalBaseF, finalInviteeF, finalInviterF,
		baseStatus, inviteStatus, statDate,
		baseLotID, inviteeLotID, inviterLotID, now); err != nil {
		return nil, err
	}

	detail := map[string]any{
		"campaign_id":          campaign.ID,
		"base_reward_usd":      finalBaseF,
		"invitee_reward_usd":   finalInviteeF,
		"inviter_reward_usd":   finalInviterF,
		"base_reward_status":   baseStatus,
		"invite_reward_status": inviteStatus,
	}
	if inviteSkipReason != "" {
		detail["invite_skip_reason"] = inviteSkipReason
	}
	_ = insertActivationEventTx(ctx, tx, act.ID, act.UserID, eventType, "system", nil, detail, now)

	// Hard total budget auto-pause at 100% (PRD §5).
	autoPaused := false
	if campaign.TotalBudgetUSD != nil && *campaign.TotalBudgetUSD > 0 && campaign.Status == service.GiftCampaignStatusActive {
		newCommitted := curCampCommitted.Add(addGranted).Add(addReserved)
		if newCommitted.GreaterThanOrEqual(decimal.NewFromFloat(*campaign.TotalBudgetUSD)) {
			if _, err := tx.ExecContext(ctx, `
				UPDATE gift_campaigns SET status = 'paused', updated_at = $2 WHERE id = $1
			`, campaign.ID, now); err != nil {
				return nil, err
			}
			_ = insertCampaignConfigAuditTx(ctx, tx, campaign.ID, nil, "auto_pause_budget", "活动总预算已达 100%，自动暂停新增资格（已发与已预留权益不受影响）",
				map[string]any{"status": campaign.Status}, map[string]any{"status": service.GiftCampaignStatusPaused}, now)
			autoPaused = true
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	updated, getErr := (&giftActivationRepository{db: r.db}).GetByID(ctx, activationID)
	return &service.GiftCampaignSettlementResult{
		Activation:      updated,
		InvalidatedUIDs: dedupeInt64s(invalidatedUIDs),
		AutoPaused:      autoPaused,
	}, getErr
}

func (r *giftCampaignRepository) SettleOnApproved(ctx context.Context, activationID int64, grantEnabled bool, now time.Time) (*service.GiftCampaignSettlementResult, error) {
	return r.settleReservedRewards(ctx, activationID, true, true, grantEnabled, nil, "approved_settlement", now)
}

func (r *giftCampaignRepository) SettleBaseOnlyKeepInviteReserved(ctx context.Context, activationID int64, grantEnabled bool, now time.Time) (*service.GiftCampaignSettlementResult, error) {
	return r.settleReservedRewards(ctx, activationID, true, false, grantEnabled, nil, "captcha_base_granted_invite_reserved", now)
}

func (r *giftCampaignRepository) settleReservedRewards(
	ctx context.Context,
	activationID int64,
	settleBase bool,
	settleInvite bool,
	grantEnabled bool,
	operatorID *int64,
	eventType string,
	now time.Time,
) (*service.GiftCampaignSettlementResult, error) {
	if r == nil || r.db == nil || activationID <= 0 || !grantEnabled {
		return nil, nil
	}
	campaignID, err := r.peekCampaignIDForActivation(ctx, activationID)
	if err != nil || campaignID <= 0 {
		return nil, err
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	campaign, err := scanGiftCampaign(tx.QueryRowContext(ctx, "SELECT "+giftCampaignSelectCols+" FROM gift_campaigns WHERE id = $1 FOR UPDATE", campaignID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	act, err := loadActivationRowForUpdateTx(ctx, tx, activationID)
	if err != nil || act == nil {
		return nil, err
	}

	statDate := now.UTC().Format("2006-01-02")
	if act.ReservedStatDate.Valid && act.ReservedStatDate.String != "" {
		statDate = act.ReservedStatDate.String
	}
	if _, _, err := lockDailyCounterTx(ctx, tx, campaign.ID, statDate, now); err != nil {
		return nil, err
	}
	var inviterID int64
	if act.InviterUserID.Valid && act.InviterUserID.Int64 > 0 {
		inviterID = act.InviterUserID.Int64
		if _, _, err := lockInviterQuotasTx(ctx, tx, campaign.ID, inviterID, statDate, now); err != nil {
			return nil, err
		}
	}

	expiresAt := computeLotExpiry(campaign.ValidityDays, now)
	newBaseStatus := act.BaseRewardStatus
	newInviteStatus := act.InviteRewardStatus
	newBaseAmt := act.BaseRewardUSD
	newInviteeAmt := act.InviteeRewardUSD
	newInviterAmt := act.InviterRewardUSD

	var (
		subReserved     = decimal.Zero
		addGranted      = decimal.Zero
		invSubReserve   = 0
		invAddGrant     = 0
		baseLotID       *int64
		inviteeLotID    *int64
		inviterLotID    *int64
		invalidatedUIDs []int64
	)

	// Base reward settlement (either reserved -> granted, or appeal override from rejected -> granted).
	if settleBase && (act.BaseRewardStatus == service.GiftRewardStatusReserved || act.BaseRewardStatus == service.GiftRewardStatusRejected) {
		amt := act.BaseRewardUSD
		if amt.LessThanOrEqual(decimal.Zero) {
			amt = decimal.NewFromFloat(campaign.RegisterBonusUSD).Round(service.UsageBillingMonetaryScale)
		}
		if amt.GreaterThan(decimal.Zero) {
			ref := fmt.Sprintf("register:act:%d", act.ID)
			lid, created, err := insertIdempotentGiftLotTx(ctx, tx, act.UserID, service.GiftSourceRegister, campaign.ID, ref, amt, expiresAt, "新人注册活动赠金（审核通过）", operatorID, now)
			if err != nil {
				return nil, err
			}
			baseLotID = &lid
			newBaseAmt = amt
			newBaseStatus = service.GiftRewardStatusGranted
			if act.BaseRewardStatus == service.GiftRewardStatusReserved {
				subReserved = subReserved.Add(amt)
			}
			if created {
				addGranted = addGranted.Add(amt)
				invalidatedUIDs = append(invalidatedUIDs, act.UserID)
			}
		}
	}

	// Invite pair settlement (reserved -> granted, or appeal override from rejected -> granted).
	if settleInvite && inviterID > 0 && (act.InviteRewardStatus == service.GiftRewardStatusReserved || act.InviteRewardStatus == service.GiftRewardStatusRejected) {
		inviteeAmt := act.InviteeRewardUSD
		inviterAmt := act.InviterRewardUSD
		if inviteeAmt.LessThanOrEqual(decimal.Zero) && inviterAmt.LessThanOrEqual(decimal.Zero) {
			inviteeAmt = decimal.NewFromFloat(campaign.InviteeBonusUSD).Round(service.UsageBillingMonetaryScale)
			inviterAmt = decimal.NewFromFloat(campaign.InviterBonusUSD).Round(service.UsageBillingMonetaryScale)
		}
		pairAmt := inviteeAmt.Add(inviterAmt)
		if pairAmt.GreaterThan(decimal.Zero) {
			refInvitee := fmt.Sprintf("invite:act:%d:invitee", act.ID)
			lid2, created2, err := insertIdempotentGiftLotTx(ctx, tx, act.UserID, service.GiftSourceInvite, campaign.ID, refInvitee, inviteeAmt, expiresAt, "受邀新人加赠（审核通过）", operatorID, now)
			if err != nil {
				return nil, err
			}
			refInviter := fmt.Sprintf("invite:act:%d:inviter", act.ID)
			lid3, created3, err := insertIdempotentGiftLotTx(ctx, tx, inviterID, service.GiftSourceInvite, campaign.ID, refInviter, inviterAmt, expiresAt, "邀请好友活动奖励（审核通过）", operatorID, now)
			if err != nil {
				return nil, err
			}
			inviteeLotID = &lid2
			inviterLotID = &lid3
			newInviteeAmt = inviteeAmt
			newInviterAmt = inviterAmt
			newInviteStatus = service.GiftRewardStatusGranted
			if act.InviteRewardStatus == service.GiftRewardStatusReserved {
				subReserved = subReserved.Add(pairAmt)
				invSubReserve = 1
			}
			if created2 {
				addGranted = addGranted.Add(inviteeAmt)
				invalidatedUIDs = append(invalidatedUIDs, act.UserID)
			}
			if created3 {
				addGranted = addGranted.Add(inviterAmt)
				invAddGrant = 1
				invalidatedUIDs = append(invalidatedUIDs, inviterID)
			}
		}
	}

	subResF, _ := subReserved.Round(service.UsageBillingMonetaryScale).Float64()
	addGrF, _ := addGranted.Round(service.UsageBillingMonetaryScale).Float64()
	if subResF > 0 || addGrF > 0 {
		if _, err := tx.ExecContext(ctx, `
			UPDATE gift_campaigns
			SET reserved_total_usd = GREATEST(0, reserved_total_usd - $2),
			    granted_total_usd = granted_total_usd + $3,
			    updated_at = $4
			WHERE id = $1
		`, campaign.ID, subResF, addGrF, now); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE gift_campaign_daily_counters
			SET reserved_usd = GREATEST(0, reserved_usd - $3),
			    granted_usd = granted_usd + $4,
			    updated_at = $5
			WHERE campaign_id = $1 AND stat_date = $2::date
		`, campaign.ID, statDate, subResF, addGrF, now); err != nil {
			return nil, err
		}
	}
	if inviterID > 0 && (invSubReserve > 0 || invAddGrant > 0) {
		for _, d := range []string{service.GiftCampaignTotalQuotaSentinelDate, statDate} {
			if _, err := tx.ExecContext(ctx, `
				UPDATE gift_campaign_inviter_quotas
				SET reserved_count = GREATEST(0, reserved_count - $4),
				    granted_count = granted_count + $5,
				    updated_at = $6
				WHERE campaign_id = $1 AND inviter_user_id = $2 AND stat_date = $3::date
			`, campaign.ID, inviterID, d, invSubReserve, invAddGrant, now); err != nil {
				return nil, err
			}
		}
	}

	newBaseF, _ := newBaseAmt.Float64()
	newInviteeF, _ := newInviteeAmt.Float64()
	newInviterF, _ := newInviterAmt.Float64()
	if _, err := tx.ExecContext(ctx, `
		UPDATE gift_newcomer_activations
		SET campaign_id = $2,
		    base_reward_usd = $3,
		    invitee_reward_usd = $4,
		    inviter_reward_usd = $5,
		    base_reward_status = $6,
		    invite_reward_status = $7,
		    base_lot_id = COALESCE($8, base_lot_id),
		    invitee_lot_id = COALESCE($9, invitee_lot_id),
		    inviter_lot_id = COALESCE($10, inviter_lot_id),
		    updated_at = $11
		WHERE id = $1
	`, act.ID, campaign.ID, newBaseF, newInviteeF, newInviterF, newBaseStatus, newInviteStatus,
		baseLotID, inviteeLotID, inviterLotID, now); err != nil {
		return nil, err
	}

	if len(invalidatedUIDs) > 0 || subResF > 0 {
		_ = insertActivationEventTx(ctx, tx, act.ID, act.UserID, eventType, "system", operatorID, map[string]any{
			"campaign_id":          campaign.ID,
			"base_reward_status":   newBaseStatus,
			"invite_reward_status": newInviteStatus,
			"granted_usd":          addGrF,
			"released_reserved":    subResF,
		}, now)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	updated, getErr := (&giftActivationRepository{db: r.db}).GetByID(ctx, activationID)
	return &service.GiftCampaignSettlementResult{
		Activation:      updated,
		InvalidatedUIDs: dedupeInt64s(invalidatedUIDs),
	}, getErr
}

// DecideInviteReward separately approves or rejects a reserved invite bonus ($50 invitee + $100 inviter),
// preserving the newcomer's base $50 lot when the invite relation is rejected.
func (r *giftCampaignRepository) DecideInviteReward(ctx context.Context, activationID, operatorID int64, approve bool, note string, grantEnabled bool, now time.Time) (*service.GiftCampaignSettlementResult, error) {
	if r == nil || r.db == nil || activationID <= 0 {
		return nil, nil
	}
	campaignID, err := r.peekCampaignIDForActivation(ctx, activationID)
	if err != nil {
		return nil, err
	}
	if campaignID <= 0 {
		return nil, service.ErrGiftCampaignNotFound
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	campaign, err := scanGiftCampaign(tx.QueryRowContext(ctx, "SELECT "+giftCampaignSelectCols+" FROM gift_campaigns WHERE id = $1 FOR UPDATE", campaignID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrGiftCampaignNotFound
	}
	if err != nil {
		return nil, err
	}
	act, err := loadActivationRowForUpdateTx(ctx, tx, activationID)
	if err != nil {
		return nil, err
	}
	if act == nil {
		return nil, service.ErrGiftActivationNotFound
	}
	if act.InviteRewardStatus != service.GiftRewardStatusReserved {
		return nil, service.ErrGiftCampaignInvalidState
	}

	statDate := now.UTC().Format("2006-01-02")
	if act.ReservedStatDate.Valid && act.ReservedStatDate.String != "" {
		statDate = act.ReservedStatDate.String
	}
	if _, _, err := lockDailyCounterTx(ctx, tx, campaign.ID, statDate, now); err != nil {
		return nil, err
	}
	var inviterID int64
	if act.InviterUserID.Valid && act.InviterUserID.Int64 > 0 {
		inviterID = act.InviterUserID.Int64
		if _, _, err := lockInviterQuotasTx(ctx, tx, campaign.ID, inviterID, statDate, now); err != nil {
			return nil, err
		}
	}

	pairAmt := act.InviteeRewardUSD.Add(act.InviterRewardUSD)
	pairF, _ := pairAmt.Round(service.UsageBillingMonetaryScale).Float64()

	var (
		opPtr           = &operatorID
		inviteeLotID    *int64
		inviterLotID    *int64
		nextInvStatus   string
		addGrantedF     float64
		invAddGrant     int
		invalidatedUIDs []int64
		eventType       string
	)

	if approve {
		if !grantEnabled {
			return nil, service.ErrGiftWalletGrantDisabled
		}
		expiresAt := computeLotExpiry(campaign.ValidityDays, now)
		refInvitee := fmt.Sprintf("invite:act:%d:invitee", act.ID)
		lid2, created2, err := insertIdempotentGiftLotTx(ctx, tx, act.UserID, service.GiftSourceInvite, campaign.ID, refInvitee, act.InviteeRewardUSD, expiresAt, "受邀新人加赠（邀请复核通过）", opPtr, now)
		if err != nil {
			return nil, err
		}
		refInviter := fmt.Sprintf("invite:act:%d:inviter", act.ID)
		lid3, created3, err := insertIdempotentGiftLotTx(ctx, tx, inviterID, service.GiftSourceInvite, campaign.ID, refInviter, act.InviterRewardUSD, expiresAt, "邀请好友活动奖励（邀请复核通过）", opPtr, now)
		if err != nil {
			return nil, err
		}
		inviteeLotID = &lid2
		inviterLotID = &lid3
		nextInvStatus = service.GiftRewardStatusGranted
		eventType = "invite_reward_approved"
		grantedDec := decimal.Zero
		if created2 {
			grantedDec = grantedDec.Add(act.InviteeRewardUSD)
			invalidatedUIDs = append(invalidatedUIDs, act.UserID)
		}
		if created3 {
			grantedDec = grantedDec.Add(act.InviterRewardUSD)
			invAddGrant = 1
			invalidatedUIDs = append(invalidatedUIDs, inviterID)
		}
		addGrantedF, _ = grantedDec.Round(service.UsageBillingMonetaryScale).Float64()
	} else {
		nextInvStatus = service.GiftRewardStatusRejected
		eventType = "invite_reward_rejected"
	}

	if pairF > 0 || addGrantedF > 0 {
		if _, err := tx.ExecContext(ctx, `
			UPDATE gift_campaigns
			SET reserved_total_usd = GREATEST(0, reserved_total_usd - $2),
			    granted_total_usd = granted_total_usd + $3,
			    updated_at = $4
			WHERE id = $1
		`, campaign.ID, pairF, addGrantedF, now); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE gift_campaign_daily_counters
			SET reserved_usd = GREATEST(0, reserved_usd - $3),
			    granted_usd = granted_usd + $4,
			    updated_at = $5
			WHERE campaign_id = $1 AND stat_date = $2::date
		`, campaign.ID, statDate, pairF, addGrantedF, now); err != nil {
			return nil, err
		}
	}
	if inviterID > 0 {
		for _, d := range []string{service.GiftCampaignTotalQuotaSentinelDate, statDate} {
			if _, err := tx.ExecContext(ctx, `
				UPDATE gift_campaign_inviter_quotas
				SET reserved_count = GREATEST(0, reserved_count - 1),
				    granted_count = granted_count + $4,
				    updated_at = $5
				WHERE campaign_id = $1 AND inviter_user_id = $2 AND stat_date = $3::date
			`, campaign.ID, inviterID, d, invAddGrant, now); err != nil {
				return nil, err
			}
		}
	}

	// If activation was only pending invite review and base is already granted, close activation as approved.
	nextActStatus := act.Status
	if act.Status == service.GiftActivationStatusPendingReview && act.BaseRewardStatus == service.GiftRewardStatusGranted {
		nextActStatus = service.GiftActivationStatusApproved
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE gift_newcomer_activations
		SET status = $2,
		    invite_reward_status = $3,
		    invitee_lot_id = COALESCE($4, invitee_lot_id),
		    inviter_lot_id = COALESCE($5, inviter_lot_id),
		    reviewed_by = $6,
		    reviewed_at = $7,
		    review_note = $8,
		    updated_at = $7
		WHERE id = $1
	`, act.ID, nextActStatus, nextInvStatus, inviteeLotID, inviterLotID, operatorID, now, note); err != nil {
		return nil, err
	}

	_ = insertActivationEventTx(ctx, tx, act.ID, act.UserID, eventType, "admin", opPtr, map[string]any{
		"approve":              approve,
		"note":                 note,
		"invite_reward_status": nextInvStatus,
		"base_reward_status":   act.BaseRewardStatus,
	}, now)

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	updated, getErr := (&giftActivationRepository{db: r.db}).GetByID(ctx, activationID)
	return &service.GiftCampaignSettlementResult{
		Activation:      updated,
		InvalidatedUIDs: dedupeInt64s(invalidatedUIDs),
	}, getErr
}

func (r *giftCampaignRepository) ReleaseOnRejectedOrExpired(ctx context.Context, activationID int64, finalStatus string, now time.Time) (*service.GiftCampaignSettlementResult, error) {
	if r == nil || r.db == nil || activationID <= 0 {
		return nil, nil
	}
	if finalStatus != service.GiftRewardStatusRejected && finalStatus != service.GiftRewardStatusExpired {
		finalStatus = service.GiftRewardStatusRejected
	}
	campaignID, err := r.peekCampaignIDForActivation(ctx, activationID)
	if err != nil || campaignID <= 0 {
		return nil, err
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := scanGiftCampaign(tx.QueryRowContext(ctx, "SELECT "+giftCampaignSelectCols+" FROM gift_campaigns WHERE id = $1 FOR UPDATE", campaignID)); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	act, err := loadActivationRowForUpdateTx(ctx, tx, activationID)
	if err != nil || act == nil {
		return nil, err
	}

	statDate := now.UTC().Format("2006-01-02")
	if act.ReservedStatDate.Valid && act.ReservedStatDate.String != "" {
		statDate = act.ReservedStatDate.String
	}
	if _, _, err := lockDailyCounterTx(ctx, tx, campaignID, statDate, now); err != nil {
		return nil, err
	}
	var inviterID int64
	if act.InviterUserID.Valid && act.InviterUserID.Int64 > 0 {
		inviterID = act.InviterUserID.Int64
		if _, _, err := lockInviterQuotasTx(ctx, tx, campaignID, inviterID, statDate, now); err != nil {
			return nil, err
		}
	}

	releaseUSD := decimal.Zero
	releaseInviterSlot := 0
	nextBase := act.BaseRewardStatus
	nextInvite := act.InviteRewardStatus

	if act.BaseRewardStatus == service.GiftRewardStatusReserved {
		releaseUSD = releaseUSD.Add(act.BaseRewardUSD)
		nextBase = finalStatus
	}
	if act.InviteRewardStatus == service.GiftRewardStatusReserved {
		releaseUSD = releaseUSD.Add(act.InviteeRewardUSD).Add(act.InviterRewardUSD)
		releaseInviterSlot = 1
		nextInvite = finalStatus
	}

	if releaseUSD.LessThanOrEqual(decimal.Zero) && releaseInviterSlot == 0 {
		_ = tx.Commit()
		return &service.GiftCampaignSettlementResult{}, nil
	}

	releaseF, _ := releaseUSD.Round(service.UsageBillingMonetaryScale).Float64()
	if releaseF > 0 {
		if _, err := tx.ExecContext(ctx, `
			UPDATE gift_campaigns
			SET reserved_total_usd = GREATEST(0, reserved_total_usd - $2), updated_at = $3
			WHERE id = $1
		`, campaignID, releaseF, now); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE gift_campaign_daily_counters
			SET reserved_usd = GREATEST(0, reserved_usd - $3), updated_at = $4
			WHERE campaign_id = $1 AND stat_date = $2::date
		`, campaignID, statDate, releaseF, now); err != nil {
			return nil, err
		}
	}
	if inviterID > 0 && releaseInviterSlot > 0 {
		for _, d := range []string{service.GiftCampaignTotalQuotaSentinelDate, statDate} {
			if _, err := tx.ExecContext(ctx, `
				UPDATE gift_campaign_inviter_quotas
				SET reserved_count = GREATEST(0, reserved_count - 1), updated_at = $4
				WHERE campaign_id = $1 AND inviter_user_id = $2 AND stat_date = $3::date
			`, campaignID, inviterID, d, now); err != nil {
				return nil, err
			}
		}
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE gift_newcomer_activations
		SET base_reward_status = $2,
		    invite_reward_status = $3,
		    updated_at = $4
		WHERE id = $1
	`, act.ID, nextBase, nextInvite, now); err != nil {
		return nil, err
	}

	_ = insertActivationEventTx(ctx, tx, act.ID, act.UserID, "rewards_released", "system", nil, map[string]any{
		"final_status":       finalStatus,
		"released_usd":       releaseF,
		"released_inv_slot":  releaseInviterSlot,
		"reserved_stat_date": statDate,
	}, now)

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &service.GiftCampaignSettlementResult{}, nil
}

// ---- User Invite Progress Queries ----

func (r *giftCampaignRepository) GetInviterUsage(ctx context.Context, campaignID, inviterUserID int64, statDate string) (dailyUsed int, totalUsed int, err error) {
	if r == nil || r.db == nil || campaignID <= 0 || inviterUserID <= 0 {
		return 0, 0, nil
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT to_char(stat_date, 'YYYY-MM-DD'), reserved_count + granted_count
		FROM gift_campaign_inviter_quotas
		WHERE campaign_id = $1 AND inviter_user_id = $2
		  AND stat_date IN ($3::date, $4::date)
	`, campaignID, inviterUserID, service.GiftCampaignTotalQuotaSentinelDate, statDate)
	if err != nil {
		return 0, 0, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var d string
		var cnt int
		if err := rows.Scan(&d, &cnt); err != nil {
			return 0, 0, err
		}
		if d == service.GiftCampaignTotalQuotaSentinelDate {
			totalUsed = cnt
		} else if d == statDate {
			dailyUsed = cnt
		}
	}
	return dailyUsed, totalUsed, rows.Err()
}

func (r *giftCampaignRepository) ListInviterProgress(ctx context.Context, inviterUserID int64, campaignID *int64, limit int) ([]service.UserInviteProgressItem, float64, float64, error) {
	if r == nil || r.db == nil || inviterUserID <= 0 {
		return []service.UserInviteProgressItem{}, 0, 0, nil
	}
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	where := "a.inviter_user_id = $1"
	args := []any{inviterUserID}
	idx := 2
	if campaignID != nil && *campaignID > 0 {
		where += fmt.Sprintf(" AND (a.campaign_id = $%d OR a.campaign_id IS NULL)", idx)
		args = append(args, *campaignID)
		idx++
	}
	args = append(args, limit)

	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT a.id, a.user_id, COALESCE(u.email, ''), a.status,
		       a.base_reward_status, a.invite_reward_status,
		       a.inviter_reward_usd::double precision,
		       COALESCE(u.created_at, a.created_at), a.activated_at, a.window_expires_at
		FROM gift_newcomer_activations a
		LEFT JOIN users u ON u.id = a.user_id
		WHERE %s
		ORDER BY a.created_at DESC, a.id DESC
		LIMIT $%d
	`, where, idx), args...)
	if err != nil {
		return nil, 0, 0, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.UserInviteProgressItem, 0)
	earned := decimal.Zero
	pending := decimal.Zero
	for rows.Next() {
		var (
			item        service.UserInviteProgressItem
			rawEmail    string
			activatedAt sql.NullTime
		)
		if err := rows.Scan(
			&item.ActivationID, &item.InviteeUserID, &rawEmail, &item.Status,
			&item.BaseRewardStatus, &item.InviteRewardStatus,
			&item.InviterRewardUSD,
			&item.SignedUpAt, &activatedAt, &item.WindowExpiresAt,
		); err != nil {
			return nil, 0, 0, err
		}
		item.InviteeEmailMasked = maskEmailAddr(rawEmail)
		if activatedAt.Valid {
			t := activatedAt.Time
			item.ActivatedAt = &t
		}
		switch item.InviteRewardStatus {
		case service.GiftRewardStatusGranted:
			earned = earned.Add(decimal.NewFromFloat(item.InviterRewardUSD))
		case service.GiftRewardStatusReserved:
			pending = pending.Add(decimal.NewFromFloat(item.InviterRewardUSD))
		}
		items = append(items, item)
	}
	earnedF, _ := earned.Round(service.UsageBillingMonetaryScale).Float64()
	pendingF, _ := pending.Round(service.UsageBillingMonetaryScale).Float64()
	return items, earnedF, pendingF, rows.Err()
}

func maskEmailAddr(email string) string {
	t := strings.TrimSpace(email)
	if t == "" {
		return "***"
	}
	parts := strings.SplitN(t, "@", 2)
	if len(parts) != 2 {
		return "***"
	}
	r := []rune(parts[0])
	if len(r) <= 2 {
		return string(r[:1]) + "***@" + parts[1]
	}
	return string(r[:2]) + "***@" + parts[1]
}

// ---- Core Campaign Analytics & Cost Monitoring (PRD §5 & §7) ----

func (r *giftCampaignRepository) GetCampaignReport(ctx context.Context, campaignID int64, startTime, endTime, now time.Time) (*service.GiftCampaignReport, error) {
	campaign, err := r.GetByID(ctx, campaignID)
	if err != nil {
		return nil, err
	}
	if campaign == nil {
		return nil, service.ErrGiftCampaignNotFound
	}
	report := &service.GiftCampaignReport{
		Campaign:    *campaign,
		ReservedUSD: campaign.ReservedTotalUSD,
		DailySeries: []service.GiftCampaignDailyPoint{},
	}

	// 1. Full lifecycle identity strictly scoped to campaign register/invite lots (excludes admin_manual).
	err = r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(SUM(initial_amount), 0)::double precision,
			COALESCE(SUM(CASE WHEN source_type = 'register' THEN initial_amount ELSE 0 END), 0)::double precision,
			COALESCE(SUM(CASE WHEN source_type = 'invite' THEN initial_amount ELSE 0 END), 0)::double precision,
			COALESCE(SUM(GREATEST(initial_amount - remaining_amount - reversed_amount - expired_amount, 0)), 0)::double precision,
			COALESCE(SUM(expired_amount + CASE WHEN status = 'active' AND remaining_amount > 0 AND expires_at IS NOT NULL AND expires_at <= $2 THEN remaining_amount ELSE 0 END), 0)::double precision,
			COALESCE(SUM(reversed_amount), 0)::double precision,
			COALESCE(SUM(CASE WHEN status = 'active' AND remaining_amount > 0 AND (expires_at IS NULL OR expires_at > $2) THEN remaining_amount ELSE 0 END), 0)::double precision
		FROM gift_wallet_lots
		WHERE campaign_id = $1 AND source_type IN ('register', 'invite')
	`, campaignID, now).Scan(
		&report.GrantedUSD,
		&report.RegisterGrantedUSD,
		&report.InviteGrantedUSD,
		&report.ConsumedUSD,
		&report.ExpiredUSD,
		&report.ReversedUSD,
		&report.ActiveRemainingUSD,
	)
	if err != nil {
		return nil, err
	}

	// 2. Grant-date perspective in [startTime, endTime) and today UTC.
	todayStart := time.Date(now.UTC().Year(), now.UTC().Month(), now.UTC().Day(), 0, 0, 0, 0, time.UTC)
	todayEnd := todayStart.AddDate(0, 0, 1)

	if err := r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN created_at >= $2 AND created_at < $3 THEN initial_amount ELSE 0 END), 0)::double precision,
			COALESCE(SUM(CASE WHEN created_at >= $4 AND created_at < $5 THEN initial_amount ELSE 0 END), 0)::double precision
		FROM gift_wallet_lots
		WHERE campaign_id = $1 AND source_type IN ('register', 'invite')
	`, campaignID, startTime, endTime, todayStart, todayEnd).Scan(
		&report.GrantWindowFaceUSD,
		&report.TodayGrantedUSD,
	); err != nil {
		return nil, err
	}

	// 3. Consume-date perspective with exact multi-lot JSONB apportionment & upstream procurement cost.
	lotShareUpstreamCostExpr := `CASE WHEN ul.gift_deducted > 0 THEN (` + profitGiftSubsidyCostExpr + `) * ((alloc->>'gift_deducted')::numeric / ul.gift_deducted) ELSE 0 END`
	if err := r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN ul.created_at >= $2 AND ul.created_at < $3 THEN (alloc->>'gift_deducted')::numeric ELSE 0 END), 0)::double precision,
			COALESCE(SUM(CASE WHEN ul.created_at >= $2 AND ul.created_at < $3 THEN (alloc->>'gift_offset_cost')::numeric ELSE 0 END), 0)::double precision,
			COALESCE(SUM(CASE WHEN ul.created_at >= $2 AND ul.created_at < $3 THEN `+lotShareUpstreamCostExpr+` ELSE 0 END), 0)::double precision,
			COUNT(DISTINCT CASE WHEN ul.created_at >= $2 AND ul.created_at < $3 THEN ul.id END),
			COALESCE(SUM(CASE WHEN ul.created_at >= $4 AND ul.created_at < $5 THEN (alloc->>'gift_deducted')::numeric ELSE 0 END), 0)::double precision,
			COALESCE(SUM(CASE WHEN ul.created_at >= $4 AND ul.created_at < $5 THEN `+lotShareUpstreamCostExpr+` ELSE 0 END), 0)::double precision
		FROM usage_logs ul
		LEFT JOIN accounts a ON a.id = ul.account_id
		CROSS JOIN LATERAL jsonb_array_elements(COALESCE(ul.gift_lot_allocations, '[]'::jsonb)) AS alloc
		WHERE ul.billing_type = 0
		  AND ul.gift_deducted > 0
		  AND ul.created_at >= LEAST($2, $4)
		  AND ul.created_at < GREATEST($3, $5)
		  AND (alloc->>'campaign_id') = $1::text
		  AND (alloc->>'source_type') IN ('register', 'invite')
	`, campaignID, startTime, endTime, todayStart, todayEnd).Scan(
		&report.ConsumeWindowGiftDeductedUSD,
		&report.ConsumeWindowGiftOffsetUSD,
		&report.ConsumeWindowUpstreamCostUSD,
		&report.ConsumeWindowRequests,
		&report.TodayConsumedGiftUSD,
		&report.TodayConsumedUpstreamCost,
	); err != nil {
		return nil, err
	}

	// 4. Source-isolated admin_manual comparison block (strictly never mixed into campaign totals).
	if err := r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(SUM(initial_amount), 0)::double precision,
			COALESCE(SUM(GREATEST(initial_amount - remaining_amount - reversed_amount - expired_amount, 0)), 0)::double precision,
			COALESCE(SUM(CASE WHEN status = 'active' AND remaining_amount > 0 AND (expires_at IS NULL OR expires_at > $3) THEN remaining_amount ELSE 0 END), 0)::double precision
		FROM gift_wallet_lots
		WHERE source_type = 'admin_manual'
		  AND created_at >= $1 AND created_at < $2
	`, startTime, endTime, now).Scan(
		&report.ManualGrantedUSD,
		&report.ManualConsumedUSD,
		&report.ManualActiveRemainingUSD,
	); err != nil {
		return nil, err
	}

	// 5. Newcomer activation funnel, first-call & paid conversion metrics.
	if err := r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE a.activated_at IS NOT NULL),
			COUNT(*) FILTER (WHERE a.status = 'approved'),
			COUNT(*) FILTER (WHERE a.status = 'pending_review'),
			COUNT(*) FILTER (WHERE a.status = 'pending_captcha'),
			COUNT(*) FILTER (WHERE a.status = 'rejected'),
			COUNT(*) FILTER (WHERE a.status = 'expired'),
			COUNT(*) FILTER (WHERE a.status = 'approved' AND a.invite_reward_status = 'granted'),
			COUNT(*) FILTER (WHERE a.status = 'approved' AND EXISTS (SELECT 1 FROM usage_logs ul WHERE ul.user_id = a.user_id)),
			COUNT(*) FILTER (WHERE a.status = 'approved' AND COALESCE(u.total_recharged, 0) > 0)
		FROM gift_newcomer_activations a
		LEFT JOIN users u ON u.id = a.user_id
		WHERE a.campaign_id = $1
	`, campaignID).Scan(
		&report.QualifiedNewcomers,
		&report.ActivatedCount,
		&report.ApprovedCount,
		&report.PendingReviewCount,
		&report.PendingCaptchaCount,
		&report.RejectedCount,
		&report.ExpiredCount,
		&report.InvitedApprovedCount,
		&report.FirstCallUsers,
		&report.PaidConvertedUsers,
	); err != nil {
		return nil, err
	}

	// 6. Dual-perspective daily trend series.
	seriesMap := map[string]*service.GiftCampaignDailyPoint{}
	getPoint := func(d string) *service.GiftCampaignDailyPoint {
		p, ok := seriesMap[d]
		if !ok {
			p = &service.GiftCampaignDailyPoint{Date: d}
			seriesMap[d] = p
		}
		return p
	}

	gRows, err := r.db.QueryContext(ctx, `
		SELECT to_char(created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD') AS d,
		       COALESCE(SUM(initial_amount), 0)::double precision
		FROM gift_wallet_lots
		WHERE campaign_id = $1 AND source_type IN ('register', 'invite')
		  AND created_at >= $2 AND created_at < $3
		GROUP BY 1
	`, campaignID, startTime, endTime)
	if err != nil {
		return nil, err
	}
	for gRows.Next() {
		var d string
		var amt float64
		if err := gRows.Scan(&d, &amt); err != nil {
			_ = gRows.Close()
			return nil, err
		}
		getPoint(d).GrantedUSD = amt
	}
	_ = gRows.Close()

	cRows, err := r.db.QueryContext(ctx, `
		SELECT to_char(ul.created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD') AS d,
		       COALESCE(SUM((alloc->>'gift_deducted')::numeric), 0)::double precision,
		       COALESCE(SUM((alloc->>'gift_offset_cost')::numeric), 0)::double precision,
		       COALESCE(SUM(`+lotShareUpstreamCostExpr+`), 0)::double precision,
		       COUNT(DISTINCT ul.id)
		FROM usage_logs ul
		LEFT JOIN accounts a ON a.id = ul.account_id
		CROSS JOIN LATERAL jsonb_array_elements(COALESCE(ul.gift_lot_allocations, '[]'::jsonb)) AS alloc
		WHERE ul.billing_type = 0
		  AND ul.gift_deducted > 0
		  AND ul.created_at >= $2 AND ul.created_at < $3
		  AND (alloc->>'campaign_id') = $1::text
		  AND (alloc->>'source_type') IN ('register', 'invite')
		GROUP BY 1
	`, campaignID, startTime, endTime)
	if err != nil {
		return nil, err
	}
	for cRows.Next() {
		var (
			d      string
			gDed   float64
			gOff   float64
			upCost float64
			reqCnt int64
		)
		if err := cRows.Scan(&d, &gDed, &gOff, &upCost, &reqCnt); err != nil {
			_ = cRows.Close()
			return nil, err
		}
		p := getPoint(d)
		p.ConsumedGiftUSD = gDed
		p.GiftOffsetUSD = gOff
		p.UpstreamCostUSD = upCost
		p.Requests = reqCnt
	}
	_ = cRows.Close()

	dates := make([]string, 0, len(seriesMap))
	for d := range seriesMap {
		dates = append(dates, d)
	}
	sort.Strings(dates)
	for _, d := range dates {
		report.DailySeries = append(report.DailySeries, *seriesMap[d])
	}

	return report, nil
}

// ---- Consumption-Side Abuse Alerts (PRD §3 & §7) ----

func (r *giftCampaignRepository) ListConsumptionAbuseAlerts(ctx context.Context, lookbackHours, minUsers int, now time.Time) ([]service.ConsumptionAbuseAlert, error) {
	if r == nil || r.db == nil {
		return []service.ConsumptionAbuseAlert{}, nil
	}
	since := now.UTC().Add(-time.Duration(lookbackHours) * time.Hour)
	alerts := make([]service.ConsumptionAbuseAlert, 0)

	// 1. Shared exit IP cluster among zero-recharge gift consumers.
	ipRows, err := r.db.QueryContext(ctx, `
		WITH zero_recharge_usage AS (
			SELECT
				TRIM(ul.ip_address) AS exit_ip,
				ul.user_id,
				COALESCE(u.email, '') AS user_email,
				ul.gift_deducted,
				ul.gift_offset_cost,
				COALESCE(ul.user_agent, '') AS user_agent,
				ul.created_at
			FROM usage_logs ul
			JOIN users u ON u.id = ul.user_id
			WHERE ul.billing_type = 0
			  AND ul.gift_deducted > 0
			  AND ul.created_at >= $1
			  AND COALESCE(u.total_recharged, 0) <= 0
			  AND TRIM(COALESCE(ul.ip_address, '')) <> ''
		),
		clusters AS (
			SELECT
				exit_ip,
				COUNT(DISTINCT user_id)::int AS user_count,
				ARRAY_AGG(DISTINCT user_id ORDER BY user_id) AS user_ids,
				ARRAY_AGG(DISTINCT user_email ORDER BY user_email) AS user_emails,
				COALESCE(SUM(gift_deducted), 0)::double precision AS total_gift_consumed,
				COALESCE(SUM(gift_offset_cost), 0)::double precision AS total_gift_offset,
				COUNT(*)::bigint AS request_count,
				(ARRAY_AGG(DISTINCT user_agent) FILTER (WHERE user_agent <> ''))[1:3] AS sample_uas,
				MAX(created_at) AS last_seen_at
			FROM zero_recharge_usage
			GROUP BY exit_ip
			HAVING COUNT(DISTINCT user_id) >= $2
		)
		SELECT
			c.exit_ip, c.user_count, c.user_ids, c.user_emails,
			c.total_gift_consumed, c.total_gift_offset, c.request_count,
			COALESCE(c.sample_uas, ARRAY[]::text[]), c.last_seen_at,
			COALESCE((
				SELECT SUM(l.remaining_amount)::double precision
				FROM gift_wallet_lots l
				WHERE l.user_id = ANY(c.user_ids)
				  AND l.status = 'active'
				  AND l.remaining_amount > 0
				  AND (l.expires_at IS NULL OR l.expires_at > $3)
			), 0) AS total_unused_gift
		FROM clusters c
		ORDER BY c.total_gift_consumed DESC, c.user_count DESC
		LIMIT 50
	`, since, minUsers, now)
	if err != nil {
		return nil, err
	}
	for ipRows.Next() {
		var (
			a       service.ConsumptionAbuseAlert
			userIDs pq.Int64Array
			emails  pq.StringArray
			uas     pq.StringArray
		)
		a.AlertType = "shared_ip_cluster"
		a.DistinctIPCount = 1
		if err := ipRows.Scan(
			&a.ClusterKey, &a.UserCount, &userIDs, &emails,
			&a.TotalGiftConsumed, &a.TotalGiftOffset, &a.RequestCount,
			&uas, &a.LastSeenAt, &a.TotalUnusedGiftUSD,
		); err != nil {
			_ = ipRows.Close()
			return nil, err
		}
		a.UserIDs = []int64(userIDs)
		a.UserEmails = []string(emails)
		a.SampleUserAgents = []string(uas)
		alerts = append(alerts, a)
	}
	_ = ipRows.Close()
	if err := ipRows.Err(); err != nil {
		return nil, err
	}

	// 2. Inviter-tree zero-recharge gift drain cluster.
	invRows, err := r.db.QueryContext(ctx, `
		WITH invitee_usage AS (
			SELECT
				a.inviter_user_id,
				COALESCE(inv.email, '') AS inviter_email,
				ul.user_id,
				COALESCE(u.email, '') AS user_email,
				TRIM(COALESCE(ul.ip_address, '')) AS exit_ip,
				ul.gift_deducted,
				ul.gift_offset_cost,
				ul.created_at
			FROM usage_logs ul
			JOIN users u ON u.id = ul.user_id
			JOIN gift_newcomer_activations a ON a.user_id = ul.user_id AND a.inviter_user_id IS NOT NULL
			LEFT JOIN users inv ON inv.id = a.inviter_user_id
			WHERE ul.billing_type = 0
			  AND ul.gift_deducted > 0
			  AND ul.created_at >= $1
			  AND COALESCE(u.total_recharged, 0) <= 0
		),
		clusters AS (
			SELECT
				inviter_user_id,
				MAX(inviter_email) AS inviter_email,
				COUNT(DISTINCT user_id)::int AS user_count,
				COUNT(DISTINCT exit_ip) FILTER (WHERE exit_ip <> '')::int AS distinct_ip_count,
				ARRAY_AGG(DISTINCT user_id ORDER BY user_id) AS user_ids,
				ARRAY_AGG(DISTINCT user_email ORDER BY user_email) AS user_emails,
				COALESCE(SUM(gift_deducted), 0)::double precision AS total_gift_consumed,
				COALESCE(SUM(gift_offset_cost), 0)::double precision AS total_gift_offset,
				COUNT(*)::bigint AS request_count,
				MAX(created_at) AS last_seen_at
			FROM invitee_usage
			GROUP BY inviter_user_id
			HAVING COUNT(DISTINCT user_id) >= $2
		)
		SELECT
			c.inviter_user_id, c.inviter_email, c.user_count, c.distinct_ip_count,
			c.user_ids, c.user_emails, c.total_gift_consumed, c.total_gift_offset,
			c.request_count, c.last_seen_at,
			COALESCE((
				SELECT SUM(l.remaining_amount)::double precision
				FROM gift_wallet_lots l
				WHERE l.user_id = ANY(c.user_ids)
				  AND l.status = 'active'
				  AND l.remaining_amount > 0
				  AND (l.expires_at IS NULL OR l.expires_at > $3)
			), 0) AS total_unused_gift
		FROM clusters c
		ORDER BY c.total_gift_consumed DESC, c.user_count DESC
		LIMIT 50
	`, since, minUsers, now)
	if err != nil {
		return nil, err
	}
	for invRows.Next() {
		var (
			a         service.ConsumptionAbuseAlert
			inviterID int64
			userIDs   pq.Int64Array
			emails    pq.StringArray
		)
		a.AlertType = "inviter_tree_cluster"
		if err := invRows.Scan(
			&inviterID, &a.InviterEmail, &a.UserCount, &a.DistinctIPCount,
			&userIDs, &emails, &a.TotalGiftConsumed, &a.TotalGiftOffset,
			&a.RequestCount, &a.LastSeenAt, &a.TotalUnusedGiftUSD,
		); err != nil {
			_ = invRows.Close()
			return nil, err
		}
		a.InviterUserID = &inviterID
		a.ClusterKey = fmt.Sprintf("inviter:%d", inviterID)
		a.UserIDs = []int64(userIDs)
		a.UserEmails = []string(emails)
		alerts = append(alerts, a)
	}
	_ = invRows.Close()
	return alerts, invRows.Err()
}

func (r *giftCampaignRepository) ListActiveLotsForUsers(ctx context.Context, userIDs []int64, now time.Time) ([]service.GiftActiveLotRef, error) {
	if r == nil || r.db == nil || len(userIDs) == 0 {
		return []service.GiftActiveLotRef{}, nil
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, remaining_amount::double precision
		FROM gift_wallet_lots
		WHERE user_id = ANY($1::bigint[])
		  AND status = 'active'
		  AND remaining_amount > 0
		  AND (expires_at IS NULL OR expires_at > $2)
		ORDER BY id ASC
	`, pq.Array(userIDs), now)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := make([]service.GiftActiveLotRef, 0)
	for rows.Next() {
		var item service.GiftActiveLotRef
		if err := rows.Scan(&item.ID, &item.RemainingAmount); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func dedupeInt64s(in []int64) []int64 {
	if len(in) <= 1 {
		return in
	}
	seen := make(map[int64]struct{}, len(in))
	out := make([]int64, 0, len(in))
	for _, v := range in {
		if v <= 0 {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}
