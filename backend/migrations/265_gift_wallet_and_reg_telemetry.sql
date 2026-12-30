-- Phase 1: Dual Wallet (Gift Wallet lots & ledger), usage_logs split columns,
-- and registration risk-control telemetry observation logs.

-- 1. Gift wallet lots (authoritative FIFO balance source)
CREATE TABLE IF NOT EXISTS gift_wallet_lots (
    id                BIGSERIAL PRIMARY KEY,
    user_id           BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    source_type       VARCHAR(32) NOT NULL, -- register | invite | lottery | admin_manual
    campaign_id       BIGINT NULL,
    source_ref_id     VARCHAR(128) NULL,
    initial_amount    NUMERIC(20,8) NOT NULL CHECK (initial_amount > 0),
    remaining_amount  NUMERIC(20,8) NOT NULL CHECK (remaining_amount >= 0),
    expires_at        TIMESTAMPTZ NULL,
    expired_amount    NUMERIC(20,8) NOT NULL DEFAULT 0 CHECK (expired_amount >= 0),
    reversed_amount   NUMERIC(20,8) NOT NULL DEFAULT 0 CHECK (reversed_amount >= 0),
    status            VARCHAR(20) NOT NULL DEFAULT 'active', -- active | exhausted | expired | reversed
    reason            TEXT NULL,
    operator_id       BIGINT NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_gift_wallet_lots_user_fifo
    ON gift_wallet_lots (user_id, expires_at ASC NULLS LAST, created_at ASC, id ASC)
    WHERE status = 'active' AND remaining_amount > 0;

CREATE INDEX IF NOT EXISTS idx_gift_wallet_lots_user_created
    ON gift_wallet_lots (user_id, created_at DESC, id DESC);

CREATE INDEX IF NOT EXISTS idx_gift_wallet_lots_campaign
    ON gift_wallet_lots (campaign_id)
    WHERE campaign_id IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_gift_wallet_lots_source_ref
    ON gift_wallet_lots (source_type, source_ref_id)
    WHERE source_ref_id IS NOT NULL;

-- 2. Gift wallet ledger (per-lot audit trail linked to request_id & usage_logs)
CREATE TABLE IF NOT EXISTS gift_wallet_ledger (
    id                BIGSERIAL PRIMARY KEY,
    user_id           BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    lot_id            BIGINT NOT NULL REFERENCES gift_wallet_lots(id) ON DELETE CASCADE,
    entry_type        VARCHAR(24) NOT NULL, -- grant | consume | refund | reverse | expire | extend
    amount            NUMERIC(20,8) NOT NULL,
    balance_after_lot NUMERIC(20,8) NOT NULL,
    request_id        VARCHAR(64) NULL,
    api_key_id        BIGINT NULL,
    usage_log_id      BIGINT NULL,
    gift_multiplier   NUMERIC(10,4) NULL,
    gift_offset_cost  NUMERIC(20,8) NULL,
    source_type       VARCHAR(32) NOT NULL DEFAULT '',
    campaign_id       BIGINT NULL,
    reason            TEXT NULL,
    operator_id       BIGINT NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_gift_wallet_ledger_user_created
    ON gift_wallet_ledger (user_id, created_at DESC, id DESC);

CREATE INDEX IF NOT EXISTS idx_gift_wallet_ledger_request
    ON gift_wallet_ledger (request_id, api_key_id)
    WHERE request_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_gift_wallet_ledger_lot
    ON gift_wallet_ledger (lot_id, created_at DESC, id DESC);

-- 3. Usage logs dual-wallet split columns (backward compatible with legacy rows)
ALTER TABLE usage_logs ADD COLUMN IF NOT EXISTS gift_wallet_split_recorded BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE usage_logs ADD COLUMN IF NOT EXISTS gift_multiplier NUMERIC(10,4) NULL;
ALTER TABLE usage_logs ADD COLUMN IF NOT EXISTS gift_deducted NUMERIC(20,8) NOT NULL DEFAULT 0;
ALTER TABLE usage_logs ADD COLUMN IF NOT EXISTS gift_offset_cost NUMERIC(20,8) NOT NULL DEFAULT 0;
ALTER TABLE usage_logs ADD COLUMN IF NOT EXISTS balance_deducted NUMERIC(20,8) NOT NULL DEFAULT 0;
ALTER TABLE usage_logs ADD COLUMN IF NOT EXISTS standard_payable_cost NUMERIC(20,10) NULL;
ALTER TABLE usage_logs ADD COLUMN IF NOT EXISTS gift_lot_allocations JSONB NULL;

-- 4. Registration risk-control telemetry observation events (Phase 1 baseline)
CREATE TABLE IF NOT EXISTS registration_telemetry_events (
    id                BIGSERIAL PRIMARY KEY,
    flow_id           VARCHAR(64) NOT NULL,
    event_name        VARCHAR(48) NOT NULL,
    source            VARCHAR(16) NOT NULL, -- client | server
    entry_type        VARCHAR(32) NOT NULL DEFAULT '',
    user_id           BIGINT NULL,
    email_hash        VARCHAR(64) NULL,
    invite_code       VARCHAR(64) NULL,
    browser_fp_hash   VARCHAR(64) NULL,
    client_ip         VARCHAR(64) NULL,
    user_agent        VARCHAR(512) NULL,
    captcha_verified  BOOLEAN NULL,
    email_verified    BOOLEAN NULL,
    outcome           VARCHAR(32) NULL,
    reason            VARCHAR(128) NULL,
    meta              JSONB NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_reg_telemetry_flow
    ON registration_telemetry_events (flow_id, created_at ASC);

CREATE INDEX IF NOT EXISTS idx_reg_telemetry_created
    ON registration_telemetry_events (created_at DESC, id DESC);

CREATE INDEX IF NOT EXISTS idx_reg_telemetry_user
    ON registration_telemetry_events (user_id)
    WHERE user_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_reg_telemetry_ip_created
    ON registration_telemetry_events (client_ip, created_at DESC)
    WHERE client_ip IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_reg_telemetry_fp_created
    ON registration_telemetry_events (browser_fp_hash, created_at DESC)
    WHERE browser_fp_hash IS NOT NULL;
