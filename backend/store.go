package perpustakaan

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

// DB adalah seluruh isi penyimpanan JSON.
type DB struct {
	Categories []Category    `json:"categories"`
	Books      []Book        `json:"books"`
	Borrowers  []Borrower    `json:"borrowers"`
	Loans      []Loan        `json:"loans"`
	Seq        map[string]int `json:"seq"`
}

// JSONStore menyimpan data ke satu file JSON dengan penguncian untuk keamanan
// terhadap permintaan bersamaan (concurrent requests).
type JSONStore struct {
	mu   sync.Mutex
	path string
	db   *DB
}

var _ Store = (*JSONStore)(nil)

// NewJSONStore membuka (atau membuat) file penyimpanan JSON.
func NewJSONStore(path string) (*JSONStore, error) {
	s := &JSONStore{path: path}
	if data, err := os.ReadFile(path); err == nil {
		var db DB
		if err := json.Unmarshal(data, &db); err != nil {
			return nil, fmt.Errorf("gagal membaca %s: %w", path, err)
		}
		if db.Seq == nil {
			db.Seq = map[string]int{}
		}
		s.db = &db
	} else {
		s.db = &DB{Seq: map[string]int{}}
	}
	return s, nil
}

// Close tidak melakukan apa-apa untuk JSONStore (disediakan untuk interface).
func (s *JSONStore) Close() {}

// SeedIfEmpty mengisi data contoh bila penyimpanan kosong.
func (s *JSONStore) SeedIfEmpty() error {
	if s.Empty() {
		s.Seed()
	}
	return nil
}

func (s *JSONStore) Empty() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.db.Categories) == 0 && len(s.db.Books) == 0 &&
		len(s.db.Borrowers) == 0 && len(s.db.Loans) == 0
}

func (d *DB) nextID(prefix, key string) string {
	d.Seq[key]++
	return fmt.Sprintf("%s%d", prefix, d.Seq[key])
}

// saveLocked menulis data ke file (atomik: tulis ke file temp lalu rename).
// Pemanggil harus sudah memegang kunci s.mu.
func (s *JSONStore) saveLocked() error {
	data, err := json.MarshalIndent(s.db, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// ---------- Baca data (salinan slice, aman untuk dibaca) ----------

func (s *JSONStore) Categories() []Category {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Category(nil), s.db.Categories...)
}

func (s *JSONStore) Books() []Book {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Book(nil), s.db.Books...)
}

func (s *JSONStore) Borrowers() []Borrower {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Borrower(nil), s.db.Borrowers...)
}

func (s *JSONStore) Loans() []Loan {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Loan(nil), s.db.Loans...)
}

// ---------- Helper pencarian & perhitungan ----------

func findCategory(list []Category, id string) *Category {
	for i := range list {
		if list[i].ID == id {
			return &list[i]
		}
	}
	return nil
}

func findBook(list []Book, id string) *Book {
	for i := range list {
		if list[i].ID == id {
			return &list[i]
		}
	}
	return nil
}

func findBorrower(list []Borrower, id string) *Borrower {
	for i := range list {
		if list[i].ID == id {
			return &list[i]
		}
	}
	return nil
}

func findLoan(list []Loan, id string) *Loan {
	for i := range list {
		if list[i].ID == id {
			return &list[i]
		}
	}
	return nil
}

// borrowedQty menjumlahkan eksemplar yang sedang dipinjam (belum kembali)
// untuk satu judul buku.
func borrowedQty(db *DB, bookID string) int {
	n := 0
	for _, l := range db.Loans {
		if l.BookID == bookID && l.ReturnedAt == nil {
			n += l.Quantity
		}
	}
	return n
}

// ---------- Tulis data ----------

func (s *JSONStore) AddCategory(c Category) (Category, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, x := range s.db.Categories {
		if stringsEqualFold(x.Name, c.Name) {
			return Category{}, badRequest("Kategori '" + c.Name + "' sudah ada")
		}
	}
	c.ID = s.db.nextID("c", "category")
	s.db.Categories = append(s.db.Categories, c)
	if err := s.saveLocked(); err != nil {
		return Category{}, err
	}
	return c, nil
}

func (s *JSONStore) DeleteCategory(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, b := range s.db.Books {
		if b.CategoryID == id {
			return badRequest("Kategori masih memiliki buku, pindahkan/hapus bukunya dulu")
		}
	}
	idx := -1
	for i, c := range s.db.Categories {
		if c.ID == id {
			idx = i
			break
		}
	}
	if idx == -1 {
		return notFound("Kategori tidak ditemukan")
	}
	s.db.Categories = append(s.db.Categories[:idx], s.db.Categories[idx+1:]...)
	return s.saveLocked()
}

func (s *JSONStore) AddBook(b Book) (Book, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if findCategory(s.db.Categories, b.CategoryID) == nil {
		return Book{}, badRequest("Kategori tidak ditemukan")
	}
	b.ID = s.db.nextID("b", "book")
	s.db.Books = append(s.db.Books, b)
	if err := s.saveLocked(); err != nil {
		return Book{}, err
	}
	return b, nil
}

func (s *JSONStore) UpdateBook(b Book) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := findBook(s.db.Books, b.ID)
	if cur == nil {
		return notFound("Buku tidak ditemukan")
	}
	if findCategory(s.db.Categories, b.CategoryID) == nil {
		return badRequest("Kategori tidak ditemukan")
	}
	if b.Stock < borrowedQty(s.db, b.ID) {
		return badRequest(fmt.Sprintf("Stok tidak boleh kurang dari jumlah yang sedang dipinjam (%d)", borrowedQty(s.db, b.ID)))
	}
	*cur = b
	return s.saveLocked()
}

func (s *JSONStore) DeleteBook(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, l := range s.db.Loans {
		if l.BookID == id {
			return badRequest("Buku memiliki riwayat peminjaman, tidak bisa dihapus")
		}
	}
	idx := -1
	for i, b := range s.db.Books {
		if b.ID == id {
			idx = i
			break
		}
	}
	if idx == -1 {
		return notFound("Buku tidak ditemukan")
	}
	s.db.Books = append(s.db.Books[:idx], s.db.Books[idx+1:]...)
	return s.saveLocked()
}

func (s *JSONStore) AddBorrower(b Borrower) (Borrower, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b.ID = s.db.nextID("p", "borrower")
	s.db.Borrowers = append(s.db.Borrowers, b)
	if err := s.saveLocked(); err != nil {
		return Borrower{}, err
	}
	return b, nil
}

func (s *JSONStore) UpdateBorrower(b Borrower) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := findBorrower(s.db.Borrowers, b.ID)
	if cur == nil {
		return notFound("Peminjam tidak ditemukan")
	}
	*cur = b
	return s.saveLocked()
}

func (s *JSONStore) DeleteBorrower(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, l := range s.db.Loans {
		if l.BorrowerID == id {
			return badRequest("Peminjam memiliki riwayat peminjaman, tidak bisa dihapus")
		}
	}
	idx := -1
	for i, b := range s.db.Borrowers {
		if b.ID == id {
			idx = i
			break
		}
	}
	if idx == -1 {
		return notFound("Peminjam tidak ditemukan")
	}
	s.db.Borrowers = append(s.db.Borrowers[:idx], s.db.Borrowers[idx+1:]...)
	return s.saveLocked()
}

func (s *JSONStore) AddLoan(l Loan) (Loan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b := findBook(s.db.Books, l.BookID)
	if b == nil {
		return Loan{}, notFound("Buku tidak ditemukan")
	}
	if findBorrower(s.db.Borrowers, l.BorrowerID) == nil {
		return Loan{}, notFound("Peminjam tidak ditemukan")
	}
	if l.Quantity < 1 {
		return Loan{}, badRequest("Jumlah yang dipinjam minimal 1")
	}
	avail := b.Stock - borrowedQty(s.db, l.BookID)
	if l.Quantity > avail {
		return Loan{}, badRequest(fmt.Sprintf("Stok tersedia hanya %d, tidak cukup untuk meminjam %d", avail, l.Quantity))
	}
	l.ID = s.db.nextID("l", "loan")
	s.db.Loans = append(s.db.Loans, l)
	if err := s.saveLocked(); err != nil {
		return Loan{}, err
	}
	return l, nil
}

func (s *JSONStore) ReturnLoan(id string, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	l := findLoan(s.db.Loans, id)
	if l == nil {
		return notFound("Peminjaman tidak ditemukan")
	}
	if l.ReturnedAt != nil {
		return badRequest("Buku ini sudah dikembalikan")
	}
	ts := at.Format(time.RFC3339)
	l.ReturnedAt = &ts
	return s.saveLocked()
}

func (s *JSONStore) DeleteLoan(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	idx := -1
	for i, l := range s.db.Loans {
		if l.ID == id {
			idx = i
			break
		}
	}
	if idx == -1 {
		return notFound("Peminjaman tidak ditemukan")
	}
	s.db.Loans = append(s.db.Loans[:idx], s.db.Loans[idx+1:]...)
	return s.saveLocked()
}

func stringsEqualFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		c1, c2 := a[i], b[i]
		if 'A' <= c1 && c1 <= 'Z' {
			c1 += 'a' - 'A'
		}
		if 'A' <= c2 && c2 <= 'Z' {
			c2 += 'a' - 'A'
		}
		if c1 != c2 {
			return false
		}
	}
	return true
}

// Seed mengisi data contoh bila penyimpanan kosong.
func (s *JSONStore) Seed() {
	s.mu.Lock()
	defer s.mu.Unlock()

	categories, books, borrowers, loans := seedCatalog()
	now := time.Now()

	catID := map[string]string{}
	for _, name := range categories {
		c := Category{ID: s.db.nextID("c", "category"), Name: name}
		catID[name] = c.ID
		s.db.Categories = append(s.db.Categories, c)
	}

	bookIDs := []string{}
	for _, sb := range books {
		b := Book{ID: s.db.nextID("b", "book"), CategoryID: catID[sb.Category],
			Title: sb.Title, Author: sb.Author, Description: sb.Description, Stock: sb.Stock}
		bookIDs = append(bookIDs, b.ID)
		s.db.Books = append(s.db.Books, b)
	}

	borIDs := []string{}
	for _, br := range borrowers {
		b := Borrower{ID: s.db.nextID("p", "borrower"), Name: br.Name, Email: br.Email, Phone: br.Phone}
		borIDs = append(borIDs, b.ID)
		s.db.Borrowers = append(s.db.Borrowers, b)
	}

	for _, sl := range loans {
		l := Loan{
			ID:         s.db.nextID("l", "loan"),
			BookID:     bookIDs[sl.BookIdx],
			BorrowerID: borIDs[sl.BorrowerIdx],
			Quantity:   sl.Quantity,
			BorrowedAt: now.Add(sl.BorrowedDelta).Format(time.RFC3339),
			DueDate:    now.Add(sl.DueDelta).Format(time.RFC3339),
		}
		if sl.ReturnedDelta != nil {
			ts := now.Add(*sl.ReturnedDelta).Format(time.RFC3339)
			l.ReturnedAt = &ts
		}
		s.db.Loans = append(s.db.Loans, l)
	}

	_ = s.saveLocked()
}
