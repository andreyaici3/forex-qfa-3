CREATE TABLE symbol_strategies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    account_id UUID NOT NULL,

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

    opposite_close BOOLEAN NOT NULL DEFAULT FALSE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_symbol_strategies_account
        FOREIGN KEY (account_id)
        REFERENCES metatrader_accounts(id)
        ON DELETE CASCADE,

    CONSTRAINT symbol_strategies_lot_positive
        CHECK (lot > 0),

    CONSTRAINT symbol_strategies_direction_check
        CHECK (direction IN ('long', 'short', 'both')),

    CONSTRAINT symbol_strategies_exit_mode_check
        CHECK (exit_mode IN ('tp_sl', 'trailing')),

    CONSTRAINT symbol_strategies_tp_mode_check
        CHECK (tp_mode IS NULL OR tp_mode IN ('pips', 'percentage', 'index_tp')),

    CONSTRAINT symbol_strategies_sl_mode_check
        CHECK (sl_mode IS NULL OR sl_mode IN ('pips', 'percentage')),

    CONSTRAINT symbol_strategies_tp_pair_check
        CHECK (
            (tp_mode IS NULL AND tp_value IS NULL)
            OR (tp_mode IS NOT NULL AND tp_value IS NOT NULL)
        ),

    CONSTRAINT symbol_strategies_tp_value_positive
        CHECK (tp_value IS NULL OR tp_value > 0),

    CONSTRAINT symbol_strategies_tp_index_integer
        CHECK (
            tp_mode IS DISTINCT FROM 'index_tp'
            OR tp_value >= 1
        ),

    CONSTRAINT symbol_strategies_sl_pair_check
        CHECK (
            (sl_mode IS NULL AND sl_value IS NULL)
            OR (sl_mode IS NOT NULL AND sl_value IS NOT NULL)
        ),

    CONSTRAINT symbol_strategies_sl_value_positive
        CHECK (sl_value IS NULL OR sl_value > 0),

    CONSTRAINT symbol_strategies_symbol_no_spaces
        CHECK (symbol = btrim(symbol) AND symbol NOT LIKE '% %'),

    CONSTRAINT symbol_strategies_broker_symbol_no_spaces
        CHECK (broker_symbol = btrim(broker_symbol) AND broker_symbol NOT LIKE '% %'),

    CONSTRAINT symbol_strategies_trail_mode_check
        CHECK (trail_mode IS NULL OR trail_mode IN ('distance', 'step', 'bep')),

    CONSTRAINT symbol_strategies_trail_unit_check
        CHECK (trail_unit IS NULL OR trail_unit IN ('points', 'pips')),

    CONSTRAINT symbol_strategies_trail_values_non_negative
        CHECK (
            (trail_distance IS NULL OR trail_distance >= 0)
            AND (trail_step IS NULL OR trail_step >= 0)
            AND (trail_activation IS NULL OR trail_activation >= 0)
            AND (trail_floor IS NULL OR trail_floor >= 0)
            AND (trail_be_target IS NULL OR trail_be_target >= 0)
            AND (trail_be_offset IS NULL OR trail_be_offset >= 0)
        )
);

CREATE UNIQUE INDEX symbol_strategies_account_symbol_unique
    ON symbol_strategies (account_id, LOWER(symbol));

CREATE INDEX symbol_strategies_account_id_index
    ON symbol_strategies (account_id);

-- Migrate existing per-strategy symbol rows into the new per-symbol table.
INSERT INTO symbol_strategies (
    account_id,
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
    opposite_close,
    created_at,
    updated_at
)
SELECT
    st.account_id,
    ss.symbol,
    ss.broker_symbol,
    ss.enabled,
    ss.direction,
    ss.lot,
    ss.exit_mode,
    ss.tp_mode,
    ss.tp_value,
    ss.sl_mode,
    ss.sl_value,
    ss.trail_mode,
    ss.trail_unit,
    ss.trail_distance,
    ss.trail_step,
    ss.trail_activation,
    ss.trail_floor,
    ss.trail_be_target,
    ss.trail_be_offset,
    COALESCE(st.opposite_close, FALSE),
    ss.created_at,
    ss.updated_at
FROM strategy_symbols ss
JOIN strategies st ON st.id = ss.strategy_id
ORDER BY ss.created_at ASC
ON CONFLICT DO NOTHING;

DROP TABLE IF EXISTS strategy_symbols;
DROP TABLE IF EXISTS strategies;
