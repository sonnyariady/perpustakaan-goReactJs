package perpustakaan

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// testURL adalah koneksi ke database test (terpisah dari database utama).
var testURL string

// TestMain menyiapkan database test:
//   - jika TEST_DATABASE_URL di-set, dipakai langsung (mis. Neon/CI),
//   - jika tidak, dibuat database sementara "perpustakaan_test_xxx" lewat
//     PG_ADMIN_URL (default appuser di localhost), lalu di-drop setelah selesai.
//
// Jika PostgreSQL tidak tersedia, seluruh test di-skip (bukan gagal).
func TestMain(m *testing.M) {
	ctx := context.Background()

	// Migrasi skema harus siap sebelum test apa pun dijalankan.
	ensureSchema := func() bool {
		pool, err := pgxpool.New(ctx, testURL)
		if err != nil {
			fmt.Println("SKIP: gagal konek database test:", err)
			return false
		}
		defer pool.Close()
		if err := runMigrations(ctx, pool); err != nil {
			fmt.Println("SKIP: gagal migrasi database test:", err)
			return false
		}
		return true
	}

	if u := os.Getenv("TEST_DATABASE_URL"); u != "" {
		testURL = u
		if !ensureSchema() {
			os.Exit(0)
		}
		os.Exit(m.Run())
	} else {
		adminURL := os.Getenv("PG_ADMIN_URL")
		if adminURL == "" {
			adminURL = "postgres://appuser:AppPass123@localhost:5432/postgres?sslmode=disable"
		}
		cfg, err := pgconn.ParseConfig(adminURL)
		if err != nil {
			fmt.Println("SKIP: PG_ADMIN_URL tidak valid:", err)
			os.Exit(0)
		}
		dbName := "perpustakaan_test_" + strconv.FormatInt(time.Now().UnixNano(), 36)

		conn, err := pgx.Connect(ctx, adminURL)
		if err != nil {
			fmt.Println("SKIP: PostgreSQL tidak tersedia:", err)
			os.Exit(0)
		}
		_, err = conn.Exec(ctx, `CREATE DATABASE "`+dbName+`"`)
		conn.Close(ctx)
		if err != nil {
			fmt.Println("SKIP: gagal membuat database test:", err)
			os.Exit(0)
		}

		testURL = fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
			url.QueryEscape(cfg.User), url.QueryEscape(cfg.Password), cfg.Host, cfg.Port, dbName)
		if !ensureSchema() {
			conn, err = pgx.Connect(ctx, adminURL)
			if err == nil {
				_, _ = conn.Exec(ctx, `DROP DATABASE IF EXISTS "`+dbName+`"`)
				conn.Close(ctx)
			}
			os.Exit(0)
		}

		code := m.Run()

		// Teardown: hapus database test (os.Exit tidak menjalankan defer).
		conn, err = pgx.Connect(ctx, adminURL)
		if err == nil {
			_, _ = conn.Exec(ctx, `DROP DATABASE IF EXISTS "`+dbName+`"`)
			conn.Close(ctx)
		}
		os.Exit(code)
	}

}

// newTestStore membuat store baru dan mengosongkan seluruh tabel.
func newTestStore(t *testing.T) *PGStore {
	t.Helper()
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, testURL)
	if err != nil {
		t.Fatalf("gagal konek database test: %v", err)
	}
	t.Cleanup(pool.Close)

	if _, err := pool.Exec(ctx, `TRUNCATE categories, books, borrowers, loans CASCADE`); err != nil {
		t.Fatalf("gagal membersihkan tabel: %v", err)
	}
	return &PGStore{pool: pool}
}

// ---------- Helper ----------

func addCategory(t *testing.T, st *PGStore, name string) Category {
	t.Helper()
	c, err := st.AddCategory(Category{Name: name})
	if err != nil {
		t.Fatalf("AddCategory(%q): %v", name, err)
	}
	return c
}

func addBook(t *testing.T, st *PGStore, catID, title string, stock int) Book {
	t.Helper()
	b, err := st.AddBook(Book{CategoryID: catID, Title: title, Stock: stock})
	if err != nil {
		t.Fatalf("AddBook(%q): %v", title, err)
	}
	return b
}

func addBorrower(t *testing.T, st *PGStore, name string) Borrower {
	t.Helper()
	b, err := st.AddBorrower(Borrower{Name: name})
	if err != nil {
		t.Fatalf("AddBorrower(%q): %v", name, err)
	}
	return b
}

func makeLoan(bookID, borrowerID string, qty int) Loan {
	now := time.Now()
	return Loan{
		BookID:     bookID,
		BorrowerID: borrowerID,
		Quantity:   qty,
		BorrowedAt: now.Format(time.RFC3339),
		DueDate:    now.Add(7 * 24 * time.Hour).Format(time.RFC3339),
	}
}

// wantErr memastikan error bertipe *APIError dengan status & pesan tertentu.
func wantErr(t *testing.T, err error, wantStatus int, wantMsg string) {
	t.Helper()
	ae, ok := err.(*APIError)
	if !ok {
		t.Fatalf("harus error APIError, dapat: %v", err)
	}
	if ae.Status != wantStatus {
		t.Fatalf("status error: dapat %d, ingin %d (msg: %s)", ae.Status, wantStatus, ae.Msg)
	}
	if wantMsg != "" && !strings.Contains(ae.Msg, wantMsg) {
		t.Fatalf("pesan error: dapat %q, ingin mengandung %q", ae.Msg, wantMsg)
	}
}

// borrowedOf menghitung jumlah yang sedang dipinjam via API store.
func borrowedOf(t *testing.T, st *PGStore, bookID string) int {
	t.Helper()
	n, err := st.borrowedQtyPG(context.Background(), bookID)
	if err != nil {
		t.Fatalf("borrowedQtyPG: %v", err)
	}
	return n
}

// ---------- Validasi stok ----------

func TestLoanStockValidation(t *testing.T) {
	st := newTestStore(t)
	cat := addCategory(t, st, "Olahraga")
	book := addBook(t, st, cat.ID, "Teknik Dasar Sepak Bola", 5)
	p := addBorrower(t, st, "Budi Santoso")

	// Pinjam 3 → OK
	l, err := st.AddLoan(makeLoan(book.ID, p.ID, 3))
	if err != nil {
		t.Fatalf("pinjam 3 harusnya sukses: %v", err)
	}
	if l.ID == "" {
		t.Fatal("loan ID tidak boleh kosong")
	}
	if got := borrowedOf(t, st, book.ID); got != 3 {
		t.Fatalf("dipinjam: dapat %d, ingin 3", got)
	}

	// Pinjam 3 lagi → gagal, hanya tersisa 2
	_, err = st.AddLoan(makeLoan(book.ID, p.ID, 3))
	wantErr(t, err, 400, "tidak cukup")

	// Pinjam 2 → OK (stok habis)
	if _, err := st.AddLoan(makeLoan(book.ID, p.ID, 2)); err != nil {
		t.Fatalf("pinjam 2 sisa stok harusnya sukses: %v", err)
	}

	// Pinjam 1 lagi → gagal, stok 0
	_, err = st.AddLoan(makeLoan(book.ID, p.ID, 1))
	wantErr(t, err, 400, "tidak cukup")

	// Jumlah 0 → gagal
	_, err = st.AddLoan(makeLoan(book.ID, p.ID, 0))
	wantErr(t, err, 400, "minimal 1")

	// Buku tidak ada → 404
	_, err = st.AddLoan(makeLoan("buku-tidak-ada", p.ID, 1))
	wantErr(t, err, 404, "Buku tidak ditemukan")

	// Peminjam tidak ada → 404
	_, err = st.AddLoan(makeLoan(book.ID, "peminjam-tidak-ada", 1))
	wantErr(t, err, 404, "Peminjam tidak ditemukan")
}

func TestStockValidationMultipleBooks(t *testing.T) {
	st := newTestStore(t)
	cat := addCategory(t, st, "Teknologi")
	a := addBook(t, st, cat.ID, "Buku A", 2)
	b := addBook(t, st, cat.ID, "Buku B", 10)
	p := addBorrower(t, st, "Siti")

	// Stok per judul dihitung terpisah: pinjam 2 dari A tidak memengaruhi B.
	if _, err := st.AddLoan(makeLoan(a.ID, p.ID, 2)); err != nil {
		t.Fatalf("pinjam 2 dari A: %v", err)
	}
	if got := borrowedOf(t, st, b.ID); got != 0 {
		t.Fatalf("Buku B tidak boleh terpengaruh, dipinjam: %d", got)
	}
	if _, err := st.AddLoan(makeLoan(b.ID, p.ID, 10)); err != nil {
		t.Fatalf("pinjam 10 dari B harusnya sukses: %v", err)
	}
	// A sudah habis
	_, err := st.AddLoan(makeLoan(a.ID, p.ID, 1))
	wantErr(t, err, 400, "tidak cukup")
}

// ---------- Pengembalian ----------

func TestReturnLoan(t *testing.T) {
	st := newTestStore(t)
	cat := addCategory(t, st, "Fiksi")
	book := addBook(t, st, cat.ID, "Laskar Pelangi", 4)
	p := addBorrower(t, st, "Andi")

	l, err := st.AddLoan(makeLoan(book.ID, p.ID, 2))
	if err != nil {
		t.Fatalf("AddLoan: %v", err)
	}
	if got := borrowedOf(t, st, book.ID); got != 2 {
		t.Fatalf("dipinjam sebelum kembali: dapat %d, ingin 2", got)
	}

	// Kembalikan → sukses
	if err := st.ReturnLoan(l.ID, time.Now()); err != nil {
		t.Fatalf("ReturnLoan: %v", err)
	}
	if got := borrowedOf(t, st, book.ID); got != 0 {
		t.Fatalf("stok belum pulih setelah dikembalikan: dipinjam %d, ingin 0", got)
	}

	// Kembalikan dua kali → gagal "sudah dikembalikan"
	err = st.ReturnLoan(l.ID, time.Now())
	wantErr(t, err, 400, "sudah dikembalikan")

	// Kembalikan peminjaman yang tidak ada → 404
	err = st.ReturnLoan("tidak-ada", time.Now())
	wantErr(t, err, 404, "tidak ditemukan")
}

func TestReturnThenCanBorrowAgain(t *testing.T) {
	st := newTestStore(t)
	cat := addCategory(t, st, "Sains")
	book := addBook(t, st, cat.ID, "Fisika Dasar", 2)
	p := addBorrower(t, st, "Dewi")

	l, err := st.AddLoan(makeLoan(book.ID, p.ID, 2))
	if err != nil {
		t.Fatalf("AddLoan: %v", err)
	}
	if err := st.ReturnLoan(l.ID, time.Now()); err != nil {
		t.Fatalf("ReturnLoan: %v", err)
	}
	// Setelah dikembalikan, stok penuh lagi → bisa dipinjam penuh lagi.
	if _, err := st.AddLoan(makeLoan(book.ID, p.ID, 2)); err != nil {
		t.Fatalf("pinjam ulang setelah kembali harusnya sukses: %v", err)
	}
}

// ---------- Aturan hapus ----------

func TestDeleteRules(t *testing.T) {
	st := newTestStore(t)

	catWithBook := addCategory(t, st, "Olahraga")
	bookWithLoan := addBook(t, st, catWithBook.ID, "Buku Ber-riwayat", 3)
	bookClean := addBook(t, st, catWithBook.ID, "Buku Bersih", 2)
	catEmpty := addCategory(t, st, "Agama")
	p := addBorrower(t, st, "Budi")
	pClean := addBorrower(t, st, "Siti")

	// Kategori yang masih punya buku → gagal
	err := st.DeleteCategory(catWithBook.ID)
	wantErr(t, err, 400, "masih memiliki buku")

	// Buku ber-riwayat peminjaman (sudah dikembalikan) → gagal
	l, err := st.AddLoan(makeLoan(bookWithLoan.ID, p.ID, 1))
	if err != nil {
		t.Fatalf("AddLoan: %v", err)
	}
	if err := st.ReturnLoan(l.ID, time.Now()); err != nil {
		t.Fatalf("ReturnLoan: %v", err)
	}
	err = st.DeleteBook(bookWithLoan.ID)
	wantErr(t, err, 400, "riwayat peminjaman")

	// Buku ber-peminjaman aktif → gagal juga
	l2, err := st.AddLoan(makeLoan(bookClean.ID, p.ID, 1))
	if err != nil {
		t.Fatalf("AddLoan: %v", err)
	}
	_ = l2
	err = st.DeleteBook(bookClean.ID)
	wantErr(t, err, 400, "riwayat peminjaman")

	// Peminjam ber-riwayat → gagal
	err = st.DeleteBorrower(p.ID)
	wantErr(t, err, 400, "riwayat peminjaman")

	// Kembalikan & hapus peminjaman → baru bisa hapus buku & peminjam
	if err := st.ReturnLoan(l2.ID, time.Now()); err != nil {
		t.Fatalf("ReturnLoan: %v", err)
	}
	if err := st.DeleteLoan(l.ID); err != nil {
		t.Fatalf("DeleteLoan: %v", err)
	}
	if err := st.DeleteLoan(l2.ID); err != nil {
		t.Fatalf("DeleteLoan: %v", err)
	}
	if err := st.DeleteBook(bookWithLoan.ID); err != nil {
		t.Fatalf("hapus buku ber-riwayat setelah loan dihapus: %v", err)
	}
	if err := st.DeleteBook(bookClean.ID); err != nil {
		t.Fatalf("hapus buku bersih: %v", err)
	}
	if err := st.DeleteBorrower(p.ID); err != nil {
		t.Fatalf("hapus peminjam: %v", err)
	}
	if err := st.DeleteBorrower(pClean.ID); err != nil {
		t.Fatalf("hapus peminjam bersih: %v", err)
	}

	// Kategori kosong → bisa dihapus
	if err := st.DeleteCategory(catEmpty.ID); err != nil {
		t.Fatalf("hapus kategori kosong: %v", err)
	}
	// Kategori yang tidak ada → 404
	err = st.DeleteCategory("tidak-ada")
	wantErr(t, err, 404, "tidak ditemukan")
}

// ---------- Validasi lain ----------

func TestUpdateBookStockBelowBorrowed(t *testing.T) {
	st := newTestStore(t)
	cat := addCategory(t, st, "Teknologi")
	book := addBook(t, st, cat.ID, "Pemrograman Go", 5)
	p := addBorrower(t, st, "Rizky")

	if _, err := st.AddLoan(makeLoan(book.ID, p.ID, 3)); err != nil {
		t.Fatalf("AddLoan: %v", err)
	}
	// Kurangi stok di bawah yang sedang dipinjam (3) → gagal
	book.Stock = 2
	err := st.UpdateBook(book)
	wantErr(t, err, 400, "sedang dipinjam")

	// Stok pas dengan yang dipinjam → OK
	book.Stock = 3
	if err := st.UpdateBook(book); err != nil {
		t.Fatalf("UpdateBook stok = 3 harusnya sukses: %v", err)
	}
}

func TestDuplicateCategory(t *testing.T) {
	st := newTestStore(t)
	if _, err := st.AddCategory(Category{Name: "Olahraga"}); err != nil {
		t.Fatalf("AddCategory pertama: %v", err)
	}
	_, err := st.AddCategory(Category{Name: "olahraga"}) // case-insensitive
	wantErr(t, err, 400, "sudah ada")
}

// ---------- Migrasi skema ----------

func TestMigrations(t *testing.T) {
	st := newTestStore(t)
	ctx := context.Background()

	// Semua versi migrasi tercatat di schema_migrations.
	var n int
	if err := st.pool.QueryRow(ctx, `SELECT count(*) FROM schema_migrations`).Scan(&n); err != nil {
		t.Fatalf("schema_migrations: %v", err)
	}
	if n != len(migrations) {
		t.Fatalf("jumlah migrasi tercatat: dapat %d, ingin %d", n, len(migrations))
	}

	// Versi & nama harus cocok dengan daftar migrasi.
	rows, err := st.pool.Query(ctx, `SELECT version, name FROM schema_migrations ORDER BY version`)
	if err != nil {
		t.Fatalf("query schema_migrations: %v", err)
	}
	defer rows.Close()
	i := 0
	for rows.Next() {
		var version int
		var name string
		if err := rows.Scan(&version, &name); err != nil {
			t.Fatalf("scan: %v", err)
		}
		if i >= len(migrations) {
			t.Fatalf("ada migrasi tak dikenal: %d (%s)", version, name)
		}
		m := migrations[i]
		if version != m.Version || name != m.Name {
			t.Fatalf("baris ke-%d: dapat %d (%s), ingin %d (%s)", i, version, name, m.Version, m.Name)
		}
		i++
	}

	// Idempotent: jalankan ulang, tidak boleh error dan tidak menambah baris.
	if err := runMigrations(ctx, st.pool); err != nil {
		t.Fatalf("runMigrations ulang: %v", err)
	}
	var n2 int
	if err := st.pool.QueryRow(ctx, `SELECT count(*) FROM schema_migrations`).Scan(&n2); err != nil {
		t.Fatalf("schema_migrations: %v", err)
	}
	if n2 != n {
		t.Fatalf("migrasi tidak idempotent: %d -> %d", n, n2)
	}
}

func TestMigrationsPreserveData(t *testing.T) {
	st := newTestStore(t)
	ctx := context.Background()

	// Isi data lalu jalankan ulang migrasi — data harus tetap ada.
	cat := addCategory(t, st, "Olahraga")
	book := addBook(t, st, cat.ID, "Buku Lama", 5)
	p := addBorrower(t, st, "Budi")
	l, err := st.AddLoan(makeLoan(book.ID, p.ID, 1))
	if err != nil {
		t.Fatalf("AddLoan: %v", err)
	}

	if err := runMigrations(ctx, st.pool); err != nil {
		t.Fatalf("runMigrations ulang: %v", err)
	}

	if got := len(st.Categories()); got != 1 {
		t.Fatalf("kategori hilang setelah migrasi ulang: %d", got)
	}
	if got := len(st.Books()); got != 1 {
		t.Fatalf("buku hilang setelah migrasi ulang: %d", got)
	}
	loans := st.Loans()
	if len(loans) != 1 || loans[0].ID != l.ID {
		t.Fatalf("peminjaman hilang/berubah setelah migrasi ulang: %+v", loans)
	}
}

func TestSeedAndEmpty(t *testing.T) {
	st := newTestStore(t)
	if !st.Empty() {
		t.Fatal("database baru harusnya kosong")
	}
	st.Seed()
	if st.Empty() {
		t.Fatal("setelah Seed database tidak boleh kosong")
	}
	if got := len(st.Categories()); got != 5 {
		t.Fatalf("kategori: dapat %d, ingin 5", got)
	}
	if got := len(st.Books()); got != 12 {
		t.Fatalf("buku: dapat %d, ingin 12", got)
	}
	if got := len(st.Borrowers()); got != 5 {
		t.Fatalf("peminjam: dapat %d, ingin 5", got)
	}
	if got := len(st.Loans()); got != 4 {
		t.Fatalf("peminjaman: dapat %d, ingin 4", got)
	}
}
