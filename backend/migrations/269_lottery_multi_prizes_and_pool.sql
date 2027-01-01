-- Phase 5: Multi-Type Lottery Prizes (Multiple Redeem Codes, External Accounts/CDKeys Pool,
-- Main Balance, Subscriptions, Manual Fulfillment), Task Grant Modes, Audience Filter, Visual Style.

-- 1. Campaign-level enhancements (task grant semantics, visual style, audience filter)
ALTER TABLE gift_lottery_campaigns
    ADD COLUMN IF NOT EXISTS task_grant_mode VARCHAR(24) NOT NULL DEFAULT 'step',
    ADD COLUMN IF NOT EXISTS visual_style VARCHAR(24) NOT NULL DEFAULT 'wheel',
    ADD COLUMN IF NOT EXISTS audience_filter VARCHAR(24) NOT NULL DEFAULT 'all';

-- 2. Prize-level type abstraction & structured configuration
ALTER TABLE gift_lottery_prizes
    ADD COLUMN IF NOT EXISTS prize_type VARCHAR(32) NOT NULL DEFAULT 'gift_wallet',
    ADD COLUMN IF NOT EXISTS prize_config JSONB NOT NULL DEFAULT '{}'::jsonb;

-- Backfill historical non-winning rows (amount_usd = 0) to explicit 'none' type.
UPDATE gift_lottery_prizes
SET prize_type = 'none'
WHERE prize_type = 'gift_wallet' AND amount_usd = 0;

-- 3. Prize inventory pool for multi-code / external account / CDKey atomic issuance
CREATE TABLE IF NOT EXISTS gift_lottery_prize_items (
    id BIGSERIAL PRIMARY KEY,
    lottery_id BIGINT NOT NULL REFERENCES gift_lottery_campaigns(id) ON DELETE CASCADE,
    prize_id BIGINT NOT NULL REFERENCES gift_lottery_prizes(id) ON DELETE CASCADE,
    item_label VARCHAR(160) NOT NULL DEFAULT '',
    item_payload TEXT NOT NULL,
    status VARCHAR(24) NOT NULL DEFAULT 'available', -- available | assigned | voided
    assigned_user_id BIGINT NULL REFERENCES users(id) ON DELETE SET NULL,
    draw_id BIGINT NULL REFERENCES gift_lottery_draws(id) ON DELETE SET NULL,
    assigned_at TIMESTAMPTZ NULL,
    created_by BIGINT NULL REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_gift_lottery_prize_items_avail
    ON gift_lottery_prize_items (prize_id, status, id ASC);

CREATE INDEX IF NOT EXISTS idx_gift_lottery_prize_items_lottery_prize
    ON gift_lottery_prize_items (lottery_id, prize_id, status);

CREATE INDEX IF NOT EXISTS idx_gift_lottery_prize_items_draw
    ON gift_lottery_prize_items (draw_id)
    WHERE draw_id IS NOT NULL;

-- 4. Draw-level fulfillment state & delivered payload (codes, accounts, subscriptions, manual notes)
ALTER TABLE gift_lottery_draws
    ADD COLUMN IF NOT EXISTS prize_type VARCHAR(32) NOT NULL DEFAULT 'gift_wallet',
    ADD COLUMN IF NOT EXISTS fulfillment_status VARCHAR(24) NOT NULL DEFAULT 'delivered',
    ADD COLUMN IF NOT EXISTS fulfillment_payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS fulfilled_by BIGINT NULL REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS fulfilled_at TIMESTAMPTZ NULL,
    ADD COLUMN IF NOT EXISTS fulfillment_note TEXT NOT NULL DEFAULT '';

-- Backfill historical non-winning draw rows to explicit 'none' type.
UPDATE gift_lottery_draws
SET prize_type = 'none'
WHERE prize_type = 'gift_wallet' AND NOT won;

CREATE INDEX IF NOT EXISTS idx_gift_lottery_draws_pending_fulfillment
    ON gift_lottery_draws (fulfillment_status, created_at DESC)
    WHERE fulfillment_status = 'pending';
