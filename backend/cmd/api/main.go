// Command api serves the HTTP API and runs the background job workers.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"

	"react-golang/internal/app"
	"react-golang/internal/config"
	"react-golang/internal/platform/database"
	"react-golang/internal/platform/logging"
)

func main() {
	// `api healthcheck` lets the container image (no shell, no curl) probe itself.
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck())
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	if err := config.LoadDotEnv(".env"); err != nil {
		return fmt.Errorf("read .env: %w", err)
	}
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("invalid configuration:\n%w", err)
	}
	logger := logging.New(os.Stdout, cfg.LogFormat, cfg.LogLevel)
	slog.SetDefault(logger)

	ctx := context.Background()
	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}

	var redisClient *redis.Client
	if cfg.RedisURL != "" {
		opts, err := redis.ParseURL(cfg.RedisURL)
		if err != nil {
			return fmt.Errorf("parse REDIS_URL: %w", err)
		}
		// Rate limits fail open: a Redis outage must not take the API down,
		// so the app starts even if Redis is unreachable right now.
		redisClient = redis.NewClient(opts)
	}

	a, err := app.New(cfg, logger, pool, redisClient)
	if err != nil {
		return err
	}
	return a.Run(ctx)
}

func healthcheck() int {
	port := 3000
	if raw := os.Getenv("PORT"); raw != "" {
		p, err := strconv.Atoi(raw)
		if err != nil {
			return 1
		}
		port = p
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	url := fmt.Sprintf("http://127.0.0.1:%d/api/health/ready", port)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil) //nolint:gosec // loopback probe of this process

	if err != nil {
		return 1
	}
	res, err := http.DefaultClient.Do(req) //nolint:gosec // loopback probe of this process
	if err != nil {
		return 1
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
