package menu

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type transaction struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Amount int    `json:"amount"`
	Time   string `json:"time"`
}

var History []transaction
var HistoryFile = "History.json"

// LoadHistory membaca data riwayat dari file JSON
func LoadHistory() {
	file, err := os.Open(HistoryFile)
	if err != nil {
		// File tidak ada, anggap riwayat masih kosong
		return
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	err = decoder.Decode(&History)
	if err != nil {
		fmt.Println("[!] Gagal membaca file riwayat:", err)
	}
}

// SaveHistory menyimpan data riwayat ke file JSON
func SaveHistory() {
	file, err := os.Create(HistoryFile)
	if err != nil {
		fmt.Println("[!] Gagal menyimpan file riwayat:", err)
		return
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ") // indent agar JSON lebih mudah dibaca
	_ = encoder.Encode(History)
}

// AddHistory menambahkan transaksi baru ke riwayat
func AddHistory(from, to string, amount int) {
	LoadHistory()
	tx := transaction{
		From:   from,
		To:     to,
		Amount: amount,
		Time:   time.Now().Format("2006-01-02 15:04:05"),
	}
	History = append(History, tx)
	SaveHistory()
}

// GetHistory mengambil semua transaksi terkait username
func GetHistory(username string) []transaction {
	LoadHistory()
	var result []transaction
	for _, tx := range History {
		if tx.From == username || tx.To == username {
			result = append(result, tx)
		}
	}
	return result
}
