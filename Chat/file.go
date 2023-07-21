package Chat

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func GetLogo() string {
	file, err := os.Open("Chat/logo.txt")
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
	return ":" + Args[0]
}
func AddTofile(s string) {
	fmt.Println(s)
	file, err := os.OpenFile("logs.txt",os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	_, e := file.WriteString(s)
	if e != nil {
		log.Fatal(e)
	}
}
