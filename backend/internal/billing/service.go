package billing

import (
	"context"
	"fmt"
	"time"
)

type Service struct {
	repository TariffRepository
	calculator *Calculator
}

func NewService(repository TariffRepository) *Service {
	return &Service{
		repository: repository,
		calculator: NewCalculator(),
	}
}

func (s *Service) PreviewBill(
	ctx context.Context,
	class TariffClass,
	billingMonth time.Time,
	input CalculationInput,
) (*Bill, error) {

	switch class {
	case Domestic, Commercial, Institutional:
	default:
		return nil, fmt.Errorf(
			"%w: unsupported tariff class",
			ErrInvalidReading,
		)
	}

	if billingMonth.IsZero() || billingMonth.Day() != 1 {
		return nil, fmt.Errorf(
			"%w: billing month must begin on the first day",
			ErrInvalidReading,
		)
	}

	plan, err := s.repository.GetEffectiveTariff(
		ctx,
		class,
		billingMonth,
	)

	if err != nil {
		return nil, err
	}

	return s.calculator.Calculate(input, *plan)
}
