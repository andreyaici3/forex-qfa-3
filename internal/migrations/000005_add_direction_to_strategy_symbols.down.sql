ALTER TABLE strategy_symbols
    DROP CONSTRAINT IF EXISTS strategy_symbols_direction_check;

ALTER TABLE strategy_symbols
    DROP COLUMN IF EXISTS direction;
