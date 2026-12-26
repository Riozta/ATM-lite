package main

import "fmt"

func main() {
	/* Deklarasi semua variabel */
	var pinBenar, pinInput, percobaan, pilihan int
	var saldo, nominal float64
	var loginBerhasil bool
	var rekeningTujuan, ulang string

	/* Nilai awal variabel */
	pinBenar = 123456
	saldo = 1000000.0
	percobaan = 0
	loginBerhasil = false
	ulang = "y"

	/* 1. Autentikasi PIN (maksimal 3 kali) */
	for !loginBerhasil && percobaan < 3 {
		fmt.Print("Masukkan PIN: ")
		fmt.Scan(&pinInput)
		if pinInput == pinBenar {
			loginBerhasil = true
			fmt.Println("PIN benar.")
		} else {
			percobaan = percobaan + 1
			fmt.Println("PIN salah! Sisa percobaan:", 3-percobaan)
		}
	}

	if !loginBerhasil {
		fmt.Println("Kartu terblokir.")
	} else {
		/* Menu transaksi berulang */
		for ulang == "y" || ulang == "Y" {
			fmt.Println("\n=== MENU ATM ===")
			fmt.Println("1. Penarikan  2. Penyetoran")
			fmt.Println("3. Transfer   4. Cek Saldo")
			fmt.Print("Pilih menu (1-4): ")
			fmt.Scan(&pilihan)

			if pilihan == 1 {
				/* 2. Penarikan dan validasi saldo */
				fmt.Print("Nominal tarik: ")
				fmt.Scan(&nominal)
				for nominal <= 0 {
					fmt.Print("Error! Nominal harus > 0: ")
					fmt.Scan(&nominal)
				}
				if saldo >= nominal {
					saldo = saldo - nominal
					fmt.Printf("Berhasil! Sisa saldo: Rp %.2f\n", saldo)
				} else {
					fmt.Printf("Error! Saldo kurang. Saldo: Rp %.2f\n", saldo)
				}
			} else if pilihan == 2 {
				/* 3. Penyetoran */
				fmt.Print("Nominal setor: ")
				fmt.Scan(&nominal)
				for nominal <= 0 {
					fmt.Print("Error! Nominal harus > 0: ")
					fmt.Scan(&nominal)
				}
				saldo = saldo + nominal
				fmt.Printf("Berhasil! Saldo sekarang: Rp %.2f\n", saldo)
			} else if pilihan == 3 {
				/* 4. Transfer simulasi dan validasi saldo */
				fmt.Print("Rekening tujuan: ")
				fmt.Scan(&rekeningTujuan)
				fmt.Print("Nominal transfer: ")
				fmt.Scan(&nominal)
				for nominal <= 0 {
					fmt.Print("Error! Nominal harus > 0: ")
					fmt.Scan(&nominal)
				}
				if saldo >= nominal {
					saldo = saldo - nominal
					fmt.Println("Transfer berhasil ke", rekeningTujuan)
					fmt.Printf("Sisa saldo: Rp %.2f\n", saldo)
				} else {
					fmt.Printf("Error! Saldo kurang. Saldo: Rp %.2f\n", saldo)
				}
			} else if pilihan == 4 {
				/* 5. Cek saldo */
				fmt.Printf("Saldo saat ini: Rp %.2f\n", saldo)
			} else {
				fmt.Println("Error! Menu tidak valid.")
			}

			fmt.Print("Transaksi lagi? (y/n): ")
			fmt.Scan(&ulang)
		}
		fmt.Println("Terima kasih.")
	}
}
