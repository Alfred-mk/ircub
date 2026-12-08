WITH assessment_payments AS (
    SELECT
        assessment_id,
        base_currency,
        SUM(base_amount) AS amount_paid
    FROM payment
    WHERE status = 'SUCCESS'
      AND paid_at < $2::TIMESTAMPTZ
      AND base_currency = $3::VARCHAR
    GROUP BY
        assessment_id,
        base_currency
),

overdue_assessments AS (
    SELECT
        a.water_account_no,
        a.assessment_id,
        a.due_date,

        GREATEST(
            a.amount_due
            + a.penalty_amount
            - COALESCE(ap.amount_paid, 0),
            0
        ) AS outstanding_amount

    FROM assessment a

    LEFT JOIN assessment_payments ap
        ON ap.assessment_id = a.assessment_id
        AND ap.base_currency = a.currency

    WHERE a.water_account_no IS NOT NULL
      AND a.status IN ('OPEN', 'PART_PAID')
      AND a.due_date < $1::DATE - 90
      AND a.currency = $3::VARCHAR
      AND a.created_at < $2::TIMESTAMPTZ
)

SELECT
    wa.account_no,
    wa.meter_no,
    wa.tariff_class,
    p.full_name AS payer_name,

    COUNT(oa.assessment_id) AS overdue_bills,

    SUM(oa.outstanding_amount) AS total_arrears,

    MIN(oa.due_date) AS oldest_due_date,

    $1::DATE - MIN(oa.due_date) AS days_overdue

FROM overdue_assessments oa

JOIN water_account wa
    ON wa.account_no = oa.water_account_no

JOIN payer p
    ON p.payer_id = wa.payer_id

WHERE oa.outstanding_amount > 0

GROUP BY
    wa.account_no,
    wa.meter_no,
    wa.tariff_class,
    p.full_name

ORDER BY
    total_arrears DESC,
    wa.account_no

LIMIT 10;