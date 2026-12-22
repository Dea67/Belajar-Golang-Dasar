# Bab 2 - Struktur Dasar Program Golang

Dokumentasi praktik pembelajaran struktur dasar program Golang berdasarkan tutorial SantriKoding.

## Materi

- Mengenal struktur dasar program Go.
- Memahami `package main`, `import`, dan `func main()`.
- Menampilkan teks menggunakan `fmt.Println()`.

## Source Code

File: `practice/main.go`

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, Elliot")
}
```

## Hasil Praktik

Program dijalankan menggunakan perintah:

```bash
go run main.go
```

Output:

```text
Hello, Elliot
```

![Hasil program Hello Elliot](screenshots/01-hello-elliot.png)

## Referensi

[SantriKoding - Belajar Golang Dasar #2: Struktur Dasar Program Golang](https://santrikoding.com/tutorial-set/belajar-golang-dasar)