ALTER TABLE metatrader_bridges
    ADD COLUMN scheme VARCHAR(10) NOT NULL DEFAULT 'http',
    ADD COLUMN mt5_port INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN default_magic BIGINT NOT NULL DEFAULT 20260101,
    ADD COLUMN default_deviation_points INTEGER NOT NULL DEFAULT 20,
    ADD COLUMN default_comment VARCHAR(255) NOT NULL DEFAULT 'mt5bridge',
    ADD COLUMN notify_enabled BOOLEAN NOT NULL DEFAULT TRUE;

UPDATE metatrader_bridges SET mt5_port = port WHERE mt5_port = 0;

ALTER TABLE metatrader_bridges
    ADD CONSTRAINT metatrader_bridges_scheme_check
        CHECK (scheme IN ('http', 'https')),
    ADD CONSTRAINT metatrader_bridges_mt5_port_range
        CHECK (mt5_port BETWEEN 0 AND 65535),
    ADD CONSTRAINT metatrader_bridges_default_magic_non_negative
        CHECK (default_magic >= 0),
    ADD CONSTRAINT metatrader_bridges_default_deviation_non_negative
        CHECK (default_deviation_points >= 0);
