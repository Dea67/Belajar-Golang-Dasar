package main

import "fmt"

func main() {
	//1. Struktur Kondisional (if, else if, else)
	// Struktur if digunakan untuk menjalankan blok kode hanya jika suatu kondisi bernilai true

	nilai := 85

	if nilai >= 90 {
		fmt.Println("Nilai A")
	} else if nilai >= 80 {
		fmt.Println("Nilai B")
	} else {
		fmt.Println("Nilai C atau di bawahnya")
	}

	//2. Struktur Pemilihan (Switch)
	// Switch hanya digunakan untuk mengecek satu nilai terhadap beberapa kemungkinan secara lebih rapi dibanding banyak if else
    
	hari := "senin"

	switch hari {
	case "senin":
		fmt.Println("Awal Minggu")
	case "sabtu", "minggu":
		fmt.Println("Weekend!")
	default:
		fmt.Println("Hari biasa")

	}

	//3. Struktur Perulangan (for)
	// Golang hanya punya satu kata untuk perulangan, yaitu for

	//1. Standar
	for i := 0; i < 5; i++ {
		fmt.Println(i)

	}

	//2. Tanpa Kondisi (Infinite loop)
	for {
	fmt.Println("Terus Jalan...")
	break // keluar dari loop
	}

	//4. Range
	angka := []int{1, 2, 3, 4}

	for index, value := range angka {
		fmt.Println(index, value)
	}
}