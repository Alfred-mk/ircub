package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

type ReportRepository interface {
	RevenueSummary(
		ctx context.Context,
		start time.Time,
		end time.Time,
		currency string,
	) ([]RevenueSummary, error)
}

type Service struct {
	Repository ReportRepository
	Redis      *redis.Client
	Logger     *slog.Logger
	TTL        time.Duration
}

func reportPrefix(month, currency string) string {

	return fmt.Sprintf(
		"ircub:reports:revenue:%s:%s",
		currency,
		month,
	)
}

func (s *Service) GetRevenueSummary(
	ctx context.Context,
	month string,
	currency string,
) (*Report, error) {

	start, err := time.Parse("2006-01", month)
	if err != nil {
		return nil, errors.New("invalid report month")
	}

	end := start.AddDate(0, 1, 0)

	prefix := reportPrefix(month, currency)

	version, err := s.Redis.Get(
		ctx,
		prefix+":version",
	).Result()

	if errors.Is(err, redis.Nil) {
		version = "0"
		err = nil
	}

	// Redis failure must not prevent report generation.
	if err != nil {
		s.Logger.Warn(
			"cache unavailable",
			"error", err,
		)

		return s.loadReport(
			ctx, start, end, month, currency,
		)
	}

	key := prefix + ":v:" + version

	data, err := s.Redis.Get(ctx, key).Bytes()

	if err == nil {

		var report Report

		if json.Unmarshal(data, &report) == nil {

			s.Logger.Debug(
				"revenue report cache hit",
				"key", key,
			)

			return &report, nil
		}
	}

	// Cache miss: retrieve fresh data from PostgreSQL.
	report, err := s.loadReport(
		ctx, start, end, month, currency,
	)

	if err != nil {
		return nil, err
	}

	payload, err := json.Marshal(report)
	if err != nil {
		return report, nil
	}

	ttl := s.TTL

	if ttl <= 0 {
		ttl = 5 * time.Minute
	}

	if err := s.Redis.Set(
		ctx,
		key,
		payload,
		ttl,
	).Err(); err != nil {

		s.Logger.Warn(
			"failed to cache report",
			"error", err,
		)
	}

	return report, nil
}

func (s *Service) loadReport(
	ctx context.Context,
	start time.Time,
	end time.Time,
	month string,
	currency string,
) (*Report, error) {

	items, err := s.Repository.RevenueSummary(
		ctx,
		start,
		end,
		currency,
	)

	if err != nil {
		return nil, err
	}

	return &Report{
		Month:       month,
		Currency:    currency,
		GeneratedAt: time.Now().UTC().Format(time.RFC3339Nano),
		Items:       items,
	}, nil
}

func (s *Service) InvalidateRevenueSummary(
	ctx context.Context,
	paidAt time.Time,
	currency string,
) error {

	month := paidAt.UTC().Format("2006-01")

	key := reportPrefix(
		month,
		currency,
	) + ":version"

	return s.Redis.Incr(ctx, key).Err()
}
