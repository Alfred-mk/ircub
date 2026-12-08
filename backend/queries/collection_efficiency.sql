WITH assessment_payments AS (
    SELECT
        assessment_id,
        base_currency,
        SUM(base_amount) AS amount_collected
    FROM payment
    WHERE status = 'SUCCESS'
      AND paid_at < $3::TIMESTAMPTZ
      AND base_currency = $4::VARCHAR
    GROUP BY
        assessment_id,
        base_currency
),

water_billing AS (
    SELECT
        a.tariff_class_snapshot AS tariff_class,
        a.billing_month,

        SUM(a.amount_due) AS total_billed,

        SUM(
            LEAST(
                a.amount_due,
                COALESCE(ap.amount_collected, 0)
            )
        ) AS total_collected

    FROM assessment a

    JOIN revenue_type rt
        ON rt.revenue_code = a.revenue_code

    LEFT JOIN assessment_payments ap
        ON ap.assessment_id = a.assessment_id
        AND ap.base_currency = a.currency

    WHERE rt.category = 'WATER'
      AND a.status <> 'CANCELLED'
      AND a.water_account_no IS NOT NULL
      AND a.billing_month >= $1::DATE
      AND a.billing_month < $2::DATE
      AND a.currency = $4::VARCHAR
      AND a.created_at < $3::TIMESTAMPTZ

    GROUP BY
        a.tariff_class_snapshot,
        a.billing_month
)

SELECT
    tariff_class,
    billing_month,
    total_billed,
    total_collected,

    ROUND(
        total_collected * 100.0
        / NULLIF(total_billed, 0),
        2
    ) AS collection_efficiency

FROM water_billing

ORDER BY
    billing_month,
    tariff_class;