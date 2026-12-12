CREATE TABLE metatrader_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL,

    name VARCHAR(100) NOT NULL,
    login VARCHAR(50) NOT NULL,
    password_encrypted TEXT NOT NULL,

    server VARCHAR(150) NOT NULL,
    broker VARCHAR(100) NOT NULL,

    account_type VARCHAR(20) NOT NULL,

    expires_at TIMESTAMPTZ NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_metatrader_accounts_user
        FOREIGN KEY (user_id)
        REFERENCES users(id)
        ON DELETE CASCADE,

    CONSTRAINT metatrader_account_type_check
        CHECK (account_type IN ('demo', 'live'))
);

CREATE UNIQUE INDEX metatrader_accounts_server_login_unique
    ON metatrader_accounts (LOWER(server), login);

CREATE INDEX metatrader_accounts_user_id_index
    ON metatrader_accounts (user_id);

CREATE INDEX metatrader_accounts_expires_at_index
    ON metatrader_accounts (expires_at);