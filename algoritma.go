package main

import (
	"fmt" 
	"net/http" 
)

func jalankanTerminal() {
	var golongan string
	var pemakaian int
	var tarif int
	var biaya, subsidi, denda, total float64
	var terlambat string

	fmt.Println("=== APLIKASI TAGIHAN LISTRIK ===")

	fmt.Print("Masukkan golongan pelanggan: ")
	fmt.Scan(&golongan)

	fmt.Print("Masukkan pemakaian listrik (kWh): ")
	fmt.Scan(&pemakaian)

	fmt.Print("Apakah terlambat membayar? (Ya/Tidak): ")
	fmt.Scan(&terlambat)

	// Menentukan tarif listrik
switch golongan {

    // RUMAH TANGGA
    case "R1_450":
        tarif = 415

    case "R1_900":
        tarif = 605

    case "R1_900_NON":
        tarif = 1352

    case "R1_1300", "R1_2200":
        tarif = 1444

    case "R2_3500", "R2_6600":
        tarif = 1699

    case "R3_200000", "R3_TM":
        tarif = 1699

    // BISNIS
    case "B1_450", "B1_900",
         "B1_1300", "B1_2200":
        tarif = 1444

    case "B2_6600":
        tarif = 1444

    case "B3_TM":
        tarif = 1114

    // INDUSTRI
    case "I1_450", "I1_900",
         "I1_1300", "I1_2200",
         "I1_3500":
        tarif = 1114

    case "I2_14000":
        tarif = 1114

    case "I3_TM":
        tarif = 1035

    default:
        fmt.Println("Golongan tidak valid!")
        return
}

	// Menghitung biaya pemakaian
	biaya = float64(pemakaian * tarif)

	// Menghitung subsidi
	subsidi = 0
	if golongan == "R1_450" || golongan == "R1_900" {
    subsidi = biaya * 20 / 100
}

	biaya = biaya - subsidi

	// Menghitung denda
	denda = 0
	if terlambat == "Ya" || terlambat == "ya" {
		denda = biaya * 5 / 100
	}

	// Menghitung total tagihan
	total = biaya + denda

	// Menampilkan hasil
	fmt.Println("\n=== RINCIAN TAGIHAN ===")
	fmt.Println("Golongan pelanggan:", golongan)
	fmt.Println("Pemakaian listrik:", pemakaian, "kWh")
	fmt.Println("Tarif per kWh: Rp", tarif)
	fmt.Println("Biaya pemakaian: Rp", biaya+subsidi)
	fmt.Println("Subsidi: Rp", subsidi)
	fmt.Println("Denda: Rp", denda)
	fmt.Println("--------------------------")
	fmt.Println("Total tagihan: Rp", total)	
}

func jalankanweb() {
	http.Handle("/", http.FileServer(http.Dir("./templates")))

    fmt.Println("Website berjalan di http://localhost:8086")

    err := http.ListenAndServe(":8086", nil)
    if err != nil {
        fmt.Println("Server gagal:", err)
    }
}
func main() {
	jalankanweb()
}