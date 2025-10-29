package main

import (
	"bufio"
	"fmt"
	"log"
	"net/rpc"
	"os"
	"strings"
)

type Message struct {
	User    string
	Content string
}

type Reply struct {
	History []string
}

func main() {
	client, err := rpc.Dial("tcp", "127.0.0.1:1234")
	if err != nil {
		log.Fatal("Error connecting to server:", err)
	}
	defer client.Close()

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter your name: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	fmt.Printf("Welcome %s! You've joined the chat.\n", name)

	var initial Reply
	err = client.Call("ChatServer.GetHistory", "", &initial)
	if err == nil && len(initial.History) > 0 {
		fmt.Println("\n--- Previous Chat History ---")
		for _, msg := range initial.History {
			fmt.Println(msg)
		}
		fmt.Println("-----------------------------")
	}

	fmt.Println("Type messages (or 'exit' to quit):")

	for {
		fmt.Print("> ")
		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(text)

		if strings.ToLower(text) == "exit" {
			fmt.Println("Goodbye!")
			break
		}

		var reply Reply
		err = client.Call("ChatServer.SendMessage", Message{User: name, Content: text}, &reply)

		if err != nil {
			fmt.Println("Server error:", err)
			break
		}

		fmt.Println("\n--- Chat History ---")
		for _, msg := range reply.History {
			fmt.Println(msg)
		}
		fmt.Println("--------------------")
	}
}
