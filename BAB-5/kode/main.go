
package main

import "fmt"

func main() {
	// 1. Konstanta tanpa tipe data
	const nama = "Golang"
	const versi = 1.0

	fmt.Println("=== KONSTANTA ===")
	fmt.Println("Nama:", nama)
	fmt.Println("Versi:", versi)

	// 2. Konstanta dengan tipe data
	const umur int = 20
	const tinggi float64 = 175.5

	fmt.Println("\n=== KONSTANTA BERTIPE ===")
	fmt.Println("Umur:", umur)
	fmt.Println("Tinggi:", tinggi)

	// 3. Grup konstanta
	const (
		senin  = "Senin"
		selasa = "Selasa"
		rabu   = "Rabu"
	)

	fmt.Println("\n=== GRUP KONSTANTA ===")
	fmt.Println(senin)
	fmt.Println(selasa)
	fmt.Println(rabu)

	// 4. Menggunakan iota
	const (
		pertama = iota
		kedua
		ketiga
	)

	fmt.Println("\n=== IOTA ===")
	fmt.Println("Pertama:", pertama)
	fmt.Println("Kedua:", kedua)
	fmt.Println("Ketiga:", ketiga)

	// 5. Konstanta untuk perhitungan
	const phi = 3.14
	const jariJari = 7.0

	luas := phi * jariJari * jariJari

	fmt.Println("\n=== PERHITUNGAN ===")
	fmt.Println("Luas lingkaran:", luas)
}
