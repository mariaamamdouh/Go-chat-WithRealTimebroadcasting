package main

import (
	"errors"
	"fmt"
	"log"
	"net"
	"net/rpc"
	"sync"
)

type Message struct {
	User    string
	Content string
}

type Reply struct {
	History []string
}

type ChatServer struct {
	mu       sync.Mutex
	messages []string
}

func (cs *ChatServer) SendMessage(msg Message, reply *Reply) error {
	if msg.Content == "" {
		return errors.New("empty message")
	}

	cs.mu.Lock()
	defer cs.mu.Unlock()

	formatted := fmt.Sprintf("%s: %s", msg.User, msg.Content)
	cs.messages = append(cs.messages, formatted)

	fmt.Println(formatted)

	*reply = Reply{History: append([]string(nil), cs.messages...)}

	return nil
}

func (cs *ChatServer) GetHistory(_ string, reply *Reply) error {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	*reply = Reply{History: append([]string(nil), cs.messages...)}
	return nil
}

func main() {
	fmt.Println("Chat server running on 127.0.0.1:1234...")

	chatServer := new(ChatServer)
	err := rpc.Register(chatServer)
	if err != nil {
		log.Fatal("Error registering RPC:", err)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:1234")
	if err != nil {
		log.Fatal("Listener error:", err)
	}

	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Panic recovered:", r)
		}
	}()

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Accept error:", err)
			continue
		}

		fmt.Println("New client connected:", conn.RemoteAddr())
		go rpc.ServeConn(conn)
	}
}
