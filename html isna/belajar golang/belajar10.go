package main

import "fmt"

func main() {
    // Array
    var tinggi [3]int = [3]int{160, 165, 170}

    fmt.Println("Array tinggi:", tinggi)

    // Slice
    nama := []string{"Trisna", "Ani", "Budi"}

    nama = append(nama, "Citra")

    fmt.Println("Slice nama:", nama)

    // Map
    biodata := map[string]interface{}{
        "nama":   "Trisna",
        "umur":   18,
        "tinggi": 160,
    }

    fmt.Println("Map biodata:", biodata)
    fmt.Println("Nama:", biodata["nama"])
}