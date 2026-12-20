package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Behind N trusted proxies the client IP is the Nth address from the right:
// anything further left was written by the client and could be forged.
func TestClientIPIgnoresSpoofedForwardedFor(t *testing.T) {
	cases := []struct {
		name, forwarded string
		hops            int
		want            string
	}{
		{"no proxy trusts the peer only", "1.1.1.1", 0, "10.0.0.9"},
		{"one proxy", "203.0.113.7", 1, "203.0.113.7"},
		{"spoofed entry left of the real one", "6.6.6.6, 203.0.113.7", 1, "203.0.113.7"},
		{"two proxies", "6.6.6.6, 203.0.113.7, 10.0.0.2", 2, "203.0.113.7"},
		{"more hops than entries", "203.0.113.7", 5, "203.0.113.7"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.RemoteAddr = "10.0.0.9:5555"
			r.Header.Set("X-Forwarded-For", tc.forwarded)
			if got := clientIP(r, tc.hops); got != tc.want {
				t.Fatalf("clientIP = %q, want %q", got, tc.want)
			}
		})
	}
}
