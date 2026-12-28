ALTER TABLE strategy_symbols
    ADD COLUMN exit_mode VARCHAR(20) NOT NULL DEFAULT 'tp_sl',
    ADD COLUMN trail_mode VARCHAR(20) NULL,
    ADD COLUMN trail_unit VARCHAR(10) NULL,
    ADD COLUMN trail_distance NUMERIC(18,4) NULL,
    ADD COLUMN trail_step NUMERIC(18,4) NULL,
    ADD COLUMN trail_activation NUMERIC(18,4) NULL,
    ADD COLUMN trail_floor NUMERIC(18,4) NULL,
    ADD COLUMN trail_be_target NUMERIC(18,4) NULL,
    ADD COLUMN trail_be_offset NUMERIC(18,4) NULL;

ALTER TABLE strategy_symbols
    ADD CONSTRAINT strategy_symbols_exit_mode_check
        CHECK (exit_mode IN ('tp_sl', 'trailing'));

ALTER TABLE strategy_symbols
    ADD CONSTRAINT strategy_symbols_trail_mode_check
        CHECK (trail_mode IS NULL OR trail_mode IN ('distance', 'step', 'bep'));

ALTER TABLE strategy_symbols
    ADD CONSTRAINT strategy_symbols_trail_unit_check
        CHECK (trail_unit IS NULL OR trail_unit IN ('points', 'pips'));

ALTER TABLE strategy_symbols
    ADD CONSTRAINT strategy_symbols_trail_values_non_negative
        CHECK (
            (trail_distance IS NULL OR trail_distance >= 0)
            AND (trail_step IS NULL OR trail_step >= 0)
            AND (trail_activation IS NULL OR trail_activation >= 0)
            AND (trail_floor IS NULL OR trail_floor >= 0)
            AND (trail_be_target IS NULL OR trail_be_target >= 0)
            AND (trail_be_offset IS NULL OR trail_be_offset >= 0)
        );

ALTER TABLE strategies
    ADD COLUMN opposite_close BOOLEAN NOT NULL DEFAULT FALSE;
