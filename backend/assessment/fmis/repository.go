package fmis

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

type Repository struct {
	DB *pgxpool.Pool
}

func (r *Repository) DailyCollections(
	ctx context.Context,
	start time.Time,
	end time.Time,
	currency string,
) ([]Collection, error) {

	rows, err := r.DB.Query(ctx, `
		SELECT
			p.revenue_code,
			rt.gl_code,
			SUM(p.base_amount)::TEXT
		FROM payment p
		JOIN revenue_type rt
			ON rt.revenue_code = p.revenue_code
		WHERE p.status = 'SUCCESS'
		  AND p.paid_at >= $1
		  AND p.paid_at < $2
		  AND p.base_currency = $3
		GROUP BY p.revenue_code, rt.gl_code
		ORDER BY p.revenue_code
	`, start, end, currency)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	collections := make([]Collection, 0)

	for rows.Next() {

		var collection Collection
		var amount string

		err := rows.Scan(
			&collection.RevenueCode,
			&collection.GLCode,
			&amount,
		)

		if err != nil {
			return nil, err
		}

		collection.Amount, err =
			decimal.NewFromString(amount)

		if err != nil {
			return nil, err
		}

		collections = append(
			collections,
			collection,
		)
	}

	return collections, rows.Err()
}

func (r *Repository) SavePostingResult(
	ctx context.Context,
	journal Journal,
	result PostingResult,
) error {

	payload, err := json.Marshal(journal)
	if err != nil {
		return err
	}

	_, err = r.DB.Exec(ctx, `
		INSERT INTO fmis_posting (
			batch_id,
			posting_date,
			currency,
			journal,
			status,
			fmis_reference,
			attempts,
			last_error
		)
		VALUES (
			$1, $2::DATE, $3, $4::JSONB,
			$5, NULLIF($6, ''), $7, NULLIF($8, '')
		)
		ON CONFLICT (batch_id)
		DO UPDATE SET
			status = EXCLUDED.status,
			fmis_reference = EXCLUDED.fmis_reference,
			attempts = EXCLUDED.attempts,
			last_error = EXCLUDED.last_error,
			updated_at = NOW()
		WHERE fmis_posting.status <> 'POSTED'
	`,
		journal.BatchID,
		journal.PostingDate,
		journal.Currency,
		payload,
		result.Status,
		result.FMISReference,
		result.Attempts,
		result.Error,
	)

	return err
}
