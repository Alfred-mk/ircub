package cache

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
)

type MockRepository struct {
	Calls  int
	Amount decimal.Decimal
}

func (m *MockRepository) RevenueSummary(
	ctx context.Context,
	start time.Time,
	end time.Time,
	currency string,
) ([]RevenueSummary, error) {

	m.Calls++

	return []RevenueSummary{
		{
			RevenueCode:    "WATER",
			RevenueName:    "Water Utility",
			TotalCollected: m.Amount,
		},
	}, nil
}

func TestRevenueCache(t *testing.T) {

	server := miniredis.RunT(t)

	client := redis.NewClient(&redis.Options{
		Addr: server.Addr(),
	})

	defer client.Close()

	repository := &MockRepository{
		Amount: decimal.NewFromInt(5000),
	}

	service := &Service{
		Repository: repository,
		Redis:      client,
		Logger:     slog.Default(),
		TTL:        5 * time.Minute,
	}

	ctx := context.Background()

	// First request: database query.
	_, err := service.GetRevenueSummary(
		ctx, "2026-12", "USD",
	)

	if err != nil {
		t.Fatal(err)
	}

	if repository.Calls != 1 {
		t.Fatal("expected one database query")
	}

	// Second request: cache hit.
	_, err = service.GetRevenueSummary(
		ctx, "2026-12", "USD",
	)

	if err != nil {
		t.Fatal(err)
	}

	if repository.Calls != 1 {
		t.Fatal("expected cached result")
	}

	// Simulate a new successful payment.
	repository.Amount = decimal.NewFromInt(6000)

	paidAt := time.Date(
		2026, 12, 8,
		10, 0, 0, 0,
		time.UTC,
	)

	err = service.InvalidateRevenueSummary(
		ctx, paidAt, "USD",
	)

	if err != nil {
		t.Fatal(err)
	}

	// Third request: fresh database query.
	report, err := service.GetRevenueSummary(
		ctx, "2026-12", "USD",
	)

	if err != nil {
		t.Fatal(err)
	}

	if repository.Calls != 2 {
		t.Fatal("expected fresh database query")
	}

	if !report.Items[0].TotalCollected.Equal(
		decimal.NewFromInt(6000),
	) {
		t.Fatal("stale revenue summary returned")
	}

	// Verify TTL expiration.
	server.FastForward(6 * time.Minute)

	_, err = service.GetRevenueSummary(
		ctx, "2026-12", "USD",
	)

	if err != nil {
		t.Fatal(err)
	}

	if repository.Calls != 3 {
		t.Fatal("expected query after TTL expiration")
	}
}
