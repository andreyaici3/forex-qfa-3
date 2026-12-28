ALTER TABLE metatrader_accounts
    ADD COLUMN currency VARCHAR(10) NOT NULL DEFAULT 'USD';

ALTER TABLE metatrader_accounts
    ADD CONSTRAINT metatrader_account_currency_check
        CHECK (currency IN ('USD', 'IDR', 'USC'));
