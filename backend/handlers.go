package perpustakaan

import (
	"encoding/json"
	"net/http"
	"sort"
	"strings"
	"time"
)

// Handler memuat routing dan seluruh handler HTTP.
type Handler struct {
	store Store
}

func NewHandler(store Store) *Handler {
	return &Handler{store: store}
}

// APIError adalah error dengan status HTTP yang dapat dikirim ke klien.
type APIError struct {
	Status int
	Msg    string
}

func (e *APIError) Error() string { return e.Msg }

func badRequest(msg string) *APIError { return &APIError{Status: http.StatusBadRequest, Msg: msg} }
func notFound(msg string) *APIError   { return &APIError{Status: http.StatusNotFound, Msg: msg} }

// ---------- Helper HTTP ----------

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, err error) {
	if ae, ok := err.(*APIError); ok {
		writeJSON(w, ae.Status, map[string]string{"error": ae.Msg})
		return
	}
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
}

func decodeJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

// cors menambahkan header CORS agar frontend (di port berbeda saat dev) bisa
// mengakses API. Mode produksi biasanya memakai reverse proxy sehingga ini
// bisa dinonaktifkan.
func (h *Handler) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Routes mendaftarkan seluruh endpoint REST API.
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", h.health)
	mux.HandleFunc("GET /api/stats", h.stats)

	mux.HandleFunc("GET /api/categories", h.listCategories)
	mux.HandleFunc("POST /api/categories", h.createCategory)
	mux.HandleFunc("DELETE /api/categories/{id}", h.deleteCategory)

	mux.HandleFunc("GET /api/books", h.listBooks)
	mux.HandleFunc("POST /api/books", h.createBook)
	mux.HandleFunc("PUT /api/books/{id}", h.updateBook)
	mux.HandleFunc("DELETE /api/books/{id}", h.deleteBook)

	mux.HandleFunc("GET /api/borrowers", h.listBorrowers)
	mux.HandleFunc("POST /api/borrowers", h.createBorrower)
	mux.HandleFunc("PUT /api/borrowers/{id}", h.updateBorrower)
	mux.HandleFunc("DELETE /api/borrowers/{id}", h.deleteBorrower)

	mux.HandleFunc("GET /api/loans", h.listLoans)
	mux.HandleFunc("POST /api/loans", h.createLoan)
	mux.HandleFunc("POST /api/loans/{id}/return", h.returnLoan)
	mux.HandleFunc("DELETE /api/loans/{id}", h.deleteLoan)

	return h.cors(mux)
}

// ---------- Sistem & statistik ----------

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) stats(w http.ResponseWriter, r *http.Request) {
	categories := h.store.Categories()
	books := h.store.Books()
	borrowers := h.store.Borrowers()
	loans := h.store.Loans()

	st := Stats{TotalCategories: len(categories), TotalBooks: len(books),
		TotalBorrowers: len(borrowers)}

	byID := map[string]string{}
	for _, b := range books {
		byID[b.ID] = b.Title
	}
	popCount := map[string]int{}
	for _, l := range loans {
		if l.ReturnedAt == nil {
			st.ActiveLoans++
			st.BooksOut += l.Quantity
		} else {
			st.ReturnedLoans++
		}
		st.TotalStock += 0
		popCount[l.BookID] += l.Quantity
	}
	for _, b := range books {
		st.TotalStock += b.Stock
	}

	type pc struct {
		id    string
		count int
	}
	var sorted []pc
	for id, c := range popCount {
		sorted = append(sorted, pc{id, c})
	}
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].count != sorted[j].count {
			return sorted[i].count > sorted[j].count
		}
		return byID[sorted[i].id] < byID[sorted[j].id]
	})
	for i := 0; i < len(sorted) && i < 5; i++ {
		st.PopularBooks = append(st.PopularBooks, PopularBook{
			BookID: sorted[i].id,
			Title:  byID[sorted[i].id],
			Count:  sorted[i].count,
		})
	}

	writeJSON(w, http.StatusOK, st)
}

// ---------- Kategori ----------

func (h *Handler) listCategories(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.store.Categories())
}

func (h *Handler) createCategory(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, badRequest("JSON tidak valid"))
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		writeErr(w, badRequest("Nama kategori wajib diisi"))
		return
	}
	c, err := h.store.AddCategory(Category{Name: in.Name})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (h *Handler) deleteCategory(w http.ResponseWriter, r *http.Request) {
	if err := h.store.DeleteCategory(r.PathValue("id")); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Kategori dihapus"})
}

// ---------- Buku ----------

func (h *Handler) listBooks(w http.ResponseWriter, r *http.Request) {
	books := h.store.Books()
	categories := h.store.Categories()
	loans := h.store.Loans()

	catName := map[string]string{}
	for _, c := range categories {
		catName[c.ID] = c.Name
	}
	borrowed := map[string]int{}
	for _, l := range loans {
		if l.ReturnedAt == nil {
			borrowed[l.BookID] += l.Quantity
		}
	}

	filter := r.URL.Query().Get("categoryId")
	views := []BookView{}
	for _, b := range books {
		if filter != "" && b.CategoryID != filter {
			continue
		}
		bq := borrowed[b.ID]
		views = append(views, BookView{
			ID: b.ID, CategoryID: b.CategoryID, CategoryName: catName[b.CategoryID],
			Title: b.Title, Author: b.Author, Description: b.Description,
			Stock: b.Stock, Borrowed: bq, Available: b.Stock - bq,
		})
	}
	sort.Slice(views, func(i, j int) bool { return views[i].Title < views[j].Title })
	writeJSON(w, http.StatusOK, views)
}

func (h *Handler) createBook(w http.ResponseWriter, r *http.Request) {
	var in struct {
		CategoryID  string `json:"categoryId"`
		Title       string `json:"title"`
		Author      string `json:"author"`
		Description string `json:"description"`
		Stock       int    `json:"stock"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, badRequest("JSON tidak valid"))
		return
	}
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		writeErr(w, badRequest("Judul buku wajib diisi"))
		return
	}
	if in.Stock < 0 {
		writeErr(w, badRequest("Stok tidak boleh negatif"))
		return
	}
	b, err := h.store.AddBook(Book{CategoryID: in.CategoryID, Title: in.Title,
		Author: in.Author, Description: in.Description, Stock: in.Stock})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, b)
}

func (h *Handler) updateBook(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var in Book
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, badRequest("JSON tidak valid"))
		return
	}
	in.ID = id
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		writeErr(w, badRequest("Judul buku wajib diisi"))
		return
	}
	if in.Stock < 0 {
		writeErr(w, badRequest("Stok tidak boleh negatif"))
		return
	}
	if err := h.store.UpdateBook(in); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, in)
}

func (h *Handler) deleteBook(w http.ResponseWriter, r *http.Request) {
	if err := h.store.DeleteBook(r.PathValue("id")); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Buku dihapus"})
}

// ---------- Peminjam ----------

func (h *Handler) listBorrowers(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.store.Borrowers())
}

func (h *Handler) createBorrower(w http.ResponseWriter, r *http.Request) {
	var in Borrower
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, badRequest("JSON tidak valid"))
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		writeErr(w, badRequest("Nama peminjam wajib diisi"))
		return
	}
	b, err := h.store.AddBorrower(in)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, b)
}

func (h *Handler) updateBorrower(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var in Borrower
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, badRequest("JSON tidak valid"))
		return
	}
	in.ID = id
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		writeErr(w, badRequest("Nama peminjam wajib diisi"))
		return
	}
	if err := h.store.UpdateBorrower(in); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, in)
}

func (h *Handler) deleteBorrower(w http.ResponseWriter, r *http.Request) {
	if err := h.store.DeleteBorrower(r.PathValue("id")); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Peminjam dihapus"})
}

// ---------- Peminjaman ----------

func (h *Handler) listLoans(w http.ResponseWriter, r *http.Request) {
	loans := h.store.Loans()
	books := h.store.Books()
	categories := h.store.Categories()
	borrowers := h.store.Borrowers()

	bookByID := map[string]Book{}
	for _, b := range books {
		bookByID[b.ID] = b
	}
	catByID := map[string]string{}
	for _, c := range categories {
		catByID[c.ID] = c.Name
	}
	borByID := map[string]Borrower{}
	for _, p := range borrowers {
		borByID[p.ID] = p
	}

	views := []LoanView{}
	for _, l := range loans {
		status := "dipinjam"
		if l.ReturnedAt != nil {
			status = "dikembalikan"
		}
		b := bookByID[l.BookID]
		p := borByID[l.BorrowerID]
		views = append(views, LoanView{
			ID: l.ID, BookID: l.BookID, BookTitle: b.Title, Category: catByID[b.CategoryID],
			BorrowerID: l.BorrowerID, Borrower: p.Name, Quantity: l.Quantity,
			BorrowedAt: l.BorrowedAt, DueDate: l.DueDate, ReturnedAt: l.ReturnedAt,
			Status: status,
		})
	}
	// Yang masih dipinjam tampil lebih dulu, lalu diurutkan dari terbaru.
	sort.Slice(views, func(i, j int) bool {
		if (views[i].ReturnedAt == nil) != (views[j].ReturnedAt == nil) {
			return views[i].ReturnedAt == nil
		}
		return views[i].BorrowedAt > views[j].BorrowedAt
	})
	writeJSON(w, http.StatusOK, views)
}

func (h *Handler) createLoan(w http.ResponseWriter, r *http.Request) {
	var in struct {
		BookID     string `json:"bookId"`
		BorrowerID string `json:"borrowerId"`
		Quantity   int    `json:"quantity"`
		DueDate    string `json:"dueDate"` // opsional, default +7 hari
	}
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, badRequest("JSON tidak valid"))
		return
	}
	if in.BookID == "" || in.BorrowerID == "" {
		writeErr(w, badRequest("Buku dan peminjam wajib dipilih"))
		return
	}
	now := time.Now()
	due := in.DueDate
	if due == "" {
		due = now.Add(7 * 24 * time.Hour).Format(time.RFC3339)
	} else {
		t, err := time.Parse(time.RFC3339, due)
		if err != nil {
			writeErr(w, badRequest("Format tanggal kembali tidak valid (gunakan RFC3339, contoh: 2026-08-22T00:00:00Z)"))
			return
		}
		due = t.Format(time.RFC3339)
	}
	l, err := h.store.AddLoan(Loan{
		BookID:     in.BookID,
		BorrowerID: in.BorrowerID,
		Quantity:   in.Quantity,
		BorrowedAt: now.Format(time.RFC3339),
		DueDate:    due,
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, l)
}

func (h *Handler) returnLoan(w http.ResponseWriter, r *http.Request) {
	if err := h.store.ReturnLoan(r.PathValue("id"), time.Now()); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Buku dikembalikan"})
}

func (h *Handler) deleteLoan(w http.ResponseWriter, r *http.Request) {
	if err := h.store.DeleteLoan(r.PathValue("id")); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Catatan peminjaman dihapus"})
}
