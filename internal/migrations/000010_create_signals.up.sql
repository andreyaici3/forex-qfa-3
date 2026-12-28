CREATE TABLE signals (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    symbol VARCHAR(50) NOT NULL,
    chat_id VARCHAR(100) NOT NULL,
    direction VARCHAR(10) NOT NULL,

    zone TEXT NOT NULL,
    zone_low NUMERIC(18,5) NULL,
    zone_high NUMERIC(18,5) NULL,

    take_profit TEXT NOT NULL,
    take_profit_targets JSONB NOT NULL DEFAULT '[]'::jsonb,

    hit_tp_count INTEGER NOT NULL DEFAULT 0,
    total_pips NUMERIC(18,4) NOT NULL DEFAULT 0,

    status VARCHAR(20) NOT NULL DEFAULT 'active',
    close_reason VARCHAR(30) NULL,
    closed_by_signal_id UUID NULL,
    closed_at TIMESTAMPTZ NULL,

    raw_payload JSONB NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT signals_direction_check
        CHECK (direction IN ('buy', 'sell')),

    CONSTRAINT signals_status_check
        CHECK (status IN ('active', 'closed')),

    CONSTRAINT signals_close_reason_check
        CHECK (close_reason IS NULL OR close_reason IN ('opposite')),

    CONSTRAINT signals_hit_tp_count_non_negative
        CHECK (hit_tp_count >= 0),

    CONSTRAINT fk_signals_closed_by
        FOREIGN KEY (closed_by_signal_id)
        REFERENCES signals(id)
        ON DELETE SET NULL
);

CREATE INDEX signals_chat_symbol_status_index
    ON signals (chat_id, symbol, status);

CREATE INDEX signals_status_created_at_index
    ON signals (status, created_at DESC);

CREATE INDEX signals_created_at_index
    ON signals (created_at DESC);

CREATE TABLE signal_tp_hits (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    signal_id UUID NOT NULL,
    tp_number INTEGER NOT NULL,

    hit_tp TEXT NOT NULL,
    pips NUMERIC(18,4) NULL,

    raw_payload JSONB NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_signal_tp_hits_signal
        FOREIGN KEY (signal_id)
        REFERENCES signals(id)
        ON DELETE CASCADE,

    CONSTRAINT signal_tp_hits_tp_number_positive
        CHECK (tp_number > 0),

    CONSTRAINT signal_tp_hits_signal_tp_unique
        UNIQUE (signal_id, tp_number)
);

CREATE INDEX signal_tp_hits_signal_id_index
    ON signal_tp_hits (signal_id, tp_number);
