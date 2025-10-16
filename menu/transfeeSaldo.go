package menu

import (
	"E-wallet/auth"
	"E-wallet/helper"
	"fmt"
)

func TransferSaldo(username string) {
	fmt.Println("\n==============================")
	fmt.Println("        TRANSFER SALDO        ")
	fmt.Println("==============================")
	fmt.Println("Silakan isi biodata tujuan transfer:")

	tujuan := helper.Input("To      : ")
	nominalStr := helper.Input("Nominal : ")
	nominal, _ := helper.InputStr(nominalStr)

	fmt.Println("Proses...")

	// Cari akun penerima
	penerima, ok := auth.GetAccount(tujuan)
	if !ok {
		fmt.Println("[!] User tidak ditemukan.\n")
		return
	}

	if nominal < 10000 {
		fmt.Println("[!] Minimal transfer adalah Rp 10.000.\n")
		return
	}

	// Cari akun pengirim
	pengirim, _ := auth.GetAccount(username)
	if pengirim.Saldo < nominal {
		fmt.Println("[!] Saldo tidak cukup.\n")
		return
	}

	// Kurangi saldo pengirim
	auth.UpdateSaldo(username, pengirim.Saldo-nominal)

	// Tambah saldo penerima
	auth.UpdateSaldo(tujuan, penerima.Saldo+nominal)

	fmt.Printf("✅ Transfer berhasil! %s telah dikirim ke %s.\n\n", helper.FormatRupiah(nominal), tujuan)

	// Tambah ke history
	AddHistory(username, tujuan, nominal)
}
