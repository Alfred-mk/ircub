package payments

import (
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

var currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)

var maxAmount = decimal.RequireFromString(
	"9999999999999999.99",
)

func NormalizeInput(input PaymentInput) PaymentInput {
	input.PayerID = strings.TrimSpace(input.PayerID)
	input.AssessmentID = strings.TrimSpace(input.AssessmentID)

	input.RevenueCode = strings.ToUpper(
		strings.TrimSpace(input.RevenueCode),
	)

	input.Currency = strings.ToUpper(
		strings.TrimSpace(input.Currency),
	)

	input.Provider = strings.ToUpper(
		strings.TrimSpace(input.Provider),
	)

	input.ExternalRef = strings.TrimSpace(input.ExternalRef)

	input.Channel = Channel(
		strings.ToUpper(
			strings.TrimSpace(string(input.Channel)),
		),
	)

	input.PaidAt = input.PaidAt.UTC().Truncate(time.Microsecond)

	if id, err := uuid.Parse(input.PayerID); err == nil {
		input.PayerID = id.String()
	}

	if id, err := uuid.Parse(input.AssessmentID); err == nil {
		input.AssessmentID = id.String()
	}

	return input
}

func ValidateInput(input PaymentInput, now time.Time) error {

	if _, err := uuid.Parse(input.PayerID); err != nil {
		return businessError(
			"INVALID_PAYER_ID",
			"A valid payer ID is required",
		)
	}

	if _, err := uuid.Parse(input.AssessmentID); err != nil {
		return businessError(
			"INVALID_ASSESSMENT_ID",
			"A valid assessment ID is required",
		)
	}

	if input.RevenueCode == "" || len(input.RevenueCode) > 30 {
		return businessError(
			"INVALID_REVENUE_CODE",
			"A valid revenue code is required",
		)
	}

	if !input.Amount.IsPositive() {
		return businessError(
			"INVALID_AMOUNT",
			"Payment amount must be greater than zero",
		)
	}

	if input.Amount.GreaterThan(maxAmount) {
		return businessError(
			"AMOUNT_OUT_OF_RANGE",
			"Payment amount exceeds the supported limit",
		)
	}

	if !input.Amount.Equal(input.Amount.Round(2)) {
		return businessError(
			"INVALID_AMOUNT_PRECISION",
			"Payment amount cannot exceed two decimal places",
		)
	}

	if !currencyPattern.MatchString(input.Currency) {
		return businessError(
			"INVALID_CURRENCY",
			"A three-letter currency code is required",
		)
	}

	switch input.Channel {
	case Bank, MobileMoney, Cash:
	default:
		return businessError(
			"INVALID_CHANNEL",
			"Unsupported payment channel",
		)
	}

	if input.Provider == "" || len(input.Provider) > 50 {
		return businessError(
			"INVALID_PROVIDER",
			"A valid payment provider is required",
		)
	}

	if input.ExternalRef == "" || len(input.ExternalRef) > 150 {
		return businessError(
			"INVALID_EXTERNAL_REFERENCE",
			"A valid external payment reference is required",
		)
	}

	if input.PaidAt.IsZero() {
		return businessError(
			"INVALID_PAYMENT_DATE",
			"Payment date is required",
		)
	}

	if input.PaidAt.After(now.Add(5 * time.Minute)) {
		return businessError(
			"INVALID_PAYMENT_DATE",
			"Payment date cannot be in the future",
		)
	}

	return nil
}
