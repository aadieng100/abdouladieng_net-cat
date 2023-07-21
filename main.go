package main

import (
	"TCPChat/Chat"
	"log"
	"net"
	"os"
	"time"
)

func main() {

	Port := Chat.GetPort()
	ln, err := net.Listen("tcp", Port)
	ch := make(chan Chat.User, 1000)
	openConnections := make(map[net.Conn]Chat.Connexion)
	if err != nil {
		log.Fatal(err)
	}
	var Historic string
	f, Er := os.Create("logs.txt")
	
	if Er != nil { // creation a file where discution will be save
		log.Fatal(Er)
	}
	 f.Close()

	go History(ch, &Historic)
	for {
		conn, er := ln.Accept()
		if er != nil {
			log.Fatal(err)
		}
		if Chat.IsChatFull(openConnections) {
			conn.Write([]byte("the chat is full CIAO\n"))
			conn.Close()
			continue
		}
		// read name and messages from
		//the new user
		go read(conn, ch, openConnections, &Historic)
	}
}

func read(conn net.Conn, ch chan Chat.User, openConnections map[net.Conn]Chat.Connexion, historic *string) {

	logo := Chat.GetLogo()
	conn.Write([]byte("Welcome to TCP-Chat!\n" + logo + "[ENTER YOUR NAME]: "))
	// conn.Write([]byte("bienvenu\n Enter your name:\t"))
	name, err := Chat.CheckNAme(conn)
	if err != nil {
		return
	}
	// register the  new user
	openConnections[conn] = Chat.Connexion{Open: true, Name: string(name)}

	//Inform all clients that a new user join the chat
	PreventUsers("", "join", conn, openConnections, string(name))

	//Write the historic of messages of the new client
	conn.Write([]byte(*historic))

	for {
		message, err := Chat.CheckMessage(name, conn)
		if err != nil {
			//the user left the chat
			PreventUsers("", "exit", conn, openConnections, string(name))
			openConnections[conn] = Chat.Connexion{Name: name, Open: false}
			break
		}
		// register the new message in the channel
		// so that the historic variable can receive it
		ch <- Chat.User{
			Name:    "[" + string(time.Now().Format("2006-01-02 15:04:05")) + "] [" + string(name) + "]: ",
			Message: string(message) + "\n",
		}
		//Send the new message to all connected clients
		PreventUsers(string(message), "new sms", conn, openConnections, string(name))
	}
}

// This fonction inform all conneted clients if
// an action occurs (join, leave, or new message)
func PreventUsers(s string, task string, conn net.Conn, openConnections map[net.Conn]Chat.Connexion, name string) {

	for item := range openConnections {
		if item != conn && openConnections[item].Open {
			switch task {
			case "join":
				item.Write([]byte("\n" + name + " has joined our chat...\n"))
				item.Write([]byte("[" + string(time.Now().Format("2006-01-02 15:04:05")) + "] [" + string(openConnections[item].Name) + "]: "))
			case "exit":
				item.Write([]byte("\n" + name + " has left our chat...\n"))
				item.Write([]byte("[" + string(time.Now().Format("2006-01-02 15:04:05")) + "] [" + string(openConnections[item].Name) + "]: "))
			default: //new message
				item.Write([]byte("\n[" + string(time.Now().Format("2006-01-02 15:04:05")) + "] [" + string(name) + "]: " + s + "\n"))
				item.Write([]byte("[" + string(time.Now().Format("2006-01-02 15:04:05")) + "] [" + string(openConnections[item].Name) + "]: "))

			}

		}
	}
}

// This function return the historic of discution
// every new message write in the channel is add to the variable
// Historic
func History(ch chan Chat.User, Historic *string) {
	for c := range ch {
		*Historic += c.Name + c.Message
		Chat.AddTofile(c.Name + c.Message)
	}
}
