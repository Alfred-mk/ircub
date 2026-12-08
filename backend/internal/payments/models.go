package payments

import (
	"time"

	"github.com/shopspring/decimal"
)

type Channel string

const (
	Bank        Channel = "BANK"
	MobileMoney Channel = "MOBILE_MONEY"
	Cash        Channel = "CASH"
)

type ResultStatus string

const (
	Accepted  ResultStatus = "ACCEPTED"
	Duplicate ResultStatus = "DUPLICATE"
	Rejected  ResultStatus = "REJECTED"
	Failed    ResultStatus = "FAILED"
)

type PaymentInput struct {
	PayerID      string          `json:"payer_id"`
	AssessmentID string          `json:"assessment_id"`
	RevenueCode  string          `json:"revenue_code"`
	Amount       decimal.Decimal `json:"amount"`
	Currency     string          `json:"currency"`
	Channel      Channel         `json:"channel"`
	Provider     string          `json:"provider"`
	ExternalRef  string          `json:"external_ref"`
	PaidAt       time.Time       `json:"paid_at"`
}

// NormalizedPayment is an internal, trusted representation.
// Exchange rates must be supplied by a backend FX service.
type NormalizedPayment struct {
	PaymentInput

	ExchangeRate decimal.Decimal
	BaseCurrency string
	BaseAmount   decimal.Decimal
}

type PaymentResult struct {
	Index       int             `json:"index"`
	ExternalRef string          `json:"external_ref"`
	PaymentID   string          `json:"payment_id,omitempty"`
	Status      ResultStatus    `json:"status"`
	Code        string          `json:"code,omitempty"`
	Message     string          `json:"message,omitempty"`
	BaseAmount  decimal.Decimal `json:"base_amount"`
}

type BatchResult struct {
	Received   int             `json:"received"`
	Accepted   int             `json:"accepted"`
	Duplicates int             `json:"duplicates"`
	Rejected   int             `json:"rejected"`
	Failed     int             `json:"failed"`
	Results    []PaymentResult `json:"results"`
}

type Rejection struct {
	Provider    string
	ExternalRef string
	Code        string
	Reason      string
}
