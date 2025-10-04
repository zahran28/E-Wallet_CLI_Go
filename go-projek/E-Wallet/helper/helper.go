package helper

import (
	
	"bufio"
	"fmt"
	"net/mail"
	"os"
	"strings"
)



func Input(promt string) string {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print(promt)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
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

