BEGIN;

ALTER TABLE payment
DROP CONSTRAINT IF EXISTS uq_payment_external_ref;

COMMIT;