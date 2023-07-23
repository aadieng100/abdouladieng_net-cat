package main

import (
	"TCPChat/Chat"
	"fmt"
	"log"
	"net"
	"os"
	"time"
)

func main() {

	Port := Chat.GetPort()
	ln, err := net.Listen("tcp", Port)
	if err != nil {
		log.Fatal(err)
	}
	
	openConnections := make([]map[net.Conn]Chat.Connexion, 0) // all chat will be register in this map

	// add the first chat
	FirtsChat := make(map[net.Conn]Chat.Connexion)
	openConnections = append(openConnections, FirtsChat)

	FirstChannel := make(chan Chat.User, 1000) // the messages of the firts chat will be write in this channel
	
	var Historic []string // This variable will stocke all messsages of all chats

	var FirtsChatHistory string // This variable will stocke all messsages the first chats
	Historic = append(Historic, FirtsChatHistory)

	go History(FirstChannel, &Historic[0]) // read messages from the fist channel

	//create a file where all messages will  be register
	f, Er := os.Create("logs.txt")
	if Er != nil { // creation a file where discution will be save
		log.Fatal(Er)
	}
	f.Close()

	for {
		conn, er := ln.Accept()
		if er != nil {
			log.Fatal(err)
		}
		chatNbr, State := Chat.IsChatFull(openConnections)
		if State { // in this case all chats are full 
					// we have to create another chat
			newChat := make(map[net.Conn]Chat.Connexion)
			openConnections = append(openConnections, newChat)

			var newChatHistory string
			Historic = append(Historic, newChatHistory)

			newChannel := make(chan Chat.User, 1000)
			go History(newChannel,&Historic[chatNbr])

			go read(conn, FirstChannel, openConnections[chatNbr], fmt.Sprintf("%v", chatNbr+1),&Historic[chatNbr])
		} else { // one of the chats is not full in this case
			go read(conn, FirstChannel, openConnections[chatNbr], fmt.Sprintf("%v", chatNbr+1),&Historic[chatNbr])
		}

	}
}

func read(conn net.Conn, ch chan Chat.User, openConnections map[net.Conn]Chat.Connexion, chatNbr string, historic *string) {

	logo := Chat.GetLogo()
	conn.Write([]byte("\t\tChat Number " + chatNbr + "\nWelcome to TCP-Chat!\n" + logo + "[ENTER YOUR NAME]: "))
	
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
