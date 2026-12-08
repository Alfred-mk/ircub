BEGIN;

ALTER TABLE payment
ADD CONSTRAINT uq_payment_external_ref
UNIQUE (external_ref);

COMMIT;