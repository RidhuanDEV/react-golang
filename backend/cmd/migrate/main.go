// Command migrate applies pending database migrations, then exits. Run it once
// per release before starting the new API version (the compose "migrate" job,
// a Kubernetes Job, a CI deploy step). It never resets or drops anything.
package main

import (
	"context"
	"fmt"
	"os"

	"react-golang/internal/config"

	"react-golang/internal/platform/database"
	"react-golang/migrations"
)

func main() {
	if err := config.LoadDotEnv(".env"); err != nil {
		fmt.Fprintln(os.Stderr, "error: read .env:", err)
		os.Exit(1)
	}
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		fmt.Fprintln(os.Stderr, "error: DATABASE_URL is required")
		os.Exit(1)
	}
	ctx := context.Background()
	pool, err := database.Connect(ctx, url)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	defer pool.Close()

	if len(os.Args) > 1 && os.Args[1] == "status" {
		statuses, err := migrations.Status(ctx, pool)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		for _, s := range statuses {
			fmt.Printf("%-8s %s\n", s.State, s.Source.Path)
		}
		return
	}
	if err := migrations.Up(ctx, pool); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println("migrations applied")
}
