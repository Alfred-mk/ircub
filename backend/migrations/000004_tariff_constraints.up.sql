BEGIN;

CREATE EXTENSION IF NOT EXISTS btree_gist;

ALTER TABLE tariff_plan
ADD CONSTRAINT tariff_plan_no_overlap
EXCLUDE USING GIST (
    tariff_class WITH =,
    daterange(
        effective_from,
        effective_to,
        '[)'
    ) WITH &&
)
WHERE (is_active);

ALTER TABLE tariff_tier
ADD CONSTRAINT tariff_tier_no_overlap
EXCLUDE USING GIST (
    tariff_plan_id WITH =,
    numrange(
        lower_bound,
        upper_bound,
        '[)'
    ) WITH &&
);

COMMIT;