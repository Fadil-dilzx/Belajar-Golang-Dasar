package main

import "fmt"

func main() {
	const phi = 3.14
	const aplikasi = "Belajar Golang"

	const angka = 10 // Tipe akan disesuaikan saat digunakan
	const umur int = 25

	const (
		satu = 1
		dua  = 2
		tiga = 3
	)

	const (
		A = iota // 0
		B        // 1
		C        // 2
	)

	// Menampilkan semua nilai konstanta
	fmt.Println("Phi:", phi)
	fmt.Println("Aplikasi:", aplikasi)
	fmt.Println("Angka:", angka)
	fmt.Println("Umur:", umur)
	fmt.Println("Urutan:", satu, dua, tiga)
	fmt.Println("Nilai Iota (A, B, C):", A, B, C)
}
