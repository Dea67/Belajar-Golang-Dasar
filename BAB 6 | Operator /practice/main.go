package main

import "fmt"

func main() {
	//1. Operator Aritmatika
	// Operator ini digunakan untuk operasi matematika dasar

	a := 10
	b := 3
	fmt.Println("a + b=", a + b) //Output: 13
	fmt.Println("a % b=", a % b) //Output: 1

	// "+" (Penjumlahan)
	// "-" (Pengurangan)
	// "*" (Perkalian)
	// "/" (Pembagian)
	// "%" (Modulus)

	//2. Operator Perbandingan
	// Operator ini menghasilkan nilai boolean (true atau false)

	x := 5
	y := 7
	fmt.Println("5 < 7:", x < y)  // true
	fmt.Println("5 == 7:", x == y) // false

	//3. Operator Logika
	// Digunakan untuk menggabungkan kondisi boolean

	c := true
	d := false
	fmt.Println("c && d:", c && d) // false
	fmt.Println("c || d:", c || d) // true
	fmt.Println("!c:", !c)         // false

	// && (AND) semua kondisi harus benar
	// || (OR) minimal satu kondisi benar
	// ! (NOT) membalik nilai boolean

}