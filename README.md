# 🌟 Fullstack Berita App (Go + React Glassmorphism)

Template fullstack production-ready: **Go REST API** (PostgreSQL, sesi JWT + refresh token, soft delete, audit log, OpenAPI, logging, metrics, job queue) dan **React 19 + Vite** SPA dengan **Strict TypeScript**. Versi Go dari template `react-nest`: kontrak API dan frontend-nya sama.

<!-- template-example:start -->
Contoh domain bawaannya adalah portal berita ("Berita") bertema **Glassmorphism**: CRUD artikel, draft, visibilitas per peran, trash & restore. Hapus contoh ini dengan `--remove-example` saat membuat proyek baru (lihat di bawah).
<!-- template-example:end -->

<!-- template-only:start -->
## 🧩 Membuat Proyek Baru dari Template Ini

Klik **Use this template** di GitHub (atau clone), lalu sekali saja di root repo:

```bash
node scripts/init-template.mjs --name toko-saya --title "Toko Saya" --remove-example
```

Script ini (Node 24 + Go, jalan di Windows/macOS/Linux):
- mengganti nama proyek di semua file (`react-golang`, `react_golang`, `React Golang`, brand UI), termasuk nama module Go, database, dan image Docker;
- menulis `backend/.env` dan `.env` (compose) dengan secret acak baru (`JWT_SECRET`, `METRICS_TOKEN`, password Grafana); file yang sudah ada tidak ditimpa;
- dengan `--remove-example`: menghapus domain contoh "Berita" (API, tabel di migration, UI, test UI, seed). Yang tetap ada: auth, sesi, keamanan akun, users, audit log, panel admin, dan semua infrastruktur;
- menjalankan `gofmt`, `go mod tidy`, `npm install` (root, frontend), meregenerasi `openapi.json` dan tipe frontend, lalu menghapus dirinya sendiri dan bagian khusus repo template (termasuk job CI `template-init`).

Wajib dijalankan di working tree git yang bersih, jadi hasilnya bisa dicek dengan `git diff` dan dibatalkan dengan `git restore . && git clean -fd`. Opsi lain: `--skip-install`, `--yes`, `--help`.

Untuk kontributor template: kode yang hanya milik contoh diberi pagar baris komentar `template-example:start` / `template-example:end` (dan `template-only:…` untuk bagian khusus repo template; komentar `//`, `#`, `--`, `<!-- -->`, `{/* */}` semua didukung). CI menjalankan script ini dengan dan tanpa `--remove-example`, lalu semua lint, test frontend, dan build harus tetap lulus.
<!-- template-only:end -->

---

## 🚀 Tech Stack

### Backend (`backend/`)
- **Bahasa:** Go 1.27, monolith modular (`internal/<modul>`), tanpa framework berat.
- **HTTP & OpenAPI:** `net/http` ServeMux + [huma v2](https://huma.rocks): handler bertipe, validasi dari struct tag, OpenAPI 3.1 dihasilkan dari kode, Swagger UI di `/api/docs`.
- **Database:** PostgreSQL 19 via [pgx v5](https://github.com/jackc/pgx) dengan SQL biasa (tanpa ORM). Migration SQL dengan [goose](https://github.com/pressly/goose), di-embed ke binary.
- **Job queue:** [River](https://riverqueue.com) di Postgres: email (verifikasi, reset password) dengan retry + backoff, dan pembersihan token terjadwal. Tidak butuh Redis.
- **Auth:** JWT HS256 (`golang-jwt/jwt/v5`, 15 menit, hanya di memori frontend) + refresh token opaque di cookie httpOnly (rotasi + deteksi reuse), bcrypt cost 12, account lockout.
- **Rate limit:** per IP, in-memory atau Redis (`go-redis`, opsional, fail-open).
- **Observability:** log JSON `log/slog` dengan `reqId`, Prometheus (`client_golang`) di `/api/metrics`, liveness/readiness, graceful shutdown.
- **Kualitas:** testing lewat API call ke dev server localhost (tanpa file unit test/e2e, lihat bagian Testing di [`AGENTS.md`](AGENTS.md)), golangci-lint v2.

### Frontend (`frontend/`)
- **Framework:** [React](https://react.dev/) 19, [Vite](https://vite.dev/) 8, [Tailwind CSS](https://tailwindcss.com/) 4, Node 24.
- **Pola:** services (HTTP) → hooks (state) → components (render); tipe API digenerate dari `backend/openapi.json`.
- **Kualitas:** ESLint, Vitest + Testing Library (happy-dom).

### AI Agents
- [`AGENTS.md`](AGENTS.md) (Codex, Cursor, Copilot, dll.) dan [`CLAUDE.md`](CLAUDE.md): aturan Go senior, system design, dan cara testing (API call ke localhost).
- `.claude/skills/`: `add-api-endpoint` (checklist endpoint Go proyek ini) plus `react-best-practices` ([vercel-labs/agent-skills](https://github.com/vercel-labs/agent-skills), MIT) dan `supabase-postgres-best-practices` ([supabase/agent-skills](https://github.com/supabase/agent-skills), MIT).

---

## ⚡ Menjalankan Proyek

Prasyarat: Go 1.27+, Node 24+, Docker (untuk Postgres/Redis/Mailpit).

```bash
# Root repo: infrastruktur lokal + git hook
docker compose up -d          # Postgres :5432, Redis :6379, Mailpit :1025 (UI http://localhost:8025)
npm install                   # sekali: pre-commit hook (gofmt + eslint pada file yang di-stage)

# Terminal 1: backend
cd backend
cp .env.example .env          # PowerShell: Copy-Item .env.example .env
go run ./cmd/migrate          # apply migration (sama seperti production)
go run ./cmd/seed             # akun demo admin@example.com / Password123! (+ contoh berita)
go run ./cmd/api              # http://localhost:3000, Swagger UI http://localhost:3000/api/docs

# Terminal 2: frontend
cd frontend
npm install
npm run dev                   # http://localhost:5173 (proxy /api ke :3000)
```

Email di development: isi `SMTP_URL=smtp://localhost:1025` di `backend/.env` lalu buka Mailpit; kalau kosong, isi email (termasuk link) ditulis ke log.

---

## 📑 API

Kontrak lengkap: `backend/openapi.json` (juga `/api/openapi.json` dan Swagger UI `/api/docs` di luar production).

| Area | Endpoint |
| --- | --- |
| Auth | `POST /api/auth/register`, `login`, `refresh`, `logout`, `password/forgot`, `password/reset`, `email/verify`, `email/verify/resend`, `GET /api/auth/me` |
| Users (ADMIN) | `GET /api/users`, `DELETE /api/users/{id}` (soft delete + cabut semua sesi), `PATCH /api/users/{id}/restore` |
| Audit log (ADMIN) | `GET /api/audit-logs` |
| Health | `GET /api/health` (liveness), `GET /api/health/ready` (readiness, 503 saat DB mati atau shutdown) |
<!-- template-example:start -->
| Berita | `GET/POST /api/berita`, `GET /api/berita/{id}`, `GET /api/berita/slug/{slug}`, `PATCH/DELETE /api/berita/{id}`, `GET /api/berita/deleted` + `PATCH /api/berita/{id}/restore` (ADMIN) |
<!-- template-example:end -->

Format error untuk semua endpoint:

```json
{ "statusCode": 400, "message": ["email: format email tidak valid"], "error": "Bad Request", "requestId": "0193f0c2-…" }
```

`message` berupa string, atau daftar pesan per field untuk error validasi. `requestId` sama dengan header `X-Request-Id` dan ada di setiap baris log request tersebut.

---

## 🛡️ Aturan Bisnis yang Dijaga

- **Soft delete di semua tabel bisnis:** hapus = isi `deleted_at`; trigger database menolak `DELETE`, foreign key `ON DELETE RESTRICT`; email/slug baris terhapus tetap ter-reserve; restore hanya ADMIN. Satu-satunya hard delete: refresh token dan token email yang sudah kedaluwarsa > 30 hari (job River tiap 6 jam, hanya di leader).
- **Audit log append-only** (trigger menolak UPDATE/DELETE), ditulis dalam transaksi yang sama dengan perubahannya.
- **Sesi:** refresh token dirotasi tiap refresh; token lama yang dipakai lagi setelah 10 detik mencabut seluruh family (indikasi pencurian). Reset password dan hapus akun mencabut semua sesi.
- **Akun:** 5 login gagal berturut-turut mengunci akun 15 menit (pesan error sama, tidak membocorkan keberadaan akun); reset password membuka kunci dan memverifikasi email.
- **Email** di-enqueue dalam transaksi yang sama dengan token-nya (tidak ada email tanpa token, atau sebaliknya), lalu dikirim worker dengan 5 percobaan (10s, 20s, 40s, 80s).

---

## 🚢 Production

> **Mau deploy ke server?** Ikuti [`DEPLOY.md`](DEPLOY.md): stack production dengan HTTPS (`compose.prod.yaml`), pipeline GitLab (`.gitlab-ci.yml`), checklist sebelum live, restore, dan rollback.

### Docker Compose (lokal / demo)

```bash
# Isi dulu JWT_SECRET (32+) dan METRICS_TOKEN (16+) di shell atau di file .env di root repo (jangan di-commit).
docker compose --profile full up -d --build
```

Menjalankan job `migrate`, API (http://localhost:3000), web nginx (http://localhost:8080), Prometheus (:9090), Alertmanager (:9093, alert dikirim ke Mailpit), Grafana (http://localhost:3001, dashboard API sudah ter-provision), dan backup harian `pg_dump` ke `./backups` (7 hari).

### Image

```bash
cd backend
docker build --target migrate -t app-migrate .   # 1. jalankan sekali per deploy, sebelum API baru naik
docker build -t app-api .                        # 2. API (boleh banyak replica), ~33 MB, distroless non-root
```

Binary statis tanpa shell; health check container memakai `/api healthcheck`. Migration tidak pernah dijalankan saat API start.

### Backup & restore

`ops/backup/pg-backup.sh` (service `db-backup`) membuat dump format custom. Restore ke database **baru**, cek isinya, baru alihkan: langkahnya di [`DEPLOY.md`](DEPLOY.md). Hindari `pg_restore --clean` ke database yang sedang dipakai. Untuk RPO menit, pakai PITR (WAL archiving) dari layanan Postgres terkelola.

### Environment variables (backend)

| Variable | Default | Keterangan |
| --- | --- | --- |
| `APP_ENV` | `development` | `production` mengaktifkan cek ketat di bawah |
| `DATABASE_URL` | wajib | `postgresql://user:pass@host:5432/db` (ukuran pool: `?pool_max_conns=…`) |
| `JWT_SECRET` | wajib | production: acak, 32+ karakter |
| `JWT_EXPIRES_IN` / `REFRESH_TOKEN_EXPIRES_IN` | `15m` / `7d` | detik atau `s/m/h/d` |
| `COOKIE_SECURE` / `COOKIE_SAMESITE` | `true` di production / `strict` | `none` butuh `COOKIE_SECURE=true` |
| `PORT` | `3000` | |
| `CORS_ORIGIN` | `http://localhost:5173` | daftar origin dipisah koma |
| `TRUST_PROXY` | `0` | jumlah proxy di depan API (IP klien dari `X-Forwarded-For`) |
| `RATE_LIMIT_TTL_SECONDS` / `RATE_LIMIT_MAX` | `60` / `100` | limit global per IP |
| `REDIS_URL` | kosong | opsional: rate limit bersama antar replica |
| `LOG_LEVEL` / `LOG_FORMAT` | `info` / `json` di production, `text` di dev | |
| `API_DOCS_ENABLED` | `false` di production | Swagger UI + spec |
| `METRICS_ENABLED` / `METRICS_TOKEN` | `true` / kosong | production: token 16+ wajib (atau matikan metrics) |
| `APP_URL` | `http://localhost:5173` | URL frontend untuk link email; wajib di production |
| `SMTP_URL` / `MAIL_FROM` | kosong | `smtp://` (STARTTLS jika ada) atau `smtps://`; wajib di production |
| `SHUTDOWN_DRAIN_SECONDS` / `SHUTDOWN_TIMEOUT_SECONDS` | `5` di production / `20` | jumlahnya harus < grace period orchestrator (30s) |

### CI

`.github/workflows/ci.yml`: golangci-lint, `go vet`, govulncheck (CVE di dependency yang benar-benar dipakai), `go build`, cek `openapi.json` dan `api.gen.ts` tidak basi, build image Docker, lint/test/build frontend, dan job `template-init`.

`.gitlab-ci.yml` menjalankan check backend dan frontend yang sama di GitLab, ditambah build image, uji migration di database kosong, dan deploy manual (lihat [`DEPLOY.md`](DEPLOY.md)). Hapus file CI yang tidak dipakai.

---

## 🔧 Perintah

| Tempat | Perintah |
| --- | --- |
| `backend/` | `go run ./cmd/api` · `go run ./cmd/migrate [status]` · `go run ./cmd/seed` · `go run ./cmd/openapi` · `golangci-lint run ./...` |
| `frontend/` | `npm run dev` · `npm run api:types` · `npm run lint` · `npm test` · `npm run build` |
| root | `docker compose up -d` · `docker compose --profile full up -d --build` |

Setelah mengubah request/response atau route: `go run ./cmd/openapi` lalu `npm run api:types`, commit kedua file hasil generate.

## ❓ Troubleshooting

- **API menolak start:** baca pesan error; tiap variabel yang salah disebutkan beserta cara memperbaikinya.
- **Login selalu 401 setelah beberapa percobaan:** akun terkunci 15 menit, atau rate limit IP (5/menit). Reset password membuka kunci.
- **Cookie refresh tidak tersimpan di http://localhost:** pastikan `COOKIE_SECURE` tidak `true` di development.
