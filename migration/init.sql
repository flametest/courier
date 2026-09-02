-- Courier notification service schema (PostgreSQL).
-- Applies to a fresh database: psql -h 127.0.0.1 -U postgres -d courier -f migration/init.sql

CREATE TABLE email_provider (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    version      bigint NOT NULL DEFAULT 0,
    name         varchar(255) NOT NULL,
    provider     varchar(32) NOT NULL,                -- ses | smtp
    from_email   varchar(255) NOT NULL,
    from_name    varchar(255),
    reply_to     varchar(255),
    api_key      varchar(512),                        -- write-only, never returned by the API
    credentials  jsonb,                               -- write-only provider credentials map
    status       varchar(32) NOT NULL DEFAULT 'active',   -- active | inactive
    hourly_quota integer,                             -- max recipients per rolling hour, NULL = unlimited
    created_at   timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at   timestamptz
);

CREATE UNIQUE INDEX uq_email_provider_name
    ON email_provider (name) WHERE deleted_at IS NULL;

CREATE TABLE email_template (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    version          bigint NOT NULL DEFAULT 0,
    name             varchar(255) NOT NULL,
    description      varchar(512),
    app_code         varchar(32) NOT NULL DEFAULT 'default',
    subject_template text NOT NULL,
    content_template text NOT NULL,
    template_type    varchar(32) NOT NULL DEFAULT 'external', -- internal | external
    status           varchar(32) NOT NULL DEFAULT 'draft',    -- draft | active | inactive
    note             text,
    created_at       timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at       timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at       timestamptz
);

CREATE UNIQUE INDEX uq_email_template_name
    ON email_template (name) WHERE deleted_at IS NULL;

CREATE INDEX idx_email_template_app
    ON email_template (app_code) WHERE deleted_at IS NULL;

CREATE TABLE email_log (
    id                  uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    version             bigint NOT NULL DEFAULT 0,
    status              varchar(32) NOT NULL DEFAULT 'init', -- init | success | fail
    template_id         uuid,
    template_name       varchar(255) NOT NULL DEFAULT '',
    provider_id         uuid,
    provider_name       varchar(255) NOT NULL DEFAULT '',
    from_email          varchar(255) NOT NULL DEFAULT '',
    from_name           varchar(255) NOT NULL DEFAULT '',
    to_emails           jsonb NOT NULL,                  -- ["a@b.com", ...]
    cc_emails           jsonb,
    bcc_emails          jsonb,
    subject             text NOT NULL DEFAULT '',
    content             text NOT NULL DEFAULT '',        -- rendered body, kept until terminal, then cleared
    content_type        varchar(16) NOT NULL DEFAULT 'html',
    task_id             varchar(64) NOT NULL DEFAULT '', -- taskd task id ('' = not registered yet)
    provider_message_id varchar(255) NOT NULL DEFAULT '',
    attempt_count       integer NOT NULL DEFAULT 0,     -- delivery attempts made (transient failures only)
    error_code          varchar(64) NOT NULL DEFAULT '',
    error_message       text NOT NULL DEFAULT '',
    last_error_code     varchar(64) NOT NULL DEFAULT '', -- snapshot surviving a later success
    last_error_message  text NOT NULL DEFAULT '',
    service_name        varchar(64) NOT NULL DEFAULT '',
    created_at          timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at          timestamptz
);

-- Outbox sweeper hot path: init rows without a taskd task.
CREATE INDEX idx_email_log_outbox
    ON email_log (created_at)
    WHERE deleted_at IS NULL AND status = 'init' AND task_id = '';

-- Rolling-hour quota counting per provider.
CREATE INDEX idx_email_log_quota
    ON email_log (provider_id, created_at)
    WHERE deleted_at IS NULL AND (error_code IS NULL OR error_code <> 'quota_exceeded');

CREATE INDEX idx_email_log_created_at ON email_log (created_at);
CREATE INDEX idx_email_log_status ON email_log (status);
CREATE INDEX idx_email_log_template ON email_log (template_id);
