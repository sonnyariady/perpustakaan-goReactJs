package main

import (
	"context"
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dataPath := os.Getenv("DATA_PATH")
	if dataPath == "" {
		dataPath = "data.json"
	}

	// Pilih penyimpanan: PostgreSQL (mis. Neon) jika DATABASE_URL di-set,
	// selain itu fallback ke file JSON (tanpa dependensi eksternal).
	var store Store
	if dbURL := os.Getenv("DATABASE_URL"); dbURL != "" {
		ctx := context.Background()
		pg, err := NewPGStore(ctx, dbURL)
		if err != nil {
			log.Fatalf("gagal menyiapkan PostgreSQL: %v", err)
		}
		defer pg.Close()
		store = pg
		log.Println("Penyimpanan: PostgreSQL (DATABASE_URL)")
		if pg.Empty() {
			log.Println("Database kosong, mengisi data contoh...")
			pg.Seed()
		}
	} else {
		js, err := NewJSONStore(dataPath)
		if err != nil {
			log.Fatalf("gagal membuka penyimpanan JSON: %v", err)
		}
		store = js
		log.Printf("Penyimpanan: file JSON (%s)", dataPath)
		if js.Empty() {
			log.Println("Penyimpanan kosong, mengisi data contoh...")
			js.Seed()
		}
	}

	handler := NewHandler(store)
	addr := ":" + port
	log.Printf("API perpustakaan berjalan di http://localhost%s", addr)
	if err := http.ListenAndServe(addr, handler.Routes()); err != nil {
		log.Fatal(err)
	}
}
