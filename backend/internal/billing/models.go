package billing

import (
	"time"

	"github.com/shopspring/decimal"
)

type TariffClass string

const (
	Domestic      TariffClass = "DOMESTIC"
	Commercial    TariffClass = "COMMERCIAL"
	Institutional TariffClass = "INSTITUTIONAL"
)

type ReadingType string

const (
	Actual    ReadingType = "ACTUAL"
	Estimated ReadingType = "ESTIMATED"
)

type TariffTier struct {
	LowerBound decimal.Decimal  `json:"lower_bound"`
	UpperBound *decimal.Decimal `json:"upper_bound"`
	Rate       decimal.Decimal  `json:"rate"`
}

type TariffPlan struct {
	ID            string          `json:"id"`
	Name          string          `json:"name"`
	Class         TariffClass     `json:"tariff_class"`
	Currency      string          `json:"currency"`
	ServiceCharge decimal.Decimal `json:"service_charge"`
	Tiers         []TariffTier    `json:"tiers"`
}

type HistoricalReading struct {
	Value decimal.Decimal `json:"value"`
	Date  time.Time       `json:"date"`
}

type CalculationInput struct {
	PreviousReading decimal.Decimal     `json:"previous_reading"`
	CurrentReading  *decimal.Decimal    `json:"current_reading"`
	ReadingType     ReadingType         `json:"reading_type"`
	MeterDigits     int                 `json:"meter_digits"`
	IsRollover      bool                `json:"is_rollover"`
	History         []HistoricalReading `json:"history"`
}

type TierCharge struct {
	LowerBound  decimal.Decimal  `json:"lower_bound"`
	UpperBound  *decimal.Decimal `json:"upper_bound"`
	Consumption decimal.Decimal  `json:"consumption"`
	Rate        decimal.Decimal  `json:"rate"`
	Amount      decimal.Decimal  `json:"amount"`
}

type Bill struct {
	TariffPlanID     string          `json:"tariff_plan_id"`
	TariffClass      TariffClass     `json:"tariff_class"`
	Currency         string          `json:"currency"`
	ReadingType      ReadingType     `json:"reading_type"`
	PreviousReading  decimal.Decimal `json:"previous_reading"`
	EffectiveReading decimal.Decimal `json:"effective_reading"`
	Consumption      decimal.Decimal `json:"consumption"`
	IsRollover       bool            `json:"is_rollover"`
	TierCharges      []TierCharge    `json:"tier_charges"`
	ConsumptionCost  decimal.Decimal `json:"consumption_cost"`
	ServiceCharge    decimal.Decimal `json:"service_charge"`
	TotalAmount      decimal.Decimal `json:"total_amount"`
}
