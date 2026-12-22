package main

import "fmt"

func main() {

	// 1. Array

	var angka [3]int

	angka[0] = 10
	angka[1] = 20
	angka[2] = 30

	fmt.Println("Angka 1, 2, 3:", angka)

	// Array dengan isi nilai langsung

	numbers := [5]int{40, 50, 60, 70, 80}

	fmt.Println("Angka ke 2:", numbers[1])

	// 2. Slice

	buah := []string{"Apel","Jeruk", "Mangga", "Pisang", "Anggur"}

	fmt.Println("Daftar buah:", buah)
	fmt.Println("Buah pertama:", buah[0])

	// Menambahkan elemen dengan append 

	buah = append(buah, "Semangka")

	fmt.Println("Daftar buah sekarang:", buah)

	//  Membuat slice dari array

	arr := [5]int{1, 2, 3, 4, 5}
	slice := arr[1:4]
	fmt.Println("Slice:", slice)

	// 3. Map

	nilai := map[string]int{
		"Romli": 90,
		"Budi": 70,
	}

	fmt.Println("Nilai Budi:", nilai["Budi"])

	// Menambah data

	nilai["Citra"] = 88

	// Menghapus data

	delete(nilai, "Romli")

	// mengecek apakah key ada

	val, ok := nilai["Nathan"]

	if ok {
		fmt.Println("Ada:", val)
	} else {
		fmt.Println("Tidak ditemukan")
	}
}