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