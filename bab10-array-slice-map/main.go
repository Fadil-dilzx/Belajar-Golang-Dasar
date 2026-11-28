package main

import "fmt"

func main() {
	// 1. Array (ukuran tetap)
	var angka [3]int

	angka[0] = 10
	angka[1] = 20
	angka[2] = 30
	fmt.Println(angka[1]) // Output: 20

	// 2. Slice (ukuran dinamis) - gunakan nama baru 'angkaSlice'
	angkaSlice := []int{10, 20, 30}
	fmt.Println(angkaSlice[0]) // Output: 10
	angkaSlice = append(angkaSlice, 40)
	fmt.Println(angkaSlice) // [10 20 30 40]

	// 3. Mengambil Slice dari Array
	arr := [5]int{1, 2, 3, 4, 5}
	slice := arr[1:4] // Ambil elemen ke-1 sampai sebelum ke-4
	fmt.Println(slice) // [2 3 4]

	// 4. Map (pasangan key-value)
	nilai := map[string]int{
		"Andi": 90,
		"Budi": 85,
	}

	fmt.Println(nilai["Andi"]) // Output: 90

	val, ok := nilai["Dina"]

	if ok {
		fmt.Println("Ada:", val)
	} else {
		fmt.Println("Tidak ditemukan")
	}
}
