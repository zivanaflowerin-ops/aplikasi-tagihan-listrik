package main

import "fmt"

func main() {
	var nama, golongan string
	var pemakaian, tarif float64
	var biaya, subsidi, denda, total float64

	fmt.Print("Nama pelanggan: ")
	fmt.Scan(&nama)

	fmt.Print("Golongan (R1/R2): ")
	fmt.Scan(&golongan)

	fmt.Print("Pemakaian listrik (kWh): ")
	fmt.Scan(&pemakaian)

	if pemakaian < 0 {
		fmt.Println("Pemakaian tidak valid")
		return
	}

	if golongan == "R1" {
		tarif = 1444
	} else if golongan == "R2" {
		tarif = 1699
	} else {
		fmt.Println("Golongan tidak valid")
		return
	}

	if pemakaian <= 100 {
		biaya = pemakaian * tarif
	} else if pemakaian <= 200 {
		biaya = (100 * tarif) + ((pemakaian - 100) * tarif * 1.1)
	} else {
		biaya = (100 * tarif) + (100 * tarif * 1.1) + ((pemakaian - 200) * tarif * 1.2)
	}

	fmt.Print("Subsidi: ")
	fmt.Scan(&subsidi)

	fmt.Print("Denda: ")
	fmt.Scan(&denda)

	if subsidi < 0 || denda < 0 {
		fmt.Println("Input tidak valid")
		return
	}

	total = biaya - subsidi

	if total < 0 {
		total = 0
	}

	total = total + denda

	fmt.Println("\nNama:", nama)
	fmt.Printf("Golongan: %s\n", golongan)
	fmt.Printf("Pemakaian: %.2f kWh\n", pemakaian)
	fmt.Printf("Tarif dasar: Rp %.0f\n", tarif)
	fmt.Printf("Biaya listrik: Rp %.0f\n", biaya)
	fmt.Printf("Subsidi: Rp %.0f\n", subsidi)
	fmt.Printf("Denda: Rp %.0f\n", denda)
	fmt.Printf("Total tagihan: Rp %.0f\n", total)
}