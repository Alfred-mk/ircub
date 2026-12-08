BEGIN;

ALTER TABLE tariff_tier
DROP CONSTRAINT IF EXISTS tariff_tier_no_overlap;

ALTER TABLE tariff_plan
DROP CONSTRAINT IF EXISTS tariff_plan_no_overlap;

COMMIT;