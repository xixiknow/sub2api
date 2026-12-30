package repository

import (
	"context"
	"database/sql"
	"github.com/Wei-Shaw/sub2api/internal/service"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
	"os"
	"strings"
	"testing"
	"time"
)

func TestUpstreamFundsPostgres(t *testing.T) {
	dsn := os.Getenv("UPSTREAM_FUNDS_TEST_DSN")
	if dsn == "" {
		t.Skip("set UPSTREAM_FUNDS_TEST_DSN to run the isolated PostgreSQL test")
	}
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	defer db.Close()
	db.SetMaxOpenConns(1)
	ctx := context.Background()
	// Temporary tables only, shadow any same-name tables on this connection.
	exec := func(q string) { _, err := db.ExecContext(ctx, q); require.NoError(t, err) }
	exec(`CREATE TEMP TABLE accounts(id bigint primary key,type text,parent_account_id bigint,extra jsonb);
 CREATE TEMP TABLE usage_logs(account_id bigint,total_cost numeric,account_rate_multiplier numeric,upstream_rate_multiplier numeric,created_at timestamptz);
 CREATE TEMP TABLE usage_cleanup_tasks(filters jsonb,status text,started_at timestamptz,deleted_rows bigint);
 CREATE TEMP TABLE scheduled_test_plans(id bigint primary key,account_id bigint);
 CREATE TEMP TABLE scheduled_test_results(id bigserial primary key,plan_id bigint,status text,finished_at timestamptz);
 SET search_path TO pg_temp`)
	for _, file := range []string{"255_upstream_balance_history", "263_upstream_balance_wallet_key", "264_upstream_funds", "264_upstream_funds"} {
		b, err := os.ReadFile("../../migrations/" + file + ".sql")
		require.NoError(t, err)
		exec(strings.ReplaceAll(string(b), "CREATE TABLE IF NOT EXISTS", "CREATE TEMP TABLE IF NOT EXISTS"))
	}
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	exec(`INSERT INTO accounts VALUES (1,'apikey',null,'{"upstream_wallet_since":"2026-12-12T00:00:00Z"}'),(2,'apikey',1,null),(3,'apikey',null,null);
 INSERT INTO usage_logs VALUES (2,0,1,1,'2026-12-14T10:00:00Z'),(1,9,1,1,'2026-12-11T10:00:00Z'),(2,5,1,2,'2026-12-15T10:00:00Z');
 INSERT INTO usage_cleanup_tasks VALUES ('{"start_time":"2026-12-01T00:00:00Z","end_time":"2026-12-03T00:00:00Z","account_id":3}','succeeded',now(),1);
 INSERT INTO scheduled_test_plans VALUES(1,1);
 INSERT INTO scheduled_test_results(plan_id,status,finished_at,tested_model) VALUES(1,'success',now()-interval '1 hour','m'),(1,'failed',now(),'m'),(1,'success',now(),'n');`)
	r := NewUpstreamBalanceOpsRepository(db)
	ids := []int64{1, 3}
	costs, err := r.GetAccountUpstreamCost(ctx, ids, now.AddDate(0, 0, -7))
	require.NoError(t, err)
	require.Equal(t, 10.0, costs[1])
	require.NoError(t, r.RollupActivity(ctx, now))
	exec("DELETE FROM usage_logs WHERE total_cost=0")
	require.NoError(t, r.RollupActivity(ctx, now))
	activity, err := r.Activity(ctx, ids, now)
	require.NoError(t, err)
	require.Len(t, activity[1].Usage, 3)
	require.Equal(t, 0.0, activity[1].Usage[1].Cost)
	require.Equal(t, 10.0, activity[1].Usage[2].Cost)
	require.False(t, activity[3].Gap.IsZero())
	tests, err := r.TestedModels(ctx, now.Add(-time.Hour))
	require.NoError(t, err)
	require.Len(t, tests, 1)
	require.Equal(t, "n", tests[0].Model)
	a := &service.UpstreamBalanceAlert{Status: "sent", Level: "test", Delivery: &service.WalletDelivery{Failed: []string{"abc"}}}
	require.NoError(t, r.InsertAlert(ctx, a))
	results, err := r.ListAlerts(ctx, time.Time{}, 10)
	require.NoError(t, err)
	require.Len(t, results, 1)
	require.Equal(t, a.Delivery, results[0].Delivery)
}
