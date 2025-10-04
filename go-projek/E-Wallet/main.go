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
	fmt.Println("             💳 E-Wallet CLI App 💳            ")
	fmt.Println("==============================================")
}

func waitEnter() {
	// pakai helper.Input supaya konsisten dengan util input lo
	_ = helper.Input("\nTekan ENTER untuk melanjutkan...")
}

func login() {
	// Memanggil Loadaccount di sini sesuai struktur lama lo (nggak ubah mekanisme save/load)
	auth.Loadaccount()
	clearScreen()
	banner()
	fmt.Println("🔐 LOGIN")
	fmt.Println("----------------------------------------------")
	username := helper.Input("👤 Username : ")
	password := helper.Input("🔑 Password : ")
	// panggil fungsi Login di package auth (tidak diubah)
	success := auth.Login(username, password)

	if success {
		fmt.Println("\n✅ Login berhasil, masuk menu utama...")
		menu.Home(username)
	} else{
		fmt.Println("❌ Login gagal, coba lagi...")
	}

	// setelah login kembali ke menu, tunggu input user
	waitEnter()
}

func main() {
	for {
		clearScreen()
		banner()
		fmt.Println("📌 Menu Utama")
		fmt.Println("----------------------------------------------")
		fmt.Println("1. 🔐 Login")
		fmt.Println("2. 📝 Register")
		fmt.Println("3. ❌ Keluar")
		fmt.Println("----------------------------------------------")

		choice := strings.TrimSpace(helper.Input("👉 Pilihan (1/2/3): "))

		switch choice {
		case "1":
			login()
		case "2":
			clearScreen()
			banner()
			fmt.Println("📝 REGISTRASI")
			fmt.Println("----------------------------------------------")
			auth.Registration()
			fmt.Println("\nRegistrasi selesai. Silakan login.")
			waitEnter()
		case "3":
			clearScreen()
			fmt.Println("👋 Terima kasih telah menggunakan E-Wallet CLI.")
			fmt.Println("Keluar...")
			os.Exit(0)
		default:
			fmt.Println("⚠️  Pilihan tidak valid! Masukkan 1, 2, atau 3.")
			waitEnter()
		}
	}
}
