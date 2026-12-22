CREATE TABLE strategies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    account_id UUID NOT NULL,

    name VARCHAR(100) NOT NULL,
    description TEXT NULL,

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
    lot NUMERIC(18,4) NOT NULL,

    tp_mode VARCHAR(20) NULL,
    tp_value NUMERIC(18,4) NULL,

    sl_mode VARCHAR(20) NULL,
    sl_value NUMERIC(18,4) NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_strategy_symbols_strategy
        FOREIGN KEY (strategy_id)
        REFERENCES strategies(id)
        ON DELETE CASCADE,

    CONSTRAINT strategy_symbols_lot_positive
        CHECK (lot > 0),

    CONSTRAINT strategy_symbols_tp_mode_check
        CHECK (tp_mode IN ('pips', 'percentage', 'index_tp')),

    CONSTRAINT strategy_symbols_sl_mode_check
        CHECK (sl_mode IN ('pips', 'percentage')),

    CONSTRAINT strategy_symbols_tp_pair_check
        CHECK (
            (tp_mode IS NULL AND tp_value IS NULL)
            OR (tp_mode IS NOT NULL AND tp_value IS NOT NULL)
        ),

    CONSTRAINT strategy_symbols_tp_value_positive
        CHECK (tp_value IS NULL OR tp_value > 0),

    CONSTRAINT strategy_symbols_tp_index_integer
        CHECK (
            tp_mode IS DISTINCT FROM 'index_tp'
            OR tp_value >= 1
        ),

    CONSTRAINT strategy_symbols_sl_pair_check
        CHECK (
            (sl_mode IS NULL AND sl_value IS NULL)
            OR (sl_mode IS NOT NULL AND sl_value IS NOT NULL)
        ),

    CONSTRAINT strategy_symbols_sl_value_positive
        CHECK (sl_value IS NULL OR sl_value > 0),

    CONSTRAINT strategy_symbols_symbol_no_spaces
        CHECK (symbol = btrim(symbol) AND symbol NOT LIKE '% %'),

    CONSTRAINT strategy_symbols_broker_symbol_no_spaces
        CHECK (broker_symbol = btrim(broker_symbol) AND broker_symbol NOT LIKE '% %')
);

CREATE UNIQUE INDEX strategy_symbols_strategy_symbol_unique
    ON strategy_symbols (strategy_id, symbol);

CREATE INDEX strategy_symbols_strategy_id_index
    ON strategy_symbols (strategy_id);
