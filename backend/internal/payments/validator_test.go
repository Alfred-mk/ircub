package payments

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func validInput() PaymentInput {

	return PaymentInput{
		PayerID: "00000000-0000-4000-8000-000000000001",

		AssessmentID: "20000000-0000-4000-8000-000000000003",

		RevenueCode: "WATER",
		Amount:      decimal.NewFromInt(100),
		Currency:    "USD",
		Channel:     Bank,
		Provider:    "MOCK_BANK",
		ExternalRef: "TEST-PAYMENT-001",
		PaidAt:      time.Now().UTC(),
	}
}

func TestValidateInput(t *testing.T) {

	tests := []struct {
		name   string
		mutate func(*PaymentInput)
		code   string
	}{
		{
			name:   "valid payment",
			mutate: func(p *PaymentInput) {},
		},
		{
			name: "zero amount",
			mutate: func(p *PaymentInput) {
				p.Amount = decimal.Zero
			},
			code: "INVALID_AMOUNT",
		},
		{
			name: "negative amount",
			mutate: func(p *PaymentInput) {
				p.Amount = decimal.NewFromInt(-100)
			},
			code: "INVALID_AMOUNT",
		},
		{
			name: "invalid precision",
			mutate: func(p *PaymentInput) {
				p.Amount = decimal.RequireFromString("10.123")
			},
			code: "INVALID_AMOUNT_PRECISION",
		},
		{
			name: "invalid payer",
			mutate: func(p *PaymentInput) {
				p.PayerID = "invalid"
			},
			code: "INVALID_PAYER_ID",
		},
		{
			name: "invalid assessment",
			mutate: func(p *PaymentInput) {
				p.AssessmentID = ""
			},
			code: "INVALID_ASSESSMENT_ID",
		},
		{
			name: "missing reference",
			mutate: func(p *PaymentInput) {
				p.ExternalRef = ""
			},
			code: "INVALID_EXTERNAL_REFERENCE",
		},
		{
			name: "missing revenue",
			mutate: func(p *PaymentInput) {
				p.RevenueCode = ""
			},
			code: "INVALID_REVENUE_CODE",
		},
		{
			name: "invalid channel",
			mutate: func(p *PaymentInput) {
				p.Channel = "CRYPTO"
			},
			code: "INVALID_CHANNEL",
		},
		{
			name: "invalid currency",
			mutate: func(p *PaymentInput) {
				p.Currency = "US"
			},
			code: "INVALID_CURRENCY",
		},
		{
			name: "future payment",
			mutate: func(p *PaymentInput) {
				p.PaidAt = time.Now().Add(time.Hour)
			},
			code: "INVALID_PAYMENT_DATE",
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			input := validInput()

			tt.mutate(&input)

			err := ValidateInput(
				input,
				time.Now(),
			)

			if tt.code == "" {

				if err != nil {
					t.Fatal(err)
				}

				return
			}

			domainErr, ok := AsBusinessError(err)

			if !ok || domainErr.Code != tt.code {
				t.Fatalf(
					"expected %s, got %v",
					tt.code,
					err,
				)
			}
		})
	}
}
