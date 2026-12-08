package payments

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

type mockRepository struct {
	mu sync.Mutex

	payments map[string]NormalizedPayment

	rejections []Rejection

	active atomic.Int32
	peak   atomic.Int32

	delay time.Duration
}

func newMockRepository() *mockRepository {
	return &mockRepository{
		payments: make(map[string]NormalizedPayment),
	}
}

func (r *mockRepository) Process(
	ctx context.Context,
	input NormalizedPayment,
) (PaymentResult, error) {

	active := r.active.Add(1)
	defer r.active.Add(-1)

	for {
		peak := r.peak.Load()

		if active <= peak ||
			r.peak.CompareAndSwap(peak, active) {
			break
		}
	}

	timer := time.NewTimer(r.delay)
	defer timer.Stop()

	select {
	case <-timer.C:
	case <-ctx.Done():
		return PaymentResult{}, ctx.Err()
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	key := input.Provider + ":" + input.ExternalRef

	if existing, found := r.payments[key]; found {

		if !existing.Amount.Equal(input.Amount) {
			return PaymentResult{}, businessError(
				"REFERENCE_CONFLICT",
				"Conflicting transaction",
			)
		}

		return PaymentResult{
			ExternalRef: input.ExternalRef,
			Status:      Duplicate,
			BaseAmount:  existing.BaseAmount,
		}, nil
	}

	r.payments[key] = input

	return PaymentResult{
		ExternalRef: input.ExternalRef,
		Status:      Accepted,
		BaseAmount:  input.BaseAmount,
	}, nil
}

func (r *mockRepository) RecordRejection(
	ctx context.Context,
	rejection Rejection,
) error {

	r.mu.Lock()
	defer r.mu.Unlock()

	r.rejections = append(r.rejections, rejection)

	return nil
}

func testService(
	t *testing.T,
	repository Repository,
	workers int,
	limit int,
) *Service {

	t.Helper()

	service, err := NewService(
		repository,
		IdentityExchangeRates{},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		"USD",
		workers,
		limit,
	)

	if err != nil {
		t.Fatal(err)
	}

	return service
}

func TestProcessBatch(t *testing.T) {

	repository := newMockRepository()

	service := testService(t, repository, 5, 10)

	first := validInput()

	second := validInput()
	second.ExternalRef = "PAYMENT-002"

	invalid := validInput()
	invalid.ExternalRef = "PAYMENT-003"
	invalid.Amount = decimal.Zero

	batch := service.ProcessBatch(
		context.Background(),
		[]PaymentInput{
			first,
			second,
			first,
			invalid,
		},
	)

	if batch.Received != 4 ||
		batch.Accepted != 2 ||
		batch.Duplicates != 1 ||
		batch.Rejected != 1 ||
		batch.Failed != 0 {

		t.Fatalf("unexpected batch result: %+v", batch)
	}

	if len(repository.rejections) != 1 {
		t.Fatal("expected one persisted rejection")
	}
}

func TestConcurrentDuplicatePayments(t *testing.T) {

	repository := newMockRepository()

	service := testService(t, repository, 10, 10)

	inputs := make([]PaymentInput, 100)

	input := validInput()

	for i := range inputs {
		inputs[i] = input
	}

	batch := service.ProcessBatch(
		context.Background(),
		inputs,
	)

	if batch.Accepted != 1 {
		t.Fatalf("expected one accepted payment, got %d",
			batch.Accepted)
	}

	if batch.Duplicates != 99 {
		t.Fatalf("expected 99 duplicates, got %d",
			batch.Duplicates)
	}

	if len(repository.payments) != 1 {
		t.Fatal("duplicate payments were persisted")
	}
}

func TestGlobalConcurrencyLimit(t *testing.T) {

	repository := newMockRepository()
	repository.delay = 20 * time.Millisecond

	service := testService(t, repository, 10, 3)

	var wg sync.WaitGroup

	for batchID := 0; batchID < 4; batchID++ {

		wg.Add(1)

		go func(id int) {

			defer wg.Done()

			inputs := make([]PaymentInput, 10)

			for i := range inputs {

				input := validInput()

				input.ExternalRef = fmt.Sprintf(
					"BATCH-%d-PAYMENT-%d",
					id,
					i,
				)

				inputs[i] = input
			}

			result := service.ProcessBatch(
				context.Background(),
				inputs,
			)

			if result.Accepted != len(inputs) {
				t.Errorf("unexpected batch result: %+v", result)
			}

		}(batchID)
	}

	wg.Wait()

	peak := repository.peak.Load()

	if peak > 3 || peak < 2 {
		t.Fatalf(
			"expected concurrent processing within limit, peak=%d",
			peak,
		)
	}
}

func TestCancelledBatch(t *testing.T) {

	repository := newMockRepository()

	service := testService(t, repository, 5, 10)

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	inputs := make([]PaymentInput, 100)

	for i := range inputs {
		inputs[i] = validInput()
	}

	result := service.ProcessBatch(ctx, inputs)

	if result.Failed != 100 {
		t.Fatalf(
			"expected 100 failed payments, got %d",
			result.Failed,
		)
	}

	if result.Accepted != 0 {
		t.Fatal("cancelled batch accepted payments")
	}
}

func TestResultOrderPreserved(t *testing.T) {

	repository := newMockRepository()

	service := testService(t, repository, 5, 10)

	inputs := make([]PaymentInput, 20)

	for i := range inputs {

		input := validInput()

		input.ExternalRef = fmt.Sprintf(
			"ORDER-%d", i,
		)

		inputs[i] = input
	}

	result := service.ProcessBatch(
		context.Background(),
		inputs,
	)

	for i, payment := range result.Results {

		if payment.Index != i ||
			payment.ExternalRef != inputs[i].ExternalRef {

			t.Fatalf("result order mismatch at index %d", i)
		}
	}
}
