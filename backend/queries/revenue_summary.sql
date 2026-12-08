WITH params AS (
    SELECT
        $1::DATE AS fy_start,
        ($1::DATE + INTERVAL '1 year')::DATE AS fy_end,
        $2::VARCHAR AS reporting_currency,
        $3::TEXT AS reporting_timezone
),

quarters AS (
    SELECT
        q AS quarter_number,
        (
            p.fy_start
            + (q - 1) * INTERVAL '3 months'
        )::DATE AS quarter_start,
        (
            p.fy_start
            + q * INTERVAL '3 months'
        )::DATE AS quarter_end
    FROM params p
    CROSS JOIN generate_series(1, 4) AS q
),

quarterly_collections AS (
    SELECT
        pay.revenue_code,
        q.quarter_number,
        SUM(pay.base_amount) AS total_collected
    FROM payment pay
    CROSS JOIN params p
    JOIN quarters q
        ON pay.paid_at >= (
            q.quarter_start::TIMESTAMP
            AT TIME ZONE p.reporting_timezone
        )
        AND pay.paid_at < (
            q.quarter_end::TIMESTAMP
            AT TIME ZONE p.reporting_timezone
        )
    WHERE pay.status = 'SUCCESS'
      AND pay.base_currency = p.reporting_currency
      AND pay.paid_at >= (
          p.fy_start::TIMESTAMP
          AT TIME ZONE p.reporting_timezone
      )
      AND pay.paid_at < (
          p.fy_end::TIMESTAMP
          AT TIME ZONE p.reporting_timezone
      )
    GROUP BY
        pay.revenue_code,
        q.quarter_number
),

revenue_quarters AS (
    SELECT
        rt.revenue_code,
        rt.name AS revenue_name,
        rt.category,
        q.quarter_number,
        q.quarter_start,
        COALESCE(qc.total_collected, 0) AS total_collected
    FROM revenue_type rt
    CROSS JOIN quarters q
    LEFT JOIN quarterly_collections qc
        ON qc.revenue_code = rt.revenue_code
        AND qc.quarter_number = q.quarter_number
)

SELECT
    revenue_code,
    revenue_name,
    category,
    quarter_number,
    quarter_start,
    total_collected,

    SUM(total_collected) OVER (
        PARTITION BY revenue_code
        ORDER BY quarter_number
        ROWS BETWEEN UNBOUNDED PRECEDING
        AND CURRENT ROW
    ) AS running_total,

    COALESCE(
        ROUND(
            total_collected * 100.0
            / NULLIF(
                SUM(total_collected) OVER (
                    PARTITION BY quarter_number
                ),
                0
            ),
            2
        ),
        0
    ) AS percentage_share

FROM revenue_quarters

ORDER BY
    quarter_number,
    revenue_code;