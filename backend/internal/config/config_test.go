package config

import (
	"strings"
	"testing"
	"time"
)

func envOf(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func validProduction() map[string]string {
	return map[string]string{
		"APP_ENV":       "production",
		"DATABASE_URL":  "postgresql://u:p@db:5432/app",
		"JWT_SECRET":    strings.Repeat("s", 48),
		"METRICS_TOKEN": strings.Repeat("m", 24),
		"APP_URL":       "https://app.example.com/",
		"SMTP_URL":      "smtp://mail:587",
	}
}

func TestProductionRefusesUnsafeSettings(t *testing.T) {
	cases := map[string]struct {
		set     map[string]string
		wantErr string
	}{
		"placeholder secret":  {map[string]string{"JWT_SECRET": jwtSecretPlaceholder}, "JWT_SECRET"},
		"short secret":        {map[string]string{"JWT_SECRET": "short"}, "JWT_SECRET"},
		"public metrics":      {map[string]string{"METRICS_TOKEN": ""}, "METRICS_TOKEN"},
		"no SMTP":             {map[string]string{"SMTP_URL": ""}, "SMTP_URL"},
		"no APP_URL":          {map[string]string{"APP_URL": ""}, "APP_URL"},
		"SameSite=None plain": {map[string]string{"COOKIE_SAMESITE": "none", "COOKIE_SECURE": "false"}, "COOKIE_SAMESITE"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			values := validProduction()
			for key, value := range tc.set {
				values[key] = value
			}
			_, err := Parse(envOf(values))
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("want error about %s, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestProductionDefaults(t *testing.T) {
	cfg, err := Parse(envOf(validProduction()))
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.CookieSecure || cfg.DocsEnabled || cfg.LogFormat != "json" || cfg.ShutdownDrain != 5*time.Second {
		t.Fatalf("unsafe production defaults: %+v", cfg)
	}
	if cfg.AppURL != "https://app.example.com" {
		t.Fatalf("APP_URL not normalized: %q", cfg.AppURL)
	}
}

func TestParseDuration(t *testing.T) {
	for raw, want := range map[string]time.Duration{"900": 15 * time.Minute, "15m": 15 * time.Minute, "7d": 7 * 24 * time.Hour} {
		if got, ok := ParseDuration(raw); !ok || got != want {
			t.Errorf("ParseDuration(%q) = %v, %v", raw, got, ok)
		}
	}
	for _, raw := range []string{"", "0", "-5m", "1w", "1.5h"} {
		if _, ok := ParseDuration(raw); ok {
			t.Errorf("ParseDuration(%q) accepted", raw)
		}
	}
}
