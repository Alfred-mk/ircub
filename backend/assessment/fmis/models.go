package fmis

import "github.com/shopspring/decimal"

type Collection struct {
	RevenueCode string
	GLCode      string
	Amount      decimal.Decimal
}

type JournalLine struct {
	GLCode      string          `json:"gl_code"`
	Description string          `json:"description"`
	Debit       decimal.Decimal `json:"debit"`
	Credit      decimal.Decimal `json:"credit"`
}

type Journal struct {
	BatchID     string        `json:"batch_id"`
	PostingDate string        `json:"posting_date"`
	Currency    string        `json:"currency"`
	Lines       []JournalLine `json:"lines"`
}

type PostingResult struct {
	BatchID       string `json:"batch_id"`
	Status        string `json:"status"`
	FMISReference string `json:"fmis_reference,omitempty"`
	Attempts      int    `json:"attempts"`
	Error         string `json:"error,omitempty"`
}
