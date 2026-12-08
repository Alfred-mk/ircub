package billing

import (
	"errors"
	"fmt"
	"sort"

	"github.com/shopspring/decimal"
)

var (
	ErrInvalidReading = errors.New("invalid meter reading")

	ErrInvalidTariff = errors.New("invalid tariff configuration")

	ErrInsufficientHistory = errors.New(
		"at least three actual readings are required",
	)

	ErrUnexpectedRollover = errors.New(
		"decreasing reading requires explicit rollover",
	)
)

type Calculator struct{}

func NewCalculator() *Calculator {
	return &Calculator{}
}

func (c *Calculator) Calculate(
	input CalculationInput,
	plan TariffPlan,
) (*Bill, error) {

	if err := validateTariff(plan); err != nil {
		return nil, err
	}

	consumption, effectiveReading, rollover, err :=
		c.calculateConsumption(input)

	if err != nil {
		return nil, err
	}

	charges, consumptionCost := calculateTierCharges(
		consumption,
		plan.Tiers,
	)

	serviceCharge := plan.ServiceCharge.Round(2)

	total := consumptionCost.
		Add(serviceCharge).
		Round(2)

	return &Bill{
		TariffPlanID:     plan.ID,
		TariffClass:      plan.Class,
		Currency:         plan.Currency,
		ReadingType:      input.ReadingType,
		PreviousReading:  input.PreviousReading,
		EffectiveReading: effectiveReading,
		Consumption:      consumption,
		IsRollover:       rollover,
		TierCharges:      charges,
		ConsumptionCost:  consumptionCost,
		ServiceCharge:    serviceCharge,
		TotalAmount:      total,
	}, nil
}

func (c *Calculator) calculateConsumption(
	input CalculationInput,
) (
	decimal.Decimal,
	decimal.Decimal,
	bool,
	error,
) {
	zero := decimal.Zero

	if input.MeterDigits < 1 || input.MeterDigits > 12 {
		return zero, zero, false, fmt.Errorf(
			"%w: meter digits must be between 1 and 12",
			ErrInvalidReading,
		)
	}

	meterCapacity := decimal.New(1, int32(input.MeterDigits))

	if !validReading(input.PreviousReading, meterCapacity) {
		return zero, zero, false, fmt.Errorf(
			"%w: previous reading outside meter range",
			ErrInvalidReading,
		)
	}

	switch input.ReadingType {

	case Actual:
		if input.CurrentReading == nil {
			return zero, zero, false, fmt.Errorf(
				"%w: current reading is required",
				ErrInvalidReading,
			)
		}

		current := *input.CurrentReading

		if !validReading(current, meterCapacity) {
			return zero, zero, false, fmt.Errorf(
				"%w: current reading outside meter range",
				ErrInvalidReading,
			)
		}

		if current.LessThan(input.PreviousReading) {
			if !input.IsRollover {
				return zero, zero, false, ErrUnexpectedRollover
			}

			consumption := meterCapacity.
				Sub(input.PreviousReading).
				Add(current)

			return consumption.Round(3), current, true, nil
		}

		if input.IsRollover {
			return zero, zero, false, fmt.Errorf(
				"%w: rollover requires a decreasing reading",
				ErrInvalidReading,
			)
		}

		consumption := current.Sub(input.PreviousReading)

		return consumption.Round(3), current, false, nil

	case Estimated:
		if input.CurrentReading != nil || input.IsRollover {
			return zero, zero, false, fmt.Errorf(
				"%w: estimated readings cannot include an actual reading or rollover flag",
				ErrInvalidReading,
			)
		}

		consumption, err := estimateConsumption(
			input.History,
			meterCapacity,
		)

		if err != nil {
			return zero, zero, false, err
		}

		effective := input.PreviousReading.Add(consumption)

		rollover := effective.GreaterThanOrEqual(meterCapacity)

		if rollover {
			effective = effective.Mod(meterCapacity)
		}

		return consumption, effective, rollover, nil

	default:
		return zero, zero, false, fmt.Errorf(
			"%w: unsupported reading type %q",
			ErrInvalidReading,
			input.ReadingType,
		)
	}
}

func validReading(
	value decimal.Decimal,
	capacity decimal.Decimal,
) bool {
	return !value.IsNegative() &&
		value.LessThan(capacity) &&
		value.Equal(value.Round(3))
}

func estimateConsumption(
	history []HistoricalReading,
	meterCapacity decimal.Decimal,
) (decimal.Decimal, error) {

	if len(history) < 3 {
		return decimal.Zero, ErrInsufficientHistory
	}

	// Copy the slice to avoid mutating caller-owned data.
	readings := append([]HistoricalReading(nil), history...)

	sort.Slice(readings, func(i, j int) bool {
		return readings[i].Date.Before(readings[j].Date)
	})

	// Use only the three most recent actual readings.
	readings = readings[len(readings)-3:]

	for i, reading := range readings {
		if reading.Date.IsZero() ||
			!validReading(reading.Value, meterCapacity) {

			return decimal.Zero, fmt.Errorf(
				"%w: invalid historical reading",
				ErrInvalidReading,
			)
		}

		if i > 0 {
			previous := readings[i-1]

			if !reading.Date.After(previous.Date) {
				return decimal.Zero, fmt.Errorf(
					"%w: duplicate historical reading date",
					ErrInvalidReading,
				)
			}

			if reading.Value.LessThan(previous.Value) {
				return decimal.Zero, fmt.Errorf(
					"%w: historical rollover or replacement requires review",
					ErrInvalidReading,
				)
			}

			// Estimation assumes consecutive monthly readings.
			monthDifference :=
				(reading.Date.Year()-previous.Date.Year())*12 +
					int(reading.Date.Month()-previous.Date.Month())

			if monthDifference != 1 {
				return decimal.Zero, fmt.Errorf(
					"%w: historical readings must be from consecutive months",
					ErrInvalidReading,
				)
			}
		}
	}

	firstInterval := readings[1].Value.Sub(readings[0].Value)
	secondInterval := readings[2].Value.Sub(readings[1].Value)

	average := firstInterval.
		Add(secondInterval).
		Div(decimal.NewFromInt(2)).
		Round(3)

	return average, nil
}

func calculateTierCharges(
	consumption decimal.Decimal,
	tiers []TariffTier,
) ([]TierCharge, decimal.Decimal) {

	charges := make([]TierCharge, 0, len(tiers))
	total := decimal.Zero

	for _, tier := range tiers {

		if consumption.LessThanOrEqual(tier.LowerBound) {
			break
		}

		upper := consumption

		if tier.UpperBound != nil {
			upper = decimal.Min(
				consumption,
				*tier.UpperBound,
			)
		}

		units := decimal.Max(
			upper.Sub(tier.LowerBound),
			decimal.Zero,
		)

		if units.IsZero() {
			continue
		}

		amount := units.Mul(tier.Rate).Round(2)

		charges = append(charges, TierCharge{
			LowerBound:  tier.LowerBound,
			UpperBound:  tier.UpperBound,
			Consumption: units,
			Rate:        tier.Rate,
			Amount:      amount,
		})

		total = total.Add(amount)
	}

	return charges, total
}

func validateTariff(plan TariffPlan) error {

	if plan.ServiceCharge.IsNegative() ||
		!plan.ServiceCharge.Equal(plan.ServiceCharge.Round(2)) {

		return fmt.Errorf(
			"%w: invalid service charge",
			ErrInvalidTariff,
		)
	}

	if len(plan.Tiers) == 0 {
		return fmt.Errorf(
			"%w: no tariff tiers configured",
			ErrInvalidTariff,
		)
	}

	expectedLowerBound := decimal.Zero

	for i, tier := range plan.Tiers {

		if tier.Rate.IsNegative() {
			return fmt.Errorf(
				"%w: tier %d has a negative rate",
				ErrInvalidTariff,
				i+1,
			)
		}

		if !tier.LowerBound.Equal(expectedLowerBound) {
			return fmt.Errorf(
				"%w: gap or overlap at tier %d",
				ErrInvalidTariff,
				i+1,
			)
		}

		if tier.UpperBound == nil {
			if i != len(plan.Tiers)-1 {
				return fmt.Errorf(
					"%w: only the final tier can be unbounded",
					ErrInvalidTariff,
				)
			}

			return nil
		}

		if !tier.UpperBound.GreaterThan(tier.LowerBound) {
			return fmt.Errorf(
				"%w: invalid tier boundaries",
				ErrInvalidTariff,
			)
		}

		expectedLowerBound = *tier.UpperBound
	}

	return fmt.Errorf(
		"%w: final tariff tier must be unbounded",
		ErrInvalidTariff,
	)
}
