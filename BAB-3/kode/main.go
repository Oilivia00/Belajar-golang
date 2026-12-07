
package main

import "fmt"

func main() {
	// 1. Tipe Data Integer
	var umur int = 20
	var angka int8 = 100

	fmt.Println("=== INTEGER ===")
	fmt.Println("Umur:", umur)
	fmt.Println("Angka:", angka)

	// 2. Tipe Data Float
	var tinggi float32 = 175.5
	var berat float64 = 65.75

	fmt.Println("\n=== FLOAT ===")
	fmt.Println("Tinggi:", tinggi)
	fmt.Println("Berat:", berat)

	// 3. Tipe Data String
	var nama string = "Belajar Golang"
	pesan := `Halo!
Ini adalah contoh
String multi-baris.`

	fmt.Println("\n=== STRING ===")
	fmt.Println("Nama:", nama)
	fmt.Println(pesan)

	// 4. Tipe Data Boolean
	var aktif bool = true
	var selesai bool = false

	fmt.Println("\n=== BOOLEAN ===")
	fmt.Println("Aktif:", aktif)
	fmt.Println("Selesai:", selesai)

	// 5. Deklarasi Tanpa Tipe Data
	kota := "Jakarta"
	tahun := 2026
	lulus := true

	fmt.Println("\n=== SHORT DECLARATION ===")
	fmt.Println("Kota:", kota)
	fmt.Println("Tahun:", tahun)
	fmt.Println("Lulus:", lulus)

	// 6. Zero Value
	var nilai int
	var harga float64
	var status bool
	var alamat string

	fmt.Println("\n=== ZERO VALUE ===")
	fmt.Println("Nilai:", nilai)
	fmt.Println("Harga:", harga)
	fmt.Println("Status:", status)
	fmt.Println("Alamat:", alamat)

	// 7. Konversi Tipe Data
	var angkaInt int = 100
	var angkaFloat float64 = float64(angkaInt)

	fmt.Println("\n=== KONVERSI TIPE DATA ===")
	fmt.Println("Integer:", angkaInt)
	fmt.Println("Float:", angkaFloat)
}
