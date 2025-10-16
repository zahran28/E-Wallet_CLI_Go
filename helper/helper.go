package helper

import (
	"bufio"
	"errors"
	"fmt"
	"net/mail"
	"os"
	"strconv"
	"strings"
)



func Input(promt string) string {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print(promt)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

func InputStr(promt string) (int,error){
	nominal, err := strconv.Atoi(promt)
	if err != nil{
		return 400 ,errors.New("; input harus berupa angka")
	}
	return nominal,nil
}

func IsValidEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

func TimeGreeting(hour int, username string){
		if hour >= 5 && hour < 12 {
		fmt.Println("Selamat pagi!", username)
	} else if hour >= 12 && hour < 15 {
		fmt.Println("Selamat siang!", username)
	} else if hour >= 15 && hour < 18 {
		fmt.Println("Selamat sore!", username)
	} else {
		fmt.Println("Selamat malam!", username)
	}
}
func FormatRupiah(n int) string{
	s := fmt.Sprintf("%d", n)
	result := ""
	counter := 0
	for i := len(s) -1; i>=0;i--{
		result = string(s[i])+ result
		counter ++
		if counter%3 == 0&& i != 0{
			result = "."+ result
		}
	}
	return "Rp. "+ result
}

