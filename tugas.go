package main

import "fmt"

// Latihan 1
func cetakHalo(n int) {
	if n == 0 {
		return
	}

	fmt.Println("Halo")
	cetakHalo(n - 1)
}

// Latihan 2
func jumlah(n int) int {
	if n == 0 {
		return 0
	}

	return n + jumlah(n-1)
}

// Latihan 3
func hitungDigit(n int) int {
	if n < 10 {
		return 1
	}

	return 1 + hitungDigit(n/10)
}

func main() {
	var n int

	// Latihan 1
	fmt.Println("=== Latihan 1 ===")
	fmt.Print("Masukkan angka n: ")
	fmt.Scan(&n)

	fmt.Println("Hasil:")
	cetakHalo(n)

	// Latihan 2
	fmt.Println("\n=== Latihan 2 ===")
	fmt.Print("Masukkan angka n: ")
	fmt.Scan(&n)

	fmt.Println("Jumlah =", jumlah(n))

	// Latihan 3
	fmt.Println("\n=== Latihan 3 ===")
	fmt.Print("Masukkan bilangan positif: ")
	fmt.Scan(&n)

	fmt.Println("Banyak digit =", hitungDigit(n))
}
