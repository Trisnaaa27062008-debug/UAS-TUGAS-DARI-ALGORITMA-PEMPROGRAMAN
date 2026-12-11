package main

import "fmt"

func biodata(nama string, umur int, tinggi float64) {
    fmt.Println("Nama:", nama)
    fmt.Println("Umur:", umur)
    fmt.Println("Tinggi:", tinggi)
}

func penjumlahan(a int, b int) int {
    return a + b
}

func main() {
    biodata("Trisna", 18, 160)

    hasil := penjumlahan(10, 20)
    fmt.Println("Hasil penjumlahan:", hasil)
}