package main

import "fmt"

type Mahasiswa struct {
    Nama   string
    Umur   int
    Tinggi float64
}

func (m Mahasiswa) TampilkanBiodata() {
    fmt.Println("Nama:", m.Nama)
    fmt.Println("Umur:", m.Umur)
    fmt.Println("Tinggi:", m.Tinggi)
}

func (m *Mahasiswa) TambahUmur() {
    m.Umur++
}

func main() {
    mhs := Mahasiswa{
        Nama:   "Trisna",
        Umur:   18,
        Tinggi: 160,
    }

    mhs.TampilkanBiodata()

    mhs.TambahUmur()

    fmt.Println("Umur setelah bertambah:", mhs.Umur)
}