CREATE TABLE channels (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    name VARCHAR(100) NOT NULL,
    slug VARCHAR(120) NOT NULL,
    description TEXT NULL,

    telegram_id VARCHAR(100) NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_by UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_channels_created_by
        FOREIGN KEY (created_by)
        REFERENCES users(id)
        ON DELETE RESTRICT
);

CREATE UNIQUE INDEX channels_slug_unique
    ON channels (LOWER(slug));

CREATE UNIQUE INDEX channels_telegram_id_unique
    ON channels (telegram_id)
    WHERE telegram_id IS NOT NULL;

CREATE INDEX channels_is_active_index
    ON channels (is_active);