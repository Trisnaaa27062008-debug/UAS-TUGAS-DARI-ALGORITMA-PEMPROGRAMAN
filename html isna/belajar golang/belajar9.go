package main

import "fmt"

func main() {
    nama := "Trisna"
    umur := 18

    pointerNama := &nama
    pointerUmur := &umur

    fmt.Println("Nama:", nama)
    fmt.Println("Alamat nama:", pointerNama)
    fmt.Println("Nilai pointer nama:", *pointerNama)

    *pointerUmur = 19

    fmt.Println("Umur setelah diubah:", umur)
}