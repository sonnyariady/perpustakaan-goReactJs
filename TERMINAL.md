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

---

## 7. Rollback — kembali ke deploy sebelumnya

### 7.1 Vercel (frontend)

1. Project → tab **Deployments**.
2. Cari deployment sukses yang ingin dipakai (yang lama).
3. Klik menu **⋯** → **Promote to Production**.
   - Production langsung memakai versi itu — selesai dalam hitungan detik, tanpa commit baru.
4. Alternatif via git: `git revert <hash>` lalu push → Vercel auto redeploy.

### 7.2 Render (backend)

1. Dashboard service → tab **Events** (daftar deploy).
2. Cari deploy sebelumnya → menu **⋯** → **Rollback**.
   - Render men-deploy ulang commit tersebut; database (Neon) tidak terpengaruh.
3. Setelah rollback, push berikutnya akan membangun di atas versi itu.

> Plan berbayar Render mendukung **Blue/Green deploy** (tanpa downtime) dan rollback
> instan. Free tier melakukan rollback dengan redeploy biasa (ada jeda singkat).

### 7.3 Rollback yang melibatkan migrasi database

Migrasi di project ini bersifat **aditif & idempotent** (`CREATE ... IF NOT EXISTS`,
`ADD COLUMN`), jadi: **rollback kode aman** — kode lama tetap jalan walau tabel/kolom
baru sudah ada di database. `schema_migrations` mencatat versi, dan versi yang sudah
diterapkan tidak dijalankan ulang.

Jika suatu saat ada migrasi **destruktif** (DROP / RENAME), lakukan penyesuaian manual
lewat **Neon → SQL Editor** sebelum/bersamaan dengan rollback kode.

---

## 8. Monitoring & keep-awake (free tier)

Masalah utama free tier: instance Render **tidur setelah ±15 menit tanpa traffic**, jadi
request pertama bisa lambat (cold start). Solusinya: **ping berkala** ke backend.

### 8.1 Opsi keep-awake

| Opsi | Interval | Catatan |
|---|---|---|
| **UptimeRobot** (gratis) | 5 menit | 50 monitor gratis + notifikasi email/Telegram/Slack. Paling simpel, langsung bisa. |
| **cron** lokal/VPS | 5–10 menit | `*/5 * * * * curl -sf https://perpustakaan-api.onrender.com/api/stats >/dev/null` |
| **GitHub Actions** terjadwal | 5–14 menit | Gratis untuk repo publik; contoh lengkap di bawah. |

Contoh `.github/workflows/keep-alive.yml` (interval 14 menit — Render tidur setelah 15):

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
      - name: Ping backend (cek server + database)
        run: curl -sf https://perpustakaan-api.onrender.com/api/stats || exit 1
```

> ⚠️ Ping tiap 5 menit memakai ±720 dari 750 jam instance free Render per bulan — hampir
> penuh. Interval 14 menit lebih hemat; UptimeRobot (5 menit) lebih aman karena ada
> toleransi jaringan. Kalau aplikasi dipakai terus-menerus, pertimbangkan upgrade plan.

### 8.2 Endpoint yang dipantau

| Endpoint | Arti |
|---|---|
| `GET /api/health` | Server hidup (liveness). |
| `GET /api/stats` | Server **dan** database sehat (readiness) — **lebih disarankan**, karena `health` tidak menyentuh database. |

### 8.3 Notifikasi & alur tanggap

1. Monitor mendeteksi turun → buka **Render → Logs** untuk melihat penyebab (mis. `FATAL` koneksi DB).
2. Jika akibat perubahan terbaru → **Rollback** (bagian 7).
3. Setelah hijau kembali, perbaiki kode di branch dan deploy ulang.
4. UptimeRobot juga bisa memantau **halaman frontend** (URL Vercel) — satu monitor lagi untuk memastikan seluruh rantai (Vercel → Render → Neon) sehat.

---

## 9. Auto-deploy via GitHub Actions (hanya jika CI lulus)

Workflow `.github/workflows/ci.yml` membuat alur otomatis:

```
push/PR → [Backend: go vet + go test (dengan PostgreSQL)] → keduanya harus HIJAU
        → [Frontend: npm ci + npm run build]                    → lalu:
        → Deploy Vercel (eksplisit dari CI)  +  Render deploy otomatis (checksPass)
```

- **PR** → hanya test & build (tidak deploy).
- **Push ke `master`/`main`** → test & build, dan jika lulus **baru** deploy.
- Render memakai `autoDeployTrigger: checksPass` di `render.yaml` — Render men-deploy
  sendiri hanya ketika check CI pada commit itu hijau.

### 9.1 Sekali setup — Vercel

1. **Matikan auto-deploy bawaan Vercel** (supaya tidak double-deploy sebelum CI):
   Project → **Settings → Git** → matikan **Automatic Deployments**.
2. **Buat token**: vercel.com → Account → **Settings → Tokens** → *Create Token* (scope: full).
3. **Ambil Org ID & Project ID** — dari folder lokal yang sudah `vercel link`:
   ```bash
   cd frontend
   npx vercel link   # pilih project Vercel yang sama
   cat .vercel/project.json   # berisi orgId dan projectId
   ```
4. **Tambahkan secrets di GitHub**: repo → **Settings → Secrets and variables → Actions** →
   buat `VERCEL_TOKEN`, `VERCEL_ORG_ID`, `VERCEL_PROJECT_ID`.

### 9.2 Sekali setup — Render

Tidak ada secret tambahan. Pastikan:

- Repo GitHub terhubung ke service Render (dari deploy Blueprint sudah otomatis).
- `render.yaml` tersync — push pertama setelah perubahan ini akan membuat Render memakai
  `autoDeployTrigger: checksPass`.

### 9.3 Verifikasi alur

1. Push perubahan:
   ```bash
   git add -A && git commit -m "fix: ..." && git push
   ```
2. Buka GitHub → tab **Actions** → workflow `CI` berjalan: test-backend → build-frontend → deploy.
3. Tab **Checks** pada commit: Render menunggu hingga check hijau, lalu deploy backend.
4. Vercel: deployment produksi baru muncul setelah job deploy selesai.
5. Buka URL Vercel → data dari Neon, versi terbaru.

### 9.4 Troubleshooting auto-deploy

| Gejala | Solusi |
|---|---|
| Job `deploy` gagal di Vercel | Cek secrets `VERCEL_TOKEN`/`VERCEL_ORG_ID`/`VERCEL_PROJECT_ID`; pastikan project sudah `vercel link` dengan folder `frontend`. |
| Render tidak deploy walau CI hijau | Pastikan `render.yaml` tersync (lihat Events), repo terhubung, dan `autoDeployTrigger: checksPass` terpasang. |
| Double deploy (Vercel deploy 2×) | Automatic Deployments Vercel masih aktif — matikan (9.1 langkah 1). |
| CI merah karena test PostgreSQL | Workflow sudah menyediakan service PostgreSQL; jika Anda memakai `TEST_DATABASE_URL` sendiri, sesuaikan nama DB di service. |
