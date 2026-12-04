# Bab 6 - Operator Golang

Dokumentasi praktik pembelajaran operator dalam bahasa Golang berdasarkan tutorial SantriKoding.

## Materi

- Mengenal operator aritmatika untuk operasi matematika dasar.
- Memahami operator perbandingan yang menghasilkan nilai boolean.
- Memahami operator logika untuk menggabungkan kondisi boolean.

## Source Code

File: `practice/main.go`

```go
package main

import "fmt"

func main() {
	//1. Operator Aritmatika
	// Operator ini digunakan untuk operasi matematika dasar

	a := 10
	b := 3
	fmt.Println("a + b=", a + b) //Output: 13
	fmt.Println("a % b=", a % b) //Output: 1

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
```

## Hasil Praktik

Program dijalankan menggunakan perintah:

```bash
go run main.go
```

Output:

```text
a + b= 13
a % b= 1
5 < 7: true
5 == 7: false
c && d: false
c || d: true
!c: false
```

![Hasil praktik operator](screenshots/01-operator.png)

## Referensi

[SantriKoding - Belajar Golang Dasar #6: Operator](https://santrikoding.com/belajar-golang-dasar-6-operator)