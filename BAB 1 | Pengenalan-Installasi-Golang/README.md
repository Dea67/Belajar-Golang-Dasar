# BAB 1 - Pengenalan dan Instalasi Golang

## Overview

Bab ini merupakan tahap awal pembelajaran bahasa pemrograman Go (Golang). Materi berfokus pada pengenalan Go, persiapan lingkungan pengembangan, serta pembuatan program sederhana sebagai praktik pertama.

## Learning Objectives

Setelah menyelesaikan materi ini, diharapkan dapat:

- Mengenal bahasa pemrograman Go.
- Memahami proses instalasi Go.
- Memeriksa versi Go yang terpasang.
- Menginisialisasi project Go.
- Membuat dan menjalankan program sederhana.

## Environment Setup

Pengecekan instalasi Go dilakukan melalui terminal menggunakan perintah:

```bash
go version
```

Perintah tersebut digunakan untuk melihat versi Go yang terpasang pada sistem.

## Source Code

**File:** `main.go`

Lokasi: `practice/main.go`

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, Friend")
}
```

### Code Explanation

- `package main`: Menentukan package utama program.
- `import "fmt"`: Mengimpor package untuk operasi input dan output.
- `func main()`: Fungsi utama yang menjadi titik awal eksekusi program.
- `fmt.Println()`: Menampilkan teks ke terminal.

## Execution

Program dijalankan menggunakan perintah:

```bash
go run main.go
```

Perintah tersebut dijalankan dari direktori `practice/`.

## Practice Documentation

Hasil praktik dan dokumentasi visual disimpan dalam folder `screenshots/`.

| No. | Dokumentasi | File |
|---|---|---|
| 01 | Pengecekan versi Go | `01-go-version.png` |
| 02 | Inisialisasi project | `02-init-project.png` |
| 03 | Eksekusi program pertama | `03-hello-friend.png` |

*Screenshot akan ditambahkan setelah setiap tahapan praktik selesai.*

## Reference

- [SantriKoding - Belajar Golang Dasar #1: Pengenalan dan Instalasi Golang](https://santrikoding.com/belajar-golang-dasar-1-pengenalan-installasi-golang)

---

*Chapter 01 - Go Fundamentals*
