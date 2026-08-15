# TERMINAL — Panduan Deploy dari Awal sampai Selesai

Panduan ini membawa aplikasi perpustakaan (backend Go + frontend React) dari repo lokal
ke internet menggunakan tiga layanan **free tier**:

| Komponen | Platform | Peran |
|---|---|---|
| Database | **Neon** | PostgreSQL serverless — data persisten |
| Backend | **Render** | Menjalankan binary Go (`/api/*`) |
| Frontend | **Vercel** | Menyajikan React (Vite) + proxy `/api` ke Render |

> Waktu pengerjaan ± 20–30 menit. Semua layanan gratis; tidak perlu kartu kredit.

---

## 0. Persiapan

### 0.1 Buat akun (sekali saja, semuanya gratis)
- [ ] GitHub — github.com
- [ ] Neon — neon.tech
- [ ] Render — render.com
- [ ] Vercel — vercel.com

### 0.2 Cek tool lokal
```bash
git --version      # wajib
node --version     # opsional (untuk test lokal)
go version         # opsional (untuk test lokal)
```

### 0.3 Commit & push repo ke GitHub

Kalau masih ada perubahan yang belum di-commit (mis. file Docker):

```bash
git status                       # lihat apa saja yang berubah
git add -A
git commit -m "Tambah konfigurasi Docker & deploy"
```

Buat repo kosong di GitHub (tanpa README — sudah ada), lalu:

```bash
git remote add origin https://github.com/NAMA-ANDA/perpustakaan.git
git push -u origin master
```

> Cabang hasil `git init` bernama `master`. Render & Vercel otomatis mendeteksi
> cabang default (master/main).

### 0.4 (Opsional) Validasi sebelum deploy
```bash
cd backend && go test ./...     # semua unit test harus PASS
cd ../frontend && npm ci && npm run build   # build Vite sukses
```

---

## 1. Database — Neon

### 1.1 Buat project
1. Login ke [neon.tech](https://neon.tech) → **Create a project**.
2. Nama: `perpustakaan` → pilih region terdekat (mis. **Singapore**) → **Create**.

### 1.2 Salin connection string
1. Di halaman project, buka tab **Connect**.
2. Pilih mode **Connection string** → salin seluruh string, contoh:

```
postgresql://neondb_owner:AbC123...@ep-cool-xxxx.ap-southeast-1.aws.neon.tech/neondb?sslmode=require
```

> Neon mewajibkan **SSL** — `sslmode=require` sudah ada di string; jangan dihapus.
> String ini **rahasia** — jangan di-commit ke git (sudah diamankan `.gitignore`).

### 1.3 (Opsional) Tes koneksi
```bash
psql "postgresql://neondb_owner:AbC123...@ep-....neon.tech/neondb?sslmode=require" -c "SELECT version();"
```

---

## 2. Backend — Render

### 2.1 Deploy lewat Blueprint (disarankan)

Repo ini sudah punya `render.yaml` (build Go, health check `/api/health`,
`DATABASE_URL` dengan `sync: false`).

1. [render.com](https://render.com) → **New** → **Blueprint**.
2. Pilih repo `perpustakaan` → Render membaca `render.yaml`.
3. Saat diminta, isi **`DATABASE_URL`** dengan connection string Neon dari langkah 1.2
   (nilai ini hanya diminta saat setup awal) → **Apply**.
4. Tunggu build & deploy (1–3 menit). Nama service dari `render.yaml` adalah
   `perpustakaan-api`, URL-nya: `https://perpustakaan-api.onrender.com`.

### 2.2 Verifikasi backend

```bash
curl https://perpustakaan-api.onrender.com/api/health
# → {"status":"ok"}

curl https://perpustakaan-api.onrender.com/api/stats
# → {"totalCategories":5,"totalBooks":12,...}
```

Cek **Logs** di dashboard Render — seharusnya terlihat:

```
Migrasi 1 (initial_schema) diterapkan
Migrasi 2 (index_loans_returned) diterapkan
Penyimpanan: PostgreSQL (DATABASE_URL)
```

> Migrasi skema & seed data (12 buku, 5 kategori, 5 peminjam) otomatis jalan
> saat pertama kali backend start.

### 2.3 Alternatif: deploy manual (tanpa Blueprint)

Kalau tidak memakai `render.yaml`:

1. **New** → **Web Service** → pilih repo.
2. **Root Directory**: `backend`
3. **Runtime**: `Go` · **Build Command**: `go build -o perpustakaan` · **Start Command**: `./perpustakaan`
4. **Environment**: tambah `DATABASE_URL` = connection string Neon.
5. **Create Web Service**. Health check: set **Health Check Path** ke `/api/health`.

---

## 3. Frontend — Vercel

### 3.1 Import repo
1. [vercel.com](https://vercel.com) → **Add New** → **Project** → import repo `perpustakaan`.
2. Atur konfigurasi:
   - **Root Directory**: `frontend`
   - **Framework Preset**: `Vite` (terdeteksi otomatis)
   - Build & Output: biarkan otomatis (`npm run build`, `dist`)
3. **Deploy**. URL hasilnya: `https://perpustakaan-XXXX.vercel.app`.

### 3.2 Hubungkan frontend ke backend — pilih **salah satu**:

**Opsi A — via rewrite (tanpa env var, disarankan)**

File `frontend/vercel.json` sudah memproksi `/api/*` ke backend:

```json
{ "source": "/api/:path*", "destination": "https://perpustakaan-api.onrender.com/api/:path*" }
```

1. Pastikan `destination` memakai URL Render Anda (ganti jika nama service berbeda).
2. Commit & push — Vercel otomatis redeploy:
   ```bash
   git add frontend/vercel.json
   git commit -m "Arahkan /api ke backend Render"
   git push
   ```

**Opsi B — via env var `VITE_API_URL` (tanpa mengubah file)**

1. Vercel → Project → **Settings** → **Environment Variables**.
2. Tambah: `VITE_API_URL` = `https://perpustakaan-api.onrender.com`
   (Production, Preview, Development).
3. **Redeploy** (Deployments → … → Redeploy).

> Keuntungan Opsi A: same-origin (tidak ada CORS sama sekali).
> Opsi B: panggilan API langsung ke backend (CORS backend sudah diizinkan `*`).

---

## 4. Verifikasi end-to-end

1. Buka URL Vercel Anda di browser.
2. **Dashboard** — angka statistik terisi dari database Neon (5 kategori, 12 buku, 58 stok).
3. Menu **Buku** → catat stok "Laskar Pelangi" (8).
4. Menu **Peminjaman** → pinjam 2 eksemplar "Laskar Pelangi" oleh Andi Wijaya.
   - Cek **Buku**: stok tersedia jadi 6. Cek **Peminjaman**: muncul di "Sedang Dipinjam".
5. Klik **Kembalikan** → pindah ke "Riwayat Pengembalian", stok kembali 8.
6. (Opsional) Cek database langsung di Neon → tab **Tables** → tabel `loans` berisi catatan.

Kalau semua berjalan — **aplikasi sudah live.** 🎉

---

## 5. Perbarui aplikasi di kemudian hari

```bash
# ubah kode, lalu:
git add -A && git commit -m "Deskripsi perubahan" && git push
```

Render & Vercel otomatis redeploy pada setiap push ke cabang default.
Perubahan struktur database cukup ditambahkan sebagai migrasi baru di
`backend/migrations.go` — diterapkan otomatis saat backend start, tanpa drop data.

---

## 6. Batasan free tier & catatan penting

| Platform | Batasan yang perlu diketahui |
|---|---|
| **Render** (free) | Instance **tidur setelah ±15 menit tanpa traffic** → request pertama lambat (cold start beberapa detik). Bisa diatasi dengan ping berkala atau upgrade. |
| **Neon** (free) | ~0,5 GB penyimpanan & kuota jam komputasi per bulan. Database kecil seperti ini jauh di bawah batas. Jika kuota habis, branch berhenti sementara — restart dari dashboard. |
| **Vercel** (Hobby) | Bandwidth & jumlah deployment terbatas tapi cukup untuk aplikasi ini. |

### Troubleshooting

| Gejala | Penyebab & solusi |
|---|---|
| Backend tidak start, log `FATAL: database ... does not exist` | `DATABASE_URL` salah/kosong. Cek lagi string Neon (termasuk `sslmode=require`). |
| Backend `connection refused` / timeout | Pastikan Neon project dalam status *Active* dan string memakai host `ep-...neon.tech` yang benar. |
| Frontend tampil tapi data kosong / error fetch | Backend masih cold start (tunggu & refresh), atau `VITE_API_URL`/rewrite salah. Buka DevTools → Network untuk melihat status request `/api/*`. |
| Halaman 404 saat refresh di Vercel | Sudah diatasi fallback SPA di `vercel.json` (semua path → `index.html`). |
| Error CORS (hanya Opsi B) | Pastikan memakai `VITE_API_URL` penuh tanpa slash di akhir (backend sudah izinkan semua origin). |
| Test `go test` gagal di CI | Butuh PostgreSQL: set `TEST_DATABASE_URL` atau `PG_ADMIN_URL` (lihat README → unit test). |

### Biaya

Semua komponen di atas **gratis**. Biaya hanya muncul jika meng-upgrade plan
(mis. Render agar tidak tidur, Neon lebih besar, Vercel Pro).
