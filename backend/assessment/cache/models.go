package cache

import "github.com/shopspring/decimal"

type RevenueSummary struct {
	RevenueCode      string          `json:"revenue_code"`
	RevenueName      string          `json:"revenue_name"`
	TotalCollected   decimal.Decimal `json:"total_collected"`
	TransactionCount int64           `json:"transaction_count"`
}

type Report struct {
	Month       string           `json:"month"`
	Currency    string           `json:"currency"`
	GeneratedAt string           `json:"generated_at"`
	Items       []RevenueSummary `json:"items"`
}
