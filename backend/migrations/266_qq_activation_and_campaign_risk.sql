-- Phase 2: QQ group whitelist activation, permanent QQ binding history,
-- newcomer lifetime deduplication, risk evaluation, secondary captcha, and review/appeal queue.

-- 1. Permanent QQ binding history (never deleted on /unbind; backfilled from qqbot_bindings).
-- Used to enforce: a QQ that ever bound an old account (< campaign_start_at) cannot activate a newcomer account.
CREATE TABLE IF NOT EXISTS qqbot_binding_history (
    id BIGSERIAL PRIMARY KEY,
    app_id VARCHAR(64) NOT NULL,
    qq_openid VARCHAR(128) NOT NULL,
    union_openid VARCHAR(128) NOT NULL DEFAULT '',
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    user_created_at TIMESTAMPTZ NOT NULL,
    scene VARCHAR(16) NOT NULL DEFAULT '',
    group_openid VARCHAR(128) NOT NULL DEFAULT '',
    bound_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    unbound_at TIMESTAMPTZ NULL
);

CREATE INDEX IF NOT EXISTS idx_qqbot_binding_history_app_openid
    ON qqbot_binding_history (app_id, qq_openid, bound_at DESC);

CREATE INDEX IF NOT EXISTS idx_qqbot_binding_history_app_union
    ON qqbot_binding_history (app_id, union_openid, bound_at DESC)
    WHERE union_openid <> '';

CREATE INDEX IF NOT EXISTS idx_qqbot_binding_history_app_user
    ON qqbot_binding_history (app_id, user_id, bound_at DESC);

-- Idempotent backfill of existing qqbot_bindings rows into permanent history.
INSERT INTO qqbot_binding_history (app_id, qq_openid, union_openid, user_id, user_created_at, scene, group_openid, bound_at)
SELECT b.app_id, b.openid, '', b.user_id, u.created_at, b.scene, '', b.created_at
FROM qqbot_bindings b
JOIN users u ON u.id = b.user_id
WHERE NOT EXISTS (
    SELECT 1 FROM qqbot_binding_history h
    WHERE h.app_id = b.app_id AND h.qq_openid = b.openid AND h.user_id = b.user_id AND h.bound_at = b.created_at
);

-- 2. One-time short activation codes for "/激活 <code >" in whitelisted QQ groups.
-- Completely decoupled from qqbot_bind_codes and qqbot_bindings.
CREATE TABLE IF NOT EXISTS gift_activation_codes (
    id BIGSERIAL PRIMARY KEY,
    app_id VARCHAR(64) NOT NULL,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    code_hash CHAR(64) NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT gift_activation_codes_hash_unique UNIQUE (code_hash)
);

CREATE INDEX IF NOT EXISTS idx_gift_activation_codes_user
    ON gift_activation_codes (user_id);

-- 3. Newcomer activation, lifetime deduplication, risk review, secondary captcha, and appeal records.
CREATE TABLE IF NOT EXISTS gift_newcomer_activations (
    id BIGSERIAL PRIMARY KEY,
    campaign_key VARCHAR(64) NOT NULL DEFAULT 'default',
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    email_hash CHAR(64) NOT NULL DEFAULT '',
    oauth_identity_hash CHAR(64) NOT NULL DEFAULT '',
    app_id VARCHAR(64) NOT NULL DEFAULT '',
    qq_openid VARCHAR(128) NOT NULL DEFAULT '',
    union_openid VARCHAR(128) NOT NULL DEFAULT '',
    group_openid VARCHAR(128) NOT NULL DEFAULT '',
    inviter_user_id BIGINT NULL REFERENCES users(id) ON DELETE SET NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'pending_activation',
    risk_level VARCHAR(16) NOT NULL DEFAULT 'none',
    risk_signals JSONB NOT NULL DEFAULT '[]'::jsonb,
    risk_facts JSONB NOT NULL DEFAULT '{}'::jsonb,
    rule_version VARCHAR(32) NOT NULL DEFAULT 'v1',
    captcha_fingerprint CHAR(64) NOT NULL DEFAULT '',
    captcha_verified_at TIMESTAMPTZ NULL,
    activated_at TIMESTAMPTZ NULL,
    window_expires_at TIMESTAMPTZ NOT NULL,
    reviewed_by BIGINT NULL REFERENCES users(id) ON DELETE SET NULL,
    reviewed_at TIMESTAMPTZ NULL,
    review_note TEXT NULL,
    appeal_status VARCHAR(24) NOT NULL DEFAULT 'none',
    appeal_reason TEXT NULL,
    appealed_at TIMESTAMPTZ NULL,
    appeal_resolved_by BIGINT NULL REFERENCES users(id) ON DELETE SET NULL,
    appeal_resolved_at TIMESTAMPTZ NULL,
    appeal_resolution_note TEXT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT gift_newcomer_activations_user_unique UNIQUE (user_id)
);

-- Hard DB unique constraints for concurrency-safe lifetime deduplication.
CREATE UNIQUE INDEX IF NOT EXISTS uq_gift_newcomer_activations_app_qq
    ON gift_newcomer_activations (app_id, qq_openid)
    WHERE qq_openid <> '';

CREATE UNIQUE INDEX IF NOT EXISTS uq_gift_newcomer_activations_app_union
    ON gift_newcomer_activations (app_id, union_openid)
    WHERE union_openid <> '';

CREATE UNIQUE INDEX IF NOT EXISTS uq_gift_newcomer_activations_email_hash
    ON gift_newcomer_activations (email_hash)
    WHERE email_hash <> '' AND status IN ('pending_captcha', 'pending_review', 'approved');

CREATE UNIQUE INDEX IF NOT EXISTS uq_gift_newcomer_activations_oauth_hash
    ON gift_newcomer_activations (oauth_identity_hash)
    WHERE oauth_identity_hash <> '' AND status IN ('pending_captcha', 'pending_review', 'approved');

CREATE UNIQUE INDEX IF NOT EXISTS uq_gift_newcomer_activations_captcha_fp
    ON gift_newcomer_activations (captcha_fingerprint)
    WHERE captcha_fingerprint <> '';

CREATE INDEX IF NOT EXISTS idx_gift_newcomer_activations_status_created
    ON gift_newcomer_activations (status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_gift_newcomer_activations_window_expires
    ON gift_newcomer_activations (status, window_expires_at)
    WHERE status IN ('pending_activation', 'pending_captcha');

CREATE INDEX IF NOT EXISTS idx_gift_newcomer_activations_appeal
    ON gift_newcomer_activations (appeal_status, appealed_at DESC)
    WHERE appeal_status <> 'none';

-- 4. Chronological timeline audit events for each activation record.
CREATE TABLE IF NOT EXISTS gift_activation_events (
    id BIGSERIAL PRIMARY KEY,
    activation_id BIGINT NOT NULL REFERENCES gift_newcomer_activations(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    event_type VARCHAR(40) NOT NULL,
    actor_type VARCHAR(20) NOT NULL DEFAULT 'system',
    actor_id BIGINT NULL,
    detail JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_gift_activation_events_activation
    ON gift_activation_events (activation_id, created_at ASC, id ASC);
