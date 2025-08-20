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
	Type       string            `json:"type"`
	Username   string            `json:"username"`
	Content    string            `json:"content"`
	Timestamp  time.Time         `json:"timestamp"`
	Users      []string          `json:"users,omitempty"`
	Status     string            `json:"status,omitempty"`
	UserStatus map[string]string `json:"user_status,omitempty"`
}

// Global variables
var (
	clients     = make(map[*websocket.Conn]string) // connected clients (websocket -> username)
	userStatus  = make(map[string]string)          // status of each user ("active" or "away")
	broadcast   = make(chan Message)               // broadcast channel
	mutex       = sync.Mutex{}                     // mutex for clients map
	chatLog     = "chat_history.log"               // file to store chat history
	chatHistory []Message                          // in-memory chat history
)

// Configure the upgrader
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for development
	},
}

func getUsernameFromRequest(r *http.Request) (string, error) {
	username := r.URL.Query().Get("username")
	if len(username) > 20 {
		username = username[:20]
	}

	log.Printf("trying to register username: %s", username)
	if username == "" {
		return "", fmt.Errorf("failed to extract username")
	}

	mutex.Lock()
	baseUsername := username
	_, exists := userStatus[username]

	log.Printf("%s", userStatus)
	// If username exists, add a suffix
	if exists {
		// Find the next available number
		suffix := 2
		for {
			newUsername := fmt.Sprintf("%s%d", baseUsername, suffix)
			if _, taken := userStatus[newUsername]; !taken {
				username = newUsername
				break
			}
			suffix++
		}
	}
	mutex.Unlock()

	return username, nil
}

func becomeWebsocket(
	w http.ResponseWriter, r *http.Request, before func(headers http.Header), after func(ws *websocket.Conn),
) {
	headers := http.Header{}
	before(headers)
	ws, err := upgrader.Upgrade(w, r, headers)
	if err != nil {
		log.Printf("Error upgrading to WebSocket: %v", err)
		return
	}
	defer ws.Close()
	after(ws)
}

func registerConnection(username string, ws *websocket.Conn) {
	clients[ws] = username
	if _, exists := userStatus[username]; !exists {
		userStatus[username] = "active"
	}
	log.Printf("Client connected: %s, total clients: %d, new user: %v", username, len(clients))
}

func writeToClient(message Message, ws *websocket.Conn) {
	log.Printf("%s", message)
	if err := ws.WriteJSON(message); err != nil {
		log.Printf("Error sending assigned username: %v", err)
	}
}

func broadcastWithDebug(message Message) {
	log.Printf("%s", message)
	broadcast <- message
}

func broadcastNewUser(username string) {
	broadcastWithDebug(Message{
		Username:  "System",
		Content:   fmt.Sprintf("%s has joined the chat", username),
		Type:      "system",
		Timestamp: time.Now(),
		Users:     nil,
		Status:    userStatus[username],
	})
}

func broadcastUserList() {
	userList := make([]string, 0)
	for k := range userStatus {
		userList = append(userList, k)
	}

	broadcastWithDebug(Message{
		Type:       "userlist",
		Content:    "Current active users",
		Timestamp:  time.Now(),
		Users:      userList,
		UserStatus: userStatus,
	})
}

func removeUser(username string, ws *websocket.Conn) {
	delete(clients, ws)
	delete(userStatus, username)
	broadcastUserList()
}

func handleSystemRequests(username string, rawMsg json.RawMessage, ws *websocket.Conn) error {
	var typeProbe struct {
		Type    string `json:"type"`
		Content string `json:"content"`
	}

	if err := json.Unmarshal(rawMsg, &typeProbe); err == nil {
		if typeProbe.Type == "ping" {
			pongMsg := Message{
				Type:      "pong",
				Username:  "System",
				Timestamp: time.Now(),
			}
			ws.WriteJSON(pongMsg)
		} else if typeProbe.Type == "status_update" {
			newStatus := typeProbe.Content
			if newStatus != "active" && newStatus != "away" {
				return fmt.Errorf("invalid status update from %s: %s", username, newStatus)
			}

			userStatus[username] = newStatus
			fmt.Printf(newStatus)
			broadcastUserList()
		}
	}
	return nil
}

func handleChatRequest(username string, rawMsg json.RawMessage, ws *websocket.Conn) error {
	var msg struct {
		Type    string `json:"type"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal(rawMsg, &msg); err != nil {
		return fmt.Errorf("error reading message from %s: %v", username, err)
	}
	if msg.Type != "message" {
		return nil
	}

	newMsg := Message{
		Type:      "message",
		Username:  username,
		Content:   msg.Content,
		Timestamp: time.Now(),
		Status:    userStatus[username],
	}
	broadcast <- newMsg
	return nil
}

func listenForRequests(username string, ws *websocket.Conn) error {
	for {
		var rawMsg json.RawMessage
		if err := ws.ReadJSON(&rawMsg); err != nil {
			log.Printf("Client disconnected due to read error: %s, total clients: %d", username, len(clients))
			return fmt.Errorf("error reading request: %s", err)
		}
		if err := handleSystemRequests(username, rawMsg, ws); err != nil {
			log.Printf("error handling system request: %s", err)
		}
		if err := handleChatRequest(username, rawMsg, ws); err != nil {
			log.Printf("error handling system request: %s", err)
		}
	}
}

// Handle WebSocket connections
func handleConnections(w http.ResponseWriter, r *http.Request) {
	username, err := getUsernameFromRequest(r)
	if err != nil {
		log.Printf("Failed to get username: %s", err)
	}

	becomeWebsocket(w, r,
		func(headers http.Header) {
			headers.Add("X-Assigned-Username", username)
		},
		func(ws *websocket.Conn) {
			registerConnection(username, ws)
			writeToClient(Message{
				Username:  "System",
				Content:   username,            // Send the assigned username as content
				Type:      "assigned_username", // Special message type
				Timestamp: time.Now(),
			}, ws)

			broadcastNewUser(username)
			broadcastUserList()
			if err := listenForRequests(username, ws); err != nil {
				log.Printf("connection broken: %s", err)
				removeUser(username, ws)
			}
		})
}

// Handle message broadcasting
func handleMessages() {
	for {
		msg := <-broadcast
		if msg.Type == "message" {
			chatHistory = append(chatHistory, msg)
		}

		if msg.Type == "message" {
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

		for client := range clients {
			writeToClient(msg, client)
		}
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

	// Filter out system messages from history
	messageHistory := []Message{}
	for _, msg := range chatHistory {
		if msg.Type == "message" {
			messageHistory = append(messageHistory, msg)
		}
	}

	log.Printf("History request received, sending %d messages", len(messageHistory))

	// Send filtered chat history
	json.NewEncoder(w).Encode(messageHistory)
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
	lines := string(fileData)
	for _, line := range []string{lines} {
		if len(line) == 0 {
			continue
		}

		var msg Message
		if err := json.Unmarshal([]byte(line), &msg); err == nil {
			chatHistory = append(chatHistory, msg)
		}
	}

	log.Printf("Loaded %d messages from history", len(chatHistory))
}

// No username validation function needed

func main() {
	// Load chat history from file
	loadChatHistory()

	// Create a simple file server for the frontend
	//fs := http.FileServer(http.Dir("../frontend/build"))
	//http.Handle("/", fs)

	// Configure WebSocket route
	http.HandleFunc("/ws", handleConnections)

	// Configure history route
	http.HandleFunc("/history", handleHistory)

	// No username validation endpoint needed

	// Start handling messages
	go handleMessages()

	// Start the server
	port := "8080"
	log.Printf("Server starting on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
