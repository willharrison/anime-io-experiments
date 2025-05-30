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
	Users     []string  `json:"users,omitempty"`
}

// Global variables
var (
	clients       = make(map[*websocket.Conn]string) // connected clients (websocket -> username)
	activeUsers   = make(map[string]int)             // users who are currently in the chat and their connection count
	pendingLeaves = make(map[string]bool)            // users with pending leave messages
	broadcast     = make(chan Message)               // broadcast channel
	mutex         = sync.Mutex{}                     // mutex for clients map
	chatLog       = "chat_history.log"               // file to store chat history
	chatHistory   []Message                          // in-memory chat history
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
	// Extract username from URL query parameters
	username := r.URL.Query().Get("username")
	if username == "" {
		http.Error(w, "Username is required", http.StatusBadRequest)
		return
	}

	// Check if username already exists and add a suffix if needed
	mutex.Lock()
	baseUsername := username
	userCount, exists := activeUsers[username]

	// If username exists, add a suffix
	if exists && userCount > 0 {
		// Find the next available number
		suffix := 2
		for {
			newUsername := fmt.Sprintf("%s#%d", baseUsername, suffix)
			if _, taken := activeUsers[newUsername]; !taken {
				username = newUsername
				break
			}
			suffix++
		}
	}
	mutex.Unlock()

	log.Printf("Connection request from user: %s", username)

	// Upgrade HTTP connection to WebSocket with modified username in header
	headers := http.Header{}
	// Include the potentially modified username in the response headers
	headers.Add("X-Assigned-Username", username)

	ws, err := upgrader.Upgrade(w, r, headers)
	if err != nil {
		log.Printf("Error upgrading to WebSocket: %v", err)
		return
	}
	defer ws.Close()

	// Register new client
	mutex.Lock()
	clients[ws] = username

	// Increment connection count for this user
	activeUsers[username]++

	// Check if this is a new user or a reconnection
	isNewUser := activeUsers[username] == 1

	// Get list of active users
	activeUsersList := []string{}
	for user, count := range activeUsers {
		if count > 0 {
			activeUsersList = append(activeUsersList, user)
		}
	}
	mutex.Unlock()

	log.Printf("Client connected: %s, total clients: %d, new user: %v", username, len(clients), isNewUser)

	// Send assigned username message directly to this client first
	assignedUsernameMsg := Message{
		Username:  "System",
		Content:   username,            // Send the assigned username as content
		Type:      "assigned_username", // Special message type
		Timestamp: time.Now(),
	}

	// Send the assigned username message directly to this client
	if err := ws.WriteJSON(assignedUsernameMsg); err != nil {
		log.Printf("Error sending assigned username: %v", err)
	}

	// Send welcome message if this is a new user
	if isNewUser {
		// Get updated list of active users
		mutex.Lock()
		updatedUsersList := []string{}
		for user, count := range activeUsers {
			if count > 0 {
				updatedUsersList = append(updatedUsersList, user)
			}
		}
		mutex.Unlock()

		// Create welcome message with updated user list
		welcomeMsg := Message{
			Username:  "System",
			Content:   fmt.Sprintf("%s has joined the chat", username),
			Type:      "system",
			Timestamp: time.Now(),
			Users:     updatedUsersList,
		}
		broadcast <- welcomeMsg

		// Also send a separate userlist message to all clients
		userListMsg := Message{
			Type:      "userlist",
			Content:   "Current active users",
			Timestamp: time.Now(),
			Users:     updatedUsersList,
		}
		broadcast <- userListMsg
	} else {
		// Send active users list to the reconnected user
		userListMsg := Message{
			Type:      "userlist",
			Content:   "Current active users",
			Timestamp: time.Now(),
			Users:     activeUsersList,
		}

		// Send directly to this client only
		ws.WriteJSON(userListMsg)
	}

	// Listen for messages from this client
	for {
		var rawMsg json.RawMessage
		if err := ws.ReadJSON(&rawMsg); err != nil {
			log.Printf("Error reading message from %s: %v", username, err)
			mutex.Lock()
			delete(clients, ws)
			activeUsers[username]--
			// If this was the last connection, mark user as inactive and send leave message
			if activeUsers[username] <= 0 {
				hasOtherConnections := false
				for _, otherUsername := range clients {
					if otherUsername == username {
						hasOtherConnections = true
						break
					}
				}
				if !hasOtherConnections && !pendingLeaves[username] {
					activeUsers[username] = 0
					pendingLeaves[username] = true
					usernameCopy := username
					go func() {
						time.Sleep(3 * time.Second)
						mutex.Lock()
						if activeUsers[usernameCopy] > 0 {
							pendingLeaves[usernameCopy] = false
							mutex.Unlock()
							log.Printf("User %s reconnected, canceling leave message", usernameCopy)
							return
						}
						pendingLeaves[usernameCopy] = false
						activeUsersList := []string{}
						for user, count := range activeUsers {
							if count > 0 && user != usernameCopy {
								activeUsersList = append(activeUsersList, user)
							}
						}
						mutex.Unlock()
						leaveMsg := Message{
							Type:      "system",
							Content:   fmt.Sprintf("%s has left the chat", usernameCopy),
							Timestamp: time.Now(),
							Users:     activeUsersList,
						}
						broadcast <- leaveMsg
						log.Printf("User %s has left the chat (all connections closed)", usernameCopy)
					}()
				}
			}
			mutex.Unlock()
			log.Printf("Client disconnected: %s, total clients: %d", username, len(clients))
			break
		}

		// Unmarshal to check type
		var typeProbe struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(rawMsg, &typeProbe); err == nil && typeProbe.Type == "ping" {
			pongMsg := Message{
				Type:      "pong",
				Username:  "System",
				Timestamp: time.Now(),
			}
			ws.WriteJSON(pongMsg)
			continue
		}

		// Fallback: treat as normal message
		var msg struct {
			Content string `json:"content"`
		}
		if err := json.Unmarshal(rawMsg, &msg); err != nil {
			log.Printf("Error reading message from %s: %v", username, err)
			mutex.Lock()
			delete(clients, ws)
			mutex.Unlock()

			// Decrement connection count for this user
			mutex.Lock()
			activeUsers[username]--

			// If this was the last connection, mark user as inactive and send leave message
			if activeUsers[username] <= 0 {
				// Double-check there are no other connections for this user
				hasOtherConnections := false
				for _, otherUsername := range clients {
					if otherUsername == username {
						hasOtherConnections = true
						break
					}
				}

				if !hasOtherConnections && !pendingLeaves[username] {
					// Reset counter to ensure it doesn't go negative
					activeUsers[username] = 0

					// Mark this user as having a pending leave
					pendingLeaves[username] = true

					// Create a copy of the username for the goroutine
					usernameCopy := username

					// Wait for a short time before sending leave message
					go func() {
						// Wait for 3 seconds to see if user reconnects
						time.Sleep(3 * time.Second)

						mutex.Lock()
						// Check if user has reconnected
						if activeUsers[usernameCopy] > 0 {
							// User reconnected, cancel leave message
							pendingLeaves[usernameCopy] = false
							mutex.Unlock()
							log.Printf("User %s reconnected, canceling leave message", usernameCopy)
							return
						}

						// User did not reconnect, send leave message
						pendingLeaves[usernameCopy] = false
						mutex.Unlock()

						// Get updated list of active users
						mutex.Lock()
						activeUsersList := []string{}
						for user, count := range activeUsers {
							if count > 0 && user != usernameCopy {
								activeUsersList = append(activeUsersList, user)
							}
						}
						mutex.Unlock()

						leaveMsg := Message{
							Type:      "system",
							Content:   fmt.Sprintf("%s has left the chat", usernameCopy),
							Timestamp: time.Now(),
							Users:     activeUsersList,
						}
						broadcast <- leaveMsg
						log.Printf("User %s has left the chat (all connections closed)", usernameCopy)
					}()
				}
			}
			mutex.Unlock()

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

		// Save message to history (only actual messages, not system messages)
		if msg.Type == "message" {
			chatHistory = append(chatHistory, msg)
		}

		// Save to log file - only save actual messages, not system messages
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
