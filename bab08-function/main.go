package main

import "fmt"

// 1. Deklarasi semua fungsi diletakkan di luar func main()
func sapa() {
	fmt.Println("Halo dari fungsi!")
}

func halo(nama string) {
	fmt.Println("Halo", nama)
}

func tambah(a int, b int) {
	fmt.Println("Hasil tambah:", a+b)
}

func kali(a, b int) int {
	return a * b
}

func hitung(a, b int) (int, int) {
	return a + b, a * b
}

func bagi(a, b int) (hasil int) {
	hasil = a / b
	return
}

// 2. Semua pemanggilan fungsi & eksekusi diletakkan di dalam func main()
func main() {
	sapa()
	halo("Golang")
	tambah(5, 3)

	hasil := kali(3, 4)
	fmt.Println("Hasil kali:", hasil) // Output: 12

	jumlah, perkalian := hitung(2, 5)
	fmt.Println("Jumlah:", jumlah)
	fmt.Println("Perkalian:", perkalian)

	hasilBagi := bagi(10, 2)
	fmt.Println("Hasil bagi:", hasilBagi)

	// Anonymous function (fungsi tanpa nama) boleh dibuat di dalam main()
	f := func(nama string) {
		fmt.Println("Hai", nama)
	}
	f("Golang")
}
