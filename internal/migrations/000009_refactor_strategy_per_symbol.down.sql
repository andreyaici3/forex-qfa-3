CREATE TABLE strategies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id UUID NOT NULL,
    name VARCHAR(100) NOT NULL,
    description TEXT NULL,
    opposite_close BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_strategies_account
        FOREIGN KEY (account_id)
        REFERENCES metatrader_accounts(id)
        ON DELETE CASCADE
);

CREATE INDEX strategies_account_id_index
    ON strategies (account_id);

CREATE TABLE strategy_symbols (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    strategy_id UUID NOT NULL,
    symbol VARCHAR(20) NOT NULL,
    broker_symbol VARCHAR(50) NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    direction VARCHAR(10) NOT NULL DEFAULT 'both',
    lot NUMERIC(18,4) NOT NULL,
    exit_mode VARCHAR(20) NOT NULL DEFAULT 'tp_sl',
    tp_mode VARCHAR(20) NULL,
    tp_value NUMERIC(18,4) NULL,
    sl_mode VARCHAR(20) NULL,
    sl_value NUMERIC(18,4) NULL,
    trail_mode VARCHAR(20) NULL,
    trail_unit VARCHAR(10) NULL,
    trail_distance NUMERIC(18,4) NULL,
    trail_step NUMERIC(18,4) NULL,
    trail_activation NUMERIC(18,4) NULL,
    trail_floor NUMERIC(18,4) NULL,
    trail_be_target NUMERIC(18,4) NULL,
    trail_be_offset NUMERIC(18,4) NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_strategy_symbols_strategy
        FOREIGN KEY (strategy_id)
        REFERENCES strategies(id)
        ON DELETE CASCADE,

    CONSTRAINT strategy_symbols_lot_positive CHECK (lot > 0),
    CONSTRAINT strategy_symbols_direction_check CHECK (direction IN ('long', 'short', 'both')),
    CONSTRAINT strategy_symbols_exit_mode_check CHECK (exit_mode IN ('tp_sl', 'trailing')),
    CONSTRAINT strategy_symbols_trail_mode_check CHECK (trail_mode IS NULL OR trail_mode IN ('distance', 'step', 'bep')),
    CONSTRAINT strategy_symbols_trail_unit_check CHECK (trail_unit IS NULL OR trail_unit IN ('points', 'pips'))
);

CREATE UNIQUE INDEX strategy_symbols_strategy_symbol_unique
    ON strategy_symbols (strategy_id, symbol);

CREATE INDEX strategy_symbols_strategy_id_index
    ON strategy_symbols (strategy_id);

INSERT INTO strategies (id, account_id, name, description, opposite_close, created_at, updated_at)
SELECT id, account_id, symbol, NULL, opposite_close, created_at, updated_at
FROM symbol_strategies;

INSERT INTO strategy_symbols (
    strategy_id,
    symbol,
    broker_symbol,
    enabled,
    direction,
    lot,
    exit_mode,
    tp_mode,
    tp_value,
    sl_mode,
    sl_value,
    trail_mode,
    trail_unit,
    trail_distance,
    trail_step,
    trail_activation,
    trail_floor,
    trail_be_target,
    trail_be_offset,
    created_at,
    updated_at
)
SELECT
    id,
    symbol,
    broker_symbol,
    enabled,
    direction,
    lot,
    exit_mode,
    tp_mode,
    tp_value,
    sl_mode,
    sl_value,
    trail_mode,
    trail_unit,
    trail_distance,
    trail_step,
    trail_activation,
    trail_floor,
    trail_be_target,
    trail_be_offset,
    created_at,
    updated_at
FROM symbol_strategies;

DROP TABLE IF EXISTS symbol_strategies;
