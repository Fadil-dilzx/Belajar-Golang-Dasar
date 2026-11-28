package main

import "fmt"

func main() {
	a := 10
	b := 3

	x := 5
	y := 7

	// Gunakan nama variabel baru (misalnya c dan d) untuk tipe boolean
	c := true
	d := false

	fmt.Println(c && d) // false
	fmt.Println(c || d) // true
	fmt.Println(!c)     // false
	fmt.Println(x < y)  // true
	fmt.Println(x == y) // false
	fmt.Println(a + b)  // Output: 13
	fmt.Println(a % b)  // Output: 1
}
