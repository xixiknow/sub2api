package repository

import (
	"context"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

// Seal completed UTC days in the same transaction as their coverage markers.
// Overlapping jobs are safe, and a later cleanup can't overwrite a completed day.
func (r *upstreamBalanceOpsRepository) RollupActivity(ctx context.Context, now time.Time) error {
	end := now.UTC().Add(-time.Hour).Truncate(24 * time.Hour)
	start := end.AddDate(0, 0, -62)
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	_, err = tx.ExecContext(ctx, `
 WITH missing AS (
   SELECT d::date AS day FROM generate_series($1::timestamp,$2::timestamp-interval '1 day',interval '1 day') d
   WHERE NOT EXISTS (SELECT 1 FROM upstream_activity_coverage c WHERE c.day_utc=d::date)
 ), saved AS (
   INSERT INTO upstream_activity_daily(day_utc,account_id,requests,cost,first_seen,last_seen)
   SELECT d.day,ul.account_id,COUNT(*),COALESCE(SUM(`+profitCostExpr+`),0),MIN(ul.created_at),MAX(ul.created_at)`+profitFrom+`
   JOIN missing d ON ul.created_at >= (d.day::timestamp AT TIME ZONE 'UTC')
     AND ul.created_at < ((d.day+1)::timestamp AT TIME ZONE 'UTC')
   WHERE a.type='apikey' OR a.parent_account_id IS NOT NULL
   GROUP BY d.day,ul.account_id ON CONFLICT DO NOTHING
 )
 INSERT INTO upstream_activity_coverage(day_utc,completed_at)
 SELECT day,now() FROM missing ON CONFLICT DO NOTHING`, start.Format("2006-01-02"), end.Format("2006-01-02"))
	if err != nil {
		return err
	}
	for _, q := range []string{`DELETE FROM upstream_activity_daily WHERE day_utc < $1`, `DELETE FROM upstream_activity_coverage WHERE day_utc < $1`} {
		if _, err = tx.ExecContext(ctx, q, start.Format("2006-01-02")); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Activity combines the daily ledger and the open day. Group by the parent,
// including shadow accounts even when not included in the admin listing.
func (r *upstreamBalanceOpsRepository) Activity(ctx context.Context, ids []int64, now time.Time) (map[int64]*service.WalletActivity, error) {
	out := make(map[int64]*service.WalletActivity, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	for _, id := range ids {
		out[id] = &service.WalletActivity{}
	}
	rows, err := r.db.QueryContext(ctx, `
 WITH members AS (
   SELECT id,COALESCE(parent_account_id,id) AS owner FROM accounts
   WHERE id=ANY($1) OR parent_account_id=ANY($1)
 ), days AS (
   SELECT m.owner,d.first_seen,d.last_seen,d.cost,d.requests
   FROM upstream_activity_daily d JOIN members m ON m.id=d.account_id
   UNION ALL
   SELECT m.owner,MIN(ul.created_at),MAX(ul.created_at),COALESCE(SUM(`+profitCostExpr+`),0),COUNT(*)`+profitFrom+`
   JOIN members m ON m.id=ul.account_id
   WHERE ul.created_at >= COALESCE((SELECT ((MAX(day_utc)+1)::timestamp AT TIME ZONE 'UTC') FROM upstream_activity_coverage),$2::timestamptz - interval '31 days')
     AND ul.created_at <= $2
   GROUP BY m.owner,(ul.created_at AT TIME ZONE 'UTC')::date
 )
 SELECT owner,first_seen,last_seen,cost,requests FROM days ORDER BY owner,first_seen`, pq.Array(ids), now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var d service.WalletUsageDay
		if err = rows.Scan(&id, &d.First, &d.Last, &d.Cost, &d.Requests); err != nil {
			return nil, err
		}
		out[id].Usage = append(out[id].Usage, d)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	// A cleanup intersecting the window invalidates negative evidence. Include
	// partial runs: the task may have removed rows before it failed.
	gaps, err := r.db.QueryContext(ctx, `
 SELECT COALESCE(parent_account_id,id),MAX(LEAST((filters->>'end_time')::timestamptz,$2::timestamptz))
 FROM (SELECT a.id,a.parent_account_id,t.filters FROM accounts a
 JOIN usage_cleanup_tasks t ON (t.filters->>'account_id' IS NULL OR (t.filters->>'account_id')::bigint=a.id)
 WHERE (a.id=ANY($1) OR a.parent_account_id=ANY($1))
 AND (t.deleted_rows>0 OR t.started_at IS NOT NULL AND t.status IN ('running','failed','canceled'))
 AND (t.filters->>'start_time')::timestamptz <= $2
 AND (t.filters->>'end_time')::timestamptz >= $2::timestamptz - interval '62 days') t
 GROUP BY 1`, pq.Array(ids), now)
	if err != nil {
		return nil, err
	}
	defer gaps.Close()
	for gaps.Next() {
		var id int64
		var gap time.Time
		if err = gaps.Scan(&id, &gap); err != nil {
			return nil, err
		}
		out[id].Gap = gap
	}
	if err = gaps.Err(); err != nil {
		return nil, err
	}
	drops, err := r.db.QueryContext(ctx, `
 SELECT account_id,wallet_key,MAX(fetched_at) FROM (
 SELECT account_id,wallet_key,fetched_at,balance,
 LAG(balance) OVER(PARTITION BY wallet_key,CASE WHEN wallet_key='' THEN account_id END ORDER BY fetched_at,id) AS previous
 FROM upstream_balance_snapshots WHERE account_id=ANY($1) AND balance IS NOT NULL AND fetched_at >= $2
 ) x WHERE balance < previous GROUP BY account_id,wallet_key`, pq.Array(ids), now.AddDate(0, 0, -31))
	if err != nil {
		return nil, err
	}
	defer drops.Close()
	for drops.Next() {
		var id int64
		var key string
		var at time.Time
		if err = drops.Scan(&id, &key, &at); err != nil {
			return nil, err
		}
		if out[id].Drops == nil {
			out[id].Drops = map[string]time.Time{}
		}
		out[id].Drops[key] = at
	}
	return out, drops.Err()
}

// Only a test whose model was recorded at execution can qualify. A later
// failure supersedes a success; editing a plan must not re-label old results.
func (r *upstreamBalanceOpsRepository) TestedModels(ctx context.Context, since time.Time) ([]service.WalletTest, error) {
	rows, err := r.db.QueryContext(ctx, `
 SELECT account_id,tested_model,finished_at FROM (
 SELECT DISTINCT ON(p.account_id,r.tested_model) p.account_id,r.tested_model,r.finished_at,r.status
 FROM scheduled_test_results r JOIN scheduled_test_plans p ON p.id=r.plan_id
 WHERE r.finished_at >= $1 AND r.tested_model<>''
 ORDER BY p.account_id,r.tested_model,r.finished_at DESC,r.id DESC
 ) latest WHERE status='success' ORDER BY finished_at DESC`, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []service.WalletTest
	for rows.Next() {
		var item service.WalletTest
		if err = rows.Scan(&item.AccountID, &item.Model, &item.At); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}
