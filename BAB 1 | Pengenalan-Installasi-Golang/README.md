# Bab 1 - Pengenalan Dan Instalasi Golang

Dokumentasi praktik pembelajaran Golang dasar berdasarkan tutorial SantriKoding: Pengenalan dan Instalasi Golang.

## Materi

Pada bab ini, dipelajari dasar-dasar bahasa pemrograman Go, mulai dari pengenalan bahasa, instalasi, hingga pembuatan program pertama.

- Pengenalan bahasa pemrograman Go (Golang).
- Instalasi Go dan pengecekan versi melalui terminal.
- Inisialisasi project menggunakan `go mod init`.
- Pengenalan struktur dasar program Go.
- Membuat dan menjalankan program sederhana menggunakan `go run`.

## Source Code

File: `main.go`

Lokasi: `BAB 1 | Pengenalan-Installasi-Golang/practice/main.go`

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, Friend")
}
```

Program tersebut menggunakan package `fmt` untuk menampilkan teks ke terminal. Fungsi `main()` merupakan titik awal eksekusi program.

## Hasil Praktik

### 1. Pengecekan Versi Go

Memastikan Go telah terinstal dengan benar melalui perintah `go version`.

![Pengecekan versi Go](screenshots/01-go-version.png)

### 2. Inisialisasi Project

Melakukan inisialisasi project Go menggunakan perintah `go mod init`.

![Inisialisasi project](screenshots/02-init-project.png)

### 3. Menjalankan Program Pertama

Menjalankan program menggunakan perintah `go run main.go` dan menampilkan teks `Hello, Friend` pada terminal.

![Hasil program Hello Friend](screenshots/03-hello-friend.png)

## Referensi

[SantriKoding - Belajar Golang Dasar #1: Pengenalan dan Instalasi Golang](https://santrikoding.com/belajar-golang-dasar-1-pengenalan-installasi-golang)