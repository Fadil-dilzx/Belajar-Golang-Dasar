package main

import "fmt"

// 1. Deklarasi struct diletakkan di luar func main()
type Alamat struct {
	Kota  string
	Jalan string
}

type Mahasiswa struct {
	Nama   string
	Umur   int
	Aktif  bool
	Alamat Alamat
}

// 2. Deklarasi fungsi juga diletakkan di luar func main()
func ubahUmur(m *Mahasiswa) {
	m.Umur = 25
}

// 3. Semua eksekusi kode dimasukkan ke dalam func main()
func main() {
	// Contoh 1: Mengisi field satu per satu
	var mhs1 Mahasiswa
	mhs1.Nama = "Budi"
	mhs1.Umur = 20
	mhs1.Aktif = true
	fmt.Println(mhs1)

	// Contoh 2: Mengisi field langsung saat deklarasi
	mhs2 := Mahasiswa{
		Nama:  "Ani",
		Umur:  22,
		Aktif: false,
	}
	fmt.Println("Nama:", mhs2.Nama)
	fmt.Println("Umur:", mhs2.Umur)

	// Contoh 3: Nested Struct (Struct di dalam Struct)
	mhs := Mahasiswa{
		Nama: "Citra",
		Umur: 21,
		Alamat: Alamat{
			Kota:  "Bandung",
			Jalan: "Jl. Merdeka",
		},
	}
	fmt.Println(mhs.Alamat.Kota) // Output: Bandung

	// Contoh 4: Mengubah nilai struct menggunakan Pointer
	m := Mahasiswa{Nama: "Doni", Umur: 20}
	ubahUmur(&m)
	fmt.Println(m.Umur) // Output: 25
}
