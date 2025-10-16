package menu

import (
	"E-wallet/auth"
	"E-wallet/helper"
	"fmt"
)

func Saldo(username string) {
	user, ok := auth.GetAccount(username)
	if !ok {
		fmt.Println("\n[!] Akun tidak ditemukan. Silakan coba lagi.\n")
		return
	}

	fmt.Println("\n==============================")
	fmt.Println("          INFORMASI SALDO       ")
	fmt.Println("==============================")
	fmt.Printf("Saldo Anda : %s\n", helper.FormatRupiah(user.Saldo))
	fmt.Println("==============================\n")
}
