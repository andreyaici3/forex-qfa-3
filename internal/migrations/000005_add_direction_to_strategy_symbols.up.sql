ALTER TABLE strategy_symbols
    ADD COLUMN direction VARCHAR(10) NOT NULL DEFAULT 'both';

ALTER TABLE strategy_symbols
    ADD CONSTRAINT strategy_symbols_direction_check
        CHECK (direction IN ('long', 'short', 'both'));
