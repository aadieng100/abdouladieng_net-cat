package errors

import (
	"bufio"
	"log"
	"os"
)

func GetLogo() string {
	file, err := os.Open("errors/logo.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var lines string
	for scanner.Scan() {
		lines += scanner.Text() + "\n"
	}
	return lines
}
func GetPort() string {
	Args := os.Args[1:]
	if len(Args) == 0 {
		return ":8989"
	}
	// Port := Args[0]
	// PortNbr,err := 
	return  ":"+Args[0]
}
