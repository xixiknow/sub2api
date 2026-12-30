-- Phase 4: Occasional Lottery Campaigns (No-Threshold & Task-Threshold),
-- Anti-Snipe Finite Prize Pool Stock, Reserved Task Chances, Captcha-Protected Idempotent Draws.

-- 1. Lottery campaigns (multiple no_threshold / task_threshold campaigns may run concurrently).
CREATE TABLE IF NOT EXISTS gift_lottery_campaigns (
    id BIGSERIAL PRIMARY KEY,
    campaign_key VARCHAR(64) NOT NULL UNIQUE,
    name VARCHAR(120) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    lottery_mode VARCHAR(24) NOT NULL DEFAULT 'no_threshold', -- no_threshold | task_threshold
    status VARCHAR(24) NOT NULL DEFAULT 'draft',              -- draft | active | paused | ended
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,
    draw_limit_mode VARCHAR(24) NOT NULL DEFAULT 'campaign_total', -- campaign_total | daily
    max_draws_per_period INT NOT NULL DEFAULT 1 CHECK (max_draws_per_period > 0),
    pool_mode VARCHAR(24) NOT NULL DEFAULT 'campaign_total',       -- campaign_total | daily_reset
    task_type VARCHAR(32) NOT NULL DEFAULT '',                     -- '' | invite_activated | first_api_call | active_days | recharge_spend
    task_threshold NUMERIC(20,8) NOT NULL DEFAULT 1 CHECK (task_threshold >= 0),
    chance_buffer_hours INT NOT NULL DEFAULT 0 CHECK (chance_buffer_hours >= 0),
    validity_days INT NOT NULL DEFAULT 30 CHECK (validity_days >= 0),
    total_budget_usd NUMERIC(20,8) NULL,
    granted_total_usd NUMERIC(20,8) NOT NULL DEFAULT 0,
    reserved_chances INT NOT NULL DEFAULT 0 CHECK (reserved_chances >= 0),
    created_by BIGINT NULL REFERENCES users(id) ON DELETE SET NULL,
    updated_by BIGINT NULL REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_gift_lottery_campaigns_status_time
    ON gift_lottery_campaigns (status, starts_at DESC, ends_at DESC);

-- 2. Prize definitions per lottery campaign (amount_usd = 0 represents a non-winning slot).
CREATE TABLE IF NOT EXISTS gift_lottery_prizes (
    id BIGSERIAL PRIMARY KEY,
    lottery_id BIGINT NOT NULL REFERENCES gift_lottery_campaigns(id) ON DELETE CASCADE,
    name VARCHAR(120) NOT NULL,
    amount_usd NUMERIC(20,8) NOT NULL DEFAULT 0 CHECK (amount_usd >= 0),
    initial_stock INT NOT NULL CHECK (initial_stock > 0),
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_gift_lottery_prizes_lottery
    ON gift_lottery_prizes (lottery_id, sort_order ASC, id ASC);

-- 3. Finite prize pool stock (pool_date = '1970-01-01' for campaign_total; site-TZ YYYY-MM-DD for daily_reset).
CREATE TABLE IF NOT EXISTS gift_lottery_prize_stock (
    id BIGSERIAL PRIMARY KEY,
    lottery_id BIGINT NOT NULL REFERENCES gift_lottery_campaigns(id) ON DELETE CASCADE,
    prize_id BIGINT NOT NULL REFERENCES gift_lottery_prizes(id) ON DELETE CASCADE,
    pool_date DATE NOT NULL,
    initial_stock INT NOT NULL CHECK (initial_stock > 0),
    remaining_stock INT NOT NULL CHECK (remaining_stock >= 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_gift_lottery_prize_stock UNIQUE (lottery_id, prize_id, pool_date)
);

CREATE INDEX IF NOT EXISTS idx_gift_lottery_prize_stock_lookup
    ON gift_lottery_prize_stock (lottery_id, pool_date, prize_id);

-- 4. Reserved task-threshold lottery chances (honored even after stock stops issuing new chances).
CREATE TABLE IF NOT EXISTS gift_lottery_chances (
    id BIGSERIAL PRIMARY KEY,
    lottery_id BIGINT NOT NULL REFERENCES gift_lottery_campaigns(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    source_key VARCHAR(128) NOT NULL,
    status VARCHAR(24) NOT NULL DEFAULT 'available', -- available | used | expired
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ NULL,
    draw_id BIGINT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_gift_lottery_chances_user_source UNIQUE (lottery_id, user_id, source_key)
);

CREATE INDEX IF NOT EXISTS idx_gift_lottery_chances_user_status
    ON gift_lottery_chances (lottery_id, user_id, status, expires_at);

-- 5. Atomic, captcha-protected, idempotent lottery draw records.
CREATE TABLE IF NOT EXISTS gift_lottery_draws (
    id BIGSERIAL PRIMARY KEY,
    lottery_id BIGINT NOT NULL REFERENCES gift_lottery_campaigns(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    period_date DATE NOT NULL,
    pool_date DATE NOT NULL,
    prize_id BIGINT NOT NULL REFERENCES gift_lottery_prizes(id) ON DELETE RESTRICT,
    prize_name VARCHAR(120) NOT NULL,
    amount_usd NUMERIC(20,8) NOT NULL DEFAULT 0,
    won BOOLEAN NOT NULL DEFAULT FALSE,
    lot_id BIGINT NULL REFERENCES gift_wallet_lots(id) ON DELETE SET NULL,
    chance_id BIGINT NULL REFERENCES gift_lottery_chances(id) ON DELETE SET NULL,
    idempotency_key VARCHAR(128) NOT NULL,
    captcha_fingerprint CHAR(64) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_gift_lottery_draws_idempotency UNIQUE (lottery_id, user_id, idempotency_key)
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_gift_lottery_draws_captcha_fp
    ON gift_lottery_draws (captcha_fingerprint)
    WHERE captcha_fingerprint <> '';

CREATE INDEX IF NOT EXISTS idx_gift_lottery_draws_user_period
    ON gift_lottery_draws (lottery_id, user_id, period_date);

CREATE INDEX IF NOT EXISTS idx_gift_lottery_draws_user_created
    ON gift_lottery_draws (user_id, created_at DESC, id DESC);
