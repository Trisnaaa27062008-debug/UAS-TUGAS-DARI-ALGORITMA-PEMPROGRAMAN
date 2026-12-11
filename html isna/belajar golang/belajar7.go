package main

import "fmt"

func main() {
    umur := 18

    if umur >= 18 {
        fmt.Println("Trisna sudah berusia 18 tahun")
    } else {
        fmt.Println("Belum 18 tahun")
    }

    nilai := 85

    switch {
    case nilai >= 90:
        fmt.Println("Nilai A")
    case nilai >= 80:
        fmt.Println("Nilai B")
    case nilai >= 70:
        fmt.Println("Nilai C")
    default:
        fmt.Println("Nilai D")
    }

    for i := 1; i <= 5; i++ {
        fmt.Println("Perulangan ke:", i)
    }
}