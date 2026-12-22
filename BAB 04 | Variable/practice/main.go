package main

import "fmt"

// Variabel di luar fungsi
var versi = "1.0.0"

func main() {
	//1. Variabel
	// Variabel adalah tempat untuk menyimpan sebuah nilai (Angka, teks, boolean, dll)
	var nama string = "Makoto Yuki"
	var umur int = 17
	fmt.Println("Nama:", nama)
	fmt.Println("Umur:", umur)

	//2. Variabel tanpa langsung mengisi nilai nya
    // Akan otomatis memiliki nilai awal (zero value)
	var status bool
	fmt.Println("Status:", status)

	//3. Type Inference
	// Golang akan menebak tipe data dari nilai yang diberikan
	var kota = "Tokyo"
	fmt.Println("Kota:", kota)

	//4. Short Declaration
	// Cara paling umum, hanya bisa didalam fungsi
	judul := "Belajar Golang"
	nilai := 90
	fmt.Println("Judul:", judul)
	fmt.Println("Nilai:", nilai)

	//5. Multiple Declaration
	// Untuk mendeklarasikan beberapa variabel sekaligus
	var a, b, c int = 1, 2, 3
	fmt.Println("a, b, c:", a, b, c)

	//6. Multiple Declaration tanpa menyebut tipe secara eksplisit
	var x, y, z = "A", "B", "C"
	fmt.Println("x, y, z:", x, y, z)

	//7. Mengganti nilai variabel
	// Gunakan '=' untuk mengubah nilai, ':=' digunakkan untuk deklarasi variabel baru
	var jumlah int = 13
	fmt.Println("Jumlah awal:", jumlah)
	jumlah = 15
	fmt.Println("Jumlah Akhir:", jumlah)

	//8. Variabel di luar fungsi
	// kita bisa mendeklarasikan variabel diluar fungsi main, tapi hanya dengan 'var' bukan ':=' 
	fmt.Println("Versi:", versi)
	


}