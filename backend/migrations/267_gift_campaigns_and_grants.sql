-- Phase 3: Register/Invite Gift Campaigns, Activation-Time Atomic Quota/Budget Reservation,
-- Idempotent Multi-Lot Grants, Config Audit, Core Analytics & Consumption-Side Abuse Monitoring.

-- 1. Main gift campaigns table (at most 1 active register_invite campaign at any time).
CREATE TABLE IF NOT EXISTS gift_campaigns (
    id BIGSERIAL PRIMARY KEY,
    campaign_key VARCHAR(64) NOT NULL UNIQUE,
    name VARCHAR(120) NOT NULL,
    campaign_type VARCHAR(32) NOT NULL DEFAULT 'register_invite',
    status VARCHAR(24) NOT NULL DEFAULT 'draft', -- draft | active | paused | ended
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NULL,
    register_bonus_usd DECIMAL(20,8) NOT NULL DEFAULT 50,
    invitee_bonus_usd DECIMAL(20,8) NOT NULL DEFAULT 50,
    inviter_bonus_usd DECIMAL(20,8) NOT NULL DEFAULT 100,
    invite_reward_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    validity_days INT NOT NULL DEFAULT 30,
    -- Optional caps (NULL or 0 = unlimited; default unlimited per product decision).
    total_budget_usd DECIMAL(20,8) NULL,
    daily_grant_cap_usd DECIMAL(20,8) NULL,
    inviter_daily_cap INT NULL,
    inviter_total_cap INT NULL,
    inviter_overrides JSONB NOT NULL DEFAULT '{}'::jsonb,
    -- Optional non-blocking daily alerts.
    daily_grant_alert_usd DECIMAL(20,8) NULL,
    daily_consume_alert_usd DECIMAL(20,8) NULL,
    -- Atomic running totals (updated under FOR UPDATE row lock).
    granted_total_usd DECIMAL(20,8) NOT NULL DEFAULT 0,
    reserved_total_usd DECIMAL(20,8) NOT NULL DEFAULT 0,
    created_by BIGINT NULL REFERENCES users(id) ON DELETE SET NULL,
    updated_by BIGINT NULL REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Enforce mutual exclusion: at most ONE active register_invite main campaign at any moment.
CREATE UNIQUE INDEX IF NOT EXISTS uq_gift_campaigns_single_active_main
    ON gift_campaigns (campaign_type)
    WHERE campaign_type = 'register_invite' AND status = 'active';

CREATE INDEX IF NOT EXISTS idx_gift_campaigns_status_starts
    ON gift_campaigns (status, starts_at DESC);

-- 2. Mandatory audit trail when campaign caps or configuration are updated.
CREATE TABLE IF NOT EXISTS gift_campaign_config_audit (
    id BIGSERIAL PRIMARY KEY,
    campaign_id BIGINT NOT NULL REFERENCES gift_campaigns(id) ON DELETE CASCADE,
    operator_id BIGINT NULL REFERENCES users(id) ON DELETE SET NULL,
    action VARCHAR(32) NOT NULL DEFAULT 'update',
    effective_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    reason TEXT NOT NULL DEFAULT '',
    before_snapshot JSONB NOT NULL DEFAULT '{}'::jsonb,
    after_snapshot JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_gift_campaign_config_audit_campaign
    ON gift_campaign_config_audit (campaign_id, created_at DESC, id DESC);

-- 3. Atomic campaign-level daily budget reservation/grant counters (locked via FOR UPDATE).
CREATE TABLE IF NOT EXISTS gift_campaign_daily_counters (
    id BIGSERIAL PRIMARY KEY,
    campaign_id BIGINT NOT NULL REFERENCES gift_campaigns(id) ON DELETE CASCADE,
    stat_date DATE NOT NULL,
    reserved_usd DECIMAL(20,8) NOT NULL DEFAULT 0,
    granted_usd DECIMAL(20,8) NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_gift_campaign_daily_counters UNIQUE (campaign_id, stat_date)
);

-- 4. Atomic per-inviter quota reservation/grant counters (stat_date='1970-01-01' = campaign total; YYYY-MM-DD = daily).
CREATE TABLE IF NOT EXISTS gift_campaign_inviter_quotas (
    id BIGSERIAL PRIMARY KEY,
    campaign_id BIGINT NOT NULL REFERENCES gift_campaigns(id) ON DELETE CASCADE,
    inviter_user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    stat_date DATE NOT NULL,
    reserved_count INT NOT NULL DEFAULT 0,
    granted_count INT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_gift_campaign_inviter_quotas UNIQUE (campaign_id, inviter_user_id, stat_date)
);

CREATE INDEX IF NOT EXISTS idx_gift_campaign_inviter_quotas_inviter
    ON gift_campaign_inviter_quotas (inviter_user_id, campaign_id);

-- 5. Extend gift_newcomer_activations with campaign reward amounts, split base/invite statuses, and lot links.
ALTER TABLE gift_newcomer_activations
    ADD COLUMN IF NOT EXISTS campaign_id BIGINT NULL REFERENCES gift_campaigns(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS base_reward_usd DECIMAL(20,8) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS invitee_reward_usd DECIMAL(20,8) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS inviter_reward_usd DECIMAL(20,8) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS base_reward_status VARCHAR(24) NOT NULL DEFAULT 'none',
    ADD COLUMN IF NOT EXISTS invite_reward_status VARCHAR(24) NOT NULL DEFAULT 'none',
    ADD COLUMN IF NOT EXISTS reserved_stat_date DATE NULL,
    ADD COLUMN IF NOT EXISTS base_lot_id BIGINT NULL REFERENCES gift_wallet_lots(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS invitee_lot_id BIGINT NULL REFERENCES gift_wallet_lots(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS inviter_lot_id BIGINT NULL REFERENCES gift_wallet_lots(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_gift_newcomer_activations_campaign
    ON gift_newcomer_activations (campaign_id, status);

CREATE INDEX IF NOT EXISTS idx_gift_newcomer_activations_inviter
    ON gift_newcomer_activations (inviter_user_id, created_at DESC)
    WHERE inviter_user_id IS NOT NULL;

-- 6. Guarantee idempotent reward grants on gift_wallet_lots (retries never double-credit).
CREATE UNIQUE INDEX IF NOT EXISTS uq_gift_wallet_lots_source_ref
    ON gift_wallet_lots (source_type, source_ref_id)
    WHERE source_ref_id IS NOT NULL AND source_ref_id <> '';
