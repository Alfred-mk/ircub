package payments

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/shopspring/decimal"
)

type ExchangeRateProvider interface {
	GetRate(
		ctx context.Context,
		from string,
		to string,
		at time.Time,
	) (decimal.Decimal, error)
}

// IdentityExchangeRates supports same-currency payments
// until the trusted mock FX integration is implemented.
type IdentityExchangeRates struct{}

func (IdentityExchangeRates) GetRate(
	ctx context.Context,
	from string,
	to string,
	at time.Time,
) (decimal.Decimal, error) {

	if from == to {
		return decimal.NewFromInt(1), nil
	}

	return decimal.Zero, fmt.Errorf(
		"exchange rate unavailable for %s/%s",
		from, to,
	)
}

type Service struct {
	repository   Repository
	rates        ExchangeRateProvider
	logger       *slog.Logger
	baseCurrency string
	workers      int
	slots        chan struct{}
	now          func() time.Time
}

func NewService(
	repository Repository,
	rates ExchangeRateProvider,
	logger *slog.Logger,
	baseCurrency string,
	workers int,
	maxConcurrent int,
) (*Service, error) {

	if workers < 1 || maxConcurrent < 1 {
		return nil, fmt.Errorf(
			"worker and concurrency limits must be positive",
		)
	}

	if !currencyPattern.MatchString(baseCurrency) {
		return nil, fmt.Errorf(
			"invalid reporting currency",
		)
	}

	return &Service{
		repository:   repository,
		rates:        rates,
		logger:       logger,
		baseCurrency: baseCurrency,
		workers:      workers,
		slots:        make(chan struct{}, maxConcurrent),
		now:          time.Now,
	}, nil
}

func (s *Service) Process(
	ctx context.Context,
	input PaymentInput,
) PaymentResult {

	input = NormalizeInput(input)

	if err := ctx.Err(); err != nil {
		return s.failed(input, err)
	}

	if err := ValidateInput(input, s.now()); err != nil {
		return s.handleError(ctx, input, err)
	}

	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()

	case <-ctx.Done():
		return s.failed(input, ctx.Err())
	}

	rate, err := s.rates.GetRate(
		ctx,
		input.Currency,
		s.baseCurrency,
		input.PaidAt,
	)

	if err != nil {
		return s.handleError(ctx, input, err)
	}

	if !rate.IsPositive() ||
		!rate.Equal(rate.Round(8)) ||
		rate.GreaterThanOrEqual(decimal.New(1, 12)) {

		return s.failed(
			input,
			fmt.Errorf("invalid exchange rate from provider"),
		)
	}

	baseAmount := input.Amount.Mul(rate).Round(2)

	if !baseAmount.IsPositive() ||
		baseAmount.GreaterThan(maxAmount) {

		return s.handleError(
			ctx,
			input,
			businessError(
				"INVALID_SETTLEMENT_AMOUNT",
				"Converted payment amount is outside supported range",
			),
		)
	}

	normalized := NormalizedPayment{
		PaymentInput: input,
		ExchangeRate: rate,
		BaseCurrency: s.baseCurrency,
		BaseAmount:   baseAmount,
	}

	result, err := s.repository.Process(
		ctx,
		normalized,
	)

	if err != nil {
		return s.handleError(ctx, input, err)
	}

	return result
}

func (s *Service) ProcessBatch(
	ctx context.Context,
	inputs []PaymentInput,
) BatchResult {

	batch := BatchResult{
		Received: len(inputs),
		Results:  make([]PaymentResult, len(inputs)),
	}

	if len(inputs) == 0 {
		return batch
	}

	workerCount := min(s.workers, len(inputs))

	type job struct {
		index int
		input PaymentInput
	}

	jobs := make(chan job, workerCount)

	var wg sync.WaitGroup

	for i := 0; i < workerCount; i++ {

		wg.Add(1)

		go func() {
			defer wg.Done()

			for task := range jobs {

				result := s.Process(ctx, task.input)
				result.Index = task.index

				// Each worker owns a distinct result index.
				batch.Results[task.index] = result
			}
		}()
	}

	for i, input := range inputs {

		select {

		case jobs <- job{
			index: i,
			input: input,
		}:

		case <-ctx.Done():

			// Mark all unscheduled payments as failed.
			for j := i; j < len(inputs); j++ {
				result := s.failed(
					inputs[j],
					ctx.Err(),
				)

				result.Index = j
				batch.Results[j] = result
			}

			close(jobs)
			wg.Wait()

			return summarize(batch)
		}
	}

	close(jobs)

	wg.Wait()

	return summarize(batch)
}

func summarize(batch BatchResult) BatchResult {

	for _, result := range batch.Results {

		switch result.Status {

		case Accepted:
			batch.Accepted++

		case Duplicate:
			batch.Duplicates++

		case Rejected:
			batch.Rejected++

		case Failed:
			batch.Failed++
		}
	}

	return batch
}

func (s *Service) handleError(
	ctx context.Context,
	input PaymentInput,
	err error,
) PaymentResult {

	domainErr, ok := AsBusinessError(err)

	if !ok {
		return s.failed(input, err)
	}

	rejection := Rejection{
		Provider:    input.Provider,
		ExternalRef: input.ExternalRef,
		Code:        domainErr.Code,
		Reason:      domainErr.Message,
	}

	// Bound rejection persistence as well, including
	// validation failures that occur before payment processing.
	// A separate semaphore could be used at higher scale.
	rejectionCtx, cancel := context.WithTimeout(
		ctx,
		3*time.Second,
	)
	defer cancel()

	if err := s.repository.RecordRejection(
		rejectionCtx,
		rejection,
	); err != nil {

		return s.failed(input, err)
	}

	s.logger.Warn(
		"payment rejected",
		"provider", input.Provider,
		"code", domainErr.Code,
	)

	return PaymentResult{
		ExternalRef: input.ExternalRef,
		Status:      Rejected,
		Code:        domainErr.Code,
		Message:     domainErr.Message,
	}
}

func (s *Service) failed(
	input PaymentInput,
	err error,
) PaymentResult {

	s.logger.Error(
		"payment processing failed",
		"provider", input.Provider,
		"error", err,
	)

	return PaymentResult{
		ExternalRef: input.ExternalRef,
		Status:      Failed,
		Code:        "PROCESSING_FAILED",
		Message:     "Payment could not be confirmed; retry using the same reference",
	}
}
