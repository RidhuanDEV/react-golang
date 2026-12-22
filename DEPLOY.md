# Deploy ke Production

Panduan ini untuk satu server Linux (VPS) dengan Docker, di-deploy dari GitLab lewat SSH. Semua yang perlu diisi ada di sini; tidak ada nilai rahasia di repo.

```text
internet → caddy (HTTPS otomatis) → web (nginx, SPA) → api → postgres
```

| File | Fungsi |
| --- | --- |
| `compose.prod.yaml` | Stack production |
| `.env.production.example` | Contoh isi `.env` di server |
| `.gitlab-ci.yml` | Check → build image → deploy (tombol manual) |
| `ops/deploy/deploy.sh` | Dijalankan di server: backup → migration → ganti container → tunggu sehat |

## 1. Siapkan server (sekali per server)

Pakai server terpisah untuk staging dan production. Mulai dari RAM 2 GB; tambah jika menyalakan monitoring.

- [ ] Pasang Docker Engine dan plugin Compose ([docs.docker.com/engine/install](https://docs.docker.com/engine/install/)).
- [ ] Buat user deploy: `sudo useradd -m -s /bin/bash deploy && sudo usermod -aG docker deploy`. Grup `docker` setara root, jadi pakai user ini hanya untuk deploy.
- [ ] Buka hanya port 22, 80, dan 443 (TCP) serta 443 (UDP) di firewall server atau panel VPS. Catatan: port yang di-publish Docker melewati `ufw`; di stack ini hanya Caddy yang di-publish ke luar.
- [ ] Arahkan DNS A record domain ke IP server. Caddy mengambil sertifikat HTTPS sendiri setelah DNS aktif.
- [ ] Buat SSH key khusus deploy di komputer Anda, tanpa passphrase: `ssh-keygen -t ed25519 -f deploy_key -N ""`. Isi `deploy_key.pub` masuk ke `/home/deploy/.ssh/authorized_keys` di server.
- [ ] Sebagai user `deploy`, buat folder aplikasi: `mkdir -p ~/app && chmod 700 ~/app`.
- [ ] Salin `.env.production.example` ke `~/app/.env`, isi semua nilainya, lalu `chmod 600 ~/app/.env`. Deploy berhenti dengan pesan jelas jika ada nilai wajib yang kosong.
- [ ] Simpan salinan `.env` di password manager.

## 2. Siapkan GitLab (sekali per proyek)

**Settings → CI/CD → Variables**. Buat satu set untuk scope `staging` dan satu set untuk `production`. Centang **Protected** (branch default harus protected).

| Variable | Type | Contoh |
| --- | --- | --- |
| `DEPLOY_HOST` | Variable | `203.0.113.10` |
| `DEPLOY_USER` | Variable | `deploy` |
| `DEPLOY_PATH` | Variable | `/home/deploy/app` |
| `SSH_PRIVATE_KEY` | **File** | isi `deploy_key`, akhiri dengan baris kosong |
| `SSH_KNOWN_HOSTS` | **File** | hasil `ssh-keyscan <DEPLOY_HOST>`; cocokkan fingerprint-nya dengan server |

- [ ] Pastikan Container Registry proyek aktif, dan buat cleanup policy (**Settings → Packages and registries**) yang menyimpan minimal 10 tag terakhir untuk rollback.
- [ ] Pipeline build memakai Docker-in-Docker. Runner bawaan GitLab.com mendukungnya; runner sendiri perlu mode `privileged`.

Free tier punya 400 compute minutes per bulan. Karena itu image hanya di-build di branch default, bukan di setiap merge request.

## 3. Deploy

1. Merge ke branch default. Pipeline menjalankan check, build image, menguji migration di database kosong, lalu push image.
2. Klik **deploy-staging**, lalu jalankan checklist di bawah.
3. Klik **deploy-production** di pipeline yang sama, jadi image-nya persis sama.

Saat container API diganti, API tidak menjawab beberapa detik (sekitar 5 detik di pengujian). Jika pull, backup, atau migration gagal, versi lama tetap jalan. Migration jalan saat versi lama masih melayani request, jadi buat migration yang kompatibel dengan kode lama (tambah kolom dulu, hapus kolom di rilis berikutnya).

Deploy manual tanpa pipeline (di server, setelah `docker login`):
```bash
REGISTRY_IMAGE=registry.gitlab.com/<grup>/<proyek> IMAGE_TAG=<commit sha> sh ops/deploy/deploy.sh
```

### Admin pertama
Seed demo sengaja ditolak di production. Daftar lewat web, lalu di folder aplikasi di server:
```bash
docker compose exec postgres psql -U postgres -d react_golang -c "UPDATE users SET role='ADMIN' WHERE email='anda@domain.com'"
```
Logout dan login lagi setelahnya.

## 4. Checklist sebelum live

Jalankan di staging dulu, lalu ulangi di production.

- [ ] `https://<domain>` terbuka tanpa peringatan sertifikat, dan `http://` dialihkan ke `https://`.
- [ ] `https://<domain>/api/health/ready` menjawab `"status":"ok"`.
- [ ] `https://<domain>/api/metrics` dan `/api/docs` menjawab `404`.
- [ ] Daftar akun dengan email sungguhan (coba Gmail). Email verifikasi masuk inbox, bukan spam, dan link-nya mengarah ke domain Anda. Jika masuk spam, atur SPF, DKIM, dan DMARC di DNS.
- [ ] Lupa kata sandi: link masuk, password baru bisa dipakai, password lama ditolak.
- [ ] Refresh halaman setelah login: tetap login.
- [ ] Rate limit memakai IP asli: login salah 6 kali dari laptop sampai muncul "429", lalu pastikan HP di jaringan lain masih bisa login. Kalau HP ikut diblokir, ada CDN atau proxy lain di depan Caddy: sesuaikan `TRUST_PROXY` (jumlah proxy) dan `trusted_proxies` di Caddyfile.
- [ ] Uji restore (bagian 5) sudah pernah berhasil.
- [ ] Backup tersalin ke luar server.
- [ ] Ada pemantau uptime dari luar server yang memanggil `/api/health/ready` (mis. UptimeRobot).

## 5. Backup dan restore

Dump dibuat setiap hari dan sebelum setiap deploy, di `./backups`, disimpan `BACKUP_RETENTION_DAYS` hari. Backup di server yang sama hilang bersama servernya, jadi salin ke tempat lain, misalnya dengan cron dan [rclone](https://rclone.org):
```bash
0 4 * * * rclone copy /home/deploy/app/backups remote:nama-bucket/backups
```

Restore selalu ke database baru, jadi data yang sedang dipakai tidak tersentuh:
```bash
docker compose run --rm db-backup once      # simpan kondisi sekarang dulu
ls -lt backups                              # pilih file
docker compose exec -T postgres createdb -U postgres react_golang_restore
docker compose exec -T postgres pg_restore -U postgres -d react_golang_restore --no-owner --exit-on-error < backups/<file>.dump
# Cek isinya
docker compose exec postgres psql -U postgres -d react_golang_restore -c 'SELECT count(*) FROM users'
```
Untuk uji restore, berhenti di sini dan bersihkan dengan `docker compose exec postgres dropdb -U postgres react_golang_restore`. Untuk benar-benar pindah ke hasil restore:
```bash
docker compose stop api db-backup
docker compose exec -T postgres psql -U postgres \
  -c 'ALTER DATABASE react_golang RENAME TO react_golang_old' \
  -c 'ALTER DATABASE react_golang_restore RENAME TO react_golang'
docker compose start api db-backup
```
Database lama tetap ada sebagai `react_golang_old`.

Dengan dump harian, data hingga 24 jam terakhir bisa hilang. Jika itu tidak bisa diterima, pakai PostgreSQL managed yang punya point-in-time recovery.

## 6. Rollback

**Operate → Environments → production → Rollback**, atau jalankan ulang job deploy dari pipeline lama. Yang kembali hanya image dan file deploy. Migration **tidak** dibatalkan, jadi kode lama harus tetap cocok dengan skema baru.

## 7. Operasional

Di folder aplikasi, `docker compose` otomatis memakai `compose.prod.yaml` dan versi yang terakhir di-deploy.

```bash
docker compose ps
docker compose logs -f api
```

- **Migration gagal:** site tetap jalan dengan versi lama. Goose menjalankan tiap migration dalam satu transaksi, jadi migration yang gagal tidak meninggalkan perubahan (kecuali yang memakai `NO TRANSACTION`). Perbaiki file migration-nya lalu deploy lagi.
- **Ganti nilai `.env`:** edit `.env`, lalu `docker compose up -d`. Mengganti `JWT_SECRET` membuat access token lama ditolak; sesi pulih sendiri lewat refresh token. `POSTGRES_PASSWORD` harus diganti di database juga (`ALTER USER postgres PASSWORD '…'`).
- **Monitoring (opsional):** isi `COMPOSE_PROFILES=monitoring` dan `GRAFANA_ADMIN_PASSWORD` di `.env`, dan ganti penerima di `monitoring/alertmanager.yml` dengan SMTP atau Slack Anda (config bawaan hanya untuk demo). Buka Grafana lewat tunnel: `ssh -L 3001:127.0.0.1:3001 deploy@<server>`, lalu `http://localhost:3001`. Setelah mengubah config, jalankan `docker compose restart prometheus alertmanager`.
- **Update image dasar** (Postgres, Caddy): `docker compose pull && docker compose up -d`. Major version Postgres butuh dump dan restore, jangan langsung diganti.
