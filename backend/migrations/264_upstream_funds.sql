-- Daily evidence survives usage-log cleanup. UTC days are rolled up by the balance runner.
CREATE TABLE IF NOT EXISTS upstream_activity_daily (
    account_id bigint NOT NULL, day_utc date NOT NULL,
    requests bigint NOT NULL, cost numeric NOT NULL,
    first_seen timestamptz NOT NULL, last_seen timestamptz NOT NULL,
    PRIMARY KEY (day_utc, account_id)
);
CREATE TABLE IF NOT EXISTS upstream_activity_coverage (
    day_utc date PRIMARY KEY, completed_at timestamptz NOT NULL
);
ALTER TABLE scheduled_test_results ADD COLUMN IF NOT EXISTS tested_model text;
ALTER TABLE upstream_balance_alerts ADD COLUMN IF NOT EXISTS delivery jsonb;
