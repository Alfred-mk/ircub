package payments

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

func integrationDB(t *testing.T) *pgxpool.Pool {

	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")

	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not configured")
	}

	parsed, err := url.Parse(dsn)

	if err != nil ||
		!strings.HasSuffix(parsed.Path, "_test") {

		t.Fatal("integration tests require a dedicated test database")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	db, err := pgxpool.New(ctx, dsn)

	if err != nil {
		t.Fatal(err)
	}

	if err := db.Ping(ctx); err != nil {
		db.Close()
		t.Fatal(err)
	}

	t.Cleanup(db.Close)

	return db
}

func createTestAssessment(
	t *testing.T,
	db *pgxpool.Pool,
	amount string,
) PaymentInput {

	t.Helper()

	ctx := context.Background()

	payerID := uuid.NewString()
	assessmentID := uuid.NewString()

	revenueCode := "TEST_" + uuid.NewString()[:8]

	_, err := db.Exec(ctx, `
		INSERT INTO payer (
			payer_id, payer_type, full_name, tin
		)
		VALUES ($1, 'INDIVIDUAL', 'Integration Test Payer', $2)
	`, payerID, "TIN-"+payerID)

	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(ctx, `
		INSERT INTO revenue_type (
			revenue_code, name, category, gl_code
		)
		VALUES ($1, 'Test Revenue', 'TAX', 'TEST-GL')
	`, revenueCode)

	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(ctx, `
		INSERT INTO assessment (
			assessment_id,
			payer_id,
			revenue_code,
			control_number,
			amount_due,
			due_date
		)
		VALUES (
			$1, $2, $3, $4, $5::NUMERIC,
			CURRENT_DATE + 30
		)
	`,
		assessmentID,
		payerID,
		revenueCode,
		"CTRL-"+assessmentID,
		amount,
	)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {

		ctx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		queries := []struct {
			sql string
			arg string
		}{
			{
				"DELETE FROM payment_rejection WHERE provider = $1",
				"TEST_" + assessmentID,
			},
			{
				"DELETE FROM payment WHERE assessment_id = $1",
				assessmentID,
			},
			{
				"DELETE FROM penalty_history WHERE assessment_id = $1",
				assessmentID,
			},
			{
				"DELETE FROM assessment WHERE assessment_id = $1",
				assessmentID,
			},
			{
				"DELETE FROM revenue_type WHERE revenue_code = $1",
				revenueCode,
			},
			{
				"DELETE FROM payer WHERE payer_id = $1",
				payerID,
			},
		}

		for _, query := range queries {
			if _, err := db.Exec(
				ctx, query.sql, query.arg,
			); err != nil {
				t.Errorf("test cleanup: %v", err)
			}
		}
	})

	return PaymentInput{
		PayerID:      payerID,
		AssessmentID: assessmentID,
		RevenueCode:  revenueCode,
		Amount:       decimal.NewFromInt(100),
		Currency:     "USD",
		Channel:      Bank,
		Provider:     "TEST_" + assessmentID,
		ExternalRef:  uuid.NewString(),
		PaidAt:       time.Now().UTC(),
	}
}

func TestIntegrationConcurrentDuplicates(t *testing.T) {

	db := integrationDB(t)

	input := createTestAssessment(t, db, "10000")

	service := testService(
		t,
		NewPostgresRepository(db),
		10,
		10,
	)

	inputs := make([]PaymentInput, 100)

	for i := range inputs {
		inputs[i] = input
	}

	result := service.ProcessBatch(
		context.Background(),
		inputs,
	)

	if result.Accepted != 1 ||
		result.Duplicates != 99 {

		t.Fatalf("unexpected result: %+v", result)
	}

	var count int

	err := db.QueryRow(
		context.Background(),
		`
			SELECT COUNT(*)
			FROM payment
			WHERE assessment_id = $1
		`,
		input.AssessmentID,
	).Scan(&count)

	if err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatalf("expected one persisted payment, got %d", count)
	}
}

func TestIntegrationConcurrentOverpayment(t *testing.T) {

	db := integrationDB(t)

	input := createTestAssessment(t, db, "1000")

	service := testService(
		t,
		NewPostgresRepository(db),
		5,
		10,
	)

	first := input
	first.Amount = decimal.NewFromInt(700)
	first.ExternalRef = "PAYMENT-A"

	second := input
	second.Amount = decimal.NewFromInt(700)
	second.ExternalRef = "PAYMENT-B"

	result := service.ProcessBatch(
		context.Background(),
		[]PaymentInput{first, second},
	)

	if result.Accepted != 1 ||
		result.Rejected != 1 {

		t.Fatalf("unexpected result: %+v", result)
	}

	var total string

	err := db.QueryRow(
		context.Background(),
		`
			SELECT COALESCE(SUM(base_amount), 0)::TEXT
			FROM payment
			WHERE assessment_id = $1
			  AND status = 'SUCCESS'
		`,
		input.AssessmentID,
	).Scan(&total)

	if err != nil {
		t.Fatal(err)
	}

	if !decimal.RequireFromString(total).Equal(
		decimal.NewFromInt(700),
	) {
		t.Fatalf("expected total collections of 700, got %s", total)
	}
}

func TestIntegrationConcurrentPartialPayments(t *testing.T) {

	db := integrationDB(t)

	input := createTestAssessment(t, db, "1000")

	service := testService(
		t,
		NewPostgresRepository(db),
		10,
		10,
	)

	inputs := make([]PaymentInput, 10)

	for i := range inputs {

		payment := input

		payment.Amount = decimal.NewFromInt(100)

		payment.ExternalRef = fmt.Sprintf(
			"PARTIAL-%d", i,
		)

		inputs[i] = payment
	}

	result := service.ProcessBatch(
		context.Background(),
		inputs,
	)

	if result.Accepted != 10 {
		t.Fatalf("unexpected result: %+v", result)
	}

	var status string

	err := db.QueryRow(
		context.Background(),
		`
			SELECT status
			FROM assessment
			WHERE assessment_id = $1
		`,
		input.AssessmentID,
	).Scan(&status)

	if err != nil {
		t.Fatal(err)
	}

	if status != "PAID" {
		t.Fatalf("expected PAID, got %s", status)
	}

	var total string

	err = db.QueryRow(
		context.Background(),
		`
			SELECT SUM(base_amount)::TEXT
			FROM payment
			WHERE assessment_id = $1
			  AND status = 'SUCCESS'
		`,
		input.AssessmentID,
	).Scan(&total)

	if err != nil {
		t.Fatal(err)
	}

	if !decimal.RequireFromString(total).Equal(
		decimal.NewFromInt(1000),
	) {
		t.Fatalf("expected total 1000, got %s", total)
	}
}

func TestIntegrationReferenceConflict(t *testing.T) {

	db := integrationDB(t)

	input := createTestAssessment(t, db, "1000")

	service := testService(
		t,
		NewPostgresRepository(db),
		5,
		10,
	)

	first := service.Process(
		context.Background(),
		input,
	)

	if first.Status != Accepted {
		t.Fatalf("expected accepted: %+v", first)
	}

	input.Amount = decimal.NewFromInt(200)

	second := service.Process(
		context.Background(),
		input,
	)

	if second.Status != Rejected ||
		second.Code != "REFERENCE_CONFLICT" {

		t.Fatalf("expected reference conflict: %+v", second)
	}
}
