ALTER TABLE symbol_strategies
    DROP CONSTRAINT IF EXISTS symbol_strategies_entry_mode_check,
    DROP CONSTRAINT IF EXISTS symbol_strategies_entry_price_ref_check,
    DROP CONSTRAINT IF EXISTS symbol_strategies_max_slippage_points_check;

ALTER TABLE symbol_strategies
    DROP COLUMN IF EXISTS entry_mode,
    DROP COLUMN IF EXISTS entry_price_ref,
    DROP COLUMN IF EXISTS max_slippage_points;
