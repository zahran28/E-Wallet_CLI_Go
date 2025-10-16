package main

import (
	"E-wallet/auth"
	"E-wallet/helper"
	"E-wallet/menu"
	"fmt"
	"os"
	"strings"
)

// clearScreen pake ANSI escape (Linux/Mac; di Windows PowerShell modern juga biasanya jalan)
func clearScreen() {
	fmt.Print("\033[H\033[2J")
}

func banner() {
	fmt.Println("==============================================")
	fmt.Println("              E-Wallet CLI App               ")
	fmt.Println("==============================================")
}

func waitEnter() {
	_ = helper.Input("\nTekan ENTER untuk melanjutkan...")
}

func login() {
	auth.Loadaccount()
	clearScreen()
	banner()
	fmt.Println("LOGIN")
	fmt.Println("----------------------------------------------")
	username := helper.Input("Username : ")
	password := helper.Input("Password : ")

	success := auth.Login(username, password)

	if success {
		fmt.Println("\nLogin berhasil! Masuk ke menu utama...\n")
		menu.Home(username)
	} else {
		fmt.Println("\nLogin gagal! Silakan coba lagi.\n")
	}

	waitEnter()
}

func main() {
	for {
		clearScreen()
		banner()
		fmt.Println("Menu Utama")
		fmt.Println("----------------------------------------------")
		fmt.Println("1. Login")
		fmt.Println("2. Register")
		fmt.Println("3. Keluar")
		fmt.Println("----------------------------------------------")

		choice := strings.TrimSpace(helper.Input("Pilihan (1/2/3): "))

		switch choice {
		case "1":
			login()
		case "2":
			clearScreen()
			banner()
			fmt.Println("REGISTRASI")
			fmt.Println("----------------------------------------------")
			auth.Registration()
			fmt.Println("\nRegistrasi selesai. Silakan login.")
			waitEnter()
		case "3":
			clearScreen()
			fmt.Println("Terima kasih telah menggunakan E-Wallet CLI.")
			fmt.Println("Keluar...")
			os.Exit(0)
		default:
			fmt.Println("\n[!] Pilihan tidak valid. Masukkan 1, 2, atau 3.\n")
			waitEnter()
		}
	}
}
