package main

import "fmt"

// 1. Function tanpa parameter dan return

func hello() {
	fmt.Println("Hello from Fsociety!")
}

// 2. Function dengan parameter

func greet(name string) {
	fmt.Println("Bonsoir", name)
}

// 3. Function dengan beberapa parameter

func multiplication(a, b int) {
	fmt.Println("Result:", a*b)
}

// 4. Function dengan return value

func plus(a, b int) int {
	return a + b
}

// 5. Multiple return value

func hitung(a, b int) (int, int) {
	return a + b, a * b
}

// 6. Function dengan return bernama

func bagi(a, b int) (hasil int) {
	hasil = a / b
	return
}

func main() {

	// 7. Function di dalam function

	f := func(nama string) {
		fmt.Println("Hai", nama)
	}

	hello()
	greet("Elliot")
	multiplication(5, 2)
	hasil := plus(3, 4)
	fmt.Println(hasil)
	jumlah, perkalian := hitung(2, 5)
	fmt.Println("Jumlah:", jumlah)
	fmt.Println("Perkalian", perkalian)
	hasilbagi := bagi(6, 2)
	fmt.Println(hasilbagi)
	f("Alok")
}
