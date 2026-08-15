# 📖 Perpustakaan — Sistem Peminjaman Buku

Aplikasi manajemen perpustakaan sederhana: mencatat **jenis (kategori) buku**, **judul buku**, **stok** per judul, **siapa yang meminjam**, **berapa banyak yang dipinjam**, dan kapan harus dikembalikan.

| Bagian | Teknologi |
|---|---|
| Backend | Go + pgx (PostgreSQL) |
| Frontend | React 18 + Vite |
| Penyimpanan | File JSON lokal (default, tanpa setup) **atau** PostgreSQL (opsional — mis. **Neon** free tier, data persisten lintas deploy) |

## Fitur

- **Dashboard** — ringkasan: jumlah kategori, judul, total stok, peminjam, peminjaman aktif, buku paling sering dipinjam.
- **Kategori Buku** — kelola jenis buku (Olahraga, Agama, Teknologi, Sains, Fiksi, dll).
- **Buku** — kelola judul buku: kategori, penulis, deskripsi, stok; kolom *tersedia* otomatis dihitung dari jumlah yang sedang dipinjam; filter per kategori.
- **Peminjam** — kelola data orang yang meminjam (nama, email, HP).
- **Peminjaman** — form pinjam (pilih buku + peminjam + jumlah + tanggal kembali) dengan **validasi stok**, daftar buku yang sedang dipinjam (termasuk penanda *terlambat*), dan proses **pengembalian** yang otomatis mengembalikan stok.

## Menjalankan

### 1. Backend (port 8080)

```bash
cd backend
go run ./cmd/perpustakaan
```

Server membaca `PORT` (default `8080`) dan `DATA_PATH` (default `data.json`).
Saat pertama kali dijalankan, aplikasi otomatis mengisi data contoh (12 buku dari 5 kategori + 5 peminjam + beberapa catatan peminjaman).

> Entry point ada di `backend/cmd/perpustakaan/main.go`; paket `perpustakaan`
> (di `backend/`) adalah library yang dipakai server standalone **dan** fungsi
> serverless Vercel (`api/[...all].go`).

### Pakai PostgreSQL (opsional — direkomendasikan untuk deploy)

Setel env **`DATABASE_URL`** dengan string koneksi PostgreSQL, misalnya dari **Neon** (free tier):

```bash
DATABASE_URL="postgresql://user:password@ep-example-xxxx.region.aws.neon.tech/perpustakaan?sslmode=require" go run ./cmd/perpustakaan
```

Saat `DATABASE_URL` ada, backend otomatis:
1. Membuat skema tabel & sequence (migrasi otomatis `CREATE TABLE IF NOT EXISTS`),
2. Mengisi data contoh bila database masih kosong,
3. Menyimpan semua data **persisten di database** — aman untuk deploy, tidak bergantung pada file lokal.

Tanpa `DATABASE_URL`, backend tetap memakai file JSON seperti sebelumnya (cocok untuk pengembangan lokal tanpa setup).

**Contoh test lokal dengan PostgreSQL** (format Npgsql bisa diterjemahkan — opsi `Pooling` dan `Include Error Detail` khusus Npgsql, tidak berlaku di Go):

```bash
# Npgsql:  Host=localhost;Port=5432;Database=PerpusGoDb;Username=appuser;Password=AppPass123
# Go/pgx:
DATABASE_URL="postgres://appuser:AppPass123@localhost:5432/PerpusGoDb?sslmode=disable" go run ./cmd/perpustakaan
```

Jika database belum ada, buat dulu dengan utility bawaan (konek via DB admin, mis. `postgres`):

```bash
PG_ADMIN_URL="postgres://appuser:AppPass123@localhost:5432/postgres?sslmode=disable" go run ./tools/mkdb
```

### Menjalankan unit test (PGStore)

Test berjalan di **database test terpisah** (bukan `PerpusGoDb`):

```bash
cd backend
go test ./...
```

Secara otomatis: membuat database sementara `perpustakaan_test_xxx` via `PG_ADMIN_URL` (default `appuser@localhost`), menjalankan seluruh test, lalu **menghapus database test** setelah selesai. Jika PostgreSQL tidak tersedia, test di-skip (tidak gagal).

Untuk memakai database test sendiri (mis. database terpisah di Neon/CI):

```bash
TEST_DATABASE_URL="postgresql://user:password@host/db_test?sslmode=require" go test ./...
```

Cakupan test: validasi stok (pinjam berlebih ditolak, stok per judul terpisah), pengembalian (dua kali dikembalikan ditolak, stok pulih), aturan hapus (kategori/buku/peminjam ber-riwayat tidak bisa dihapus), update stok di bawah jumlah yang dipinjam, kategori duplikat, proses seed, dan migrasi skema (idempotent + data tidak hilang).

### Migrasi skema berversi (PostgreSQL)

Perubahan struktur database dikelola lewat **`schema_migrations`** (`backend/migrations.go`): setiap migrasi punya nomor versi, nama, dan SQL. Saat server start, migrasi yang belum tercatat diterapkan otomatis — masing-masing dalam satu transaksi — tanpa perlu drop data.

```go
var migrations = []migration{
	{Version: 1, Name: "initial_schema", Up: `CREATE TABLE IF NOT EXISTS ...`},
	{Version: 2, Name: "index_loans_returned", Up: `CREATE INDEX IF NOT EXISTS ...`},
	// perubahan berikutnya: {Version: 3, Name: "...", Up: `ALTER TABLE ...`},
}
```

Untuk perubahan struktur ke depan, cukup tambahkan migrasi baru di akhir daftar lalu restart/deploy — sisanya ditangani otomatis. SQL migrasi harus idempotent (`IF NOT EXISTS` dst.) supaya aman di database yang sudah ada.

> Catatan: jika environment Anda sudah punya variabel `PORT`, set secara eksplisit, mis. `PORT=8080 go run .` (pada Windows PowerShell: `$env:PORT=8080; go run .`).

### 2. Frontend (port 5173)

```bash
cd frontend
npm install
npm run dev
```

Buka **http://localhost:5173**. Permintaan `/api/*` diteruskan (proxy Vite) ke backend di port 8080.

Validasi + commit + push sekali jalan (butuh bash): `./deploy.sh "Pesan commit"` — uji dulu tanpa commit dengan `./deploy.sh --dry-run`.

### Menjalankan dengan Docker (compose)

Seluruh aplikasi (PostgreSQL + backend Go + frontend nginx) dalam satu perintah:

```bash
docker compose up --build
# buka http://localhost:8080
```

- Data PostgreSQL tersimpan di volume `pgdata` → **persisten** walau container dihapus.
- Migrasi skema & seed berjalan otomatis saat backend start.
- Frontend (nginx) memproksi `/api` ke backend → same-origin, tanpa CORS.

Untuk VPS/cloud, tinggal copy folder project ke server lalu `docker compose up -d --build`
(atau push image ke registry: `docker build -t user/perpustakaan-backend ./backend`).

Catatan: backend container berjalan sebagai user non-root. Mode file JSON di dalam
container membutuhkan volume yang bisa ditulis — disarankan tetap pakai PostgreSQL
(`DATABASE_URL`) seperti di compose.

### Build produksi

```bash
cd backend && go build -o perpustakaan ./cmd/perpustakaan
cd frontend && npm run build   # hasil di frontend/dist

# Compile-check fungsi serverless Vercel (api/[...all].go)
bash scripts/check-vercel-function.sh
```

## REST API

| Method | Endpoint | Keterangan |
|---|---|---|
| GET | `/api/stats` | Ringkasan dashboard |
| GET / POST | `/api/categories` | Daftar / tambah kategori |
| DELETE | `/api/categories/{id}` | Hapus kategori (tidak bisa jika masih ada buku) |
| GET / POST | `/api/books` | Daftar / tambah buku (`?categoryId=` untuk filter) |
| PUT / DELETE | `/api/books/{id}` | Ubah / hapus buku |
| GET / POST | `/api/borrowers` | Daftar / tambah peminjam |
| PUT / DELETE | `/api/borrowers/{id}` | Ubah / hapus peminjam |
| GET / POST | `/api/loans` | Daftar / buat peminjaman |
| POST | `/api/loans/{id}/return` | Kembalikan buku (stok otomatis pulih) |
| DELETE | `/api/loans/{id}` | Hapus catatan peminjaman |

### Contoh membuat peminjaman

```bash
curl -X POST http://localhost:8080/api/loans \
  -H "Content-Type: application/json" \
  -d '{"bookId":"b2","borrowerId":"p3","quantity":2,"dueDate":"2026-08-30T00:00:00Z"}'
```

Jika jumlah melebihi stok tersedia, API mengembalikan `400` dengan pesan error.

## Deploy (publish ke internet)

> **Panduan langkah demi langkah dari nol sampai selesai ada di [`TERMINAL.md`](./TERMINAL.md)**
> (Neon → Vercel, lengkap dengan verifikasi & troubleshooting).

Arsitektur deploy sekarang **semua di Vercel** (satu project) + database Neon:

| Komponen | Tempat | Alasan |
|---|---|---|
| Database | **Neon** (free tier, serverless Postgres) | Data persisten di cloud, gratis, tanpa mengelola server DB |
| Backend | **Vercel** (fungsi serverless Go `api/[...all].go`) | Satu project dengan frontend — tanpa server terpisah, tanpa CORS |
| Frontend | **Vercel** (React/Vite statis) | Build & hosting gratis; `/api/*` di-handle fungsi Go di project yang sama |

Backend diubah menjadi **fungsi serverless** (`api/[...all].go` memanggil `ServeHTTP` dari paket `perpustakaan`), jadi tidak perlu server berjalan terus. Data tetap persisten di Neon — aman terhadap cold start & redeploy.

### Langkah deploy (Neon + Vercel)

1. **Buat database di Neon** (neon.tech → New Project). Salin **connection string** (tab *Connect* → *Connection string*):
   ```
   postgresql://neondb_owner:xxxx@ep-xxx-xxx.region.aws.neon.tech/neondb?sslmode=require
   ```
2. **Vercel** → *Add New* → *Project* → import repo ini.
   - **Root Directory: `.`** (root repo — jangan pilih `frontend`).
   - **Environment Variables**: isi **`DATABASE_URL`** = connection string Neon di atas. Hapus `PORT` (tidak dipakai serverless).
   - Build & fungsi Go dikonfigurasi otomatis lewat **`vercel.json`** di root.
3. **Deploy** — pertama kali, fungsi Go otomatis menjalankan migrasi skema + seed data ke Neon.
4. Buka URL Vercel (`https://<project>.vercel.app`) — aplikasi live, data tersimpan di Neon.

> ⚠️ Vercel membaca `.env.example` di root saat import — hanya **`DATABASE_URL`** yang perlu diisi; variabel lain sudah dikomentari agar tidak ikut terdeteksi.

### File konfigurasi siap pakai

- **`vercel.json`** (root) — konfigurasi satu project: `buildCommand` build frontend (`cd frontend && npm ci && npm run build`), `outputDirectory: frontend/dist`, fungsi Go `api/[...all].go` (maxDuration 30s, region `sin1` dekat Neon Singapore), dan **fallback SPA** (semua path non-`/api` → `index.html`).
- **`api/[...all].go`** — fungsi serverless catch-all: seluruh `/api/*` diteruskan ke routing aplikasi.
- **`go.mod`** (root) — modul Vercel: memakai paket backend via `replace peminjaman-buku => ./backend`.
- **`.env.example`** — dokumentasi variabel; hanya `DATABASE_URL` aktif (dipakai fungsi serverless), sisanya untuk mode lokal/Docker.
- **`scripts/check-vercel-function.sh`** — compile-check lokal fungsi `api/[...all].go` (Go lokal tidak bisa membangun file bernama kurung siku; skrip ini menyalinnya ke nama aman).

Alur cepat:

1. Buat database di **Neon**, salin connection string.
2. **Vercel** → import repo (root directory `.`) → isi env `DATABASE_URL` → Deploy.
3. Buka URL Vercel — aplikasi siap. `/api/*` ditangani fungsi Go di project yang sama (same-origin, tanpa CORS, tanpa env tambahan).

Alternatif **semua dalam satu VPS/Docker**: backend standalone (`cmd/perpustakaan`) + frontend build + PostgreSQL — lihat bagian *Menjalankan dengan Docker (compose)*.

## Struktur

```
api/
  [...all].go       # fungsi serverless Vercel: seluruh /api/* → ServeHTTP (paket perpustakaan)
backend/
  server.go         # Run() (server standalone) + ServeHTTP (entry point serverless, lazy init)
  cmd/perpustakaan/ # entry point binary standalone (go run ./cmd/perpustakaan)
  models.go         # struktur data (kategori, buku, peminjam, peminjaman)
  store_iface.go    # interface Store (dipakai handler, tidak peduli backend penyimpanannya)
  store.go          # JSONStore: penyimpanan file JSON + validasi bisnis
  pgstore.go        # PGStore: penyimpanan PostgreSQL (pgx) + migrasi skema otomatis
  migrations.go     # migrasi skema berversi (schema_migrations)
  seed.go           # katalog data contoh (dipakai kedua store)
  handlers.go       # routing & handler REST API
  tools/mkdb/       # utility membuat database (CREATE DATABASE via DB admin)
scripts/
  check-vercel-function.sh  # compile-check lokal api/[...all].go
frontend/
  src/
    App.jsx              # kerangka aplikasi + navigasi sidebar
    api.js               # klien HTTP ke backend (same-origin /api; VITE_API_URL opsional)
    components/          # Dashboard, Kategori, Buku, Peminjam, Peminjaman, Modal, Alert
    styles.css           # gaya global
vercel.json   # konfigurasi deploy Vercel (build frontend + fungsi Go + SPA fallback)
go.mod        # modul root Vercel (replace peminjaman-buku => ./backend)
```
