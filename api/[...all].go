// Fungsi serverless Vercel: menangani seluruh permintaan /api/*.
// File catch-all ini dipetakan Vercel ke rute /api/{path+}.
package handler

import (
	"net/http"

	perpustakaan "peminjaman-buku"
)

// Handler meneruskan request ke routing aplikasi (kategori, buku, peminjam,
// peminjaman, statistik). Inisialisasi store (PostgreSQL/Neon via
// DATABASE_URL) berlangsung sekali per instance secara lazy.
func Handler(w http.ResponseWriter, r *http.Request) {
	perpustakaan.ServeHTTP(w, r)
}
