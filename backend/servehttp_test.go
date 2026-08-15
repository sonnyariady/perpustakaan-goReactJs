package perpustakaan

import (
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// TestServeHTTPSmoke memverifikasi entry point serverless (dipakai fungsi
// Vercel api/[...all].go): inisialisasi store lazy + migrasi + seed + routing.
// Membutuhkan PostgreSQL — set TEST_DATABASE_URL untuk menjalankan, selain itu
// di-skip.
func TestServeHTTPSmoke(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL tidak diset — skip (butuh PostgreSQL)")
	}
	// CATATAN: ServeHTTP menginisialisasi store sekali per proses (sync.Once).
	// Test ini harus berjalan sebelum test lain yang menyentuh ServeHTTP.
	os.Setenv("DATABASE_URL", dbURL)
	t.Cleanup(func() { os.Unsetenv("DATABASE_URL") })

	// 1) Health
	rec := httptest.NewRecorder()
	ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 {
		t.Fatalf("health: status %d, ingin 200", rec.Code)
	}

	// 2) Stats — memicu inisialisasi pertama (migrasi + seed)
	rec = httptest.NewRecorder()
	ServeHTTP(rec, httptest.NewRequest("GET", "/api/stats", nil))
	if rec.Code != 200 {
		t.Fatalf("stats: status %d, ingin 200 — body: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{`"totalBooks":12`, `"totalCategories":5`, `"totalBorrowers":5`} {
		if !strings.Contains(body, want) {
			t.Fatalf("stats tidak mengandung %s: %s", want, body)
		}
	}

	// 3) Rute tak dikenal → 404 (bukan fallback index.html)
	rec = httptest.NewRecorder()
	ServeHTTP(rec, httptest.NewRequest("GET", "/api/tidak-ada", nil))
	if rec.Code != 404 {
		t.Fatalf("rute tak dikenal: status %d, ingin 404", rec.Code)
	}
}
