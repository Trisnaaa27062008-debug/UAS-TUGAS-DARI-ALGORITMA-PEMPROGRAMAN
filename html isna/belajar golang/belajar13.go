package main

import "fmt"

type Identitas interface {
	Tampilkan()
}

type Mahasiswa struct {
	Nama   string
	Umur   int
	Tinggi float64
}

func (m Mahasiswa) Tampilkan() {
	fmt.Println("Nama:", m.Nama)
	fmt.Println("Umur:", m.Umur)
	fmt.Println("Tinggi:", m.Tinggi)
}

func main() {
	var data Identitas

	data = Mahasiswa{
		Nama:   "Trisna",
		Umur:   18,
		Tinggi: 160,
	}

	data.Tampilkan()
}
