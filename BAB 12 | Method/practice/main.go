package main

import "fmt"

// Struct
type Mahasiswa struct {
    Nama string
    Umur int
}

// Method
func (m Mahasiswa) Perkenalan() {
    fmt.Printf("Halo, nama saya %s dan umur saya %d\n", m.Nama, m.Umur)
}

// Method dengan return value

func (m Mahasiswa) TahunLahir(tahunSekarang int) int {
	return tahunSekarang - m.Umur
}

// Value Receiver 

func (m Mahasiswa) ubahNamaBaru(nama string) {
	m.Nama = nama
}

// Pointer Receiver

func (m *Mahasiswa) UbahNama(nama string) {
	m.Nama = nama
}

func main() {

    // Penggunaan method
    mhs := Mahasiswa{
        Nama: "Raditya",
        Umur: 19,
    }

    mhs.Perkenalan()

	tahun := mhs.TahunLahir(2026)
	fmt.Printf("%s Lahir pada tahun %d\n", mhs.Nama, tahun)

	mhs.ubahNamaBaru("Amba")
	fmt.Println("Nama Tidak berubah karena hanya salinan", mhs.Nama)

	mhs.UbahNama("Amba")
	fmt.Println("Setelah Nama Siswa Diubah:", mhs.Nama)
}