ALTER TABLE symbol_strategies
    ADD COLUMN entry_mode VARCHAR(20) NOT NULL DEFAULT 'market',
    ADD COLUMN entry_price_ref VARCHAR(20) NULL,
    ADD COLUMN max_slippage_points INTEGER NULL;

ALTER TABLE symbol_strategies
    ADD CONSTRAINT symbol_strategies_entry_mode_check
        CHECK (entry_mode IN ('market', 'pending')),
    ADD CONSTRAINT symbol_strategies_entry_price_ref_check
        CHECK (entry_price_ref IS NULL OR entry_price_ref IN ('zone_low', 'zone_high', 'zone_mid')),
    ADD CONSTRAINT symbol_strategies_max_slippage_points_check
        CHECK (max_slippage_points IS NULL OR max_slippage_points BETWEEN 0 AND 10000);
