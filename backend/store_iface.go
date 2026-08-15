package perpustakaan

import "time"

// Store adalah kontrak penyimpanan data. Dua implementasi tersedia:
// JSONStore (file JSON, tanpa dependensi) dan PGStore (PostgreSQL, mis. Neon).
// Handler hanya bergantung pada interface ini.
type Store interface {
	// Empty mengembalikan true jika belum ada data sama sekali.
	Empty() bool

	// Baca data (salinan).
	Categories() []Category
	Books() []Book
	Borrowers() []Borrower
	Loans() []Loan

	// Tulis data. ID dibuat oleh store; entity yang dikembalikan memuat ID.
	AddCategory(c Category) (Category, error)
	DeleteCategory(id string) error

	AddBook(b Book) (Book, error)
	UpdateBook(b Book) error
	DeleteBook(id string) error

	AddBorrower(b Borrower) (Borrower, error)
	UpdateBorrower(b Borrower) error
	DeleteBorrower(id string) error

	AddLoan(l Loan) (Loan, error)
	ReturnLoan(id string, at time.Time) error
	DeleteLoan(id string) error

	// Seed mengisi data contoh bila penyimpanan kosong.
	Seed()

	// SeedIfEmpty mengisi data contoh bila kosong, aman untuk inisialisasi
	// bersamaan (serverless): hanya satu pemanggil yang men-seed.
	SeedIfEmpty() error

	Close()
}
