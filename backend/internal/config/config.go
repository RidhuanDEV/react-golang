// Package config loads and validates the environment once at startup.
// Anything invalid stops the process with a clear message (fail fast), so a
// misconfigured instance never starts serving traffic.
package config

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	jwtSecretPlaceholder      = "change-me-to-a-long-random-secret"
	minProductionSecretLength = 32
	minProductionMetricsToken = 16
	defaultAppURL             = "http://localhost:5173"
	defaultMailFrom           = "React Golang <no-reply@localhost>"
)

// Config is the validated runtime configuration. Build it with Load or Parse.
type Config struct {
	Production bool

	Port        int
	DatabaseURL string
	RedisURL    string

	JWTSecret       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	CookieSecure    bool
	CookieSameSite  http.SameSite

	CORSOrigins []string
	// TrustProxyHops is how many reverse proxies sit in front of the API.
	// 0 means the TCP peer address is the client IP.
	TrustProxyHops int

	RateLimitWindow time.Duration
	RateLimitMax    int

	LogLevel  string
	LogFormat string

	DocsEnabled    bool
	MetricsEnabled bool
	MetricsToken   string

	AppURL   string
	SMTPURL  string
	MailFrom string

	ShutdownDrain   time.Duration
	ShutdownTimeout time.Duration
}

// Load reads the process environment.
func Load() (Config, error) {
	return Parse(os.Getenv)
}

var (
	durationPattern = regexp.MustCompile(`^(\d+)([smhd]?)$`)
	postgresPattern = regexp.MustCompile(`^postgres(ql)?://`)
	smtpPattern     = regexp.MustCompile(`^smtps?://`)
)

// ParseDuration accepts "3600", "15m", "12h" or "7d" (seconds when no unit).
func ParseDuration(raw string) (time.Duration, bool) {
	match := durationPattern.FindStringSubmatch(strings.TrimSpace(raw))
	if match == nil {
		return 0, false
	}
	amount, err := strconv.Atoi(match[1])
	if err != nil || amount <= 0 {
		return 0, false
	}
	unit := map[string]time.Duration{"": time.Second, "s": time.Second, "m": time.Minute, "h": time.Hour, "d": 24 * time.Hour}[match[2]]
	return time.Duration(amount) * unit, true
}

// Parse validates the variables returned by getenv. Errors name the variable
// and say how to fix it.
func Parse(getenv func(string) string) (Config, error) {
	env := func(key string) string { return strings.TrimSpace(getenv(key)) }
	var errs []error
	fail := func(format string, args ...any) { errs = append(errs, fmt.Errorf(format, args...)) }

	cfg := Config{Production: env("APP_ENV") == "production"}

	cfg.DatabaseURL = env("DATABASE_URL")
	switch {
	case cfg.DatabaseURL == "":
		fail("DATABASE_URL is required. Copy .env.example to .env")
	case !postgresPattern.MatchString(cfg.DatabaseURL):
		fail("DATABASE_URL must be a PostgreSQL URL (postgresql://user:password@host:5432/db)")
	}

	cfg.JWTSecret = env("JWT_SECRET")
	switch {
	case cfg.JWTSecret == "":
		fail("JWT_SECRET is required. Copy .env.example to .env")
	case cfg.Production && (cfg.JWTSecret == jwtSecretPlaceholder || len(cfg.JWTSecret) < minProductionSecretLength):
		fail("JWT_SECRET must be a random value of at least %d characters in production", minProductionSecretLength)
	}

	duration := func(key string, fallback time.Duration) time.Duration {
		raw := env(key)
		if raw == "" {
			return fallback
		}
		d, ok := ParseDuration(raw)
		if !ok {
			fail("%s must look like 3600, 15m, 12h or 7d", key)
		}
		return d
	}
	boolean := func(key string, fallback bool) bool {
		switch env(key) {
		case "":
			return fallback
		case "true":
			return true
		case "false":
			return false
		}
		fail("%s must be true or false", key)
		return fallback
	}
	integer := func(key string, fallback, minimum int) int {
		raw := env(key)
		if raw == "" {
			return fallback
		}
		n, err := strconv.Atoi(raw)
		if err != nil || n < minimum {
			fail("%s must be a whole number >= %d", key, minimum)
			return fallback
		}
		return n
	}
	oneOf := func(key, fallback string, allowed ...string) string {
		raw := strings.ToLower(env(key))
		if raw == "" {
			return fallback
		}
		for _, candidate := range allowed {
			if raw == candidate {
				return raw
			}
		}
		fail("%s must be one of: %s", key, strings.Join(allowed, ", "))
		return fallback
	}

	cfg.Port = integer("PORT", 3000, 1)
	cfg.AccessTokenTTL = duration("JWT_EXPIRES_IN", 15*time.Minute)
	cfg.RefreshTokenTTL = duration("REFRESH_TOKEN_EXPIRES_IN", 7*24*time.Hour)

	cfg.CookieSecure = boolean("COOKIE_SECURE", cfg.Production)
	switch oneOf("COOKIE_SAMESITE", "strict", "strict", "lax", "none") {
	case "lax":
		cfg.CookieSameSite = http.SameSiteLaxMode
	case "none":
		cfg.CookieSameSite = http.SameSiteNoneMode
		if !cfg.CookieSecure {
			fail("COOKIE_SAMESITE=none requires COOKIE_SECURE=true (browsers reject it otherwise)")
		}
	default:
		cfg.CookieSameSite = http.SameSiteStrictMode
	}

	cfg.CORSOrigins = []string{defaultAppURL}
	if raw := env("CORS_ORIGIN"); raw != "" {
		cfg.CORSOrigins = nil
		for origin := range strings.SplitSeq(raw, ",") {
			if origin = strings.TrimSpace(origin); origin != "" {
				cfg.CORSOrigins = append(cfg.CORSOrigins, origin)
			}
		}
	}
	cfg.TrustProxyHops = integer("TRUST_PROXY", 0, 0)

	cfg.RateLimitWindow = time.Duration(integer("RATE_LIMIT_TTL_SECONDS", 60, 1)) * time.Second
	cfg.RateLimitMax = integer("RATE_LIMIT_MAX", 100, 1)

	cfg.LogLevel = oneOf("LOG_LEVEL", "info", "debug", "info", "warn", "error")
	defaultFormat := "text"
	if cfg.Production {
		defaultFormat = "json"
	}
	cfg.LogFormat = oneOf("LOG_FORMAT", defaultFormat, "json", "text")

	cfg.DocsEnabled = boolean("API_DOCS_ENABLED", !cfg.Production)
	cfg.MetricsEnabled = boolean("METRICS_ENABLED", true)
	cfg.MetricsToken = env("METRICS_TOKEN")
	if cfg.Production && cfg.MetricsEnabled && len(cfg.MetricsToken) < minProductionMetricsToken {
		// Metrics leak route names, traffic and runtime details: never public by accident.
		fail("set METRICS_TOKEN (at least %d characters) or METRICS_ENABLED=false in production", minProductionMetricsToken)
	}

	cfg.RedisURL = env("REDIS_URL")
	if cfg.RedisURL != "" && !strings.HasPrefix(cfg.RedisURL, "redis://") && !strings.HasPrefix(cfg.RedisURL, "rediss://") {
		fail("REDIS_URL must start with redis:// or rediss://")
	}

	cfg.AppURL = parseAppURL(env("APP_URL"), cfg.Production, fail)
	cfg.SMTPURL = env("SMTP_URL")
	switch {
	case cfg.SMTPURL != "" && !smtpPattern.MatchString(cfg.SMTPURL):
		fail("SMTP_URL must start with smtp:// or smtps://")
	case cfg.Production && cfg.SMTPURL == "":
		// Without email, password reset and verification silently never arrive.
		fail("SMTP_URL is required in production (password reset and email verification)")
	}
	cfg.MailFrom = env("MAIL_FROM")
	if cfg.MailFrom == "" {
		cfg.MailFrom = defaultMailFrom
	}

	// Load balancers need a few seconds to stop routing to a draining instance.
	defaultDrain := 0
	if cfg.Production {
		defaultDrain = 5
	}
	cfg.ShutdownDrain = time.Duration(integer("SHUTDOWN_DRAIN_SECONDS", defaultDrain, 0)) * time.Second
	cfg.ShutdownTimeout = time.Duration(integer("SHUTDOWN_TIMEOUT_SECONDS", 20, 1)) * time.Second

	return cfg, errors.Join(errs...)
}

// parseAppURL returns the public frontend URL (used in email links) without a trailing slash.
func parseAppURL(raw string, production bool, fail func(string, ...any)) string {
	if raw == "" {
		if production {
			fail("APP_URL (public frontend URL, e.g. https://app.example.com) is required in production")
		}
		return defaultAppURL
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		fail("APP_URL must be an absolute http(s) URL like https://app.example.com")
		return defaultAppURL
	}
	return u.Scheme + "://" + u.Host + strings.TrimRight(u.Path, "/")
}
