package main

import "fmt"

func main() {
    a := 10
    b := 5

    fmt.Println("Tambah:", a+b)
    fmt.Println("Kurang:", a-b)
    fmt.Println("Kali:", a*b)
    fmt.Println("Bagi:", a/b)
    fmt.Println("Modulus:", a%b)

    fmt.Println("Sama dengan:", a == b)
    fmt.Println("Lebih besar:", a > b)
    fmt.Println("Lebih kecil:", a < b)
}