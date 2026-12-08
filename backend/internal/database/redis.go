package database

import (
	"context"
	"fmt"
	"time"

	"github.com/Alfred-mk/ircub/backend/internal/config"
	"github.com/redis/go-redis/v9"
)

func NewRedis(
	ctx context.Context,
	cfg config.RedisConfig,
) (*redis.Client, error) {

	client := redis.NewClient(&redis.Options{
		Addr:         cfg.Address(),
		Password:     cfg.Password,
		DB:           cfg.DB,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     10,
	})

	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("ping Redis: %w", err)
	}

	return client, nil
}
