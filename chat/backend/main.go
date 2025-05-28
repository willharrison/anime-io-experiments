package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/rs/cors"
)

// Configure WebSocket upgrader
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for development
	},
}

// Message represents a chat message
type Message struct {
	Type      string    `json:"type"`
	Username  string    `json:"username"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
}

// Client represents a connected user
type Client struct {
	conn     *websocket.Conn
	username string
	send     chan Message
}

// ChatManager handles all chat operations
type ChatManager struct {
	clients    map[*Client]bool
	broadcast  chan Message
	register   chan *Client
	unregister chan *Client
	history    []Message
	mutex      sync.Mutex
	logFile    *os.File
}

// NewChatManager creates a new chat manager
func NewChatManager(logPath string) (*ChatManager, error) {
	// Open log file in append mode, create if it doesn't exist
	logFile, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %v", err)
	}

	cm := &ChatManager{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan Message),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		history:    []Message{},
		logFile:    logFile,
	}

	// Load chat history from log file
	if err := cm.loadHistory(logPath); err != nil {
		log.Printf("Warning: Failed to load chat history: %v", err)
	}

	return cm, nil
}

// loadHistory loads chat history from the log file
func (cm *ChatManager) loadHistory(logPath string) error {
	file, err := os.Open(logPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // File doesn't exist yet, not an error
		}
		return err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	var messages []Message
	for decoder.More() {
		var msg Message
		if err := decoder.Decode(&msg); err != nil {
			return err
		}
		messages = append(messages, msg)
	}

	cm.mutex.Lock()
	cm.history = messages
	cm.mutex.Unlock()
	
	log.Printf("Loaded %d messages from history", len(messages))
	return nil
}

// Run starts the chat manager
func (cm *ChatManager) Run() {
	defer cm.logFile.Close()
	
	log.Printf("Chat manager started with %d clients", len(cm.clients))
	
	for {
		select {
		case client := <-cm.register:
			cm.clients[client] = true
			
			// Send system message about new user
			joinMsg := Message{
				Type:      "system",
				Content:   fmt.Sprintf("%s has joined the chat", client.username),
				Timestamp: time.Now(),
			}
			cm.broadcast <- joinMsg
			
			// Send chat history to new client
			cm.mutex.Lock()
			for _, msg := range cm.history {
				select {
				case client.send <- msg:
				default:
					close(client.send)
					delete(cm.clients, client)
				}
			}
			cm.mutex.Unlock()
			
		case client := <-cm.unregister:
			if _, ok := cm.clients[client]; ok {
				delete(cm.clients, client)
				close(client.send)
				
				// Send system message about user leaving
				leaveMsg := Message{
					Type:      "system",
					Content:   fmt.Sprintf("%s has left the chat", client.username),
					Timestamp: time.Now(),
				}
				cm.broadcast <- leaveMsg
			}
			
		case message := <-cm.broadcast:
			// Log message to file
			if message.Type == "message" || message.Type == "system" {
				messageJSON, err := json.Marshal(message)
				if err == nil {
					cm.logFile.Write(messageJSON)
					cm.logFile.WriteString("\n")
					log.Printf("Message saved to log file: %s", string(messageJSON))
				} else {
					log.Printf("Error marshaling message for log file: %v", err)
				}
				
				// Add to history
				cm.mutex.Lock()
				cm.history = append(cm.history, message)
				cm.mutex.Unlock()
			}
			
			// Broadcast to all clients
			log.Printf("Broadcasting message to %d clients", len(cm.clients))
	
			// Create a list of clients to avoid modifying the map during iteration
			var clientList []*Client
			for client := range cm.clients {
				clientList = append(clientList, client)
			}
			
			// Send message to each client
			for _, client := range clientList {
				select {
				case client.send <- message:
					log.Printf("Message sent to user %s", client.username)
				default:
					log.Printf("Failed to send message to user %s, removing client", client.username)
					close(client.send)
					delete(cm.clients, client)
				}
			}
		}
	}
}

// handleWebSocket handles WebSocket connections
func (cm *ChatManager) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	log.Printf("WebSocket connection request from %s", r.RemoteAddr)
	// Extract username from query parameters
	username := r.URL.Query().Get("username")
	if username == "" {
		log.Printf("WebSocket connection attempt without username")
		http.Error(w, "Username is required", http.StatusBadRequest)
		return
	}
	
	log.Printf("WebSocket connection attempt from user: %s", username)
	
	// Upgrade HTTP connection to WebSocket
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Error upgrading connection for user %s: %v", username, err)
		return
	}
	
	log.Printf("WebSocket connection established for user: %s", username)
	
	// Create new client
	client := &Client{
		conn:     conn,
		username: username,
		send:     make(chan Message, 256),
	}
	
	// Register client with chat manager
	log.Printf("Registering user %s with chat manager", username)
	cm.register <- client
	
	// Start goroutines for reading and writing
	go client.writePump(cm)
	go client.readPump(cm)
}

// readPump reads messages from the client
func (client *Client) readPump(cm *ChatManager) {
	defer func() {
		cm.unregister <- client
		client.conn.Close()
	}()
	
	client.conn.SetReadLimit(4096)
	client.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	client.conn.SetPongHandler(func(string) error {
		client.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})
	
	for {
		_, msgBytes, err := client.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("Error reading message from user %s: %v", client.username, err)
			} else {
				log.Printf("WebSocket connection closed for user %s: %v", client.username, err)
			}
			break
		}
		
		log.Printf("Received message from user %s: %s", client.username, string(msgBytes))
		
		var msg struct {
			Content string `json:"content"`
		}
		
		if err := json.Unmarshal(msgBytes, &msg); err != nil {
			log.Printf("Error parsing message from user %s: %v", client.username, err)
			continue
		}
		
		log.Printf("Parsed message from user %s: %s", client.username, msg.Content)
		
		// Create message and broadcast
		message := Message{
			Type:      "message",
			Username:  client.username,
			Content:   msg.Content,
			Timestamp: time.Now(),
		}
		
		log.Printf("Broadcasting message from user %s: %s", client.username, msg.Content)
		cm.broadcast <- message
	}
}

// writePump writes messages to the client
func (client *Client) writePump(cm *ChatManager) {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		client.conn.Close()
	}()
	
	for {
		select {
		case message, ok := <-client.send:
			client.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				// Channel was closed
				client.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			
			w, err := client.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			
			messageJSON, err := json.Marshal(message)
			if err != nil {
				log.Printf("Error marshaling message for user %s: %v", client.username, err)
				return
			}
			
			log.Printf("Writing message to user %s: %s", client.username, string(messageJSON))
			w.Write(messageJSON)
			
			if err := w.Close(); err != nil {
				return
			}
			
		case <-ticker.C:
			client.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := client.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// getHistory returns chat history
func (cm *ChatManager) getHistory(w http.ResponseWriter, r *http.Request) {
	cm.mutex.Lock()
	defer cm.mutex.Unlock()
	
	// Set CORS headers directly
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	
	// Handle preflight OPTIONS request
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	
	log.Printf("Sending chat history with %d messages", len(cm.history))
	err := json.NewEncoder(w).Encode(cm.history)
	if err != nil {
		log.Printf("Error encoding chat history: %v", err)
		http.Error(w, "Error encoding chat history", http.StatusInternalServerError)
		return
	}
}

func main() {
	// Create chat manager
	chatManager, err := NewChatManager("chat_history.log")
	if err != nil {
		log.Fatalf("Failed to create chat manager: %v", err)
	}
	
	// Start chat manager in a goroutine
	go chatManager.Run()
	
	// Create router
	mux := http.NewServeMux()
	
	// WebSocket endpoint
	mux.HandleFunc("/ws", chatManager.handleWebSocket)
	
	// History endpoint
	mux.HandleFunc("/history", chatManager.getHistory)
	
	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})
	
	// Apply CORS middleware with custom configuration
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"}, // Allow all origins
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization", "Accept"},
		AllowCredentials: false, // Set to false when using '*' for AllowedOrigins
		Debug:           true,
	})
	handler := c.Handler(mux)
	
	// Start server
	port := "8080"
	log.Printf("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
