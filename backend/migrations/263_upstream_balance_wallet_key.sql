-- 新快照归属于钱包。旧快照保留账号归属，兼容升级前的余额历史。
ALTER TABLE upstream_balance_snapshots
    ADD COLUMN IF NOT EXISTS wallet_key TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_upstream_balance_snapshots_wallet_fetched
    ON upstream_balance_snapshots (wallet_key, fetched_at DESC);
