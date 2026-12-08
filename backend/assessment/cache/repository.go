package cache

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

type Repository struct {
	DB *pgxpool.Pool
}

func (r *Repository) RevenueSummary(
	ctx context.Context,
	start time.Time,
	end time.Time,
	currency string,
) ([]RevenueSummary, error) {

	rows, err := r.DB.Query(ctx, `
		SELECT
			rt.revenue_code,
			rt.name,
			COALESCE(SUM(p.base_amount), 0)::TEXT,
			COUNT(p.payment_id)
		FROM revenue_type rt
		LEFT JOIN payment p
			ON p.revenue_code = rt.revenue_code
			AND p.status = 'SUCCESS'
			AND p.paid_at >= $1
			AND p.paid_at < $2
			AND p.base_currency = $3
		GROUP BY rt.revenue_code, rt.name
		ORDER BY rt.revenue_code
	`, start, end, currency)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	results := make([]RevenueSummary, 0)

	for rows.Next() {

		var item RevenueSummary
		var amount string

		err := rows.Scan(
			&item.RevenueCode,
			&item.RevenueName,
			&amount,
			&item.TransactionCount,
		)

		if err != nil {
			return nil, err
		}

		item.TotalCollected, err =
			decimal.NewFromString(amount)

		if err != nil {
			return nil, err
		}

		results = append(results, item)
	}

	return results, rows.Err()
}
