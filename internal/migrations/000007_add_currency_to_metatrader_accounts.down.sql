ALTER TABLE metatrader_accounts
    DROP CONSTRAINT IF EXISTS metatrader_account_currency_check;

ALTER TABLE metatrader_accounts
    DROP COLUMN IF EXISTS currency;
