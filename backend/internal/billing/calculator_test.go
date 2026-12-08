package billing

import (
	"errors"
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func d(value string) decimal.Decimal {
	return decimal.RequireFromString(value)
}

func ptr(value string) *decimal.Decimal {
	n := d(value)
	return &n
}

func domesticTariff() TariffPlan {
	return TariffPlan{
		ID:            "test-domestic",
		Name:          "Domestic Test Tariff",
		Class:         Domestic,
		Currency:      "USD",
		ServiceCharge: d("200"),
		Tiers: []TariffTier{
			{
				LowerBound: d("0"),
				UpperBound: ptr("10"),
				Rate:       d("50"),
			},
			{
				LowerBound: d("10"),
				UpperBound: ptr("30"),
				Rate:       d("75"),
			},
			{
				LowerBound: d("30"),
				UpperBound: nil,
				Rate:       d("110"),
			},
		},
	}
}

func TestCalculateActualBill(t *testing.T) {

	calculator := NewCalculator()

	tests := []struct {
		name        string
		previous    string
		current     string
		rollover    bool
		consumption string
		total       string
		wantErr     error
	}{
		{
			name:        "zero consumption",
			previous:    "100",
			current:     "100",
			consumption: "0",
			total:       "200",
		},
		{
			name:        "first tier",
			previous:    "100",
			current:     "105",
			consumption: "5",
			total:       "450",
		},
		{
			name:        "first tier boundary",
			previous:    "100",
			current:     "110",
			consumption: "10",
			total:       "700",
		},
		{
			name:        "second tier begins",
			previous:    "100",
			current:     "111",
			consumption: "11",
			total:       "775",
		},
		{
			name:        "second tier boundary",
			previous:    "100",
			current:     "130",
			consumption: "30",
			total:       "2200",
		},
		{
			name:        "third tier begins",
			previous:    "100",
			current:     "131",
			consumption: "31",
			total:       "2310",
		},
		{
			name:        "all three tiers",
			previous:    "100",
			current:     "135",
			consumption: "35",
			total:       "2750",
		},
		{
			name:        "fractional consumption",
			previous:    "100",
			current:     "110.5",
			consumption: "10.5",
			total:       "737.50",
		},
		{
			name:        "five digit rollover",
			previous:    "99990",
			current:     "15",
			rollover:    true,
			consumption: "25",
			total:       "1825",
		},
		{
			name:        "rollover at exact capacity",
			previous:    "99999",
			current:     "0",
			rollover:    true,
			consumption: "1",
			total:       "250",
		},
		{
			name:     "unconfirmed rollover",
			previous: "99990",
			current:  "15",
			wantErr:  ErrUnexpectedRollover,
		},
		{
			name:     "negative reading",
			previous: "100",
			current:  "-1",
			wantErr:  ErrInvalidReading,
		},
		{
			name:     "reading exceeds meter capacity",
			previous: "99999",
			current:  "100000",
			wantErr:  ErrInvalidReading,
		},
		{
			name:     "incorrect rollover flag",
			previous: "100",
			current:  "110",
			rollover: true,
			wantErr:  ErrInvalidReading,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			input := CalculationInput{
				PreviousReading: d(tt.previous),
				CurrentReading:  ptr(tt.current),
				ReadingType:     Actual,
				MeterDigits:     5,
				IsRollover:      tt.rollover,
			}

			bill, err := calculator.Calculate(
				input,
				domesticTariff(),
			)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf(
						"expected error %v, got %v",
						tt.wantErr,
						err,
					)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !bill.Consumption.Equal(d(tt.consumption)) {
				t.Errorf(
					"expected consumption %s, got %s",
					tt.consumption,
					bill.Consumption,
				)
			}

			if !bill.TotalAmount.Equal(d(tt.total)) {
				t.Errorf(
					"expected total %s, got %s",
					tt.total,
					bill.TotalAmount,
				)
			}

			if bill.IsRollover != tt.rollover {
				t.Errorf(
					"expected rollover %v, got %v",
					tt.rollover,
					bill.IsRollover,
				)
			}
		})
	}
}

func TestEstimatedBill(t *testing.T) {

	calculator := NewCalculator()

	input := CalculationInput{
		PreviousReading: d("145"),
		ReadingType:     Estimated,
		MeterDigits:     5,
		History: []HistoricalReading{
			{
				Value: d("100"),
				Date: time.Date(
					2026, 1, 1, 0, 0, 0, 0, time.UTC,
				),
			},
			{
				Value: d("120"),
				Date: time.Date(
					2026, 2, 1, 0, 0, 0, 0, time.UTC,
				),
			},
			{
				Value: d("145"),
				Date: time.Date(
					2026, 3, 1, 0, 0, 0, 0, time.UTC,
				),
			},
		},
	}

	bill, err := calculator.Calculate(
		input,
		domesticTariff(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if !bill.Consumption.Equal(d("22.5")) {
		t.Errorf("unexpected consumption: %s", bill.Consumption)
	}

	if !bill.EffectiveReading.Equal(d("167.5")) {
		t.Errorf("unexpected reading: %s", bill.EffectiveReading)
	}

	if !bill.TotalAmount.Equal(d("1637.50")) {
		t.Errorf("unexpected total: %s", bill.TotalAmount)
	}
}

func TestEstimatedBillInsufficientHistory(t *testing.T) {

	input := CalculationInput{
		PreviousReading: d("100"),
		ReadingType:     Estimated,
		MeterDigits:     5,
	}

	_, err := NewCalculator().Calculate(
		input,
		domesticTariff(),
	)

	if !errors.Is(err, ErrInsufficientHistory) {
		t.Fatalf("expected insufficient history, got %v", err)
	}
}

func TestInvalidTariffConfigurations(t *testing.T) {

	tests := []struct {
		name   string
		mutate func(*TariffPlan)
	}{
		{
			name: "empty tiers",
			mutate: func(plan *TariffPlan) {
				plan.Tiers = nil
			},
		},
		{
			name: "overlapping tiers",
			mutate: func(plan *TariffPlan) {
				plan.Tiers[1].LowerBound = d("9")
			},
		},
		{
			name: "gap between tiers",
			mutate: func(plan *TariffPlan) {
				plan.Tiers[1].LowerBound = d("11")
			},
		},
		{
			name: "negative rate",
			mutate: func(plan *TariffPlan) {
				plan.Tiers[0].Rate = d("-50")
			},
		},
		{
			name: "bounded final tier",
			mutate: func(plan *TariffPlan) {
				plan.Tiers[2].UpperBound = ptr("100")
			},
		},
		{
			name: "negative service charge",
			mutate: func(plan *TariffPlan) {
				plan.ServiceCharge = d("-200")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			plan := domesticTariff()
			tt.mutate(&plan)

			_, err := NewCalculator().Calculate(
				CalculationInput{
					PreviousReading: d("100"),
					CurrentReading:  ptr("135"),
					ReadingType:     Actual,
					MeterDigits:     5,
				},
				plan,
			)

			if !errors.Is(err, ErrInvalidTariff) {
				t.Fatalf("expected invalid tariff, got %v", err)
			}
		})
	}
}

func TestConfiguredTariffRates(t *testing.T) {

	plan := domesticTariff()

	plan.Tiers[0].Rate = d("100")
	plan.ServiceCharge = d("50")

	bill, err := NewCalculator().Calculate(
		CalculationInput{
			PreviousReading: d("100"),
			CurrentReading:  ptr("105"),
			ReadingType:     Actual,
			MeterDigits:     5,
		},
		plan,
	)

	if err != nil {
		t.Fatal(err)
	}

	if !bill.TotalAmount.Equal(d("550")) {
		t.Errorf("expected configured total 550, got %s",
			bill.TotalAmount)
	}
}
