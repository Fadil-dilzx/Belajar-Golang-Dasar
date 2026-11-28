package main

import "fmt"

// Fungsi dengan parameter biasa (pass by value)
func ubahNilai(x int) {
	x = 100
}

// Fungsi dengan parameter pointer (pass by reference)
func ubahPointer(x *int) {
	*x = 100
}

func main() {
	// 1. Dasar Pointer (& dan *)
	var angka int = 10
	var ptr *int = &angka

	fmt.Println("Nilai angka:", angka)
	fmt.Println("Alamat angka:", &angka)
	fmt.Println("Pointer ptr:", ptr)
	fmt.Println("Nilai melalui pointer:", *ptr)

	fmt.Println("--------------------")

	// 2. Perbandingan fungsi tanpa pointer vs dengan pointer
	a := 10
	ubahNilai(a)
	fmt.Println("Setelah ubahNilai:", a) // Tetap 10

	ubahPointer(&a)
	fmt.Println("Setelah ubahPointer:", a) // Berubah jadi 100

	fmt.Println("--------------------")

	// 3. Membuat pointer dengan fungsi new()
	angkaBaru := new(int)
	*angkaBaru = 50
	fmt.Println("Nilai angkaBaru:", *angkaBaru) // Output: 50
}
