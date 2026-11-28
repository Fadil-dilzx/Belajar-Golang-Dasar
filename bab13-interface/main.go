package main

import "fmt"

// 1. Deklarasi Interface
type BisaBerjalan interface {
	Jalan()
}

// 2. Deklarasi Struct
type Manusia struct {
	Nama string
}

type Robot struct {
	Kode string
}

// 3. Implementasi Method Jalan() untuk Manusia dan Robot
func (m Manusia) Jalan() {
	fmt.Println(m.Nama, "sedang berjalan")
}

func (r Robot) Jalan() {
	fmt.Println("Robot", r.Kode, "berjalan otomatis")
}

// 4. Fungsi yang menerima parameter Interface
func Gerakkan(b BisaBerjalan) {
	b.Jalan()
}

// 5. Fungsi dengan Empty Interface (interface{} / any)
func CetakData(data interface{}) {
	fmt.Println("Data:", data)
}

func main() {
	m := Manusia{Nama: "Andi"}
	r := Robot{Kode: "RX-01"}

	Gerakkan(m)
	Gerakkan(r)

	fmt.Println("--------------------")

	// Memanggil CetakData dengan berbagai tipe data berbeda
	CetakData("Halo Golang")
	CetakData(123)
	CetakData(true)
}
