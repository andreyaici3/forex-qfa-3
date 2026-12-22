CREATE TABLE metatrader_bridges (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    account_id UUID NOT NULL,

    host VARCHAR(255) NOT NULL,
    path VARCHAR(255) NULL,
    port INTEGER NOT NULL,

    api_key_encrypted TEXT NOT NULL,

    terminal_path TEXT NULL,

    notify_telegram_token_encrypted TEXT NULL,
    notify_telegram_chat_id VARCHAR(50) NULL,
    notify_webhook_url TEXT NULL,
    notify_webhook_secret_encrypted TEXT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_metatrader_bridges_account
        FOREIGN KEY (account_id)
        REFERENCES metatrader_accounts(id)
        ON DELETE CASCADE,

    CONSTRAINT metatrader_bridges_account_unique
        UNIQUE (account_id),

    CONSTRAINT metatrader_bridges_port_range
        CHECK (port BETWEEN 1 AND 65535),

    CONSTRAINT metatrader_bridges_host_no_scheme
        CHECK (host = btrim(host) AND host NOT LIKE '%://%'),

    CONSTRAINT metatrader_bridges_host_not_empty
        CHECK (length(host) > 0)
);

CREATE UNIQUE INDEX metatrader_bridges_host_port_unique
    ON metatrader_bridges (LOWER(host), port);
