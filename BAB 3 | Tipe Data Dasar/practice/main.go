package main

import "fmt"

func main() {
	//1. Tipe Data Angka (Integer)
	// Digunakan untuk menyimpan bilangan bulat
	var usia int = 25
	fmt.Println("Usia:", usia)

	//2. Tipe Data Desimal (Float)
	//Digunakan untuk bilangan desimal
	var tinggi float32 = 175.5
	fmt.Println("Tinggi:", tinggi)
	
	//3. Tipe Data String
	//Digunakan untuk menyimpan teks
	var nama string = "Tyrell Wellick"
	fmt.Println("Nama:", nama)

	//4. String Multi-Baris
	//Menggunakan tanda backtick(`) untuk string multi-baris
	pesan := `Halo,
	Ini adalah teks
	dengan banyak baris`
	fmt.Println("Pesan:", pesan)

	//5. Tipe Data Boolean
	//Digunakan untuk menyimpan nilai benar(true) atau salah(false)
	var imut bool = true
	fmt.Println("Imut:", imut)

	//6. Tipe Data Default(Deklarasi tanpa tipe)
	//Golang mendukung deklarasi variabel tanpa menyebutkan tipe secara eksplisit
	name := "Elliot Alderson"
	age := 30
	chad := true
	fmt.Println("Nama:", name)
	fmt.Println("Umur:", age)
	fmt.Println("Chad:", chad)

	//7. Zero Value
	//Jika sebuah variabel dideklarasikan tanpa diberi nilai awal
	//Maka Golang akan memberikan nilai default(zero value)

	var angka int
	fmt.Println(angka)

	//8. Konversi Tipe Data

	var x int = 10
	var y float64 = float64(x)
	fmt.Println(x, y)
}