package payments

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

type Repository interface {
	Process(
		ctx context.Context,
		input NormalizedPayment,
	) (PaymentResult, error)

	RecordRejection(
		ctx context.Context,
		rejection Rejection,
	) error
}

type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewPostgresRepository(
	db *pgxpool.Pool,
) *PostgresRepository {
	return &PostgresRepository{db: db}
}

type assessmentRecord struct {
	PayerID       string
	RevenueCode   string
	Currency      string
	Status        string
	AmountDue     decimal.Decimal
	Penalty       decimal.Decimal
	PayerActive   bool
	RevenueActive bool
}

func (r *PostgresRepository) Process(
	ctx context.Context,
	input NormalizedPayment,
) (PaymentResult, error) {

	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: pgx.ReadCommitted,
	})

	if err != nil {
		return PaymentResult{}, fmt.Errorf(
			"begin payment transaction: %w", err,
		)
	}

	defer tx.Rollback(context.Background())

	// Check existing references before validating current
	// assessment state. A successful payment remains
	// idempotent even if the assessment is now fully paid.
	existing, found, err := findExistingPayment(
		ctx, tx, input,
	)

	if err != nil {
		return PaymentResult{}, err
	}

	if found {
		return existing, nil
	}

	assessment, err := lockAssessment(
		ctx, tx, input.AssessmentID,
	)

	if err != nil {
		return PaymentResult{}, err
	}

	// A concurrent transaction may have inserted the
	// payment while this transaction waited for the lock.
	existing, found, err = findExistingPayment(
		ctx, tx, input,
	)

	if err != nil {
		return PaymentResult{}, err
	}

	if found {
		return existing, nil
	}

	if err := validateAssessment(assessment, input); err != nil {
		return PaymentResult{}, err
	}

	paid, err := getTotalPaid(
		ctx, tx, input.AssessmentID,
	)

	if err != nil {
		return PaymentResult{}, err
	}

	totalDue := assessment.AmountDue.Add(
		assessment.Penalty,
	)

	outstanding := totalDue.Sub(paid)

	if outstanding.IsNegative() {
		return PaymentResult{}, fmt.Errorf(
			"assessment balance invariant violated",
		)
	}

	if outstanding.IsZero() {
		return PaymentResult{}, businessError(
			"ASSESSMENT_PAID",
			"Assessment has no outstanding balance",
		)
	}

	if input.BaseAmount.GreaterThan(outstanding) {
		return PaymentResult{}, businessError(
			"OVERPAYMENT",
			"Payment exceeds outstanding assessment balance",
		)
	}

	paymentID, err := insertPayment(ctx, tx, input)

	if errors.Is(err, pgx.ErrNoRows) {
		// A competing transaction using the same provider
		// reference may have committed on another assessment.
		existing, found, lookupErr := findExistingPayment(
			ctx, tx, input,
		)

		if lookupErr != nil {
			return PaymentResult{}, lookupErr
		}

		if found {
			return existing, nil
		}

		return PaymentResult{}, fmt.Errorf(
			"payment reference conflict could not be resolved",
		)
	}

	if err != nil {
		return PaymentResult{}, err
	}

	newBalance := outstanding.Sub(input.BaseAmount)

	newStatus := "PART_PAID"

	if newBalance.IsZero() {
		newStatus = "PAID"
	}

	_, err = tx.Exec(ctx, `
		UPDATE assessment
		SET status = $2,
		    updated_at = NOW()
		WHERE assessment_id = $1
	`, input.AssessmentID, newStatus)

	if err != nil {
		return PaymentResult{}, fmt.Errorf(
			"update assessment status: %w", err,
		)
	}

	if err := tx.Commit(ctx); err != nil {
		return PaymentResult{}, fmt.Errorf(
			"commit payment transaction: %w", err,
		)
	}

	return PaymentResult{
		ExternalRef: input.ExternalRef,
		PaymentID:   paymentID,
		Status:      Accepted,
		BaseAmount:  input.BaseAmount,
	}, nil
}

func lockAssessment(
	ctx context.Context,
	tx pgx.Tx,
	assessmentID string,
) (assessmentRecord, error) {

	var record assessmentRecord
	var amountDue, penalty string

	err := tx.QueryRow(ctx, `
		SELECT
			a.payer_id::TEXT,
			a.revenue_code,
			a.currency,
			a.status,
			a.amount_due::TEXT,
			a.penalty_amount::TEXT,
			p.is_active,
			rt.is_active
		FROM assessment a
		JOIN payer p
			ON p.payer_id = a.payer_id
		JOIN revenue_type rt
			ON rt.revenue_code = a.revenue_code
		WHERE a.assessment_id = $1
		FOR UPDATE OF a
		FOR SHARE OF p, rt
	`, assessmentID).Scan(
		&record.PayerID,
		&record.RevenueCode,
		&record.Currency,
		&record.Status,
		&amountDue,
		&penalty,
		&record.PayerActive,
		&record.RevenueActive,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return record, businessError(
			"ASSESSMENT_NOT_FOUND",
			"Assessment does not exist",
		)
	}

	if err != nil {
		return record, fmt.Errorf(
			"lock assessment: %w", err,
		)
	}

	record.AmountDue, err = decimal.NewFromString(amountDue)
	if err != nil {
		return record, err
	}

	record.Penalty, err = decimal.NewFromString(penalty)
	if err != nil {
		return record, err
	}

	return record, nil
}

func validateAssessment(
	record assessmentRecord,
	input NormalizedPayment,
) error {

	if record.PayerID != input.PayerID {
		return businessError(
			"PAYER_MISMATCH",
			"Assessment does not belong to the supplied payer",
		)
	}

	if !record.PayerActive {
		return businessError(
			"INACTIVE_PAYER",
			"Payer account is inactive",
		)
	}

	if record.RevenueCode != input.RevenueCode {
		return businessError(
			"REVENUE_MISMATCH",
			"Revenue type does not match assessment",
		)
	}

	if !record.RevenueActive {
		return businessError(
			"INACTIVE_REVENUE_TYPE",
			"Revenue type is inactive",
		)
	}

	if record.Status == "CANCELLED" {
		return businessError(
			"ASSESSMENT_CANCELLED",
			"Assessment has been cancelled",
		)
	}

	if record.Status == "PAID" {
		return businessError(
			"ASSESSMENT_PAID",
			"Assessment has already been paid",
		)
	}

	if record.Currency != input.BaseCurrency {
		return businessError(
			"CURRENCY_MISMATCH",
			"Payment settlement currency does not match assessment",
		)
	}

	return nil
}

func getTotalPaid(
	ctx context.Context,
	tx pgx.Tx,
	assessmentID string,
) (decimal.Decimal, error) {

	var total string

	err := tx.QueryRow(ctx, `
		SELECT COALESCE(SUM(base_amount), 0)::TEXT
		FROM payment
		WHERE assessment_id = $1
		  AND status = 'SUCCESS'
	`, assessmentID).Scan(&total)

	if err != nil {
		return decimal.Zero, fmt.Errorf(
			"calculate successful collections: %w", err,
		)
	}

	return decimal.NewFromString(total)
}

func insertPayment(
	ctx context.Context,
	tx pgx.Tx,
	input NormalizedPayment,
) (string, error) {

	var paymentID string

	err := tx.QueryRow(ctx, `
		INSERT INTO payment (
			payer_id,
			assessment_id,
			revenue_code,
			amount,
			currency,
			exchange_rate,
			base_currency,
			channel,
			provider,
			external_ref,
			status,
			fmis_status,
			paid_at
		)
		VALUES (
			$1, $2, $3, $4::NUMERIC, $5,
			$6::NUMERIC, $7, $8, $9, $10,
			'SUCCESS', 'PENDING', $11
		)
		ON CONFLICT (provider, external_ref)
		DO NOTHING
		RETURNING payment_id::TEXT
	`,
		input.PayerID,
		input.AssessmentID,
		input.RevenueCode,
		input.Amount.String(),
		input.Currency,
		input.ExchangeRate.String(),
		input.BaseCurrency,
		string(input.Channel),
		input.Provider,
		input.ExternalRef,
		input.PaidAt,
	).Scan(&paymentID)

	return paymentID, err
}

func findExistingPayment(
	ctx context.Context,
	tx pgx.Tx,
	input NormalizedPayment,
) (PaymentResult, bool, error) {

	var (
		id           string
		payerID      string
		assessmentID string
		revenueCode  string
		amount       string
		currency     string
		channel      string
		baseAmount   string
		status       string
		samePaidAt   bool
	)

	err := tx.QueryRow(ctx, `
		SELECT
			payment_id::TEXT,
			payer_id::TEXT,
			assessment_id::TEXT,
			revenue_code,
			amount::TEXT,
			currency,
			channel,
			base_amount::TEXT,
			status,
			paid_at = $3::TIMESTAMPTZ
		FROM payment
		WHERE provider = $1
		  AND external_ref = $2
	`,
		input.Provider,
		input.ExternalRef,
		input.PaidAt,
	).Scan(
		&id,
		&payerID,
		&assessmentID,
		&revenueCode,
		&amount,
		&currency,
		&channel,
		&baseAmount,
		&status,
		&samePaidAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return PaymentResult{}, false, nil
	}

	if err != nil {
		return PaymentResult{}, false, fmt.Errorf(
			"lookup existing payment: %w", err,
		)
	}

	originalAmount, err := decimal.NewFromString(amount)
	if err != nil {
		return PaymentResult{}, false, err
	}

	if payerID != input.PayerID ||
		assessmentID != input.AssessmentID ||
		revenueCode != input.RevenueCode ||
		!originalAmount.Equal(input.Amount) ||
		currency != input.Currency ||
		channel != string(input.Channel) ||
		!samePaidAt {

		return PaymentResult{}, true, businessError(
			"REFERENCE_CONFLICT",
			"Payment reference belongs to a different transaction",
		)
	}

	if status != "SUCCESS" {
		return PaymentResult{}, true, businessError(
			"REFERENCE_ALREADY_USED",
			"Payment reference exists in a non-successful state",
		)
	}

	settledAmount, err := decimal.NewFromString(baseAmount)
	if err != nil {
		return PaymentResult{}, false, err
	}

	return PaymentResult{
		PaymentID:   id,
		ExternalRef: input.ExternalRef,
		Status:      Duplicate,
		BaseAmount:  settledAmount,
		Message:     "Payment has already been processed",
	}, true, nil
}

func (r *PostgresRepository) RecordRejection(
	ctx context.Context,
	rejection Rejection,
) error {

	_, err := r.db.Exec(ctx, `
		INSERT INTO payment_rejection (
			external_ref,
			provider,
			rejection_code,
			rejection_reason
		)
		VALUES (
			LEFT($1, 150),
			LEFT($2, 50),
			$3,
			$4
		)
	`,
		rejection.ExternalRef,
		rejection.Provider,
		rejection.Code,
		rejection.Reason,
	)

	if err != nil {
		return fmt.Errorf(
			"persist payment rejection: %w", err,
		)
	}

	return nil
}

var _ Repository = (*PostgresRepository)(nil)
