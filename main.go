package main


import (
	"bufio"
	"fmt"
	"net"
	"net/mail"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter email: ")
	email, _ := reader.ReadString('\n')
	email = strings.TrimSpace(email)

	
	_, err := mail.ParseAddress(email)
	if err != nil {
		fmt.Println("Invalid email format")
		return
	}

	
	parts := strings.Split(email, "@")
	domain := parts[1]


	mxRecords, err := net.LookupMX(domain)
	if err != nil || len(mxRecords) == 0 {
		fmt.Println("Domain cannot receive emails")
		return
	}

	fmt.Println("Email format is valid")
	fmt.Println("Domain exists")

	fmt.Println("\nMX Records:")
	for _, mx := range mxRecords {
		fmt.Println("-", mx.Host)
	}
}