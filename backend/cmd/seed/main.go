// Command seed loads demo data: an ADMIN account with a published password
// (admin@example.com / Password123!) and sample content. It refuses to run
// with APP_ENV=production. Safe to run again (upserts).
package main

import (
	"context"
	"fmt"
	"os"

	"react-golang/internal/auth"
	"react-golang/internal/config"
	"react-golang/internal/platform/database"
)

const (
	adminEmail    = "admin@example.com"
	adminPassword = "Password123!"
)

// template-example:start
var sampleBerita = []struct{ title, slug, content, category string }{
	{"Arsitektur Modular dengan Go dan Monolith Modular 2026", "arsitektur-modular-dengan-go-dan-monolith-modular-2026",
		"Backend modern menuntut batas modul yang jelas, kontrak yang eksplisit dan type safety. Monolith modular dengan Go memberi deploy sederhana tanpa mengorbankan kemudahan memecah layanan ketika benar-benar dibutuhkan.", "Teknologi"},
	{"Transformasi FinTech: Strategi Adopsi Real-time Settlement", "transformasi-fintech-strategi-adopsi-realtime-settlement",
		"Lanskap perbankan digital bergerak ke arah zero-latency processing. Pelajari bagaimana sistem perbankan menerapkan event sourcing dan distributed ledger untuk settlement instan antar negara.", "Bisnis"},
	{"Evolusi Glassmorphism: Desain UI Futuristik & Accessible", "evolusi-glassmorphism-desain-ui-futuristik-accessible",
		"Prinsip depth, frosted backdrop blur, dan color luminosity dalam web modern. Bagaimana mengkombinasikan estetika premium tanpa mengorbankan performa GPU dan standar kontras aksesibilitas WCAG AAA.", "Desain"},
	{"Eksplorasi Bioinformatika: Terobosan Pemodelan Protein AI", "eksplorasi-bioinformatika-terobosan-pemodelan-protein-ai",
		"Algoritma deep learning generasi terbaru kini mampu memprediksi interaksi multimer protein dalam hitungan detik, mempercepat siklus riset penemuan obat baru hingga 10 kali lipat.", "Sains"},
	{"Seni Deep Work: Meningkatkan Fokus di Era Distraksi Digital", "seni-deep-work-meningkatkan-fokus-di-era-distraksi-digital",
		"Panduan teruji untuk insinyur perangkat lunak dan kreator konten dalam mengelola energi kognitif, memangkas context switching, dan mencapai puncak produktivitas harian yang berkelanjutan.", "Gaya Hidup"},
	{"Optimalisasi Sirkadian: Fondasi Vitalitas Mental & Fisik", "optimalisasi-sirkadian-fondasi-vitalitas-mental-fisik",
		"Penelitian neurologis terbaru mengungkap pentingnya sinkronisasi ritme sirkadian dengan pencahayaan alami untuk memaksimalkan neurogenesis, pemulihan seluler, dan kejernihan berpikir.", "Kesehatan"},
}

// template-example:end

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	if err := config.LoadDotEnv(".env"); err != nil {
		return err
	}
	// The seed creates an ADMIN with a published password: never on production data.
	if os.Getenv("APP_ENV") == "production" && os.Getenv("SEED_ALLOW_PRODUCTION") != "true" {
		return fmt.Errorf("refusing to seed demo data with APP_ENV=production (set SEED_ALLOW_PRODUCTION=true to override)")
	}
	ctx := context.Background()
	pool, err := database.Connect(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()

	hash, err := auth.HashPassword(adminPassword)
	if err != nil {
		return err
	}
	var adminID string
	err = pool.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, name, role, email_verified_at)
		VALUES ($1, $2, 'Admin Editor', 'ADMIN', now())
		ON CONFLICT (email) DO UPDATE SET role = 'ADMIN'
		RETURNING id`, adminEmail, hash).Scan(&adminID)
	if err != nil {
		return fmt.Errorf("seed admin: %w", err)
	}
	fmt.Printf("Admin ready: %s / %s (id %s)\n", adminEmail, adminPassword, adminID)

	// template-example:start
	for _, b := range sampleBerita {
		_, err := pool.Exec(ctx, `
			INSERT INTO berita (title, slug, content, category, is_published, author_id)
			VALUES ($1, $2, $3, $4, true, $5)
			ON CONFLICT (slug) DO UPDATE SET title = EXCLUDED.title, content = EXCLUDED.content, category = EXCLUDED.category`,
			b.title, b.slug, b.content, b.category, adminID)
		if err != nil {
			return fmt.Errorf("seed berita: %w", err)
		}
	}
	fmt.Printf("Seeded %d berita\n", len(sampleBerita))
	// template-example:end
	return nil
}
