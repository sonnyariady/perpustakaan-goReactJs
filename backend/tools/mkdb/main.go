// Utility kecil untuk membuat database lokal jika belum ada.
// Penggunaan: go run ./tools/mkdb
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
)

func main() {
	adminURL := os.Getenv("PG_ADMIN_URL")
	if adminURL == "" {
		adminURL = "postgres://appuser:AppPass123@localhost:5432/postgres?sslmode=disable"
	}
	dbname := os.Getenv("PG_DBNAME")
	if dbname == "" {
		dbname = "PerpusGoDb"
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		fmt.Printf("GAGAL konek ke database admin: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close(ctx)

	var exists bool
	if err := conn.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)`, dbname).Scan(&exists); err != nil {
		fmt.Printf("GAGAL cek database: %v\n", err)
		os.Exit(1)
	}
	if exists {
		fmt.Printf("Database %q sudah ada.\n", dbname)
		return
	}
	if _, err := conn.Exec(ctx, fmt.Sprintf(`CREATE DATABASE %q`, dbname)); err != nil {
		fmt.Printf("GAGAL membuat database %q: %v\n", dbname, err)
		fmt.Println("Kemungkinan user tidak punya izin CREATEDB. Jalankan sebagai superuser:")
		fmt.Printf("  CREATE DATABASE %q;\n", dbname)
		os.Exit(1)
	}
	fmt.Printf("Database %q berhasil dibuat.\n", dbname)
}
