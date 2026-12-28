-- Initial baseline schema for QFA - Autotrade.
-- Consolidated from the former incremental migrations 000001-000020.

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    name VARCHAR(100) NOT NULL,
    email VARCHAR(255) NOT NULL,
    password_hash TEXT NOT NULL,

    role VARCHAR(30) NOT NULL DEFAULT 'member',

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT users_role_check
        CHECK (role IN ('member', 'admin'))
);

CREATE UNIQUE INDEX users_email_unique
    ON users (LOWER(email));

CREATE TABLE channels (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    name VARCHAR(100) NOT NULL,
    slug VARCHAR(120) NOT NULL,
    description TEXT NULL,

    telegram_id VARCHAR(100) NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_by UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_channels_created_by
        FOREIGN KEY (created_by)
        REFERENCES users(id)
        ON DELETE RESTRICT
);

CREATE UNIQUE INDEX channels_slug_unique
    ON channels (LOWER(slug));

CREATE UNIQUE INDEX channels_telegram_id_unique
    ON channels (telegram_id)
    WHERE telegram_id IS NOT NULL;

CREATE INDEX channels_is_active_index
    ON channels (is_active);

CREATE TABLE subscription_codes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    channel_id UUID NOT NULL,
    code VARCHAR(100) NOT NULL,
    created_by UUID NOT NULL,
    user_id UUID NULL,

    max_uses INTEGER NOT NULL DEFAULT 0,
    uses_count INTEGER NOT NULL DEFAULT 0,

    expires_at TIMESTAMPTZ NULL,
    revoked_at TIMESTAMPTZ NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_subscription_codes_channel
        FOREIGN KEY (channel_id)
        REFERENCES channels(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_subscription_codes_created_by
        FOREIGN KEY (created_by)
        REFERENCES users(id)
        ON DELETE RESTRICT,

    CONSTRAINT fk_subscription_codes_user
        FOREIGN KEY (user_id)
        REFERENCES users(id)
        ON DELETE CASCADE,

    CONSTRAINT subscription_codes_max_uses_non_negative
        CHECK (max_uses >= 0),

    CONSTRAINT subscription_codes_uses_count_non_negative
        CHECK (uses_count >= 0)
);

CREATE UNIQUE INDEX subscription_codes_code_unique
    ON subscription_codes (UPPER(code));

CREATE INDEX subscription_codes_channel_id_index
    ON subscription_codes (channel_id);

CREATE TABLE channel_subscriptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL,
    channel_id UUID NOT NULL,
    source VARCHAR(20) NOT NULL,
    code_id UUID NULL,

    starts_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NULL,
    revoked_at TIMESTAMPTZ NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_channel_subscriptions_user
        FOREIGN KEY (user_id)
        REFERENCES users(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_channel_subscriptions_channel
        FOREIGN KEY (channel_id)
        REFERENCES channels(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_channel_subscriptions_code
        FOREIGN KEY (code_id)
        REFERENCES subscription_codes(id)
        ON DELETE SET NULL,

    CONSTRAINT channel_subscriptions_source_check
        CHECK (source IN ('redeem', 'admin_assign'))
);

CREATE UNIQUE INDEX channel_subscriptions_one_active_unique
    ON channel_subscriptions (user_id, channel_id)
    WHERE revoked_at IS NULL;

CREATE INDEX channel_subscriptions_user_id_index
    ON channel_subscriptions (user_id);

CREATE INDEX channel_subscriptions_channel_id_index
    ON channel_subscriptions (channel_id);

CREATE TABLE metatrader_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL,

    name VARCHAR(100) NOT NULL,
    login VARCHAR(50) NOT NULL,
    password_encrypted TEXT NOT NULL,

    server VARCHAR(150) NOT NULL,
    broker VARCHAR(100) NOT NULL,

    account_type VARCHAR(20) NOT NULL,
    currency VARCHAR(10) NOT NULL DEFAULT 'USD',

    expires_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_metatrader_accounts_user
        FOREIGN KEY (user_id)
        REFERENCES users(id)
        ON DELETE CASCADE,

    CONSTRAINT metatrader_account_type_check
        CHECK (account_type IN ('demo', 'live')),

    CONSTRAINT metatrader_account_currency_check
        CHECK (currency IN ('USD', 'IDR', 'USC'))
);

CREATE UNIQUE INDEX metatrader_accounts_server_login_unique
    ON metatrader_accounts (LOWER(server), login);

CREATE INDEX metatrader_accounts_user_id_index
    ON metatrader_accounts (user_id);

CREATE INDEX metatrader_accounts_expires_at_index
    ON metatrader_accounts (expires_at);

CREATE TABLE metatrader_bridges (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    account_id UUID NOT NULL,

    scheme VARCHAR(10) NOT NULL DEFAULT 'http',
    host VARCHAR(255) NOT NULL,
    path VARCHAR(255) NULL,
    port INTEGER NOT NULL,

    api_key_encrypted TEXT NOT NULL,

    terminal_path TEXT NULL,

    mt5_port INTEGER NOT NULL DEFAULT 0,
    default_magic BIGINT NOT NULL DEFAULT 20260101,
    default_deviation_points INTEGER NOT NULL DEFAULT 20,
    default_comment VARCHAR(255) NOT NULL DEFAULT 'mt5bridge',
    notify_enabled BOOLEAN NOT NULL DEFAULT TRUE,

    notify_telegram_token_encrypted TEXT NULL,
    notify_telegram_chat_id VARCHAR(50) NULL,
    notify_webhook_url TEXT NULL,
    notify_webhook_secret_encrypted TEXT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_metatrader_bridges_account
        FOREIGN KEY (account_id)
        REFERENCES metatrader_accounts(id)
        ON DELETE CASCADE,

    CONSTRAINT metatrader_bridges_account_unique
        UNIQUE (account_id),

    CONSTRAINT metatrader_bridges_port_range
        CHECK (port BETWEEN 1 AND 65535),

    CONSTRAINT metatrader_bridges_host_no_scheme
        CHECK (host = btrim(host) AND host NOT LIKE '%://%'),

    CONSTRAINT metatrader_bridges_host_not_empty
        CHECK (length(host) > 0),

    CONSTRAINT metatrader_bridges_scheme_check
        CHECK (scheme IN ('http', 'https')),

    CONSTRAINT metatrader_bridges_mt5_port_range
        CHECK (mt5_port BETWEEN 0 AND 65535),

    CONSTRAINT metatrader_bridges_default_magic_non_negative
        CHECK (default_magic >= 0),

    CONSTRAINT metatrader_bridges_default_deviation_non_negative
        CHECK (default_deviation_points >= 0)
);

CREATE UNIQUE INDEX metatrader_bridges_host_port_unique
    ON metatrader_bridges (LOWER(host), port);

CREATE TABLE symbol_strategies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    account_id UUID NOT NULL,

    symbol VARCHAR(20) NOT NULL,
    broker_symbol VARCHAR(50) NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    direction VARCHAR(10) NOT NULL DEFAULT 'both',
    lot NUMERIC(18,4) NOT NULL,

    entry_mode VARCHAR(20) NOT NULL DEFAULT 'market',
    entry_price_ref VARCHAR(20) NULL,
    max_slippage_points INTEGER NULL,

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

    CONSTRAINT symbol_strategies_entry_mode_check
        CHECK (entry_mode IN ('market', 'pending')),

    CONSTRAINT symbol_strategies_entry_price_ref_check
        CHECK (entry_price_ref IS NULL OR entry_price_ref IN ('zone_low', 'zone_high', 'zone_mid')),

    CONSTRAINT symbol_strategies_max_slippage_points_check
        CHECK (max_slippage_points IS NULL OR max_slippage_points BETWEEN 0 AND 10000),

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

CREATE INDEX symbol_strategies_lower_symbol_enabled_idx
    ON symbol_strategies (LOWER(symbol))
    WHERE enabled = TRUE;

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
        CHECK (close_reason IS NULL OR close_reason IN ('opposite', 'full_tp')),

    CONSTRAINT signals_hit_tp_count_non_negative
        CHECK (hit_tp_count >= 0),

    CONSTRAINT fk_signals_closed_by
        FOREIGN KEY (closed_by_signal_id)
        REFERENCES signals(id)
        ON DELETE SET NULL
);

CREATE UNIQUE INDEX signals_one_active_per_chat_symbol_unique
    ON signals (chat_id, symbol)
    WHERE status = 'active';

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

CREATE TABLE signal_executions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    signal_id UUID NOT NULL REFERENCES signals(id) ON DELETE CASCADE,
    account_id UUID NOT NULL REFERENCES metatrader_accounts(id) ON DELETE CASCADE,
    strategy_id UUID NULL REFERENCES symbol_strategies(id) ON DELETE SET NULL,

    symbol VARCHAR(50) NOT NULL,
    broker_symbol VARCHAR(50) NOT NULL,
    direction VARCHAR(10) NOT NULL,
    entry_mode VARCHAR(20) NOT NULL,
    order_type VARCHAR(20) NOT NULL,
    volume NUMERIC(18,4) NOT NULL,

    requested_price NUMERIC(18,5) NULL,
    sl NUMERIC(18,5) NULL,
    tp NUMERIC(18,5) NULL,

    ticket BIGINT NULL,
    position_ticket BIGINT NULL,

    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    close_reason VARCHAR(30) NULL,
    trailing_started BOOLEAN NOT NULL DEFAULT FALSE,
    last_error TEXT NULL,

    request_payload JSONB NULL,
    response_payload JSONB NULL,

    open_price NUMERIC(18,5) NULL,
    close_price NUMERIC(18,5) NULL,
    profit NUMERIC(18,5) NULL,
    net_profit NUMERIC(18,5) NULL,
    running_profit NUMERIC(18,5) NULL,
    opened_at TIMESTAMPTZ NULL,
    closed_at TIMESTAMPTZ NULL,
    profit_synced_at TIMESTAMPTZ NULL,
    profit_sync_attempts INTEGER NOT NULL DEFAULT 0,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT signal_executions_signal_account_unique
        UNIQUE (signal_id, account_id),

    CONSTRAINT signal_executions_status_check
        CHECK (status IN ('pending', 'open', 'closed', 'cancelled', 'failed'))
);

CREATE INDEX signal_executions_account_symbol_status_idx
    ON signal_executions (account_id, symbol, status);

CREATE INDEX signal_executions_signal_id_idx
    ON signal_executions (signal_id);

CREATE INDEX signal_executions_account_created_idx
    ON signal_executions (account_id, created_at DESC);

CREATE INDEX signal_executions_syncable_idx
    ON signal_executions (created_at)
    WHERE status IN ('pending', 'open');

CREATE INDEX signal_executions_closed_missing_profit_idx
    ON signal_executions (updated_at)
    WHERE status = 'closed' AND profit_synced_at IS NULL;

CREATE TABLE orchestrator_deployments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    mt5_account_id UUID NULL REFERENCES metatrader_accounts(id) ON DELETE SET NULL,
    vps_id TEXT NOT NULL,
    job_id TEXT,
    install_dir TEXT NOT NULL DEFAULT '',
    bridge_port INTEGER NOT NULL CHECK (bridge_port BETWEEN 1 AND 65535),
    status TEXT NOT NULL DEFAULT 'queued',

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX orchestrator_deployments_vps_idx
    ON orchestrator_deployments (vps_id, bridge_port);

CREATE INDEX orchestrator_deployments_job_idx
    ON orchestrator_deployments (job_id)
    WHERE job_id IS NOT NULL AND job_id <> '';

CREATE UNIQUE INDEX orchestrator_deployments_active_port_uq
    ON orchestrator_deployments (vps_id, bridge_port)
    WHERE status NOT IN ('failed', 'cancelled');

CREATE TABLE payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    mt5_account_id UUID NOT NULL REFERENCES metatrader_accounts(id) ON DELETE CASCADE,

    months INTEGER NOT NULL CHECK (months > 0),
    amount NUMERIC(14,2) NOT NULL DEFAULT 0,

    proof_data BYTEA NULL,
    proof_mime VARCHAR(100) NULL,

    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'approved', 'rejected')),

    admin_note TEXT NULL,
    reviewed_by UUID NULL REFERENCES users(id) ON DELETE SET NULL,
    reviewed_at TIMESTAMPTZ NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX payments_user_created_idx
    ON payments (user_id, created_at DESC);

CREATE INDEX payments_status_created_idx
    ON payments (status, created_at DESC);

CREATE INDEX payments_account_idx
    ON payments (mt5_account_id);

CREATE TABLE audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    actor_type VARCHAR(30) NOT NULL DEFAULT 'system',
    actor_id VARCHAR(160) NOT NULL DEFAULT '',
    action VARCHAR(200) NOT NULL,
    entity_type VARCHAR(100) NOT NULL DEFAULT '',
    entity_id VARCHAR(160) NOT NULL DEFAULT '',
    metadata JSONB NULL,
    ip VARCHAR(64) NOT NULL DEFAULT '',

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX audit_logs_created_at_idx
    ON audit_logs (created_at DESC);

CREATE INDEX audit_logs_actor_type_idx
    ON audit_logs (actor_type, created_at DESC);

CREATE INDEX audit_logs_action_idx
    ON audit_logs (LOWER(action));
