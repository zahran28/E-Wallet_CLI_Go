package menu

import (
	"E-wallet/helper"
	"fmt"
	"strings"
	"time"
)

func Home(username string) {

	now := time.Now()
	hour := now.Hour()

	helper.TimeGreeting(hour, username)

	for {
		fmt.Println("\n==============================")
		fmt.Println("          MENU UTAMA          ")
		fmt.Println("==============================")
		fmt.Println("1. Lihat Akun")
		fmt.Println("2. Lihat Saldo")
		fmt.Println("3. Transfer Saldo")
		fmt.Println("4. Lihat Riwayat Transaksi")
		fmt.Println("5. Top Up Saldo")
		fmt.Println("6. Logout")
		fmt.Println("==============================")

		pilihan := strings.TrimSpace(helper.Input("Pilih menu (1-6): "))

		switch pilihan {
		case "1":
			Account(username)
		case "2":
			Saldo(username)
		case "3":
			TransferSaldo(username)
		case "4":
			riwayat := GetHistory(username)
			if len(riwayat) == 0 {
				fmt.Println("\nBelum ada transaksi.\n")
			} else {
				fmt.Println("\n--- Riwayat Transaksi ---")
				for _, tx := range History {
					fmt.Printf("Dari : %s -> Ke : %s | Jumlah : %s | Waktu : %s\n",
						tx.From, tx.To, helper.FormatRupiah(tx.Amount), tx.Time)
				}
				fmt.Println("--------------------------\n")
			}
		case "5":
			Topup(username)
		case "6":
			fmt.Println("\nTerima kasih telah menggunakan layanan kami.\n")
			return
		default:
			fmt.Println("\n[!] Pilihan tidak valid. Silakan masukkan angka antara 1-6.\n")
		}
	}

}
