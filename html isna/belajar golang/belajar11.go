package main

import "fmt"

type Mahasiswa struct {
    Nama   string
    Umur   int
    Tinggi float64
    Prodi  string
}

func main() {
    mhs := Mahasiswa{
        Nama:   "Trisna",
        Umur:   18,
        Tinggi: 160,
        Prodi:  "Sistem Informasi",
    }

    fmt.Println("Nama:", mhs.Nama)
    fmt.Println("Umur:", mhs.Umur)
    fmt.Println("Tinggi:", mhs.Tinggi)
    fmt.Println("Prodi:", mhs.Prodi)
}