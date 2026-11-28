package main

import "fmt"

// Deklarasi Struct
type Mahasiswa struct {
	Nama string
	Umur int
}

// Method dengan Value Receiver (hanya membaca data)
func (m Mahasiswa) Perkenalan() {
	fmt.Printf("Halo, nama saya %s dan umur saya %d\n", m.Nama, m.Umur)
}

func (m Mahasiswa) TahunLahir(tahunSekarang int) int {
	return tahunSekarang - m.Umur
}

// Value Receiver tidak bisa mengubah data asli struct
func (m Mahasiswa) UbahNamaBaru(nama string) {
	m.Nama = nama
}

// Pointer Receiver (*Mahasiswa) bisa mengubah data asli struct
func (m *Mahasiswa) UbahNama(nama string) {
	m.Nama = nama
}

func main() {
	// Contoh 1: Memanggil Perkenalan() dan TahunLahir()
	mhs1 := Mahasiswa{Nama: "Adit", Umur: 21}
	mhs1.Perkenalan()
	fmt.Println("Tahun lahir:", mhs1.TahunLahir(2026))

	fmt.Println("--------------------")

	// Contoh 2: Perbandingan Value Receiver vs Pointer Receiver
	mhs2 := Mahasiswa{Nama: "Rudi", Umur: 22}

	mhs2.UbahNamaBaru("Budi")
	fmt.Println("Setelah UbahNamaBaru (tanpa pointer):", mhs2.Nama) // Tetap Rudi

	mhs2.UbahNama("Santi")
	fmt.Println("Setelah UbahNama (pakai pointer):", mhs2.Nama) // Berubah jadi Santi
}
