package perpustakaan

import "time"

// SeedBook adalah satu entri katalog buku (tanpa ID; ID dibuat oleh store).
type SeedBook struct {
	Category    string
	Title       string
	Author      string
	Description string
	Stock       int
}

// SeedLoan adalah spesifikasi peminjaman contoh. BookIdx/BorrowerIdx menunjuk
// indeks pada katalog; delta dihitung relatif terhadap waktu sekarang.
type SeedLoan struct {
	BookIdx       int
	BorrowerIdx   int
	Quantity      int
	BorrowedDelta time.Duration // negatif = di masa lalu
	DueDelta      time.Duration
	ReturnedDelta *time.Duration // nil = masih dipinjam
}

func duration(days int) time.Duration {
	return time.Duration(days) * 24 * time.Hour
}

func ptr(d time.Duration) *time.Duration { return &d }

// seedCatalog mengembalikan data contoh yang sama untuk kedua store:
// 5 kategori, 12 buku (olahraga, agama, teknologi, sains, fiksi),
// 5 peminjam, dan 4 catatan peminjaman.
func seedCatalog() (categories []string, books []SeedBook, borrowers []Borrower, loans []SeedLoan) {
	categories = []string{"Olahraga", "Agama", "Teknologi", "Sains", "Fiksi"}

	books = []SeedBook{
		// --- Olahraga ---
		{"Olahraga", "Teknik Dasar Sepak Bola", "Rudi Hartono", "Panduan lengkap teknik menendang, mengoper, dan menggiring bola.", 5},
		{"Olahraga", "Bulu Tangkis untuk Pemula", "Siti Rahayu", "Langkah awal mengenal bulu tangkis: servis, smash, dan pola latihan.", 4},
		{"Olahraga", "Renang Gaya Bebas", "Bambang Sutrisno", "Latihan pernapasan dan gerakan kaki untuk perenang pemula.", 3},
		// --- Agama ---
		{"Agama", "Fiqih Ibadah Sehari-hari", "KH. Ahmad Zainuddin", "Tuntunan sholat, puasa, zakat, dan haji secara praktis.", 6},
		{"Agama", "Tafsir Al-Qur'an Ringkas", "Prof. Dr. Muhammad Nuh", "Penjelasan singkat ayat-ayat pilihan Al-Qur'an.", 4},
		{"Agama", "Akhlak Mulia dalam Kehidupan", "Dr. Syafii Maarif", "Etika dan budi pekerti dalam kehidupan bermasyarakat.", 5},
		// --- Teknologi ---
		{"Teknologi", "Dasar-Dasar Pemrograman Go", "Eko Kurniawan", "Pengenalan bahasa pemrograman Go untuk pemula.", 7},
		{"Teknologi", "Pengenalan Kecerdasan Buatan", "Maya Puspita", "Konsep dasar AI dan penerapannya di dunia nyata.", 4},
		// --- Sains ---
		{"Sains", "Fisika Dasar untuk SMA", "Dr. Hendra Gunawan", "Mekanika, listrik, dan gelombang untuk pelajar.", 5},
		{"Sains", "Biologi: Sel dan Kehidupan", "Dr. Ratna Dewi", "Struktur sel dan proses-proses kehidupan.", 3},
		// --- Fiksi ---
		{"Fiksi", "Laskar Pelangi", "Andrea Hirata", "Kisah anak-anak Belitung yang gigih mengejar mimpi.", 8},
		{"Fiksi", "Bumi Manusia", "Pramoedya Ananta Toer", "Novel sejarah berlatar masa kolonial.", 4},
	}

	borrowers = []Borrower{
		{Name: "Budi Santoso", Email: "budi@example.com", Phone: "0812-3456-7890"},
		{Name: "Siti Aminah", Email: "siti@example.com", Phone: "0813-9876-5432"},
		{Name: "Andi Wijaya", Email: "andi@example.com", Phone: "0821-1111-2222"},
		{Name: "Dewi Lestari", Email: "dewi@example.com", Phone: "0857-3333-4444"},
		{Name: "Rizky Pratama", Email: "rizky@example.com", Phone: "0896-5555-6666"},
	}

	loans = []SeedLoan{
		{BookIdx: 0, BorrowerIdx: 0, Quantity: 1, BorrowedDelta: duration(-3), DueDelta: duration(4)},
		{BookIdx: 5, BorrowerIdx: 1, Quantity: 1, BorrowedDelta: duration(-2), DueDelta: duration(5)},
		{BookIdx: 10, BorrowerIdx: 2, Quantity: 2, BorrowedDelta: duration(-10), DueDelta: duration(-8), ReturnedDelta: ptr(duration(-8))},
		{BookIdx: 2, BorrowerIdx: 3, Quantity: 1, BorrowedDelta: duration(-5), DueDelta: duration(-3), ReturnedDelta: ptr(duration(-3))},
	}

	return categories, books, borrowers, loans
}
