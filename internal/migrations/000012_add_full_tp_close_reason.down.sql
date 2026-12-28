UPDATE signals
SET close_reason = NULL
WHERE close_reason = 'full_tp';

ALTER TABLE signals
    DROP CONSTRAINT signals_close_reason_check;

ALTER TABLE signals
    ADD CONSTRAINT signals_close_reason_check
    CHECK (close_reason IS NULL OR close_reason IN ('opposite'));
