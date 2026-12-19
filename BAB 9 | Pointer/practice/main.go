package main

import "fmt"

// Pointer dan fungsi
// 1. contoh tanpa pointer(nilai tidak berubah)

func ubah(x int) {
	x = 100
}

// 2. contoh dengan pointer (nilai berubah)

func ganti(y *int) {
	*y = 200
}

func main() {

	// 1. Mengambil alamat variabel (&)

	var umur int = 17
	var ptr *int = &umur

	fmt.Println("Umur:", umur)
	fmt.Println("Alamat Umur:", &umur)
	fmt.Println("Pointer ptr:", ptr)

	// 2. Mengakses nilai dari pointer (*)

	fmt.Println("Nilai melalui pointer:", *ptr)

	a := 10
	ubah(a)
	fmt.Println(a) // Tetap 10

	b := 20
	ganti(&b)
	fmt.Println(b) // Jadi 200, yeayy

	// 3. Pointer Default

	angka := new(int)
	*angka = 50
	fmt.Println(*angka) // Output 50
}