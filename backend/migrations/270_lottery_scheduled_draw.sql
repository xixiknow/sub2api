-- Phase 6: Scheduled Batch Draw (Raffle) for Lottery Campaigns.
-- Users enroll during [starts_at, ends_at) and the server atomically settles all winners
-- using a cryptographically fair shuffle once ends_at is reached (instead of first-come-first-served).

ALTER TABLE gift_lottery_campaigns
    ADD COLUMN IF NOT EXISTS draw_mode VARCHAR(24) NOT NULL DEFAULT 'instant',
    ADD COLUMN IF NOT EXISTS settled_at TIMESTAMPTZ NULL;

CREATE INDEX IF NOT EXISTS idx_gift_lottery_campaigns_scheduled_due
    ON gift_lottery_campaigns (draw_mode, status, ends_at)
    WHERE draw_mode = 'scheduled' AND settled_at IS NULL;

CREATE TABLE IF NOT EXISTS gift_lottery_entries (
    id BIGSERIAL PRIMARY KEY,
    lottery_id BIGINT NOT NULL REFERENCES gift_lottery_campaigns(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status VARCHAR(24) NOT NULL DEFAULT 'enrolled', -- enrolled | won | lost
    draw_id BIGINT NULL REFERENCES gift_lottery_draws(id) ON DELETE SET NULL,
    prize_id BIGINT NULL REFERENCES gift_lottery_prizes(id) ON DELETE SET NULL,
    prize_name VARCHAR(120) NOT NULL DEFAULT '',
    prize_type VARCHAR(32) NOT NULL DEFAULT '',
    captcha_fingerprint CHAR(64) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    settled_at TIMESTAMPTZ NULL,
    CONSTRAINT uq_gift_lottery_entries_user UNIQUE (lottery_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_gift_lottery_entries_lottery_status
    ON gift_lottery_entries (lottery_id, status, id ASC);

CREATE INDEX IF NOT EXISTS idx_gift_lottery_entries_user
    ON gift_lottery_entries (user_id, created_at DESC);

CREATE UNIQUE INDEX IF NOT EXISTS uq_gift_lottery_entries_captcha_fp
    ON gift_lottery_entries (captcha_fingerprint)
    WHERE captcha_fingerprint <> '';
