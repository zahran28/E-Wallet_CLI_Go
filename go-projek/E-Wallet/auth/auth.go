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

func Loadaccount() {
	file, err := os.Open(datafile)
	if err != nil {
		return
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	err = decoder.Decode(&acount)
	if err != nil {
		fmt.Println("gagal membaca file akun: ", err)
	}
}
func Saveaccount() {
	file, err := os.Create(datafile)
	if err != nil {
		fmt.Println("gagal memuat file :", err)
		return
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", " ")
	err = encoder.Encode(acount)
	if err != nil {
		fmt.Println("gagal menyimpan akun:")
	}
}
func Login(username, password string) bool{
	Loadaccount()
	user, ok := acount[username]
	switch {
	case !ok:
		fmt.Println("username tidak di temukan")
		fmt.Println("kamu registrasi terlebih dahulu")
		return false
	case user.Password != password:
		fmt.Println("password salah")
		return false
	default:
	
		return true
	}

}

func Registration() {
	for {
		Loadaccount()
		fmt.Println("silahkan untuk registrasi terlebih dahulu: ")
		username := helper.Input("username :")
		password := helper.Input("password : ")
		email := helper.Input("email : ")

		if username == "" || password == "" || email == "" {
			fmt.Println("semua wajib di isi")
			continue
		}

		if _, exists := acount[username]; exists {
			fmt.Println("username sudah terdaftar! cari nama username lain")
			continue
		}

		if !helper.IsValidEmail(email) {
			fmt.Println("format email tidak valid")
			continue
		}

		acount[username] = count{Password: password, Gmail: email, Saldo: 0}
		Saveaccount()
		return

	}
	
}
func GetAccount(username string)(count, bool){
	Loadaccount()
	acc,ok := acount[username]
	return acc,ok
}

