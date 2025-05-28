package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Message represents a chat message
type Message struct {
	Type      string    `json:"type"`
	Username  string    `json:"username"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
}

// Global variables
var (
	clients    = make(map[*websocket.Conn]string) // connected clients (websocket -> username)
	broadcast  = make(chan Message)               // broadcast channel
	mutex      = sync.Mutex{}                     // mutex for clients map
	chatLog    = "chat_history.log"               // file to store chat history
	chatHistory []Message                         // in-memory chat history
)

// Configure the upgrader
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for development
	},
}

// Handle WebSocket connections
func handleConnections(w http.ResponseWriter, r *http.Request) {
	// Get username from URL query
	username := r.URL.Query().Get("username")
	if username == "" {
		http.Error(w, "Username is required", http.StatusBadRequest)
		return
	}

	log.Printf("Connection request from user: %s", username)

	// Upgrade initial GET request to a WebSocket
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Error upgrading to WebSocket: %v", err)
		return
	}
	defer ws.Close()

	// Register new client
	mutex.Lock()
	clients[ws] = username
	mutex.Unlock()

	log.Printf("Client connected: %s, total clients: %d", username, len(clients))

	// Send system message about new user
	joinMsg := Message{
		Type:      "system",
		Content:   fmt.Sprintf("%s has joined the chat", username),
		Timestamp: time.Now(),
	}
	broadcast <- joinMsg

	// Listen for messages from this client
	for {
		var msg struct {
			Content string `json:"content"`
		}

		// Read message
		err := ws.ReadJSON(&msg)
		if err != nil {
			log.Printf("Error reading message from %s: %v", username, err)
			mutex.Lock()
			delete(clients, ws)
			mutex.Unlock()
			
			// Send system message about user leaving
			leaveMsg := Message{
				Type:      "system",
				Content:   fmt.Sprintf("%s has left the chat", username),
				Timestamp: time.Now(),
			}
			broadcast <- leaveMsg
			
			log.Printf("Client disconnected: %s, total clients: %d", username, len(clients))
			break
		}

		// Create message
		newMsg := Message{
			Type:      "message",
			Username:  username,
			Content:   msg.Content,
			Timestamp: time.Now(),
		}

		log.Printf("Message from %s: %s", username, msg.Content)

		// Send to broadcast channel
		broadcast <- newMsg
	}
}

// Handle message broadcasting
func handleMessages() {
	for {
		// Get next message from broadcast channel
		msg := <-broadcast

		// Save message to history
		chatHistory = append(chatHistory, msg)
		
		// Save to log file
		if msg.Type == "message" || msg.Type == "system" {
			msgJSON, err := json.Marshal(msg)
			if err == nil {
				f, err := os.OpenFile(chatLog, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
				if err == nil {
					f.Write(msgJSON)
					f.WriteString("\n")
					f.Close()
					log.Printf("Message saved to log: %s", string(msgJSON))
				}
			}
		}

		// Send message to all clients
		mutex.Lock()
		for client, username := range clients {
			err := client.WriteJSON(msg)
			if err != nil {
				log.Printf("Error sending message to %s: %v", username, err)
				client.Close()
				delete(clients, client)
			} else {
				log.Printf("Message sent to %s", username)
			}
		}
		mutex.Unlock()
	}
}

// Handle chat history requests
func handleHistory(w http.ResponseWriter, r *http.Request) {
	// Set CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	
	// Handle preflight OPTIONS request
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	
	log.Printf("History request received, sending %d messages", len(chatHistory))
	
	// Send chat history
	json.NewEncoder(w).Encode(chatHistory)
}

// Load chat history from file
func loadChatHistory() {
	// Check if file exists
	if _, err := os.Stat(chatLog); os.IsNotExist(err) {
		log.Println("Chat history file does not exist yet")
		return
	}

	// Read file
	fileData, err := ioutil.ReadFile(chatLog)
	if err != nil {
		log.Printf("Error reading chat history file: %v", err)
		return
	}

	// Parse each line as a message
	lines := []Message{}
	for _, line := range []byte(fileData) {
		if len(line) == 0 {
			continue
		}
		
		var msg Message
		if err := json.Unmarshal([]byte(line), &msg); err == nil {
			lines = append(lines, msg)
		}
	}

	chatHistory = lines
	log.Printf("Loaded %d messages from history", len(chatHistory))
}

func main() {
	// Load chat history
	loadChatHistory()

	// Create a simple file server for the frontend
	fs := http.FileServer(http.Dir("../frontend/build"))
	http.Handle("/", fs)

	// Configure WebSocket route
	http.HandleFunc("/ws", handleConnections)
	
	// Configure history route
	http.HandleFunc("/history", handleHistory)
	
	// Start handling messages
	go handleMessages()

	// Start the server
	port := "8080"
	log.Printf("Server starting on http://localhost:%s", port)
	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal("ListenAndServe: ", err)
	}
}
