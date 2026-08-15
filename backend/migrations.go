package perpustakaan

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

// migration adalah satu perubahan skema berversi. SQL-nya harus idempotent
// (aman dijalankan ulang) agar database yang sudah ada tidak perlu di-drop.
type migration struct {
	Version int
	Name    string
	Up      string
}

// migrations berisi seluruh perubahan skema secara berurutan. Perubahan
// struktur ke depan cukup ditambahkan di akhir daftar (version+1) — backend
// menerapkannya otomatis saat start tanpa menyentuh data yang sudah ada.
var migrations = []migration{
	{
		Version: 1,
		Name:    "initial_schema",
		Up: `
CREATE TABLE IF NOT EXISTS categories (
	id   TEXT PRIMARY KEY,
	name TEXT NOT NULL UNIQUE
);
CREATE TABLE IF NOT EXISTS books (
	id          TEXT PRIMARY KEY,
	category_id TEXT NOT NULL REFERENCES categories(id),
	title       TEXT NOT NULL,
	author      TEXT NOT NULL DEFAULT '',
	description TEXT NOT NULL DEFAULT '',
	stock       INT  NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS borrowers (
	id    TEXT PRIMARY KEY,
	name  TEXT NOT NULL,
	email TEXT NOT NULL DEFAULT '',
	phone TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS loans (
	id           TEXT PRIMARY KEY,
	book_id      TEXT NOT NULL REFERENCES books(id),
	borrower_id  TEXT NOT NULL REFERENCES borrowers(id),
	quantity     INT  NOT NULL,
	borrowed_at  TEXT NOT NULL,
	due_date     TEXT NOT NULL,
	returned_at  TEXT
);
CREATE INDEX IF NOT EXISTS idx_loans_book ON loans(book_id);
CREATE INDEX IF NOT EXISTS idx_loans_borrower ON loans(borrower_id);
CREATE SEQUENCE IF NOT EXISTS seq_category  START 1;
CREATE SEQUENCE IF NOT EXISTS seq_book      START 1;
CREATE SEQUENCE IF NOT EXISTS seq_borrower  START 1;
CREATE SEQUENCE IF NOT EXISTS seq_loan      START 1;
`,
	},
	{
		Version: 2,
		Name:    "index_loans_returned",
		Up: `
CREATE INDEX IF NOT EXISTS idx_loans_returned ON loans(returned_at);
`,
	},
}

// runMigrations menerapkan migrasi yang belum tercatat di schema_migrations,
// masing-masing dalam satu transaksi. Aman dipanggil berulang (idempotent) dan
// aman bila dua instance start bersamaan (versi yang sudah ada dilewati).
func runMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	if _, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version    INT PRIMARY KEY,
			name       TEXT NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`); err != nil {
		return fmt.Errorf("gagal membuat tabel schema_migrations: %w", err)
	}

	for _, m := range migrations {
		var applied bool
		if err := pool.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)`, m.Version).Scan(&applied); err != nil {
			return fmt.Errorf("cek migrasi %d: %w", m.Version, err)
		}
		if applied {
			continue
		}

		tx, err := pool.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, m.Up); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("migrasi %d (%s) gagal: %w", m.Version, m.Name, err)
		}
		// ON CONFLICT: bila dua instance (mis. cold start serverless) menjalankan
		// migrasi yang sama bersamaan, instance kedua tidak error.
		if _, err := tx.Exec(ctx,
			`INSERT INTO schema_migrations (version, name) VALUES ($1, $2) ON CONFLICT (version) DO NOTHING`, m.Version, m.Name); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("migrasi %d (%s) gagal mencatat versi: %w", m.Version, m.Name, err)
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
		log.Printf("Migrasi %d (%s) diterapkan", m.Version, m.Name)
	}
	return nil
}
