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
go run .
```

Server membaca `PORT` (default `8080`) dan `DATA_PATH` (default `data.json`).
Saat pertama kali dijalankan, aplikasi otomatis mengisi data contoh (12 buku dari 5 kategori + 5 peminjam + beberapa catatan peminjaman).

### Pakai PostgreSQL (opsional — direkomendasikan untuk deploy)

Setel env **`DATABASE_URL`** dengan string koneksi PostgreSQL, misalnya dari **Neon** (free tier):

```bash
DATABASE_URL="postgresql://user:password@ep-example-xxxx.region.aws.neon.tech/perpustakaan?sslmode=require" go run .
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
DATABASE_URL="postgres://appuser:AppPass123@localhost:5432/PerpusGoDb?sslmode=disable" go run .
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
cd backend && go build -o perpustakaan .
cd frontend && npm run build   # hasil di frontend/dist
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
> (Neon → Render → Vercel, lengkap dengan verifikasi & troubleshooting).

Karena aplikasi ini terdiri dari backend Go dan frontend React, rekomendasi arsitektur deploy:

| Komponen | Tempat | Alasan |
|---|---|---|
| Database | **Neon** (free tier, serverless Postgres) | Data persisten, gratis, tanpa perlu mengelola server DB |
| Backend | **Render** / **Railway** / **Fly.io** (free tier) atau VPS | Menjalankan proses Go terus-menerus; data ada di Neon jadi restart aman |
| Frontend | **Vercel** / Netlify | Build Vite React gratis & mudah (hubungkan repo Git) |

### Langkah deploy dengan Neon (opsi paling umum)

1. **Buat database di Neon** (neon.tech → New Project). Salin **connection string** (tab *Connect* → *Connection string*, mode *Prisma/PSL* atau *SQL*):
   ```
   postgresql://neondb_owner:xxxx@ep-xxx-xxx.region.aws.neon.tech/neondb?sslmode=require
   ```
2. **Backend** di Render/Railway: buat service dari repo, perintah build `go build -o perpustakaan .`, perintah start `./perpustakaan`. Set env **`DATABASE_URL`** = connection string Neon di atas (dan `PORT` — platform menyediakannya). Data otomatis terseed & tersimpan di Neon.
3. **Frontend** di Vercel: `vercel` (atau hubungkan repo). Build otomatis `npm run build`. Set Environment Variable **`VITE_API_URL=https://perpustakaan-api.onrender.com`** — frontend sudah membaca variabel ini untuk memanggil API lintas domain (CORS backend sudah diizinkan).
4. Selesai — buka URL Vercel, aplikasi siap dipakai. Data peminjaman tersimpan di Neon dan tetap ada meskipun service backend di-restart/redeploy.

> ⚠️ Vercel sendiri adalah platform *serverless*: backend Go kita berupa server HTTP berjalan terus, jadi tetap lebih cocok di Render/Railway/Fly (atau VPS). Bagian yang tadinya tidak persisten — file JSON — kini **tidak lagi menjadi masalah** karena semua data disimpan di PostgreSQL (Neon).

### File konfigurasi siap pakai

- **`render.yaml`** — Blueprint Render untuk backend: build `go build`, start `./perpustakaan`, health check `/api/health`, dan `DATABASE_URL` dengan `sync: false` (Render meminta diisi saat setup Blueprint). Ada juga alternatif yang dikomentari: frontend ikut di Render (static site) atau pakai Render Postgres bawaan.
- **`.env.example`** — dokumentasi semua variabel (backend: `DATABASE_URL`, `PORT`, `DATA_PATH`; frontend: `VITE_API_URL`).
- **`frontend/.env.example`** — template env Vite (salin ke `frontend/.env` atau isi di dashboard Vercel).
- **`frontend/vercel.json`** — konfigurasi Vercel: **rewrite `/api/*` ke backend Render** (jadi `VITE_API_URL` tidak wajib) + **fallback SPA** (semua path lain → `index.html`).

Alur cepat:

1. Buat database di **Neon**, salin connection string.
2. **Render** → *New* → *Blueprint* → pilih repo → isi `DATABASE_URL` saat diminta (backend otomatis migrasi + seed). Dapatkan URL backend, mis. `https://perpustakaan-api.onrender.com`.
3. **Vercel** → import repo (root directory `frontend`).
4. **Pilih salah satu cara menghubungkan API:**
   - **Lewat rewrite (tanpa env var):** ubah `destination` di `frontend/vercel.json` menjadi URL backend Anda (default sudah `https://perpustakaan-api.onrender.com`). Keuntungan: same-origin, tidak ada CORS.
   - **Langsung (tanpa ubah file):** set env `VITE_API_URL` = URL backend Render di dashboard Vercel (panggilan API langsung, melewati satu hop).
5. Buka URL Vercel — aplikasi siap.

> ⚠️ Plan gratis Render membuat instance **tidur** setelah ~15 menit tanpa traffic (cold start beberapa detik saat dipanggil lagi).

Alternatif **semua dalam satu VPS**: jalankan `perpustakaan` binary dengan systemd (env `DATABASE_URL` menunjuk ke Neon), dan sajikan `frontend/dist` memakai Nginx/Caddy sebagai reverse proxy ke `localhost:8080`.

## Struktur

```
backend/
  main.go         # entry point: pilih penyimpanan (PostgreSQL jika DATABASE_URL ada, selain itu JSON)
  models.go       # struktur data (kategori, buku, peminjam, peminjaman)
  store_iface.go  # interface Store (dipakai handler, tidak peduli backend penyimpanannya)
  store.go        # JSONStore: penyimpanan file JSON + validasi bisnis
  pgstore.go      # PGStore: penyimpanan PostgreSQL (pgx) + migrasi skema otomatis
  seed.go         # katalog data contoh (dipakai kedua store)
  handlers.go     # routing & handler REST API
frontend/
  src/
    App.jsx              # kerangka aplikasi + navigasi sidebar
    api.js               # klien HTTP ke backend (baca VITE_API_URL saat deploy)
    components/          # Dashboard, Kategori, Buku, Peminjam, Peminjaman, Modal, Alert
    styles.css           # gaya global
```
