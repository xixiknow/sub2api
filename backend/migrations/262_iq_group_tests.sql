-- 分组测智（fork 扩展，属于「智力测试」模块）：
-- 通过 manxue.ai 对「本站网关 + 绑定分组的站点 API Key」做鹈鹕骑行 / 自由创作检测，
-- 作品源码与判定拉回本地，供测试画廊与渠道状态展示。

CREATE TABLE IF NOT EXISTS iq_group_plans (
    id               BIGSERIAL PRIMARY KEY,
    group_id         BIGINT       NOT NULL,
    api_key_id       BIGINT       NOT NULL,
    benchmarks       JSONB        NOT NULL DEFAULT '[]'::jsonb,
    model            VARCHAR(128) NOT NULL,
    reasoning_effort VARCHAR(16)  NOT NULL DEFAULT 'low',
    service_tier     VARCHAR(16)  NOT NULL DEFAULT '',
    base_url         VARCHAR(512) NOT NULL DEFAULT '',   -- 空 = 跟随站点默认地址
    cron_expression  VARCHAR(64)  NOT NULL DEFAULT '',   -- 空 = 仅手动执行
    enabled          BOOLEAN      NOT NULL DEFAULT TRUE,
    public           BOOLEAN      NOT NULL DEFAULT TRUE, -- 是否在渠道状态与用户画廊中展示
    max_rounds       INT          NOT NULL DEFAULT 50,
    created_by       BIGINT       NOT NULL DEFAULT 0,
    last_run_at      TIMESTAMPTZ,
    next_run_at      TIMESTAMPTZ,
    last_verdict     VARCHAR(16)  NOT NULL DEFAULT '',   -- passed | failed | unknown
    last_round_id    VARCHAR(64)  NOT NULL DEFAULT '',
    last_tested_at   TIMESTAMPTZ,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_iq_group_plans_group ON iq_group_plans (group_id);
CREATE INDEX IF NOT EXISTS idx_iq_group_plans_due ON iq_group_plans (enabled, next_run_at);

CREATE TABLE IF NOT EXISTS iq_group_results (
    id                BIGSERIAL PRIMARY KEY,
    plan_id           BIGINT REFERENCES iq_group_plans(id) ON DELETE SET NULL,
    round_id          VARCHAR(64)  NOT NULL,
    group_id          BIGINT       NOT NULL DEFAULT 0,
    group_name        VARCHAR(255) NOT NULL DEFAULT '',
    api_key_id        BIGINT       NOT NULL DEFAULT 0,
    api_key_name      VARCHAR(255) NOT NULL DEFAULT '',
    base_url          VARCHAR(512) NOT NULL DEFAULT '',
    benchmark         VARCHAR(16)  NOT NULL,             -- pelican | creative
    model             VARCHAR(128) NOT NULL DEFAULT '',
    reasoning_effort  VARCHAR(16)  NOT NULL DEFAULT '',
    service_tier      VARCHAR(16)  NOT NULL DEFAULT '',
    idempotency_key   VARCHAR(64)  NOT NULL,
    remote_id         VARCHAR(128) NOT NULL DEFAULT '',
    status            VARCHAR(16)  NOT NULL DEFAULT 'pending', -- pending | running | succeeded | failed | cancelled | expired | error
    phase             VARCHAR(32)  NOT NULL DEFAULT '',
    quality           VARCHAR(16)  NOT NULL DEFAULT '',  -- normal | degraded | unknown | suspicious
    label             VARCHAR(64)  NOT NULL DEFAULT '',
    reason            TEXT         NOT NULL DEFAULT '',
    assessment_source VARCHAR(255) NOT NULL DEFAULT '',
    prompt            TEXT         NOT NULL DEFAULT '',
    error_message     TEXT         NOT NULL DEFAULT '',
    input_tokens      BIGINT       NOT NULL DEFAULT 0,
    output_tokens     BIGINT       NOT NULL DEFAULT 0,
    duration_ms       BIGINT       NOT NULL DEFAULT 0,
    html              TEXT,
    raw_result        JSONB        NOT NULL DEFAULT '{}'::jsonb,
    attempts          INT          NOT NULL DEFAULT 0,
    next_poll_at      TIMESTAMPTZ,
    remote_expires_at TIMESTAMPTZ,
    submitted_at      TIMESTAMPTZ,
    finished_at       TIMESTAMPTZ,
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_iq_group_results_active
    ON iq_group_results (status, next_poll_at)
    WHERE status IN ('pending', 'running');
CREATE INDEX IF NOT EXISTS idx_iq_group_results_group ON iq_group_results (group_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_iq_group_results_plan ON iq_group_results (plan_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_iq_group_results_round ON iq_group_results (round_id);
