🗨️ Go RPC Chat Application
📌 Overview

This is a simple Chat Application built using Go (Golang) and RPC (Remote Procedure Call).
The app allows multiple clients to connect to a server, send messages, and see the full chat history.

It demonstrates:

Basic client-server communication using Go’s net/rpc package

Safe concurrent access with sync.Mutex

Real-time message broadcasting (chat history is shared across all clients)

🛠️ How It Works
🧩 Server (server.go)

Listens for client connections on port 1234

Receives messages from clients

Stores them in memory

Returns the full chat history to clients

💬 Client (client.go)

Connects to the server

Sends messages typed by the user

Displays the chat history after each message

▶️ How to Run
1️⃣ Run the Server
go run server.go


You should see:

Chat server running on 127.0.0.1:1234...

2️⃣ Run the Client

Open another terminal window and run:

go run client.go


Then:

Enter your name when prompted

Type messages and press Enter

Type exit to quit the chat

You can open multiple client terminals to simulate a group chat.

🎥 Demo Recording

🎬 Demo video: https://drive.google.com/file/d/18fE4cunbo2sHNTZtLj1vl6ElLzoXqy7V/view