package perpustakaan

import (
	"context"
	"log"
	"net/http"
	"os"
	"sync"
)

// Run menjalankan server HTTP standalone (lokal, Docker, atau VPS).
// Binary-nya ada di ./cmd/perpustakaan (paket main).
func Run() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	st, err := newStoreFromEnv()
	if err != nil {
		log.Fatalf("gagal menyiapkan penyimpanan: %v", err)
	}
	defer st.Close()

	addr := ":" + port
	log.Printf("API perpustakaan berjalan di http://localhost%s", addr)
	if err := http.ListenAndServe(addr, NewHandler(st).Routes()); err != nil {
		log.Fatal(err)
	}
}

// newStoreFromEnv memilih penyimpanan berdasarkan env:
// PostgreSQL bila DATABASE_URL di-set, selain itu file JSON.
func newStoreFromEnv() (Store, error) {
	if dbURL := os.Getenv("DATABASE_URL"); dbURL != "" {
		ctx := context.Background()
		pg, err := NewPGStore(ctx, dbURL)
		if err != nil {
			return nil, err
		}
		log.Println("Penyimpanan: PostgreSQL (DATABASE_URL)")
		if err := pg.SeedIfEmpty(); err != nil {
			return nil, err
		}
		return pg, nil
	}

	dataPath := os.Getenv("DATA_PATH")
	if dataPath == "" {
		dataPath = "data.json"
	}
	js, err := NewJSONStore(dataPath)
	if err != nil {
		return nil, err
	}
	log.Printf("Penyimpanan: file JSON (%s)", dataPath)
	if err := js.SeedIfEmpty(); err != nil {
		return nil, err
	}
	return js, nil
}

// ServeHTTP adalah entry point untuk serverless (mis. Vercel):
// inisialisasi store dilakukan sekali per instance (lazy, aman terhadap
// cold start bersamaan), lalu seluruh request diteruskan ke routing API.
var (
	serveOnce sync.Once
	serveErr  error
	serveH    http.Handler
)

func ServeHTTP(w http.ResponseWriter, r *http.Request) {
	serveOnce.Do(func() {
		st, err := newStoreFromEnv()
		if err != nil {
			serveErr = err
			return
		}
		serveH = NewHandler(st).Routes()
	})
	if serveErr != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": serveErr.Error()})
		return
	}
	serveH.ServeHTTP(w, r)
}
