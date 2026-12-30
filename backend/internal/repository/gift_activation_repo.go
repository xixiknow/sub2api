package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

type giftActivationRepository struct {
	db *sql.DB
}

func NewGiftActivationRepository(sqlDB *sql.DB) service.GiftActivationRepository {
	return &giftActivationRepository{db: sqlDB}
}

func isGiftActivationPQConstraint(err error, constraint string) bool {
	var pqErr *pq.Error
	if !errors.As(err, &pqErr) || pqErr.Code != "23505" {
		return false
	}
	if constraint == "" {
		return true
	}
	return pqErr.Constraint == constraint
}

const giftActivationSelectCols = `
	a.id, a.campaign_id, a.campaign_key, a.user_id, COALESCE(u.email, ''), COALESCE(u.username, ''), u.created_at,
	a.email_hash, a.oauth_identity_hash, a.app_id, a.qq_openid, a.union_openid, a.group_openid,
	a.inviter_user_id, a.status,
	a.base_reward_usd::double precision, a.invitee_reward_usd::double precision, a.inviter_reward_usd::double precision,
	a.base_reward_status, a.invite_reward_status, to_char(a.reserved_stat_date, 'YYYY-MM-DD'),
	a.base_lot_id, a.invitee_lot_id, a.inviter_lot_id,
	a.risk_level, a.risk_signals, a.risk_facts, a.rule_version,
	a.captcha_fingerprint, a.captcha_verified_at, a.activated_at, a.window_expires_at,
	a.reviewed_by, a.reviewed_at, a.review_note,
	a.appeal_status, a.appeal_reason, a.appealed_at,
	a.appeal_resolved_by, a.appeal_resolved_at, a.appeal_resolution_note,
	a.created_at, a.updated_at
`

type giftActivationScanner interface {
	Scan(dest ...any) error
}

func scanGiftActivation(sc giftActivationScanner) (*service.GiftNewcomerActivation, error) {
	var (
		item             service.GiftNewcomerActivation
		campaignID       sql.NullInt64
		userCreatedAt    sql.NullTime
		signalsRaw       []byte
		factsRaw         []byte
		inviterID        sql.NullInt64
		reservedStatDate sql.NullString
		baseLotID        sql.NullInt64
		inviteeLotID     sql.NullInt64
		inviterLotID     sql.NullInt64
		captchaAt        sql.NullTime
		activatedAt      sql.NullTime
		reviewedBy       sql.NullInt64
		reviewedAt       sql.NullTime
		reviewNote       sql.NullString
		appealReason     sql.NullString
		appealedAt       sql.NullTime
		appealResBy      sql.NullInt64
		appealResAt      sql.NullTime
		appealResNote    sql.NullString
	)
	if err := sc.Scan(
		&item.ID, &campaignID, &item.CampaignKey, &item.UserID, &item.UserEmail, &item.Username, &userCreatedAt,
		&item.EmailHash, &item.OAuthIdentityHash, &item.AppID, &item.QQOpenID, &item.UnionOpenID, &item.GroupOpenID,
		&inviterID, &item.Status,
		&item.BaseRewardUSD, &item.InviteeRewardUSD, &item.InviterRewardUSD,
		&item.BaseRewardStatus, &item.InviteRewardStatus, &reservedStatDate,
		&baseLotID, &inviteeLotID, &inviterLotID,
		&item.RiskLevel, &signalsRaw, &factsRaw, &item.RuleVersion,
		&item.CaptchaFingerprint, &captchaAt, &activatedAt, &item.WindowExpiresAt,
		&reviewedBy, &reviewedAt, &reviewNote,
		&item.AppealStatus, &appealReason, &appealedAt,
		&appealResBy, &appealResAt, &appealResNote,
		&item.CreatedAt, &item.UpdatedAt,
	); err != nil {
		return nil, err
	}
	if campaignID.Valid {
		v := campaignID.Int64
		item.CampaignID = &v
	}
	if reservedStatDate.Valid && reservedStatDate.String != "" {
		v := reservedStatDate.String
		item.ReservedStatDate = &v
	}
	if baseLotID.Valid {
		v := baseLotID.Int64
		item.BaseLotID = &v
	}
	if inviteeLotID.Valid {
		v := inviteeLotID.Int64
		item.InviteeLotID = &v
	}
	if inviterLotID.Valid {
		v := inviterLotID.Int64
		item.InviterLotID = &v
	}
	if userCreatedAt.Valid {
		t := userCreatedAt.Time
		item.UserCreatedAt = &t
	}
	if inviterID.Valid {
		v := inviterID.Int64
		item.InviterUserID = &v
	}
	if captchaAt.Valid {
		t := captchaAt.Time
		item.CaptchaVerifiedAt = &t
	}
	if activatedAt.Valid {
		t := activatedAt.Time
		item.ActivatedAt = &t
	}
	if reviewedBy.Valid {
		v := reviewedBy.Int64
		item.ReviewedBy = &v
	}
	if reviewedAt.Valid {
		t := reviewedAt.Time
		item.ReviewedAt = &t
	}
	if reviewNote.Valid {
		v := reviewNote.String
		item.ReviewNote = &v
	}
	if appealReason.Valid {
		v := appealReason.String
		item.AppealReason = &v
	}
	if appealedAt.Valid {
		t := appealedAt.Time
		item.AppealedAt = &t
	}
	if appealResBy.Valid {
		v := appealResBy.Int64
		item.AppealResolvedBy = &v
	}
	if appealResAt.Valid {
		t := appealResAt.Time
		item.AppealResolvedAt = &t
	}
	if appealResNote.Valid {
		v := appealResNote.String
		item.AppealResolutionNote = &v
	}
	item.RiskSignals = []string{}
	if len(signalsRaw) > 0 {
		_ = json.Unmarshal(signalsRaw, &item.RiskSignals)
	}
	item.RiskFacts = map[string]any{}
	if len(factsRaw) > 0 {
		_ = json.Unmarshal(factsRaw, &item.RiskFacts)
	}
	return &item, nil
}

func (r *giftActivationRepository) GetByUserID(ctx context.Context, userID int64) (*service.GiftNewcomerActivation, error) {
	if r == nil || r.db == nil {
		return nil, nil
	}
	row := r.db.QueryRowContext(ctx, `
		SELECT `+giftActivationSelectCols+`
		FROM gift_newcomer_activations a
		LEFT JOIN users u ON u.id = a.user_id
		WHERE a.user_id = $1
	`, userID)
	item, err := scanGiftActivation(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return item, err
}

func (r *giftActivationRepository) GetByID(ctx context.Context, id int64) (*service.GiftNewcomerActivation, error) {
	if r == nil || r.db == nil {
		return nil, nil
	}
	row := r.db.QueryRowContext(ctx, `
		SELECT `+giftActivationSelectCols+`
		FROM gift_newcomer_activations a
		LEFT JOIN users u ON u.id = a.user_id
		WHERE a.id = $1
	`, id)
	item, err := scanGiftActivation(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return item, err
}

// GetUserInviterID returns the user's signup-time direct inviter ONLY.
// Post-signup retroactive inviter binding (updated_at > user.created_at + 5m when not already frozen
// on gift_newcomer_activations) is intentionally excluded per PRD §1.
func (r *giftActivationRepository) GetUserInviterID(ctx context.Context, userID int64) (*int64, error) {
	if r == nil || r.db == nil {
		return nil, nil
	}
	var inviter sql.NullInt64
	err := r.db.QueryRowContext(ctx, `
		SELECT ua.inviter_id
		FROM user_affiliates ua
		JOIN users u ON u.id = ua.user_id
		WHERE ua.user_id = $1
		  AND ua.inviter_id IS NOT NULL
		  AND ua.inviter_id <> ua.user_id
		  AND (
		      ua.updated_at <= u.created_at + INTERVAL '5 minutes'
		      OR EXISTS (
		          SELECT 1 FROM gift_newcomer_activations a
		          WHERE a.user_id = ua.user_id AND a.inviter_user_id = ua.inviter_id
		      )
		  )
	`, userID).Scan(&inviter)
	if errors.Is(err, sql.ErrNoRows) || !inviter.Valid {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	v := inviter.Int64
	return &v, nil
}

func (r *giftActivationRepository) BindCampaignIfUnset(ctx context.Context, userID, campaignID int64, campaignKey string) error {
	if r == nil || r.db == nil || userID <= 0 || campaignID <= 0 {
		return nil
	}
	_, err := r.db.ExecContext(ctx, `
		UPDATE gift_newcomer_activations
		SET campaign_id = $2,
		    campaign_key = CASE WHEN $3 <> '' THEN $3 ELSE campaign_key END,
		    updated_at = NOW()
		WHERE user_id = $1 AND campaign_id IS NULL
	`, userID, campaignID, strings.TrimSpace(campaignKey))
	return err
}

func (r *giftActivationRepository) EnsurePendingForUser(
	ctx context.Context,
	user *service.User,
	inviterID *int64,
	windowExpiresAt time.Time,
	ruleVersion string,
	now time.Time,
) (*service.GiftNewcomerActivation, error) {
	emailHash := service.HashNormalizedEmail(user.Email)
	oauthHash := r.lookupUserPrimaryOAuthHash(ctx, r.db, user.ID)
	status := service.GiftActivationStatusPendingActivation
	if !windowExpiresAt.After(now) {
		status = service.GiftActivationStatusExpired
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO gift_newcomer_activations (
			campaign_key, user_id, email_hash, oauth_identity_hash,
			inviter_user_id, status, rule_version, window_expires_at, created_at, updated_at
		) VALUES ('default', $1, $2, $3, $4, $5, $6, $7, $8, $8)
		ON CONFLICT (user_id) DO NOTHING
	`, user.ID, emailHash, oauthHash, inviterID, status, ruleVersion, windowExpiresAt, now)
	if err != nil {
		return nil, err
	}
	return r.GetByUserID(ctx, user.ID)
}

func (r *giftActivationRepository) lookupUserPrimaryOAuthHash(ctx context.Context, q interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}, userID int64) string {
	var providerKey, providerSubject string
	err := q.QueryRowContext(ctx, `
		SELECT provider_key, provider_subject
		FROM auth_identities
		WHERE user_id = $1 AND provider_type = 'oauth'
		ORDER BY created_at ASC, id ASC
		LIMIT 1
	`, userID).Scan(&providerKey, &providerSubject)
	if err != nil {
		return ""
	}
	return service.HashNormalizedEmail(providerKey + ":" + providerSubject)
}

func (r *giftActivationRepository) ReplaceActivationCode(ctx context.Context, appID string, userID int64, codeHash string, expiresAt, now time.Time) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM gift_activation_codes WHERE user_id = $1 OR expires_at <= $2`, userID, now); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO gift_activation_codes (app_id, user_id, code_hash, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`, appID, userID, codeHash, expiresAt, now); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *giftActivationRepository) RedeemActivationCode(ctx context.Context, params service.GiftActivationRedeemParams) (*service.GiftNewcomerActivation, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	// 1. Atomically consume the one-time code inside the TX (prevents concurrent double redemption).
	var userID int64
	err = tx.QueryRowContext(ctx, `
		DELETE FROM gift_activation_codes
		WHERE app_id = $1 AND code_hash = $2 AND expires_at > $3
		RETURNING user_id
	`, params.AppID, params.CodeHash, params.Now).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrGiftActivationCodeInvalid
	}
	if err != nil {
		return nil, err
	}

	// 2. Load user and enforce hard old-user cutoff.
	var (
		userEmail     string
		userStatus    string
		userCreatedAt time.Time
	)
	if err := tx.QueryRowContext(ctx, `
		SELECT email, status, created_at FROM users WHERE id = $1 AND deleted_at IS NULL
	`, userID).Scan(&userEmail, &userStatus, &userCreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrUserNotFound
		}
		return nil, err
	}
	if userStatus != service.StatusActive {
		return nil, service.ErrGiftActivationInvalidState
	}
	if params.Config.IsLegacyUser(userCreatedAt) {
		return nil, service.ErrGiftActivationLegacyUser
	}

	// 3. Enforce: a QQ that EVER bound an old account (< campaign_start_at) — even after /unbind — is permanently blocked.
	if params.Config.CampaignStartAt != nil {
		var oldBoundCount int
		err = tx.QueryRowContext(ctx, `
			SELECT COUNT(*)
			FROM (
				SELECT h.user_id, h.user_created_at
				FROM qqbot_binding_history h
				WHERE h.app_id = $1
				  AND (h.qq_openid = $2 OR ($3 <> '' AND h.union_openid = $3))
				  AND h.user_created_at < $4
				UNION ALL
				SELECT b.user_id, u.created_at
				FROM qqbot_bindings b
				JOIN users u ON u.id = b.user_id
				WHERE b.app_id = $1 AND b.openid = $2 AND u.created_at < $4
			) t
		`, params.AppID, params.QQOpenID, params.UnionOpenID, *params.Config.CampaignStartAt).Scan(&oldBoundCount)
		if err != nil {
			return nil, err
		}
		if oldBoundCount > 0 {
			return nil, service.ErrGiftActivationOldQQBlocked
		}
	}

	// 4. If user already has an active qqbot_bindings entry with a different QQ, reject.
	var currentBoundOpenID string
	err = tx.QueryRowContext(ctx, `
		SELECT openid FROM qqbot_bindings WHERE app_id = $1 AND user_id = $2
	`, params.AppID, userID).Scan(&currentBoundOpenID)
	if err == nil && currentBoundOpenID != "" && currentBoundOpenID != params.QQOpenID {
		return nil, service.ErrGiftActivationDifferentBoundQQ
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	// 5. Lock/ensure the user's activation row (only capture signup-time inviter; never retroactively bind post-signup inviter).
	var inviter sql.NullInt64
	_ = tx.QueryRowContext(ctx, `
		SELECT ua.inviter_id
		FROM user_affiliates ua
		JOIN users u ON u.id = ua.user_id
		WHERE ua.user_id = $1
		  AND ua.inviter_id IS NOT NULL
		  AND ua.inviter_id <> ua.user_id
		  AND (
		      ua.updated_at <= u.created_at + INTERVAL '5 minutes'
		      OR EXISTS (
		          SELECT 1 FROM gift_newcomer_activations a
		          WHERE a.user_id = ua.user_id AND a.inviter_user_id = ua.inviter_id
		      )
		  )
	`, userID).Scan(&inviter)
	var inviterPtr *int64
	if inviter.Valid {
		v := inviter.Int64
		inviterPtr = &v
	}
	emailHash := service.HashNormalizedEmail(userEmail)
	oauthHash := r.lookupUserPrimaryOAuthHash(ctx, tx, userID)
	defaultWindow := userCreatedAt.UTC().Add(time.Duration(params.Config.ActivationWindowHours) * time.Hour)

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO gift_newcomer_activations (
			campaign_key, user_id, email_hash, oauth_identity_hash,
			inviter_user_id, status, rule_version, window_expires_at, created_at, updated_at
		) VALUES ('default', $1, $2, $3, $4, $5, $6, $7, $8, $8)
		ON CONFLICT (user_id) DO NOTHING
	`, userID, emailHash, oauthHash, inviterPtr, service.GiftActivationStatusPendingActivation, params.Config.RuleVersion, defaultWindow, params.Now); err != nil {
		return nil, err
	}

	var (
		activationID    int64
		curStatus       string
		windowExpiresAt time.Time
		storedInviter   sql.NullInt64
	)
	if err := tx.QueryRowContext(ctx, `
		SELECT id, status, window_expires_at, inviter_user_id
		FROM gift_newcomer_activations
		WHERE user_id = $1
		FOR UPDATE
	`, userID).Scan(&activationID, &curStatus, &windowExpiresAt, &storedInviter); err != nil {
		return nil, err
	}
	// Preserve frozen signup-time inviter; if row was created at signup without inviter, do NOT retroactively accept a later-bound inviter.
	if storedInviter.Valid {
		v := storedInviter.Int64
		inviterPtr = &v
	} else {
		inviterPtr = nil
	}
	if curStatus != service.GiftActivationStatusPendingActivation {
		return nil, service.ErrGiftActivationInvalidState
	}
	if !windowExpiresAt.After(params.Now) {
		_, _ = tx.ExecContext(ctx, `
			UPDATE gift_newcomer_activations SET status = $2, updated_at = $3 WHERE id = $1
		`, activationID, service.GiftActivationStatusExpired, params.Now)
		_ = insertActivationEventTx(ctx, tx, activationID, userID, "window_expired", "system", nil, map[string]any{"stage": "qq_activation"}, params.Now)
		_ = tx.Commit()
		return nil, service.ErrGiftActivationWindowExpired
	}

	// 6. Pre-check lifetime QQ / identity dedup (DB unique indexes also enforce under races).
	var qqUsed int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM gift_newcomer_activations
		WHERE app_id = $1 AND id <> $2
		  AND (qq_openid = $3 OR ($4 <> '' AND union_openid = $4))
	`, params.AppID, activationID, params.QQOpenID, params.UnionOpenID).Scan(&qqUsed); err != nil {
		return nil, err
	}
	if qqUsed > 0 {
		return nil, service.ErrGiftActivationQQAlreadyUsed
	}

	// 7. Evaluate risk signals (A/B/C/D).
	decision := service.GiftActivationRiskDecision{
		NextStatus: service.GiftActivationStatusApproved,
		RiskLevel:  service.GiftRiskLevelNone,
		Signals:    []string{},
		Facts:      map[string]any{},
	}
	if params.EvaluateRisk != nil {
		decision = params.EvaluateRisk(ctx, userID, inviterPtr)
	}

	signalsJSON, _ := json.Marshal(decision.Signals)
	factsJSON, _ := json.Marshal(decision.Facts)
	nextWindow := windowExpiresAt
	if decision.NextStatus == service.GiftActivationStatusPendingCaptcha {
		nextWindow = params.Now.Add(time.Duration(params.Config.CaptchaWindowHours) * time.Hour)
	}

	// 8. Commit activation state (never touches qqbot_bindings!).
	if _, err := tx.ExecContext(ctx, `
		UPDATE gift_newcomer_activations
		SET app_id = $2,
		    qq_openid = $3,
		    union_openid = $4,
		    group_openid = $5,
		    email_hash = $6,
		    oauth_identity_hash = $7,
		    inviter_user_id = $8,
		    status = $9,
		    risk_level = $10,
		    risk_signals = $11::jsonb,
		    risk_facts = $12::jsonb,
		    rule_version = $13,
		    activated_at = $14,
		    window_expires_at = $15,
		    updated_at = $14
		WHERE id = $1
	`, activationID, params.AppID, params.QQOpenID, params.UnionOpenID, params.GroupOpenID,
		emailHash, oauthHash, inviterPtr, decision.NextStatus, decision.RiskLevel,
		string(signalsJSON), string(factsJSON), params.Config.RuleVersion, params.Now, nextWindow); err != nil {
		if isGiftActivationPQConstraint(err, "uq_gift_newcomer_activations_app_qq") ||
			isGiftActivationPQConstraint(err, "uq_gift_newcomer_activations_app_union") {
			return nil, service.ErrGiftActivationQQAlreadyUsed
		}
		if isGiftActivationPQConstraint(err, "uq_gift_newcomer_activations_email_hash") ||
			isGiftActivationPQConstraint(err, "uq_gift_newcomer_activations_oauth_hash") {
			return nil, service.ErrGiftActivationDuplicateIdentity
		}
		return nil, err
	}

	_ = insertActivationEventTx(ctx, tx, activationID, userID, "qq_activated", "qqbot", nil, map[string]any{
		"group_openid": params.GroupOpenID,
		"next_status":  decision.NextStatus,
		"risk_level":   decision.RiskLevel,
		"risk_signals": decision.Signals,
		"rule_version": params.Config.RuleVersion,
	}, params.Now)

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetByID(ctx, activationID)
}

func (r *giftActivationRepository) CompleteSecondaryCaptcha(ctx context.Context, userID int64, fingerprint string, now time.Time) (*service.GiftNewcomerActivation, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		id              int64
		status          string
		windowExpiresAt time.Time
		factsRaw        []byte
	)
	err = tx.QueryRowContext(ctx, `
		SELECT id, status, window_expires_at, risk_facts
		FROM gift_newcomer_activations
		WHERE user_id = $1
		FOR UPDATE
	`, userID).Scan(&id, &status, &windowExpiresAt, &factsRaw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrGiftActivationNotFound
	}
	if err != nil {
		return nil, err
	}
	if status != service.GiftActivationStatusPendingCaptcha {
		return nil, service.ErrGiftActivationInvalidState
	}
	if !windowExpiresAt.After(now) {
		_, _ = tx.ExecContext(ctx, `UPDATE gift_newcomer_activations SET status = $2, updated_at = $3 WHERE id = $1`,
			id, service.GiftActivationStatusExpired, now)
		_ = insertActivationEventTx(ctx, tx, id, userID, "window_expired", "system", nil, map[string]any{"stage": "secondary_captcha"}, now)
		_ = tx.Commit()
		return nil, service.ErrGiftActivationWindowExpired
	}

	nextStatus := service.GiftActivationStatusApproved
	var facts map[string]any
	if len(factsRaw) > 0 && json.Unmarshal(factsRaw, &facts) == nil {
		if v, ok := facts["invite_relation_review_after_captcha"].(bool); ok && v {
			nextStatus = service.GiftActivationStatusPendingReview
		}
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE gift_newcomer_activations
		SET captcha_fingerprint = $2,
		    captcha_verified_at = $3,
		    status = $4,
		    updated_at = $3
		WHERE id = $1
	`, id, fingerprint, now, nextStatus); err != nil {
		if isGiftActivationPQConstraint(err, "uq_gift_newcomer_activations_captcha_fp") {
			return nil, service.ErrGiftActivationCaptchaReplayed
		}
		return nil, err
	}

	_ = insertActivationEventTx(ctx, tx, id, userID, "captcha_passed", "user", &userID, map[string]any{
		"next_status": nextStatus,
	}, now)

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetByID(ctx, id)
}

func (r *giftActivationRepository) SubmitAppeal(ctx context.Context, userID int64, reason string, now time.Time) (*service.GiftNewcomerActivation, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		id           int64
		status       string
		appealStatus string
	)
	err = tx.QueryRowContext(ctx, `
		SELECT id, status, appeal_status
		FROM gift_newcomer_activations
		WHERE user_id = $1
		FOR UPDATE
	`, userID).Scan(&id, &status, &appealStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrGiftActivationNotFound
	}
	if err != nil {
		return nil, err
	}
	if status != service.GiftActivationStatusRejected && status != service.GiftActivationStatusPendingReview {
		return nil, service.ErrGiftActivationInvalidState
	}
	if appealStatus != service.GiftAppealStatusNone {
		return nil, service.ErrGiftActivationAppealLimitReached
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE gift_newcomer_activations
		SET appeal_status = $2, appeal_reason = $3, appealed_at = $4, updated_at = $4
		WHERE id = $1
	`, id, service.GiftAppealStatusPending, reason, now); err != nil {
		return nil, err
	}
	_ = insertActivationEventTx(ctx, tx, id, userID, "appeal_submitted", "user", &userID, map[string]any{
		"reason": reason,
	}, now)

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetByID(ctx, id)
}

func (r *giftActivationRepository) AdminDecide(
	ctx context.Context,
	activationID, operatorID int64,
	decision, note string,
	captchaWindowHours int,
	now time.Time,
) (*service.GiftNewcomerActivation, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		userID int64
		status string
	)
	err = tx.QueryRowContext(ctx, `
		SELECT user_id, status FROM gift_newcomer_activations WHERE id = $1 FOR UPDATE
	`, activationID).Scan(&userID, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrGiftActivationNotFound
	}
	if err != nil {
		return nil, err
	}

	var nextStatus, eventType string
	switch decision {
	case service.GiftActivationDecisionApprove:
		nextStatus = service.GiftActivationStatusApproved
		eventType = "admin_approved"
	case service.GiftActivationDecisionReject:
		nextStatus = service.GiftActivationStatusRejected
		eventType = "admin_rejected"
	case service.GiftActivationDecisionRequireCaptcha:
		nextStatus = service.GiftActivationStatusPendingCaptcha
		eventType = "admin_require_captcha"
	default:
		return nil, service.ErrGiftActivationInvalidState
	}

	if decision == service.GiftActivationDecisionRequireCaptcha {
		newWindow := now.Add(time.Duration(captchaWindowHours) * time.Hour)
		_, err = tx.ExecContext(ctx, `
			UPDATE gift_newcomer_activations
			SET status = $2, reviewed_by = $3, reviewed_at = $4, review_note = $5,
			    window_expires_at = $6, updated_at = $4
			WHERE id = $1
		`, activationID, nextStatus, operatorID, now, note, newWindow)
	} else {
		_, err = tx.ExecContext(ctx, `
			UPDATE gift_newcomer_activations
			SET status = $2, reviewed_by = $3, reviewed_at = $4, review_note = $5, updated_at = $4
			WHERE id = $1
		`, activationID, nextStatus, operatorID, now, note)
	}
	if err != nil {
		if isGiftActivationPQConstraint(err, "uq_gift_newcomer_activations_email_hash") ||
			isGiftActivationPQConstraint(err, "uq_gift_newcomer_activations_oauth_hash") {
			return nil, service.ErrGiftActivationDuplicateIdentity
		}
		return nil, err
	}
	_ = insertActivationEventTx(ctx, tx, activationID, userID, eventType, "admin", &operatorID, map[string]any{
		"prev_status": status,
		"next_status": nextStatus,
		"note":        note,
	}, now)

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetByID(ctx, activationID)
}

func (r *giftActivationRepository) AdminResolveAppeal(
	ctx context.Context,
	activationID, operatorID int64,
	decision, note string,
	now time.Time,
) (*service.GiftNewcomerActivation, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		userID       int64
		status       string
		appealStatus string
	)
	err = tx.QueryRowContext(ctx, `
		SELECT user_id, status, appeal_status FROM gift_newcomer_activations WHERE id = $1 FOR UPDATE
	`, activationID).Scan(&userID, &status, &appealStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrGiftActivationNotFound
	}
	if err != nil {
		return nil, err
	}
	if appealStatus != service.GiftAppealStatusPending {
		return nil, service.ErrGiftActivationInvalidState
	}

	nextAppeal := service.GiftAppealStatusRejected
	nextStatus := status
	if decision == service.GiftActivationDecisionApprove {
		nextAppeal = service.GiftAppealStatusApproved
		nextStatus = service.GiftActivationStatusApproved
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE gift_newcomer_activations
		SET status = $2,
		    appeal_status = $3,
		    appeal_resolved_by = $4,
		    appeal_resolved_at = $5,
		    appeal_resolution_note = $6,
		    updated_at = $5
		WHERE id = $1
	`, activationID, nextStatus, nextAppeal, operatorID, now, note); err != nil {
		return nil, err
	}
	_ = insertActivationEventTx(ctx, tx, activationID, userID, "appeal_resolved", "admin", &operatorID, map[string]any{
		"decision":    decision,
		"next_status": nextStatus,
		"note":        note,
	}, now)

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetByID(ctx, activationID)
}

func (r *giftActivationRepository) ExpireTimedOut(ctx context.Context, now time.Time) (int64, error) {
	ids, err := r.ExpireTimedOutIDs(ctx, now)
	return int64(len(ids)), err
}

func (r *giftActivationRepository) ExpireTimedOutIDs(ctx context.Context, now time.Time) ([]int64, error) {
	if r == nil || r.db == nil {
		return nil, nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, `
		UPDATE gift_newcomer_activations
		SET status = $1, updated_at = $2
		WHERE status IN ($3, $4) AND window_expires_at <= $2
		RETURNING id, user_id
	`, service.GiftActivationStatusExpired, now,
		service.GiftActivationStatusPendingActivation, service.GiftActivationStatusPendingCaptcha)
	if err != nil {
		return nil, err
	}
	type pair struct{ id, uid int64 }
	var expired []pair
	for rows.Next() {
		var p pair
		if err := rows.Scan(&p.id, &p.uid); err != nil {
			_ = rows.Close()
			return nil, err
		}
		expired = append(expired, p)
	}
	_ = rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(expired))
	for _, p := range expired {
		ids = append(ids, p.id)
		_ = insertActivationEventTx(ctx, tx, p.id, p.uid, "window_expired", "system", nil, map[string]any{
			"reason": "72h window elapsed",
		}, now)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return ids, nil
}

func (r *giftActivationRepository) ExpireTimedOutForUser(ctx context.Context, userID int64, now time.Time) error {
	_, err := r.ExpireTimedOutForUserID(ctx, userID, now)
	return err
}

func (r *giftActivationRepository) ExpireTimedOutForUserID(ctx context.Context, userID int64, now time.Time) (int64, error) {
	if r == nil || r.db == nil {
		return 0, nil
	}
	var id int64
	err := r.db.QueryRowContext(ctx, `
		UPDATE gift_newcomer_activations
		SET status = $2, updated_at = $3
		WHERE user_id = $1 AND status IN ($4, $5) AND window_expires_at <= $3
		RETURNING id
	`, userID, service.GiftActivationStatusExpired, now,
		service.GiftActivationStatusPendingActivation, service.GiftActivationStatusPendingCaptcha).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	_ = r.AppendEvent(ctx, id, userID, "window_expired", "system", nil, map[string]any{"reason": "window elapsed"})
	return id, nil
}

func (r *giftActivationRepository) ListActivations(
	ctx context.Context,
	filter service.GiftActivationFilter,
	params pagination.PaginationParams,
	now time.Time,
) ([]service.GiftNewcomerActivation, *pagination.PaginationResult, error) {
	var where []string
	var args []any
	idx := 1

	if filter.UserID != nil && *filter.UserID > 0 {
		where = append(where, fmt.Sprintf("a.user_id = $%d", idx))
		args = append(args, *filter.UserID)
		idx++
	}
	if v := strings.TrimSpace(filter.Status); v != "" {
		where = append(where, fmt.Sprintf("a.status = $%d", idx))
		args = append(args, v)
		idx++
	}
	if v := strings.TrimSpace(filter.AppealStatus); v != "" {
		where = append(where, fmt.Sprintf("a.appeal_status = $%d", idx))
		args = append(args, v)
		idx++
	}
	if v := strings.TrimSpace(filter.RiskLevel); v != "" {
		where = append(where, fmt.Sprintf("a.risk_level = $%d", idx))
		args = append(args, v)
		idx++
	}
	if v := strings.TrimSpace(filter.Signal); v != "" {
		where = append(where, fmt.Sprintf("a.risk_signals ? $%d", idx))
		args = append(args, v)
		idx++
	}
	if v := strings.TrimSpace(filter.QQOpenID); v != "" {
		where = append(where, fmt.Sprintf("a.qq_openid = $%d", idx))
		args = append(args, v)
		idx++
	}
	slaHours := filter.SLAHours
	if slaHours <= 0 {
		slaHours = 24
	}
	slaCutoff := now.Add(-time.Duration(slaHours) * time.Hour)
	if filter.OverdueOnly {
		where = append(where, fmt.Sprintf("a.status = 'pending_review' AND a.activated_at IS NOT NULL AND a.activated_at <= $%d", idx))
		args = append(args, slaCutoff)
		idx++
	}

	whereSQL := ""
	if len(where) > 0 {
		whereSQL = "WHERE " + strings.Join(where, " AND ")
	}

	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM gift_newcomer_activations a "+whereSQL, args...).Scan(&total); err != nil {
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
		FROM gift_newcomer_activations a
		LEFT JOIN users u ON u.id = a.user_id
		%s
		ORDER BY a.updated_at DESC, a.id DESC
		LIMIT $%d OFFSET $%d
	`, giftActivationSelectCols, whereSQL, idx, idx+1), args...)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.GiftNewcomerActivation, 0)
	for rows.Next() {
		item, err := scanGiftActivation(rows)
		if err != nil {
			return nil, nil, err
		}
		if item.Status == service.GiftActivationStatusPendingReview && item.ActivatedAt != nil && !item.ActivatedAt.After(slaCutoff) {
			item.Overdue = true
		}
		items = append(items, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return items, buildGiftPaginationResult(total, page, pageSize), nil
}

func (r *giftActivationRepository) ListEvents(ctx context.Context, activationID int64) ([]service.GiftActivationEvent, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, activation_id, user_id, event_type, actor_type, actor_id, detail, created_at
		FROM gift_activation_events
		WHERE activation_id = $1
		ORDER BY created_at ASC, id ASC
	`, activationID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]service.GiftActivationEvent, 0)
	for rows.Next() {
		var (
			ev        service.GiftActivationEvent
			actorID   sql.NullInt64
			detailRaw []byte
		)
		if err := rows.Scan(&ev.ID, &ev.ActivationID, &ev.UserID, &ev.EventType, &ev.ActorType, &actorID, &detailRaw, &ev.CreatedAt); err != nil {
			return nil, err
		}
		if actorID.Valid {
			v := actorID.Int64
			ev.ActorID = &v
		}
		ev.Detail = map[string]any{}
		if len(detailRaw) > 0 {
			_ = json.Unmarshal(detailRaw, &ev.Detail)
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}

func (r *giftActivationRepository) AppendEvent(ctx context.Context, activationID, userID int64, eventType, actorType string, actorID *int64, detail map[string]any) error {
	if r == nil || r.db == nil {
		return nil
	}
	return insertActivationEventTx(ctx, r.db, activationID, userID, eventType, actorType, actorID, detail, time.Now().UTC())
}

func insertActivationEventTx(
	ctx context.Context,
	exec interface {
		ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	},
	activationID, userID int64,
	eventType, actorType string,
	actorID *int64,
	detail map[string]any,
	now time.Time,
) error {
	if detail == nil {
		detail = map[string]any{}
	}
	b, _ := json.Marshal(detail)
	_, err := exec.ExecContext(ctx, `
		INSERT INTO gift_activation_events (activation_id, user_id, event_type, actor_type, actor_id, detail, created_at)
		VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7)
	`, activationID, userID, eventType, actorType, actorID, string(b), now)
	return err
}

func (r *giftActivationRepository) CollectRiskInput(
	ctx context.Context,
	userID int64,
	inviterID *int64,
	cfg service.CampaignActivationConfig,
	now time.Time,
) (service.GiftActivationRiskInput, error) {
	in := service.GiftActivationRiskInput{
		EntryType:     "email",
		InviterUserID: inviterID,
	}
	if r == nil || r.db == nil {
		return in, nil
	}

	// 1. Find this user's registration server event (entry_type, flow_id, browser_fp_hash, client_ip).
	var (
		flowID    sql.NullString
		entryType sql.NullString
		fpHash    sql.NullString
		clientIP  sql.NullString
		regTime   sql.NullTime
	)
	_ = r.db.QueryRowContext(ctx, `
		SELECT flow_id, entry_type, browser_fp_hash, client_ip, created_at
		FROM registration_telemetry_events
		WHERE user_id = $1 AND source = 'server'
		ORDER BY created_at DESC, id DESC
		LIMIT 1
	`, userID).Scan(&flowID, &entryType, &fpHash, &clientIP, &regTime)

	if entryType.Valid && strings.TrimSpace(entryType.String) != "" {
		in.EntryType = strings.TrimSpace(entryType.String)
	}
	if fpHash.Valid {
		in.BrowserFPHash = strings.TrimSpace(fpHash.String)
	}
	if clientIP.Valid {
		in.ClientIP = strings.TrimSpace(clientIP.String)
	}
	anchorTime := now
	if regTime.Valid {
		anchorTime = regTime.Time
	}

	// 2. Check Signal A: client web funnel events matching this flow_id or user_id.
	var clientEvents int
	if flowID.Valid && strings.TrimSpace(flowID.String) != "" {
		_ = r.db.QueryRowContext(ctx, `
			SELECT COUNT(*)
			FROM registration_telemetry_events
			WHERE source = 'client' AND flow_id = $1
			  AND event_name IN ('page_ready', 'submit_click', 'verify_enter')
		`, flowID.String).Scan(&clientEvents)
	}
	in.HasClientWebFlow = clientEvents > 0

	// 3. Check Signal B: distinct new accounts sharing browser_fp_hash in rolling window.
	if in.BrowserFPHash != "" {
		fpSince := anchorTime.Add(-time.Duration(cfg.BrowserFPWindowHours) * time.Hour)
		_ = r.db.QueryRowContext(ctx, `
			SELECT COUNT(DISTINCT user_id)
			FROM registration_telemetry_events
			WHERE browser_fp_hash = $1 AND user_id IS NOT NULL AND created_at >= $2
		`, in.BrowserFPHash, fpSince).Scan(&in.BrowserFPAccountCount)
	}

	// 4. Check Signal C: distinct new accounts sharing client_ip in rolling window.
	if in.ClientIP != "" {
		ipSince := anchorTime.Add(-time.Duration(cfg.IPWindowMinutes) * time.Minute)
		_ = r.db.QueryRowContext(ctx, `
			SELECT COUNT(DISTINCT user_id)
			FROM registration_telemetry_events
			WHERE client_ip = $1 AND user_id IS NOT NULL AND created_at >= $2
		`, in.ClientIP, ipSince).Scan(&in.IPAccountCount)
	}

	// 5. Check Signal D: inviter overlap / abuse history.
	if inviterID != nil && *inviterID > 0 {
		if in.BrowserFPHash != "" {
			var n int
			_ = r.db.QueryRowContext(ctx, `
				SELECT COUNT(*) FROM registration_telemetry_events
				WHERE user_id = $1 AND browser_fp_hash = $2
			`, *inviterID, in.BrowserFPHash).Scan(&n)
			in.InviterSharesBrowserFP = n > 0
		}
		if in.ClientIP != "" {
			var n int
			_ = r.db.QueryRowContext(ctx, `
				SELECT COUNT(*) FROM registration_telemetry_events
				WHERE user_id = $1 AND client_ip = $2
			`, *inviterID, in.ClientIP).Scan(&n)
			in.InviterSharesClientIP = n > 0
		}
		_ = r.db.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM gift_newcomer_activations
			WHERE inviter_user_id = $1 AND status = 'rejected'
		`, *inviterID).Scan(&in.InviterAbuseCount)
	}

	return in, nil
}

func (r *giftActivationRepository) ListQQBindingHistory(
	ctx context.Context,
	filter service.QQBindingHistoryFilter,
	params pagination.PaginationParams,
) ([]service.QQBindingHistoryEntry, *pagination.PaginationResult, error) {
	var where []string
	var args []any
	idx := 1

	if v := strings.TrimSpace(filter.AppID); v != "" {
		where = append(where, fmt.Sprintf("h.app_id = $%d", idx))
		args = append(args, v)
		idx++
	}
	if filter.UserID != nil && *filter.UserID > 0 {
		where = append(where, fmt.Sprintf("h.user_id = $%d", idx))
		args = append(args, *filter.UserID)
		idx++
	}
	if v := strings.TrimSpace(filter.QQOpenID); v != "" {
		where = append(where, fmt.Sprintf("(h.qq_openid = $%d OR h.union_openid = $%d)", idx, idx))
		args = append(args, v)
		idx++
	}
	whereSQL := ""
	if len(where) > 0 {
		whereSQL = "WHERE " + strings.Join(where, " AND ")
	}

	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM qqbot_binding_history h "+whereSQL, args...).Scan(&total); err != nil {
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
		SELECT h.id, h.app_id, h.qq_openid, h.union_openid, h.user_id,
		       COALESCE(u.email, ''), h.user_created_at, h.scene, h.group_openid,
		       h.bound_at, h.unbound_at
		FROM qqbot_binding_history h
		LEFT JOIN users u ON u.id = h.user_id
		%s
		ORDER BY h.bound_at DESC, h.id DESC
		LIMIT $%d OFFSET $%d
	`, whereSQL, idx, idx+1), args...)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.QQBindingHistoryEntry, 0)
	for rows.Next() {
		var (
			item      service.QQBindingHistoryEntry
			unboundAt sql.NullTime
		)
		if err := rows.Scan(
			&item.ID, &item.AppID, &item.QQOpenID, &item.UnionOpenID, &item.UserID,
			&item.UserEmail, &item.UserCreatedAt, &item.Scene, &item.GroupOpenID,
			&item.BoundAt, &unboundAt,
		); err != nil {
			return nil, nil, err
		}
		if unboundAt.Valid {
			t := unboundAt.Time
			item.UnboundAt = &t
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return items, buildGiftPaginationResult(total, page, pageSize), nil
}
