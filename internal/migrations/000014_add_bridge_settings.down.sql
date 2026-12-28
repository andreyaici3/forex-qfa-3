ALTER TABLE metatrader_bridges
    DROP CONSTRAINT IF EXISTS metatrader_bridges_scheme_check,
    DROP CONSTRAINT IF EXISTS metatrader_bridges_mt5_port_range,
    DROP CONSTRAINT IF EXISTS metatrader_bridges_default_magic_non_negative,
    DROP CONSTRAINT IF EXISTS metatrader_bridges_default_deviation_non_negative;

ALTER TABLE metatrader_bridges
    DROP COLUMN IF EXISTS scheme,
    DROP COLUMN IF EXISTS mt5_port,
    DROP COLUMN IF EXISTS default_magic,
    DROP COLUMN IF EXISTS default_deviation_points,
    DROP COLUMN IF EXISTS default_comment,
    DROP COLUMN IF EXISTS notify_enabled;
