
package main

import "fmt"

// Deklarasi variabel di luar function
var versi string = "1.0.0"

func main() {
	// 1. Deklarasi menggunakan var
	var nama string = "Golang"
	var umur int = 20

	fmt.Println("=== VAR ===")
	fmt.Println("Nama:", nama)
	fmt.Println("Umur:", umur)

	// 2. Deklarasi tanpa tipe data (Type Inference)
	var kota = "Jakarta"

	fmt.Println("\n=== TYPE INFERENCE ===")
	fmt.Println("Kota:", kota)

	// 3. Short Declaration
	judul := "Belajar Golang"
	nilai := 90

	fmt.Println("\n=== SHORT DECLARATION ===")
	fmt.Println("Judul:", judul)
	fmt.Println("Nilai:", nilai)

	// 4. Multiple Declaration
	var a, b, c int = 10, 20, 30

	fmt.Println("\n=== MULTIPLE DECLARATION ===")
	fmt.Println("A:", a)
	fmt.Println("B:", b)
	fmt.Println("C:", c)

	// 5. Mengubah nilai variabel
	jumlah := 100
	jumlah = 150

	fmt.Println("\n=== MENGUBAH NILAI ===")
	fmt.Println("Jumlah:", jumlah)

	// 6. Variabel tanpa nilai awal
	var status bool

	fmt.Println("\n=== ZERO VALUE ===")
	fmt.Println("Status:", status)

	// 7. Variabel di luar function
	fmt.Println("\n=== GLOBAL VARIABLE ===")
	fmt.Println("Versi:", versi)
}
