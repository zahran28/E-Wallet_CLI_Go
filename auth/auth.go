package auth

import (
	"E-wallet/helper"
	"encoding/json"
	"fmt"
	"os"
)

type count struct {
	Password string `json:"password"`
	Gmail    string `json:"email"`
	Saldo    int    `json:"saldo"`
}

var acount map[string]count = make(map[string]count)

const datafile = "account.json"

// Loadaccount membaca data akun dari file JSON
func Loadaccount() {
	file, err := os.Open(datafile)
	if err != nil {
		// File tidak ada, anggap akun kosong
		return
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	err = decoder.Decode(&acount)
	if err != nil {
		fmt.Println("[!] Gagal membaca file akun:", err)
	}
}

// Saveaccount menyimpan data akun ke file JSON
func Saveaccount() {
	file, err := os.Create(datafile)
	if err != nil {
		fmt.Println("[!] Gagal memuat file:", err)
		return
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	err = encoder.Encode(acount)
	if err != nil {
		fmt.Println("[!] Gagal menyimpan akun")
	}
}

// Login memeriksa username dan password
func Login(username, password string) bool {
	Loadaccount()
	user, ok := acount[username]

	switch {
	case !ok:
		fmt.Println("[!] Username tidak ditemukan.")
		fmt.Println("Silakan registrasi terlebih dahulu.")
		return false
	case user.Password != password:
		fmt.Println("[!] Password salah.")
		return false
	default:
		return true
	}
}

// Registration untuk membuat akun baru
func Registration() {
	for {
		Loadaccount()
		fmt.Println("Silakan registrasi terlebih dahulu:")

		username := helper.Input("Username : ")
		password := helper.Input("Password : ")
		email := helper.Input("Email    : ")

		if username == "" || password == "" || email == "" {
			fmt.Println("[!] Semua field wajib diisi.")
			continue
		}

		if _, exists := acount[username]; exists {
			fmt.Println("[!] Username sudah terdaftar. Silakan pilih username lain.")
			continue
		}

		if !helper.IsValidEmail(email) {
			fmt.Println("[!] Format email tidak valid.")
			continue
		}

		acount[username] = count{Password: password, Gmail: email, Saldo: 0}
		Saveaccount()
		fmt.Println("\nRegistrasi berhasil. Silakan login.\n")
		return
	}
}

// GetAccount mengambil akun berdasarkan username
func GetAccount(username string) (count, bool) {
	Loadaccount()
	acc, ok := acount[username]
	return acc, ok
}

// UpdateSaldo mengubah saldo akun
func UpdateSaldo(username string, nominal int) bool {
	Loadaccount()
	user, ok := acount[username]
	if !ok {
		return false
	}

	user.Saldo = nominal
	acount[username] = user
	Saveaccount()
	return true
}
