package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Alfred-mk/ircub/backend/assessment/capture"
	"github.com/Alfred-mk/ircub/backend/assessment/concurrency"
	"github.com/Alfred-mk/ircub/backend/assessment/paymentapi"
	"github.com/Alfred-mk/ircub/backend/internal/billing"
	"github.com/Alfred-mk/ircub/backend/internal/config"
	"github.com/Alfred-mk/ircub/backend/internal/database"
	"github.com/gin-gonic/gin"
)

func main() {
	logger := slog.New(
		slog.NewJSONHandler(os.Stdout, nil),
	)

	if err := run(logger); err != nil {
		logger.Error("application stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	db, err := database.NewPostgres(ctx, cfg.Database)
	if err != nil {
		return err
	}
	defer db.Close()

	logger.Info("PostgreSQL connected")

	cache, err := database.NewRedis(ctx, cfg.Redis)
	if err != nil {
		return err
	}
	defer cache.Close()

	logger.Info("Redis connected")

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	if err := router.SetTrustedProxies(nil); err != nil {
		return err
	}

	// Liveness: confirms the API process is running.
	router.GET("/health/live", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": cfg.AppName,
		})
	})

	// Readiness: confirms dependencies are available.
	router.GET("/health/ready", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(
			c.Request.Context(),
			3*time.Second,
		)
		defer cancel()

		checks := gin.H{
			"postgres": "healthy",
			"redis":    "healthy",
		}

		status := "healthy"
		statusCode := http.StatusOK

		if err := db.Ping(ctx); err != nil {
			checks["postgres"] = "unavailable"
			status = "unhealthy"
			statusCode = http.StatusServiceUnavailable
		}

		if err := cache.Ping(ctx).Err(); err != nil {
			checks["redis"] = "unavailable"
			status = "degraded"

			if statusCode == http.StatusServiceUnavailable {
				status = "unhealthy"
			}
		}

		c.JSON(statusCode, gin.H{
			"status":       status,
			"dependencies": checks,
		})
	})

	api := router.Group("/api/v1")

	// Initialize billing module.
	tariffRepository := billing.NewPostgresTariffRepository(db)

	billingService := billing.NewService(tariffRepository)

	billingHandler := billing.NewHandler(
		billingService,
		logger,
	)

	billingHandler.RegisterRoutes(api)

	paymentHandler := &paymentapi.Handler{
		Processor: &concurrency.Processor{
			DB:     db,
			Logger: logger,
		},
		Secrets: map[string]string{
			"BANK": os.Getenv(
				"BANK_WEBHOOK_SECRET",
			),
			"MOBILE_MONEY": os.Getenv(
				"MOBILE_MONEY_WEBHOOK_SECRET",
			),
			"BULK": os.Getenv(
				"BULK_UPLOAD_SECRET",
			),
		},
	}

	paymentHandler.Register(api)

	captureHandler := &capture.Handler{
		DB: db,
		Processor: &concurrency.Processor{
			DB:     db,
			Logger: logger,
		},
	}

	captureHandler.Register(api)

	api.GET("/status", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"application": cfg.AppName,
			"version":     "0.1.0",
		})
	})

	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	serverErrors := make(chan error, 1)

	go func() {
		logger.Info(
			"API server started",
			"port", cfg.AppPort,
			"environment", cfg.AppEnv,
		)

		serverErrors <- server.ListenAndServe()
	}()

	shutdownCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil

	case <-shutdownCtx.Done():
		logger.Info("shutting down API server")
	}

	ctx, shutdownCancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer shutdownCancel()

	return server.Shutdown(ctx)
}
