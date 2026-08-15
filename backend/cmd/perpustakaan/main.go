// Binary server standalone untuk aplikasi perpustakaan.
// Jalankan: go run ./cmd/perpustakaan   (dari folder backend)
package main

import (
	perpustakaan "peminjaman-buku"
)

func main() {
	perpustakaan.Run()
}
