package Chat

import (
	"net"
	"testing"
)

type Tests struct {
	input string
	want  string
}

func TestChatFull(t *testing.T) {
	ln, _ := net.Listen("tcp", ":8080")
	conn := make(map[net.Conn]Connexion)
	for i := 0; i <= 10; i++ {
		newConn, _ := ln.Accept()
		conn[newConn] = Connexion{Open: true, Name: ""}
		t.Log(newConn)
	}
	res := IsChatFull(conn)
	if !res {
		t.Errorf("expected %v, found %v", !res, res)
	}
}
