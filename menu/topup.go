package menu

import (
	"E-wallet/auth"
	"E-wallet/helper"
	"fmt"
)

func Topup(username string) {
	tujuan := "Isi Ulang"
	penerima, ok := auth.GetAccount(username)

	if !ok {
		fmt.Println("\n[!] Akun tidak ditemukan.\n")
		return
	}

	fmt.Println("\n==============================")
	fmt.Println("           TOP UP SALDO       ")
	fmt.Println("==============================")
	fmt.Println("Silakan masukkan nominal top up...")

	saldoInput := helper.Input("Nominal : ")
	saldoInt, _ := helper.InputStr(saldoInput)

	fmt.Println("Proses...")

	if saldoInt < 10000 {
		fmt.Printf("[!] Minimal Top Up %s\n", helper.FormatRupiah(10000))
		return
	}

	auth.UpdateSaldo(username, penerima.Saldo+saldoInt)
	AddHistory(username, tujuan, saldoInt)

	fmt.Printf("✅ Top Up berhasil! Saldo Anda bertambah %s\n\n", helper.FormatRupiah(saldoInt))
}
