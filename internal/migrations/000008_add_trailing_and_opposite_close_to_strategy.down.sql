ALTER TABLE strategies
    DROP COLUMN IF EXISTS opposite_close;

ALTER TABLE strategy_symbols
    DROP CONSTRAINT IF EXISTS strategy_symbols_trail_values_non_negative;

ALTER TABLE strategy_symbols
    DROP CONSTRAINT IF EXISTS strategy_symbols_trail_unit_check;

ALTER TABLE strategy_symbols
    DROP CONSTRAINT IF EXISTS strategy_symbols_trail_mode_check;

ALTER TABLE strategy_symbols
    DROP CONSTRAINT IF EXISTS strategy_symbols_exit_mode_check;

ALTER TABLE strategy_symbols
    DROP COLUMN IF EXISTS trail_be_offset,
    DROP COLUMN IF EXISTS trail_be_target,
    DROP COLUMN IF EXISTS trail_floor,
    DROP COLUMN IF EXISTS trail_activation,
    DROP COLUMN IF EXISTS trail_step,
    DROP COLUMN IF EXISTS trail_distance,
    DROP COLUMN IF EXISTS trail_unit,
    DROP COLUMN IF EXISTS trail_mode,
    DROP COLUMN IF EXISTS exit_mode;
