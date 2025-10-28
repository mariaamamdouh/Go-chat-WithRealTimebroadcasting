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
	// Store message
	formatted := fmt.Sprintf("%s: %s", msg.User, msg.Content)
	cs.messages = append(cs.messages, formatted)

	// ✅ Also print new message to server console
	fmt.Println(formatted)

	// Return full chat history
	*reply = Reply{History: cs.messages}
	cs.mu.Unlock()

	return nil
}

func main() {
	chatServer := new(ChatServer)
	err := rpc.Register(chatServer)
	if err != nil {
		log.Fatal("Error registering RPC:", err)
	}

	listener, err := net.Listen("tcp", ":1234")
	if err != nil {
		log.Fatal("Listener error:", err)
	}

	fmt.Println("Chat server running on port 1234...")
	rpc.Accept(listener)
}
