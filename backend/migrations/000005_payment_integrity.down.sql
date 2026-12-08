BEGIN;

DROP INDEX IF EXISTS idx_payment_rejection_reference;

ALTER TABLE payment_rejection
DROP COLUMN IF EXISTS channel;

ALTER TABLE payment_rejection
DROP COLUMN IF EXISTS assessment_id;

ALTER TABLE payment
DROP CONSTRAINT IF EXISTS chk_payment_provider;

ALTER TABLE payment
DROP CONSTRAINT IF EXISTS fk_payment_assessment_currency;

ALTER TABLE assessment
DROP CONSTRAINT IF EXISTS uq_assessment_currency;

COMMIT;