package concurrency

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

type Payment struct {
	PayerID      string          `json:"payer_id"`
	AssessmentID string          `json:"assessment_id"`
	RevenueCode  string          `json:"revenue_code"`
	Amount       decimal.Decimal `json:"amount"`
	Currency     string          `json:"currency"`
	Channel      string          `json:"channel"`
	ExternalRef  string          `json:"external_ref"`
}

type Result struct {
	ExternalRef string `json:"external_ref"`
	Status      string `json:"status"`
	Reason      string `json:"reason,omitempty"`
}

type Processor struct {
	DB     *pgxpool.Pool
	Logger *slog.Logger
}

func (p *Processor) Process(
	ctx context.Context,
	payment Payment,
) Result {

	reject := func(reason string) Result {

		_, err := p.DB.Exec(ctx, `
		INSERT INTO payment_rejection (
			external_ref,
			provider,
			rejection_code,
			rejection_reason
		)
		VALUES ($1, $2, $3, $4)
	`,
			payment.ExternalRef,
			payment.Channel,
			"VALIDATION_FAILED",
			reason,
		)

		if err != nil {
			p.Logger.Error(
				"failed to persist rejection",
				"error", err,
			)

			return Result{
				ExternalRef: payment.ExternalRef,
				Status:      "FAILED",
				Reason:      "Could not persist rejection",
			}
		}

		p.Logger.Warn(
			"payment rejected",
			"external_ref", payment.ExternalRef,
			"reason", reason,
		)

		return Result{
			ExternalRef: payment.ExternalRef,
			Status:      "REJECTED",
			Reason:      reason,
		}
	}

	fail := func(err error) Result {
		p.Logger.Error(
			"payment processing failed",
			"external_ref", payment.ExternalRef,
			"error", err,
		)

		return Result{
			ExternalRef: payment.ExternalRef,
			Status:      "FAILED",
			Reason:      "Database or processing error",
		}
	}

	// Validate the payment amount.
	if !payment.Amount.IsPositive() {
		return reject("Amount must be greater than zero")
	}

	if !payment.Amount.Equal(payment.Amount.Round(2)) {
		return reject("Amount must have at most two decimal places")
	}

	if strings.TrimSpace(payment.ExternalRef) == "" {
		return reject("External reference is required")
	}

	tx, err := p.DB.Begin(ctx)
	if err != nil {
		return fail(err)
	}

	defer tx.Rollback(context.Background())

	// Validate payer existence.
	var exists bool

	err = tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM payer
			WHERE payer_id::TEXT = $1
		)
	`, payment.PayerID).Scan(&exists)

	if err != nil {
		return fail(err)
	}

	if !exists {
		return reject("Payer does not exist")
	}

	// Validate revenue type.
	var active bool

	err = tx.QueryRow(ctx, `
		SELECT is_active
		FROM revenue_type
		WHERE revenue_code = $1
		FOR SHARE
	`, payment.RevenueCode).Scan(&active)

	if errors.Is(err, pgx.ErrNoRows) {
		return reject("Invalid revenue code")
	}

	if err != nil {
		return fail(err)
	}

	if !active {
		return reject("Revenue type is inactive")
	}

	// Validate assessment ownership.
	err = tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM assessment
			WHERE assessment_id::TEXT = $1
			  AND payer_id::TEXT = $2
			  AND revenue_code = $3
		)
	`,
		payment.AssessmentID,
		payment.PayerID,
		payment.RevenueCode,
	).Scan(&exists)

	if err != nil {
		return fail(err)
	}

	if !exists {
		return reject("Invalid assessment or payer mismatch")
	}

	// Insert atomically. PostgreSQL prevents duplicates.
	tag, err := tx.Exec(ctx, `
    INSERT INTO payment (
        payer_id,
        assessment_id,
        revenue_code,
        amount,
        currency,
        channel,
        provider,
        external_ref,
        exchange_rate,
        base_currency,
        status,
        paid_at,
        fmis_status
    )
    VALUES (
        $1, $2, $3, $4, $5, $6,
        $7, $8, 1, $5, 'SUCCESS',
        NOW(), 'PENDING'
    )
    ON CONFLICT (external_ref) DO NOTHING
`,
		payment.PayerID,
		payment.AssessmentID,
		payment.RevenueCode,
		payment.Amount.String(),
		payment.Currency,
		payment.Channel,
		"MANUAL_CAPTURE",
		payment.ExternalRef,
	)

	if err != nil {
		return fail(err)
	}

	if tag.RowsAffected() == 0 {
		return reject("Duplicate external reference")
	}

	if err := tx.Commit(ctx); err != nil {
		return fail(err)
	}

	return Result{
		ExternalRef: payment.ExternalRef,
		Status:      "ACCEPTED",
	}
}

func (p *Processor) ProcessBatch(
	ctx context.Context,
	payments []Payment,
	workers int,
) ([]Result, error) {

	if workers < 1 {
		return nil, fmt.Errorf("workers must be greater than zero")
	}

	type Job struct {
		Index   int
		Payment Payment
	}

	jobs := make(chan Job, workers)
	results := make([]Result, len(payments))

	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for job := range jobs {
				results[job.Index] = p.Process(
					ctx,
					job.Payment,
				)
			}
		}()
	}

	for i, payment := range payments {
		select {
		case jobs <- Job{
			Index:   i,
			Payment: payment,
		}:

		case <-ctx.Done():
			close(jobs)
			wg.Wait()

			for j := i; j < len(payments); j++ {
				results[j] = Result{
					ExternalRef: payments[j].ExternalRef,
					Status:      "FAILED",
					Reason:      "Processing cancelled",
				}
			}

			return results, ctx.Err()
		}
	}

	close(jobs)
	wg.Wait()

	return results, nil
}
