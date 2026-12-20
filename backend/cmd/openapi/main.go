// Command openapi writes the API contract to openapi.json (the frontend
// generates its types from it). CI fails when the committed file is stale.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"react-golang/internal/app"
	"react-golang/internal/config"
)

func main() {
	out := "openapi.json"
	if len(os.Args) > 1 {
		out = os.Args[1]
	}
	// Placeholder values: building the spec connects to nothing.
	cfg, err := config.Parse(func(key string) string {
		return map[string]string{ //nolint:gosec // placeholders, nothing connects
			"DATABASE_URL": "postgresql://spec:spec@localhost:5432/spec",
			"JWT_SECRET":   "spec-only",
		}[key]
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	spec, err := app.OpenAPI(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	data, err := json.MarshalIndent(spec, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(out, append(data, '\n'), 0o644); err != nil { //nolint:gosec // public contract, committed to git
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println("wrote", out)
}
