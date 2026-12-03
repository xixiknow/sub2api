package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

// 分组测智仓储（fork 扩展，原生 SQL）。

type iqGroupTestRepository struct {
	db *sql.DB
}

func NewIQGroupTestRepository(db *sql.DB) service.IQGroupTestRepository {
	return &iqGroupTestRepository{db: db}
}

type iqRowScanner interface{ Scan(...any) error }

func iqNullTime(t sql.NullTime) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}

func iqTimeArg(t *time.Time) any {
	if t == nil {
		return nil
	}
	return *t
}

// ---------------- plans ----------------

const iqGroupPlanSelect = `
SELECT p.id, p.group_id, COALESCE(g.name, ''), COALESCE(g.platform, ''), p.api_key_id, COALESCE(k.name, ''),
       p.benchmarks, p.model, p.reasoning_effort, p.service_tier, p.base_url, p.cron_expression,
       p.enabled, p.public, p.max_rounds, p.created_by, p.last_run_at, p.next_run_at,
       p.last_verdict, p.last_round_id, p.last_tested_at, p.created_at, p.updated_at
FROM iq_group_plans p
LEFT JOIN groups g ON g.id = p.group_id
LEFT JOIN api_keys k ON k.id = p.api_key_id`

func scanIQGroupPlan(row iqRowScanner) (*service.IQGroupPlan, error) {
	p := &service.IQGroupPlan{}
	var benchmarks []byte
	var lastRun, nextRun, lastTested sql.NullTime
	if err := row.Scan(&p.ID, &p.GroupID, &p.GroupName, &p.GroupPlatform, &p.APIKeyID, &p.APIKeyName,
		&benchmarks, &p.Model, &p.ReasoningEffort, &p.ServiceTier, &p.BaseURL, &p.CronExpression,
		&p.Enabled, &p.Public, &p.MaxRounds, &p.CreatedBy, &lastRun, &nextRun,
		&p.LastVerdict, &p.LastRoundID, &lastTested, &p.CreatedAt, &p.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrIQGroupPlanNotFound
		}
		return nil, err
	}
	_ = json.Unmarshal(benchmarks, &p.Benchmarks)
	if p.Benchmarks == nil {
		p.Benchmarks = []string{}
	}
	p.LastRunAt = iqNullTime(lastRun)
	p.NextRunAt = iqNullTime(nextRun)
	p.LastTestedAt = iqNullTime(lastTested)
	return p, nil
}

func (r *iqGroupTestRepository) listPlans(ctx context.Context, query string, args ...any) ([]*service.IQGroupPlan, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := make([]*service.IQGroupPlan, 0)
	for rows.Next() {
		p, err := scanIQGroupPlan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func iqBenchmarksJSON(v []string) []byte {
	if v == nil {
		v = []string{}
	}
	b, _ := json.Marshal(v)
	return b
}

func (r *iqGroupTestRepository) CreateGroupPlan(ctx context.Context, p *service.IQGroupPlan) (*service.IQGroupPlan, error) {
	var id int64
	err := r.db.QueryRowContext(ctx, `
INSERT INTO iq_group_plans (group_id, api_key_id, benchmarks, model, reasoning_effort, service_tier, base_url,
    cron_expression, enabled, public, max_rounds, created_by, next_run_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
RETURNING id`,
		p.GroupID, p.APIKeyID, iqBenchmarksJSON(p.Benchmarks), p.Model, p.ReasoningEffort, p.ServiceTier, p.BaseURL,
		p.CronExpression, p.Enabled, p.Public, p.MaxRounds, p.CreatedBy, iqTimeArg(p.NextRunAt)).Scan(&id)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, infraerrors.Conflict("IQ_GROUP_PLAN_EXISTS", "该分组已有测智计划")
		}
		return nil, err
	}
	return r.GetGroupPlan(ctx, id)
}

func (r *iqGroupTestRepository) UpdateGroupPlan(ctx context.Context, p *service.IQGroupPlan) (*service.IQGroupPlan, error) {
	res, err := r.db.ExecContext(ctx, `
UPDATE iq_group_plans
SET api_key_id = $2, benchmarks = $3, model = $4, reasoning_effort = $5, service_tier = $6, base_url = $7,
    cron_expression = $8, enabled = $9, public = $10, max_rounds = $11, next_run_at = $12, updated_at = NOW()
WHERE id = $1`,
		p.ID, p.APIKeyID, iqBenchmarksJSON(p.Benchmarks), p.Model, p.ReasoningEffort, p.ServiceTier, p.BaseURL,
		p.CronExpression, p.Enabled, p.Public, p.MaxRounds, iqTimeArg(p.NextRunAt))
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, service.ErrIQGroupPlanNotFound
	}
	return r.GetGroupPlan(ctx, p.ID)
}

func (r *iqGroupTestRepository) GetGroupPlan(ctx context.Context, id int64) (*service.IQGroupPlan, error) {
	return scanIQGroupPlan(r.db.QueryRowContext(ctx, iqGroupPlanSelect+` WHERE p.id = $1`, id))
}

func (r *iqGroupTestRepository) GetGroupPlanByGroup(ctx context.Context, groupID int64) (*service.IQGroupPlan, error) {
	return scanIQGroupPlan(r.db.QueryRowContext(ctx, iqGroupPlanSelect+` WHERE p.group_id = $1`, groupID))
}

func (r *iqGroupTestRepository) DeleteGroupPlan(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM iq_group_plans WHERE id = $1`, id)
	return err
}

func (r *iqGroupTestRepository) ListGroupPlans(ctx context.Context) ([]*service.IQGroupPlan, error) {
	return r.listPlans(ctx, iqGroupPlanSelect+` ORDER BY COALESCE(g.name, ''), p.id`)
}

func (r *iqGroupTestRepository) ListPublicGroupPlans(ctx context.Context) ([]*service.IQGroupPlan, error) {
	return r.listPlans(ctx, iqGroupPlanSelect+` WHERE p.enabled = TRUE AND p.public = TRUE ORDER BY p.id`)
}

func (r *iqGroupTestRepository) ListDueGroupPlans(ctx context.Context, now time.Time) ([]*service.IQGroupPlan, error) {
	return r.listPlans(ctx, iqGroupPlanSelect+`
WHERE p.enabled = TRUE AND p.cron_expression <> '' AND p.next_run_at IS NOT NULL AND p.next_run_at <= $1
ORDER BY p.next_run_at, p.id`, now)
}

func (r *iqGroupTestRepository) ClaimGroupPlanRun(ctx context.Context, id int64, expected *time.Time, next *time.Time, now time.Time) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
UPDATE iq_group_plans
SET next_run_at = $3, last_run_at = $4, updated_at = NOW()
WHERE id = $1 AND enabled = TRUE AND next_run_at IS NOT DISTINCT FROM $2`,
		id, iqTimeArg(expected), iqTimeArg(next), now)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

func (r *iqGroupTestRepository) TouchGroupPlanRun(ctx context.Context, id int64, now time.Time) error {
	_, err := r.db.ExecContext(ctx, `UPDATE iq_group_plans SET last_run_at = $2 WHERE id = $1`, id, now)
	return err
}

func (r *iqGroupTestRepository) UpdateGroupPlanVerdict(ctx context.Context, id int64, roundID, verdict string, testedAt time.Time) error {
	_, err := r.db.ExecContext(ctx, `
UPDATE iq_group_plans
SET last_verdict = $2, last_round_id = $3, last_tested_at = $4, updated_at = NOW()
WHERE id = $1 AND (last_tested_at IS NULL OR last_tested_at <= $4)`,
		id, verdict, roundID, testedAt)
	return err
}

// ---------------- results ----------------

const iqGroupResultColumns = `r.id, r.plan_id, r.round_id, r.group_id, r.group_name, r.api_key_id, r.api_key_name, r.base_url,
       r.benchmark, r.model, r.reasoning_effort, r.service_tier, r.idempotency_key, r.remote_id, r.status, r.phase,
       r.quality, r.label, r.reason, r.assessment_source, r.prompt, r.error_message, r.input_tokens, r.output_tokens,
       r.duration_ms, (r.html IS NOT NULL AND r.html <> ''), r.raw_result, r.attempts, r.next_poll_at,
       r.remote_expires_at, r.submitted_at, r.finished_at, r.created_at, r.updated_at`

func scanIQGroupResult(row iqRowScanner, withHTML bool) (*service.IQGroupResult, error) {
	x := &service.IQGroupResult{}
	var planID sql.NullInt64
	var raw []byte
	var html sql.NullString
	var nextPoll, remoteExpires, submitted, finished sql.NullTime
	dest := []any{&x.ID, &planID, &x.RoundID, &x.GroupID, &x.GroupName, &x.APIKeyID, &x.APIKeyName, &x.BaseURL,
		&x.Benchmark, &x.Model, &x.ReasoningEffort, &x.ServiceTier, &x.IdempotencyKey, &x.RemoteID, &x.Status, &x.Phase,
		&x.Quality, &x.Label, &x.Reason, &x.AssessmentSource, &x.Prompt, &x.ErrorMessage, &x.InputTokens, &x.OutputTokens,
		&x.DurationMs, &x.HasHTML, &raw, &x.Attempts, &nextPoll,
		&remoteExpires, &submitted, &finished, &x.CreatedAt, &x.UpdatedAt}
	if withHTML {
		dest = append(dest, &html)
	}
	if err := row.Scan(dest...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrIQGroupResultNotFound
		}
		return nil, err
	}
	if planID.Valid {
		v := planID.Int64
		x.PlanID = &v
	}
	if len(raw) > 0 && string(raw) != "{}" && string(raw) != "null" {
		x.RawResult = json.RawMessage(raw)
	}
	if withHTML && html.Valid {
		x.HTML = html.String
	}
	x.NextPollAt = iqNullTime(nextPoll)
	x.RemoteExpiresAt = iqNullTime(remoteExpires)
	x.SubmittedAt = iqNullTime(submitted)
	x.FinishedAt = iqNullTime(finished)
	return x, nil
}

func iqNullableHTML(html string) any {
	if html == "" {
		return nil
	}
	return html
}

func iqRawJSON(raw json.RawMessage) []byte {
	if len(raw) == 0 || !json.Valid(raw) {
		return []byte("{}")
	}
	return raw
}

func (r *iqGroupTestRepository) CreateGroupResults(ctx context.Context, results []*service.IQGroupResult) error {
	if len(results) == 0 {
		return nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, x := range results {
		err := tx.QueryRowContext(ctx, `
INSERT INTO iq_group_results (plan_id, round_id, group_id, group_name, api_key_id, api_key_name, base_url,
    benchmark, model, reasoning_effort, service_tier, idempotency_key, status, error_message,
    next_poll_at, finished_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
RETURNING id, created_at, updated_at`,
			x.PlanID, x.RoundID, x.GroupID, x.GroupName, x.APIKeyID, x.APIKeyName, x.BaseURL,
			x.Benchmark, x.Model, x.ReasoningEffort, x.ServiceTier, x.IdempotencyKey, x.Status, x.ErrorMessage,
			iqTimeArg(x.NextPollAt), iqTimeArg(x.FinishedAt)).Scan(&x.ID, &x.CreatedAt, &x.UpdatedAt)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *iqGroupTestRepository) GetGroupResult(ctx context.Context, id int64, withHTML bool) (*service.IQGroupResult, error) {
	cols := iqGroupResultColumns
	if withHTML {
		cols += ", r.html"
	}
	return scanIQGroupResult(r.db.QueryRowContext(ctx, `SELECT `+cols+` FROM iq_group_results r WHERE r.id = $1`, id), withHTML)
}

func (r *iqGroupTestRepository) GetGroupResultHTML(ctx context.Context, id int64) (string, error) {
	var html sql.NullString
	err := r.db.QueryRowContext(ctx, `SELECT html FROM iq_group_results WHERE id = $1`, id).Scan(&html)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", service.ErrIQGroupResultNotFound
		}
		return "", err
	}
	return html.String, nil
}

func (r *iqGroupTestRepository) ListGroupResults(ctx context.Context, f service.IQGroupResultFilter) ([]*service.IQGroupResult, int64, error) {
	clauses := make([]string, 0, 8)
	args := make([]any, 0, 10)
	add := func(cond string, v any) {
		args = append(args, v)
		clauses = append(clauses, fmt.Sprintf(cond, len(args)))
	}
	if f.GroupID > 0 {
		add("r.group_id = $%d", f.GroupID)
	}
	if f.PlanID > 0 {
		add("r.plan_id = $%d", f.PlanID)
	}
	if f.RoundID != "" {
		add("r.round_id = $%d", f.RoundID)
	}
	if f.Benchmark != "" {
		add("r.benchmark = $%d", f.Benchmark)
	}
	if f.Status != "" {
		add("r.status = $%d", f.Status)
	}
	if f.Quality != "" {
		add("r.quality = $%d", f.Quality)
	}
	if f.HasHTML {
		clauses = append(clauses, "r.html IS NOT NULL AND r.html <> ''")
	}
	if f.GroupIDs != nil {
		add("r.group_id = ANY($%d)", pq.Array(f.GroupIDs))
	}
	from := ` FROM iq_group_results r`
	if f.PublicOnly {
		from += ` JOIN iq_group_plans p ON p.id = r.plan_id AND p.enabled = TRUE AND p.public = TRUE AND p.group_id = r.group_id`
	}
	where := ""
	if len(clauses) > 0 {
		where = " WHERE " + strings.Join(clauses, " AND ")
	}

	var total int64
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*)`+from+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, f.PageSize, (f.Page-1)*f.PageSize)
	rows, err := r.db.QueryContext(ctx, `SELECT `+iqGroupResultColumns+from+where+
		fmt.Sprintf(` ORDER BY r.created_at DESC, r.id DESC LIMIT $%d OFFSET $%d`, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()
	out := make([]*service.IQGroupResult, 0)
	for rows.Next() {
		x, err := scanIQGroupResult(rows, false)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, x)
	}
	return out, total, rows.Err()
}

func (r *iqGroupTestRepository) ListRoundResults(ctx context.Context, roundID string) ([]*service.IQGroupResult, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT `+iqGroupResultColumns+` FROM iq_group_results r WHERE r.round_id = $1 ORDER BY r.id`, roundID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := make([]*service.IQGroupResult, 0)
	for rows.Next() {
		x, err := scanIQGroupResult(rows, false)
		if err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (r *iqGroupTestRepository) UpdateGroupResult(ctx context.Context, x *service.IQGroupResult) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
UPDATE iq_group_results
SET remote_id = $2, status = $3, phase = $4, quality = $5, label = $6, reason = $7, assessment_source = $8,
    prompt = $9, error_message = $10, input_tokens = $11, output_tokens = $12, duration_ms = $13,
    html = COALESCE($14, html), raw_result = $15, attempts = $16, next_poll_at = $17, remote_expires_at = $18,
    submitted_at = $19, finished_at = $20, updated_at = NOW()
WHERE id = $1 AND status IN ('pending', 'running')`,
		x.ID, x.RemoteID, x.Status, x.Phase, x.Quality, x.Label, x.Reason, x.AssessmentSource,
		x.Prompt, x.ErrorMessage, x.InputTokens, x.OutputTokens, x.DurationMs,
		iqNullableHTML(x.HTML), iqRawJSON(x.RawResult), x.Attempts, iqTimeArg(x.NextPollAt), iqTimeArg(x.RemoteExpiresAt),
		iqTimeArg(x.SubmittedAt), iqTimeArg(x.FinishedAt))
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

func (r *iqGroupTestRepository) DeleteGroupResult(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM iq_group_results WHERE id = $1`, id)
	return err
}

func (r *iqGroupTestRepository) HasActiveGroupRound(ctx context.Context, planID int64) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, `
SELECT EXISTS (SELECT 1 FROM iq_group_results WHERE plan_id = $1 AND status IN ('pending', 'running'))`, planID).Scan(&exists)
	return exists, err
}

func (r *iqGroupTestRepository) ClaimStaleGroupResults(ctx context.Context, staleBefore, now time.Time, limit int) ([]int64, error) {
	rows, err := r.db.QueryContext(ctx, `
UPDATE iq_group_results
SET next_poll_at = $2, updated_at = NOW()
WHERE id IN (
    SELECT id FROM iq_group_results
    WHERE status IN ('pending', 'running') AND (next_poll_at IS NULL OR next_poll_at < $1)
    ORDER BY id
    LIMIT $3
    FOR UPDATE SKIP LOCKED
)
RETURNING id`, staleBefore, now, limit)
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

// PruneGroupRounds 只保留计划最近 keepRounds 轮（进行中的轮次不删）。
func (r *iqGroupTestRepository) PruneGroupRounds(ctx context.Context, planID int64, keepRounds int) error {
	if keepRounds <= 0 {
		return nil
	}
	_, err := r.db.ExecContext(ctx, `
DELETE FROM iq_group_results
WHERE plan_id = $1
  AND round_id NOT IN (
      SELECT round_id FROM iq_group_results
      WHERE plan_id = $1
      GROUP BY round_id
      ORDER BY MAX(created_at) DESC
      LIMIT $2
  )
  AND round_id NOT IN (
      SELECT DISTINCT round_id FROM iq_group_results
      WHERE plan_id = $1 AND status IN ('pending', 'running')
  )`, planID, keepRounds)
	return err
}

func (r *iqGroupTestRepository) CountGroupArtworks(ctx context.Context, groupIDs []int64) (map[int64]int64, error) {
	out := make(map[int64]int64, len(groupIDs))
	if len(groupIDs) == 0 {
		return out, nil
	}
	rows, err := r.db.QueryContext(ctx, `
SELECT r.group_id, COUNT(*)
FROM iq_group_results r
JOIN iq_group_plans p ON p.id = r.plan_id AND p.enabled = TRUE AND p.public = TRUE AND p.group_id = r.group_id
WHERE r.group_id = ANY($1) AND r.status = 'succeeded' AND r.html IS NOT NULL AND r.html <> ''
GROUP BY r.group_id`, pq.Array(groupIDs))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var gid, n int64
		if err := rows.Scan(&gid, &n); err != nil {
			return nil, err
		}
		out[gid] = n
	}
	return out, rows.Err()
}
