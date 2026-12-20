package ratelimit

import (
	"context"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"react-golang/internal/platform/metrics"
)

func TestMemoryStoreCountsPerWindow(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s := NewMemoryStore()
	s.now = func() time.Time { return now }
	ctx := context.Background()

	for want := 1; want <= 3; want++ {
		if got, _, _ := s.Hit(ctx, "login:1.2.3.4", time.Minute); got != want {
			t.Fatalf("hit %d counted as %d", want, got)
		}
	}
	if got, _, _ := s.Hit(ctx, "login:5.6.7.8", time.Minute); got != 1 {
		t.Fatal("clients must not share a window")
	}
	now = now.Add(time.Minute)
	if got, _, _ := s.Hit(ctx, "login:1.2.3.4", time.Minute); got != 1 {
		t.Fatal("a new window must start from zero")
	}
}

// Runs against a real Redis when REDIS_TEST_URL is set (CI does).
func TestRedisStoreSharesOneWindow(t *testing.T) {
	url := os.Getenv("REDIS_TEST_URL")
	if url == "" {
		t.Skip("REDIS_TEST_URL not set")
	}
	opts, err := redis.ParseURL(url)
	if err != nil {
		t.Fatal(err)
	}
	client := redis.NewClient(opts)
	t.Cleanup(func() { _ = client.Close() })
	ctx := context.Background()
	key := "test:" + time.Now().Format(time.RFC3339Nano)

	// Two replicas = two stores on one Redis: they count together.
	a, b := NewRedisStore(client), NewRedisStore(client)
	if n, _, err := a.Hit(ctx, key, time.Minute); err != nil || n != 1 {
		t.Fatalf("first hit: %d, %v", n, err)
	}
	n, resetIn, err := b.Hit(ctx, key, time.Minute)
	if err != nil || n != 2 || resetIn <= 0 || resetIn > time.Minute {
		t.Fatalf("second hit: %d, %v, %v", n, resetIn, err)
	}
}

// A Redis outage must degrade rate limiting, not take the API down.
func TestLimiterFailsOpen(t *testing.T) {
	client := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1})
	t.Cleanup(func() { _ = client.Close() })
	l := New(NewRedisStore(client), metrics.New(), slog.New(slog.DiscardHandler))
	if ok, _ := l.allow(context.Background(), Rule{"x", 1, time.Minute}, "1.2.3.4"); !ok {
		t.Fatal("request refused while the store is down")
	}
}
