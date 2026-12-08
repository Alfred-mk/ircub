BEGIN;

ALTER TABLE assessment
ADD CONSTRAINT uq_assessment_currency
UNIQUE (assessment_id, currency);

ALTER TABLE payment
ADD CONSTRAINT fk_payment_assessment_currency
FOREIGN KEY (assessment_id, base_currency)
REFERENCES assessment(assessment_id, currency);

ALTER TABLE payment
ADD CONSTRAINT chk_payment_provider
CHECK (LENGTH(TRIM(provider)) > 0);

ALTER TABLE payment_rejection
ADD COLUMN assessment_id UUID;

ALTER TABLE payment_rejection
ADD COLUMN channel VARCHAR(20);

CREATE INDEX idx_payment_rejection_reference
ON payment_rejection(provider, external_ref);

COMMIT;