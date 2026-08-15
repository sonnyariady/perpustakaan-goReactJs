package perpustakaan

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PGStore menyimpan data di PostgreSQL (mis. Neon, Supabase, atau Postgres
// lokal). Data persisten lintas restart sehingga cocok untuk deploy.
type PGStore struct {
	pool *pgxpool.Pool
}

var _ Store = (*PGStore)(nil)

// NewPGStore menghubungkan ke PostgreSQL, menerapkan migrasi skema berversi
// (lihat migrations.go), dan mengembalikan store yang siap dipakai.
func NewPGStore(ctx context.Context, url string) (*PGStore, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("gagal koneksi PostgreSQL: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("PostgreSQL tidak dapat dijangkau: %w", err)
	}
	s := &PGStore{pool: pool}
	if err := s.migrate(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("gagal migrasi skema: %w", err)
	}
	return s, nil
}

func (s *PGStore) migrate(ctx context.Context) error {
	return runMigrations(ctx, s.pool)
}

func (s *PGStore) Close() { s.pool.Close() }

// SeedIfEmpty mengisi data contoh bila database kosong. Menggunakan kunci
// advisory agar aman bila beberapa instance (mis. cold start serverless)
// melakukan inisialisasi bersamaan — hanya satu yang men-seed.
func (s *PGStore) SeedIfEmpty() error {
	ctx := context.Background()
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()

	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock(7270001)`); err != nil {
		return err
	}
	defer func() { _, _ = conn.Exec(ctx, `SELECT pg_advisory_unlock(7270001)`) }()

	if s.Empty() {
		s.Seed()
	}
	return nil
}

func (s *PGStore) Empty() bool {
	ctx := context.Background()
	var n int
	err := s.pool.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM categories)
		     + (SELECT count(*) FROM books)
		     + (SELECT count(*) FROM borrowers)
		     + (SELECT count(*) FROM loans)`).Scan(&n)
	if err != nil {
		log.Printf("PGStore.Empty: %v", err)
		return true
	}
	return n == 0
}

// ---------- Baca data ----------

func (s *PGStore) Categories() []Category {
	ctx := context.Background()
	rows, err := s.pool.Query(ctx, `SELECT id, name FROM categories ORDER BY name`)
	if err != nil {
		log.Printf("PGStore.Categories: %v", err)
		return nil
	}
	defer rows.Close()
	out := []Category{}
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			log.Printf("PGStore.Categories: %v", err)
			return out
		}
		out = append(out, c)
	}
	return out
}

func (s *PGStore) Books() []Book {
	ctx := context.Background()
	rows, err := s.pool.Query(ctx, `
		SELECT id, category_id, title, author, description, stock
		FROM books ORDER BY title`)
	if err != nil {
		log.Printf("PGStore.Books: %v", err)
		return nil
	}
	defer rows.Close()
	out := []Book{}
	for rows.Next() {
		var b Book
		if err := rows.Scan(&b.ID, &b.CategoryID, &b.Title, &b.Author, &b.Description, &b.Stock); err != nil {
			log.Printf("PGStore.Books: %v", err)
			return out
		}
		out = append(out, b)
	}
	return out
}

func (s *PGStore) Borrowers() []Borrower {
	ctx := context.Background()
	rows, err := s.pool.Query(ctx, `SELECT id, name, email, phone FROM borrowers ORDER BY name`)
	if err != nil {
		log.Printf("PGStore.Borrowers: %v", err)
		return nil
	}
	defer rows.Close()
	out := []Borrower{}
	for rows.Next() {
		var b Borrower
		if err := rows.Scan(&b.ID, &b.Name, &b.Email, &b.Phone); err != nil {
			log.Printf("PGStore.Borrowers: %v", err)
			return out
		}
		out = append(out, b)
	}
	return out
}

func (s *PGStore) Loans() []Loan {
	ctx := context.Background()
	rows, err := s.pool.Query(ctx, `
		SELECT id, book_id, borrower_id, quantity, borrowed_at, due_date, returned_at
		FROM loans ORDER BY borrowed_at DESC`)
	if err != nil {
		log.Printf("PGStore.Loans: %v", err)
		return nil
	}
	defer rows.Close()
	out := []Loan{}
	for rows.Next() {
		var l Loan
		if err := rows.Scan(&l.ID, &l.BookID, &l.BorrowerID, &l.Quantity,
			&l.BorrowedAt, &l.DueDate, &l.ReturnedAt); err != nil {
			log.Printf("PGStore.Loans: %v", err)
			return out
		}
		out = append(out, l)
	}
	return out
}

// borrowedQtyPG menjumlahkan eksemplar yang sedang dipinjam untuk satu buku.
func (s *PGStore) borrowedQtyPG(ctx context.Context, bookID string) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(quantity), 0) FROM loans
		WHERE book_id = $1 AND returned_at IS NULL`, bookID).Scan(&n)
	return n, err
}

// ---------- Tulis data ----------

func (s *PGStore) AddCategory(c Category) (Category, error) {
	ctx := context.Background()
	var exists bool
	if err := s.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM categories WHERE LOWER(name) = LOWER($1))`, c.Name).Scan(&exists); err != nil {
		return Category{}, err
	}
	if exists {
		return Category{}, badRequest("Kategori '" + c.Name + "' sudah ada")
	}
	err := s.pool.QueryRow(ctx,
		`INSERT INTO categories (id, name) VALUES (nextval('seq_category'), $1) RETURNING id`, c.Name).Scan(&c.ID)
	if err != nil {
		return Category{}, err
	}
	return c, nil
}

func (s *PGStore) DeleteCategory(id string) error {
	ctx := context.Background()
	var cnt int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM books WHERE category_id = $1`, id).Scan(&cnt); err != nil {
		return err
	}
	if cnt > 0 {
		return badRequest("Kategori masih memiliki buku, pindahkan/hapus bukunya dulu")
	}
	tag, err := s.pool.Exec(ctx, `DELETE FROM categories WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return notFound("Kategori tidak ditemukan")
	}
	return nil
}

func (s *PGStore) AddBook(b Book) (Book, error) {
	ctx := context.Background()
	var exists bool
	if err := s.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM categories WHERE id = $1)`, b.CategoryID).Scan(&exists); err != nil {
		return Book{}, err
	}
	if !exists {
		return Book{}, badRequest("Kategori tidak ditemukan")
	}
	err := s.pool.QueryRow(ctx, `
		INSERT INTO books (id, category_id, title, author, description, stock)
		VALUES (nextval('seq_book'), $1, $2, $3, $4, $5) RETURNING id`,
		b.CategoryID, b.Title, b.Author, b.Description, b.Stock).Scan(&b.ID)
	if err != nil {
		return Book{}, err
	}
	return b, nil
}

func (s *PGStore) UpdateBook(b Book) error {
	ctx := context.Background()
	var exists bool
	if err := s.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM categories WHERE id = $1)`, b.CategoryID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return badRequest("Kategori tidak ditemukan")
	}
	borrowed, err := s.borrowedQtyPG(ctx, b.ID)
	if err != nil {
		return err
	}
	if b.Stock < borrowed {
		return badRequest(fmt.Sprintf("Stok tidak boleh kurang dari jumlah yang sedang dipinjam (%d)", borrowed))
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE books SET category_id = $1, title = $2, author = $3, description = $4, stock = $5
		WHERE id = $6`,
		b.CategoryID, b.Title, b.Author, b.Description, b.Stock, b.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return notFound("Buku tidak ditemukan")
	}
	return nil
}

func (s *PGStore) DeleteBook(id string) error {
	ctx := context.Background()
	var cnt int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM loans WHERE book_id = $1`, id).Scan(&cnt); err != nil {
		return err
	}
	if cnt > 0 {
		return badRequest("Buku memiliki riwayat peminjaman, tidak bisa dihapus")
	}
	tag, err := s.pool.Exec(ctx, `DELETE FROM books WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return notFound("Buku tidak ditemukan")
	}
	return nil
}

func (s *PGStore) AddBorrower(b Borrower) (Borrower, error) {
	ctx := context.Background()
	err := s.pool.QueryRow(ctx, `
		INSERT INTO borrowers (id, name, email, phone)
		VALUES (nextval('seq_borrower'), $1, $2, $3) RETURNING id`,
		b.Name, b.Email, b.Phone).Scan(&b.ID)
	if err != nil {
		return Borrower{}, err
	}
	return b, nil
}

func (s *PGStore) UpdateBorrower(b Borrower) error {
	ctx := context.Background()
	tag, err := s.pool.Exec(ctx, `
		UPDATE borrowers SET name = $1, email = $2, phone = $3 WHERE id = $4`,
		b.Name, b.Email, b.Phone, b.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return notFound("Peminjam tidak ditemukan")
	}
	return nil
}

func (s *PGStore) DeleteBorrower(id string) error {
	ctx := context.Background()
	var cnt int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM loans WHERE borrower_id = $1`, id).Scan(&cnt); err != nil {
		return err
	}
	if cnt > 0 {
		return badRequest("Peminjam memiliki riwayat peminjaman, tidak bisa dihapus")
	}
	tag, err := s.pool.Exec(ctx, `DELETE FROM borrowers WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return notFound("Peminjam tidak ditemukan")
	}
	return nil
}

func (s *PGStore) AddLoan(l Loan) (Loan, error) {
	ctx := context.Background()
	var stock int
	err := s.pool.QueryRow(ctx, `SELECT stock FROM books WHERE id = $1`, l.BookID).Scan(&stock)
	if err == pgx.ErrNoRows {
		return Loan{}, notFound("Buku tidak ditemukan")
	} else if err != nil {
		return Loan{}, err
	}
	var exists bool
	if err := s.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM borrowers WHERE id = $1)`, l.BorrowerID).Scan(&exists); err != nil {
		return Loan{}, err
	}
	if !exists {
		return Loan{}, notFound("Peminjam tidak ditemukan")
	}
	if l.Quantity < 1 {
		return Loan{}, badRequest("Jumlah yang dipinjam minimal 1")
	}
	borrowed, err := s.borrowedQtyPG(ctx, l.BookID)
	if err != nil {
		return Loan{}, err
	}
	avail := stock - borrowed
	if l.Quantity > avail {
		return Loan{}, badRequest(fmt.Sprintf("Stok tersedia hanya %d, tidak cukup untuk meminjam %d", avail, l.Quantity))
	}
	err = s.pool.QueryRow(ctx, `
		INSERT INTO loans (id, book_id, borrower_id, quantity, borrowed_at, due_date, returned_at)
		VALUES (nextval('seq_loan'), $1, $2, $3, $4, $5, NULL) RETURNING id`,
		l.BookID, l.BorrowerID, l.Quantity, l.BorrowedAt, l.DueDate).Scan(&l.ID)
	if err != nil {
		return Loan{}, err
	}
	return l, nil
}

func (s *PGStore) ReturnLoan(id string, at time.Time) error {
	ctx := context.Background()
	tag, err := s.pool.Exec(ctx,
		`UPDATE loans SET returned_at = $1 WHERE id = $2 AND returned_at IS NULL`,
		at.Format(time.RFC3339), id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		var exists bool
		if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM loans WHERE id = $1)`, id).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return notFound("Peminjaman tidak ditemukan")
		}
		return badRequest("Buku ini sudah dikembalikan")
	}
	return nil
}

func (s *PGStore) DeleteLoan(id string) error {
	ctx := context.Background()
	tag, err := s.pool.Exec(ctx, `DELETE FROM loans WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return notFound("Peminjaman tidak ditemukan")
	}
	return nil
}

// Seed mengisi data contoh bila database masih kosong.
func (s *PGStore) Seed() {
	ctx := context.Background()
	categories, books, borrowers, loans := seedCatalog()
	now := time.Now()

	catID := map[string]string{}
	for _, name := range categories {
		var id string
		if err := s.pool.QueryRow(ctx,
			`INSERT INTO categories (id, name) VALUES (nextval('seq_category'), $1) RETURNING id`, name).Scan(&id); err != nil {
			log.Printf("PGStore.Seed (kategori %s): %v", name, err)
			return
		}
		catID[name] = id
	}

	bookIDs := []string{}
	for _, sb := range books {
		var id string
		if err := s.pool.QueryRow(ctx, `
			INSERT INTO books (id, category_id, title, author, description, stock)
			VALUES (nextval('seq_book'), $1, $2, $3, $4, $5) RETURNING id`,
			catID[sb.Category], sb.Title, sb.Author, sb.Description, sb.Stock).Scan(&id); err != nil {
			log.Printf("PGStore.Seed (buku %s): %v", sb.Title, err)
			return
		}
		bookIDs = append(bookIDs, id)
	}

	borIDs := []string{}
	for _, br := range borrowers {
		var id string
		if err := s.pool.QueryRow(ctx, `
			INSERT INTO borrowers (id, name, email, phone)
			VALUES (nextval('seq_borrower'), $1, $2, $3) RETURNING id`,
			br.Name, br.Email, br.Phone).Scan(&id); err != nil {
			log.Printf("PGStore.Seed (peminjam %s): %v", br.Name, err)
			return
		}
		borIDs = append(borIDs, id)
	}

	for _, sl := range loans {
		var returned *string
		if sl.ReturnedDelta != nil {
			ts := now.Add(*sl.ReturnedDelta).Format(time.RFC3339)
			returned = &ts
		}
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO loans (id, book_id, borrower_id, quantity, borrowed_at, due_date, returned_at)
			VALUES (nextval('seq_loan'), $1, $2, $3, $4, $5, $6)`,
			bookIDs[sl.BookIdx], borIDs[sl.BorrowerIdx], sl.Quantity,
			now.Add(sl.BorrowedDelta).Format(time.RFC3339),
			now.Add(sl.DueDelta).Format(time.RFC3339), returned); err != nil {
			log.Printf("PGStore.Seed (peminjaman #%d): %v", sl.BookIdx, err)
			return
		}
	}
}
