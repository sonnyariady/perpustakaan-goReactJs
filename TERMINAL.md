# TERMINAL — Panduan Deploy dari Awal sampai Selesai

Panduan ini membawa aplikasi perpustakaan (backend Go + frontend React) dari repo lokal
ke internet menggunakan **dua** layanan **free tier**:

| Komponen | Platform | Peran |
|---|---|---|
| Database | **Neon** | PostgreSQL serverless — data persisten |
| Backend | **Vercel** | Fungsi serverless Go (`api/[...all].go`) — menangani seluruh `/api/*` |
| Frontend | **Vercel** | React (Vite) statis — **satu project** dengan backend, jadi same-origin tanpa CORS |

> Waktu pengerjaan ± 15–20 menit. Semua layanan gratis; tidak perlu kartu kredit.
> Backend TIDAK memakai server berjalan terus — diubah menjadi fungsi serverless,
> sehingga Vercel cukup untuk semuanya.

---

## 0. Persiapan

### 0.1 Buat akun (sekali saja, semuanya gratis)
- [ ] GitHub — github.com (repo: `sonnyariady/perpustakaan-goReactJs`)
- [ ] Neon — neon.tech
- [ ] Vercel — vercel.com

### 0.2 Cek tool lokal
```bash
git --version      # wajib
node --version     # opsional (untuk test lokal)
go version         # opsional (untuk test lokal)
```

### 0.3 Pastikan repo sudah ter-push ke GitHub

```bash
git status                       # harus bersih (atau commit dulu)
git push -u origin master
```

> Cabang lokal bernama `master` — Vercel otomatis mendeteksi cabang default.

### 0.4 (Opsional) Validasi sebelum deploy
```bash
cd backend && go test ./...                     # semua unit test harus PASS
bash scripts/check-vercel-function.sh           # fungsi serverless Go terkompilasi
cd frontend && npm ci && npm run build          # build Vite sukses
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
> Driver kita (pgx) menerima string ini apa adanya (termasuk host `-pooler` dan
> parameter `channel_binding=require` jika ada).
> String ini **rahasia** — jangan di-commit ke git (sudah diamankan `.gitignore`),
> dan jangan ditempel di kode.

---

## 2. Deploy — Vercel (satu project: frontend + fungsi Go)

Repo ini sudah dikonfigurasi lewat **`vercel.json`** di root + fungsi **`api/[...all].go`**:
- buildCommand build frontend: `cd frontend && npm ci && npm run build`
- output: `frontend/dist`
- fungsi Go menangani seluruh `/api/*` (migrasi + seed otomatis saat pertama jalan)
- fallback SPA: semua path non-`/api` → `index.html` (refresh/deep-link tidak 404)
- fungsi di-pin ke region `sin1` (Singapore — dekat Neon), maxDuration 30s

### 2.1 Import repo

1. [vercel.com](https://vercel.com) → **Add New** → **Project** → import repo
   `perpustakaan-goReactJs`.
2. **Root Directory: `.`** (root repo — **jangan** pilih `frontend`).
   - Build & Output Settings boleh dibiarkan — `vercel.json` sudah mengaturnya
     (jika diminta, **Framework Preset: Other**).
3. Bagian **Environment Variables**:
   - **`DATABASE_URL`** = connection string Neon dari langkah 1.2 → **ini satu-satunya
     yang wajib**.
   - Hapus variabel lain yang terdeteksi (mis. `PORT`, `DATA_PATH`, `VITE_API_URL` —
     tidak dipakai di arsitektur ini; `.env.example` sudah dikomentari sehingga
     seharusnya hanya `DATABASE_URL` yang muncul).
4. **Deploy**.

### 2.2 Verifikasi backend (fungsi Go)

```bash
curl https://<project>.vercel.app/api/stats
# → {"totalCategories":5,"totalBooks":12,...}
```

Deploy pertama menjalankan **migrasi skema + seed data** (12 buku, 5 kategori,
5 peminjam) ke Neon secara otomatis. Cek di **Neon → Tables** → tabel
`schema_migrations` berisi versi 1 & 2.

### 2.3 Troubleshooting singkat

| Gejala | Solusi |
|---|---|
| `/api/stats` mengembalikan 500 | `DATABASE_URL` kosong/salah di Environment Variables → perbaiki → **Redeploy** (Deployments → ⋯ → Redeploy). |
| Request pertama lambat (5–10 detik) | Normal: cold start Vercel + Neon free tier yang sempat tidur. Request berikutnya cepat. |
| Halaman muncul tapi data kosong | Buka DevTools → Network → cek status request `/api/*` (harus 200). |

---

## 3. Verifikasi end-to-end

1. Buka URL Vercel Anda di browser.
2. **Dashboard** — angka statistik terisi dari database Neon (5 kategori, 12 buku, 58 stok).
3. Menu **Buku** → catat stok "Laskar Pelangi" (8).
4. Menu **Peminjaman** → pinjam 2 eksemplar "Laskar Pelangi" oleh Andi Wijaya.
   - Cek **Buku**: stok tersedia jadi 6. Cek **Peminjaman**: muncul di "Sedang Dipinjam".
5. Klik **Kembalikan** → pindah ke "Riwayat Pengembalian", stok kembali 8.
6. (Opsional) Cek database langsung di Neon → tab **Tables** → tabel `loans` berisi catatan.

Kalau semua berjalan — **aplikasi sudah live.** 🎉

---

## 4. Perbarui aplikasi di kemudian hari

```bash
# ubah kode, lalu:
git add -A && git commit -m "Deskripsi perubahan" && git push
```

Vercel otomatis redeploy pada setiap push ke cabang default (atau via CI — bagian 8).
Perubahan struktur database cukup ditambahkan sebagai migrasi baru di
`backend/migrations.go` — diterapkan otomatis saat fungsi Go start, tanpa drop data.

---

## 5. Batasan free tier & troubleshooting

| Platform | Batasan yang perlu diketahui |
|---|---|
| **Vercel** (Hobby) | Fungsi **cold start** setelah idle (beberapa detik untuk request pertama). Bandwidth & jumlah deployment terbatas tapi cukup untuk aplikasi ini. |
| **Neon** (free) | Compute **tidur setelah ±5 menit tanpa traffic** → request pertama sedikit lebih lambat (otomatis bangun). ~0,5 GB penyimpanan & kuota jam komputasi per bulan — database kecil ini jauh di bawah batas. |

### Troubleshooting

| Gejala | Penyebab & solusi |
|---|---|
| `/api/*` error `500` di Vercel | `DATABASE_URL` kosong/salah (periksa Environment Variables) atau Neon dalam status *Active*. Perbaiki → Redeploy. |
| Request pertama lambat | Cold start Vercel + Neon tidur — normal. Bisa dikurangi dengan ping berkala (bagian 7). |
| Halaman 404 saat refresh | Sudah diatasi fallback SPA di `vercel.json` (semua path non-`/api` → `index.html`). |
| Test `go test` gagal di CI | Butuh PostgreSQL: workflow CI sudah menyediakan service PostgreSQL; lokal set `TEST_DATABASE_URL` atau `PG_ADMIN_URL` (lihat README → unit test). |

### Biaya

Semua komponen di atas **gratis**. Biaya hanya muncul jika meng-upgrade plan
(mis. Neon lebih besar, Vercel Pro).

---

## 6. Rollback — kembali ke deploy sebelumnya

### 6.1 Vercel (seluruh aplikasi — frontend + fungsi Go)

1. Project → tab **Deployments**.
2. Cari deployment sukses yang ingin dipakai (yang lama).
3. Klik menu **⋯** → **Promote to Production**.
   - Production langsung memakai versi itu — selesai dalam hitungan detik, tanpa commit baru.
4. Alternatif via git: `git revert <hash>` lalu push → Vercel auto redeploy.

### 6.2 Rollback yang melibatkan migrasi database

Migrasi di project ini bersifat **aditif & idempotent** (`CREATE ... IF NOT EXISTS`,
`ADD COLUMN`), jadi: **rollback kode aman** — kode lama tetap jalan walau tabel/kolom
baru sudah ada di database. `schema_migrations` mencatat versi, dan versi yang sudah
diterapkan tidak dijalankan ulang.

Jika suatu saat ada migrasi **destruktif** (DROP / RENAME), lakukan penyesuaian manual
lewat **Neon → SQL Editor** sebelum/bersamaan dengan rollback kode.

---

## 7. Monitoring & keep-awake (free tier)

Di serverless, tidak ada "instance tidur" seperti Render — fungsi Vercel mengecil ke nol
saat tidak dipakai, dan **cold start** adalah satu-satunya biaya. Agar aplikasi terasa
responsif (dan Neon tidak lama tidur), bisa **ping berkala** ke `/api/stats`.

### 7.1 Opsi keep-awake

| Opsi | Interval | Catatan |
|---|---|---|
| **UptimeRobot** (gratis) | 5–10 menit | 50 monitor gratis + notifikasi email/Telegram/Slack. Paling simpel. |
| **cron** lokal/VPS | 5–10 menit | `*/10 * * * * curl -sf https://<project>.vercel.app/api/stats >/dev/null` |
| **GitHub Actions** terjadwal | 10–14 menit | Gratis untuk repo publik; contoh lengkap di bawah. |

Contoh `.github/workflows/keep-alive.yml`:

```yaml
name: Keep Alive
on:
  schedule:
    - cron: "*/14 * * * *"
  workflow_dispatch: {}

jobs:
  ping:
    runs-on: ubuntu-latest
    steps:
      - name: Ping API (cek server + database)
        run: curl -sf https://<project>.vercel.app/api/stats || exit 1
```

> Ganti `<project>` dengan nama project Vercel Anda. Ping memakai kuota Neon juga,
> tapi sangat kecil (satu query `stats` per ping).

### 7.2 Endpoint yang dipantau

| Endpoint | Arti |
|---|---|
| `GET /api/health` | Fungsi hidup (liveness). |
| `GET /api/stats` | Fungsi **dan** database sehat (readiness) — **lebih disarankan**, karena `health` tidak menyentuh database. |

### 7.3 Notifikasi & alur tanggap

1. Monitor mendeteksi turun → buka **Vercel → Functions/Logs** atau **Neon → Monitoring**
   untuk melihat penyebab (mis. `FATAL` koneksi DB).
2. Jika akibat perubahan terbaru → **Rollback** (bagian 6).
3. Setelah hijau kembali, perbaiki kode di branch dan deploy ulang.

---

## 8. Auto-deploy via GitHub Actions (hanya jika CI lulus)

Workflow `.github/workflows/ci.yml` membuat alur otomatis:

```
push/PR → [Backend: go vet + go test (dengan PostgreSQL) + compile-check fungsi]
        → keduanya harus HIJAU
        → [Frontend: npm ci + npm run build]
        → Deploy ke Vercel (dari root repo, hanya jika semua job lulus)
```

- **PR** → hanya test & build (tidak deploy).
- **Push ke `master`/`main`** → test & build, dan jika lulus **baru** deploy produksi.

### 8.1 Sekali setup — Vercel

1. **Matikan auto-deploy bawaan Vercel** (supaya tidak double-deploy sebelum CI):
   Project → **Settings → Git** → matikan **Automatic Deployments**.
2. **Buat token**: vercel.com → Account → **Settings → Tokens** → *Create Token* (scope: full).
3. **Ambil Org ID & Project ID** — dari folder lokal yang sudah `vercel link`:
   ```bash
   npx vercel link   # di root repo (atau folder mana pun), pilih project Vercel yang sama
   cat .vercel/repo.json   # berisi orgId dan projectId (versi CLI baru; dulu project.json)
   ```
   (Folder `.vercel/` sudah masuk `.gitignore`.)
4. **Tambahkan secrets di GitHub**: repo → **Settings → Secrets and variables → Actions** →
   buat `VERCEL_TOKEN`, `VERCEL_ORG_ID`, `VERCEL_PROJECT_ID`.

> Catatan: job deploy Vercel memakai `vercel pull` + `vercel deploy --prod` dari **root repo** —
> build dijalankan oleh **server Vercel** (bukan `--prebuilt`, yang bermasalah untuk fungsi Go:
> error `ENOENT ... bootstrap`). Pastikan project Vercel memakai Root Directory `.` (bagian 2.1).

### 8.2 Verifikasi alur

1. Push perubahan:
   ```bash
   git add -A && git commit -m "fix: ..." && git push
   ```
2. Buka GitHub → tab **Actions** → workflow `CI` berjalan: test-backend → build-frontend → deploy.
3. Vercel: deployment produksi baru muncul setelah job deploy selesai (tanpa
   double-deploy karena Automatic Deployments dimatikan).
4. Buka URL Vercel → data dari Neon, versi terbaru.

### 8.3 Troubleshooting auto-deploy

| Gejala | Solusi |
|---|---|
| Job `deploy` gagal di Vercel | Cek secrets `VERCEL_TOKEN`/`VERCEL_ORG_ID`/`VERCEL_PROJECT_ID`; pastikan project memakai Root Directory `.` dan sudah `vercel link`. |
| Double deploy (Vercel deploy 2×) | Automatic Deployments Vercel masih aktif — matikan (8.1 langkah 1). |
| CI merah karena test PostgreSQL | Workflow sudah menyediakan service PostgreSQL; jika memakai `TEST_DATABASE_URL` sendiri, sesuaikan nama DB di service. |
| CI merah di compile-check fungsi | `api/[...all].go` gagal dikompilasi — perbaiki kode backend (fungsi memakai paket `perpustakaan`). |
