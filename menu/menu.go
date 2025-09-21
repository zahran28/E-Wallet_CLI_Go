package menu

import (
	"E-wallet/helper"
	"fmt"
	"strings"
	"time"
)

func Home(user string) {
	now := time.Now()
	hour := now.Hour()

	if hour >= 5 && hour < 12 {
		fmt.Println("Selamat pagi!", user)
	} else if hour >= 12 && hour < 15 {
		fmt.Println("Selamat siang!", user)
	} else if hour >= 15 && hour < 18 {
		fmt.Println("Selamat sore!", user)
	} else {
		fmt.Println("Selamat malam!", user)
	}

	for {
		fmt.Println("1. Lihat acount")
		fmt.Println("2. Lihat saldo")
		fmt.Println("3. Transfer saldo")
		fmt.Println("4. Lihat riwayat")
		fmt.Println("5. Top up saldo ")
		fmt.Println("6. Logout : ")

		pilihan := strings.TrimSpace(helper.Input("Pilihan (1-6): "))

		switch pilihan {
		case "1":

		case "2":
		case "3":
		case "4":
		case "5":
		case "6":
			return
		default:
			fmt.Println("pilihan tidak valid! masukan input yang benar")
		}
	}

}
