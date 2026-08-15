package perpustakaan

// Category adalah jenis/kategori buku, misal: Olahraga, Agama, Teknologi.
type Category struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Book adalah judul buku yang dapat dipinjam. Stock adalah total stok judul ini.
type Book struct {
	ID          string `json:"id"`
	CategoryID  string `json:"categoryId"`
	Title       string `json:"title"`
	Author      string `json:"author"`
	Description string `json:"description"`
	Stock       int    `json:"stock"`
}

// Borrower adalah orang yang meminjam buku.
type Borrower struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

// Loan adalah catatan peminjaman satu judul buku oleh satu peminjam.
// ReturnedAt nil berarti buku masih dipinjam (belum dikembalikan).
type Loan struct {
	ID         string  `json:"id"`
	BookID     string  `json:"bookId"`
	BorrowerID string  `json:"borrowerId"`
	Quantity   int     `json:"quantity"`
	BorrowedAt string  `json:"borrowedAt"` // RFC3339
	DueDate    string  `json:"dueDate"`    // RFC3339
	ReturnedAt *string `json:"returnedAt"` // RFC3339, nil jika belum dikembalikan
}

// BookView adalah tampilan buku yang diperkaya untuk API (dengan nama kategori
// dan jumlah stok yang sedang dipinjam/tersedia).
type BookView struct {
	ID           string `json:"id"`
	CategoryID   string `json:"categoryId"`
	CategoryName string `json:"categoryName"`
	Title        string `json:"title"`
	Author       string `json:"author"`
	Description  string `json:"description"`
	Stock        int    `json:"stock"`
	Borrowed     int    `json:"borrowed"`
	Available    int    `json:"available"`
}

// LoanView adalah tampilan peminjaman yang diperkaya untuk API.
type LoanView struct {
	ID         string  `json:"id"`
	BookID     string  `json:"bookId"`
	BookTitle  string  `json:"bookTitle"`
	Category   string  `json:"category"`
	BorrowerID string  `json:"borrowerId"`
	Borrower   string  `json:"borrower"`
	Quantity   int     `json:"quantity"`
	BorrowedAt string  `json:"borrowedAt"`
	DueDate    string  `json:"dueDate"`
	ReturnedAt *string `json:"returnedAt"`
	Status     string  `json:"status"` // "dipinjam" | "dikembalikan"
}

// Stats adalah ringkasan untuk dashboard.
type Stats struct {
	TotalCategories int           `json:"totalCategories"`
	TotalBooks      int           `json:"totalBooks"`
	TotalStock      int           `json:"totalStock"`
	TotalBorrowers  int           `json:"totalBorrowers"`
	ActiveLoans     int           `json:"activeLoans"`
	ReturnedLoans   int           `json:"returnedLoans"`
	BooksOut        int           `json:"booksOut"`
	PopularBooks    []PopularBook `json:"popularBooks"`
}

// PopularBook adalah judul buku yang paling sering dipinjam.
type PopularBook struct {
	BookID string `json:"bookId"`
	Title  string `json:"title"`
	Count  int    `json:"count"`
}
