<<<<<<< HEAD
# Assignment 04 — Simple Chatroom using Go RPC

## 📌 Description
This application implements a **Simple Chatroom** using Golang RPC based on *Demo 1*.  
Multiple clients can connect to a coordinating server, send chat messages, and receive the full chat history on each message.

The server persists all messages in a long list (in memory), and exposes RPC functions that allow clients to:
1️⃣ Send a message to the server  
2️⃣ Fetch the complete chat history

The client runs in a continuous loop until:
- The user types **exit**, or  
- The program is stopped using **Ctrl + C**

---

## 🧩 RPC Functions

| Component | RPC Behavior |
|----------|--------------|
| Client   | Calls remote procedure to send a message and request message history |
| Server   | Stores every message, returns full history on every new message |

The server terminal also prints the messages it receives.

---

## 🛠 How to Run the Project

### ✅ Step 1 — Start the server
```bash
go run server.go
```
Expected output:
```
Chat server running on port 1234...
```

### ✅ Step 2 — Run one or more clients (multiple terminals)
```bash
go run client.go
```

Each client will:
- Ask for username
- Send messages until `exit`
- Display full updated chat history

---

## 🎥 Demonstration Video
📌 Link to recording of running application:  
👉 https://drive.google.com/file/d/1jpK2bK8fK_cae_95pcA73ZSB1cb7YrK6/view?usp=sharing
=======
# simple-chatroom
Simple RPC chatroom in Go
>>>>>>> 0cd1686a1575f44b00a2f0c4da5ce397ac5cafbb
