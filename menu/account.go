package menu

import (
	"E-wallet/auth"
	"fmt"
)

func Account(username string) {
	user, ok := auth.GetAccount(username)
	if !ok {
		fmt.Println("\n[!] Akun tidak ditemukan. Silakan coba lagi.\n")
		return
	}

	fmt.Println("\n==============================")
	fmt.Println("         DETAIL AKUN          ")
	fmt.Println("==============================")
	fmt.Printf("Username : %s\n", username)
	fmt.Printf("Password : %s\n", user.Password)
	fmt.Printf("Email    : %s\n", user.Gmail)
	fmt.Println("==============================\n")
}
