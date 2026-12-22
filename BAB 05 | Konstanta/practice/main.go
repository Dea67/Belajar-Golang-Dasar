package main

import "fmt"

func main() {
	//1. Konstanta 
	// Adalah variabel khusus yang nilainya tidak dapat diubah setelah di deklarasikan
	const phi = 3.14
	const aplikasi = "Belajar Golang"
	fmt.Println("Phi:", phi)
	fmt.Println("Aplikasi:", aplikasi)
	
	//2. Konstanta tanpa tipe
	const angka = 10
	fmt.Println("Angka:", angka)

	//3. Konstanta dengan tipe tertentu
	const umur int = 25
	fmt.Println("Umur:", umur)

	//4. Grup Konstanta
	// Mendeklarasikan beberapa konstanta sekaligus dalam satu blok
	const (
		tiga = 3
		dua = 2
		satu = 1
	)
	fmt.Println("grup konstanta:", tiga, dua, satu)
	
	//5. Keyword 'iota'
	// Keyword iota untuk membuat urutan konstanta secara otomatis
	const (
		A = iota // 0
		B        // 1
		C        // 2
	)
    fmt.Println("Iota:", A, B, C)	

}