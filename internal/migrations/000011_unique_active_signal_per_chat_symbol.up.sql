CREATE UNIQUE INDEX signals_one_active_per_chat_symbol_unique
    ON signals (chat_id, symbol)
    WHERE status = 'active';
