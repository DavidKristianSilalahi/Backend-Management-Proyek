package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Client represents a WebSocket connection
type Client struct {
	ID       string
	Conn     *websocket.Conn
	Send     chan []byte
	UserID   string
	UserRole string
	Topics   map[string]bool // subscribed topics
	LastSeen time.Time
	mu       sync.RWMutex
}

// Hub maintains the set of active clients and broadcasts messages to the clients
type Hub struct {
	// Registered clients
	clients map[string]*Client

	// Inbound messages from the clients
	broadcast chan []byte

	// Register requests from the clients
	register chan *Client

	// Unregister requests from clients
	unregister chan *Client

	// Topic-based broadcasting
	topicBroadcast chan TopicMessage

	mu sync.RWMutex
}

// Message represents a WebSocket message
type Message struct {
	Type      string      `json:"type"`
	Topic     string      `json:"topic,omitempty"`
	Data      interface{} `json:"data"`
	Timestamp time.Time   `json:"timestamp"`
	UserID    string      `json:"user_id,omitempty"`
}

// TopicMessage represents a message for specific topic
type TopicMessage struct {
	Topic   string
	Message Message
}

// Connection upgrader
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// Allow connections from any origin in development
		// In production, implement proper origin checking
		return true
	},
}

// NewHub creates a new Hub
func NewHub() *Hub {
	return &Hub{
		clients:        make(map[string]*Client),
		broadcast:      make(chan []byte),
		register:       make(chan *Client),
		unregister:     make(chan *Client),
		topicBroadcast: make(chan TopicMessage),
	}
}

// Run starts the hub
func (h *Hub) Run() {
	log.Println("WebSocket Hub started")
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client.ID] = client
			h.mu.Unlock()
			log.Printf("Client %s registered (User: %s, Role: %s)", client.ID, client.UserID, client.UserRole)
			
			// Send welcome message
			welcome := Message{
				Type:      "connected",
				Data:      map[string]string{"status": "connected", "client_id": client.ID},
				Timestamp: time.Now(),
			}
			client.SendMessage(welcome)

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client.ID]; ok {
				delete(h.clients, client.ID)
				close(client.Send)
				log.Printf("Client %s unregistered", client.ID)
			}
			h.mu.Unlock()

		case message := <-h.broadcast:
			h.mu.RLock()
			for clientID, client := range h.clients {
				select {
				case client.Send <- message:
				default:
					delete(h.clients, clientID)
					close(client.Send)
				}
			}
			h.mu.RUnlock()

		case topicMsg := <-h.topicBroadcast:
			h.BroadcastToTopic(topicMsg.Topic, topicMsg.Message)
		}
	}
}

// RegisterClient registers a new client
func (h *Hub) RegisterClient(client *Client) {
	h.register <- client
}

// UnregisterClient unregisters a client
func (h *Hub) UnregisterClient(client *Client) {
	h.unregister <- client
}

// BroadcastMessage broadcasts a message to all clients
func (h *Hub) BroadcastMessage(message Message) {
	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling broadcast message: %v", err)
		return
	}
	h.broadcast <- data
}

// BroadcastToTopic broadcasts a message to clients subscribed to a specific topic
func (h *Hub) BroadcastToTopic(topic string, message Message) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling topic message: %v", err)
		return
	}

	for clientID, client := range h.clients {
		client.mu.RLock()
		subscribed := client.Topics[topic]
		client.mu.RUnlock()

		if subscribed {
			select {
			case client.Send <- data:
			default:
				// Client's send channel is full, remove client
				delete(h.clients, clientID)
				close(client.Send)
			}
		}
	}
}

// BroadcastToRole broadcasts a message to clients with specific role
func (h *Hub) BroadcastToRole(role string, message Message) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling role message: %v", err)
		return
	}

	for clientID, client := range h.clients {
		if client.UserRole == role {
			select {
			case client.Send <- data:
			default:
				delete(h.clients, clientID)
				close(client.Send)
			}
		}
	}
}

// BroadcastToUser broadcasts a message to a specific user
func (h *Hub) BroadcastToUser(userID string, message Message) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling user message: %v", err)
		return
	}

	for clientID, client := range h.clients {
		if client.UserID == userID {
			select {
			case client.Send <- data:
			default:
				delete(h.clients, clientID)
				close(client.Send)
			}
		}
	}
}

// GetOnlineUsers returns list of online users
func (h *Hub) GetOnlineUsers() []map[string]interface{} {
	h.mu.RLock()
	defer h.mu.RUnlock()

	users := make(map[string]map[string]interface{})
	
	for _, client := range h.clients {
		if client.UserID != "" {
			users[client.UserID] = map[string]interface{}{
				"user_id":   client.UserID,
				"role":      client.UserRole,
				"last_seen": client.LastSeen,
			}
		}
	}

	result := make([]map[string]interface{}, 0, len(users))
	for _, user := range users {
		result = append(result, user)
	}

	return result
}

// GetClientCount returns total number of connected clients
func (h *Hub) GetClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// SendMessage sends a message to client
func (c *Client) SendMessage(message Message) {
	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling message: %v", err)
		return
	}

	select {
	case c.Send <- data:
	default:
		log.Printf("Client %s send channel full", c.ID)
	}
}

// SubscribeToTopic subscribes client to a topic
func (c *Client) SubscribeToTopic(topic string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	if c.Topics == nil {
		c.Topics = make(map[string]bool)
	}
	c.Topics[topic] = true
	log.Printf("Client %s subscribed to topic: %s", c.ID, topic)
}

// UnsubscribeFromTopic unsubscribes client from a topic
func (c *Client) UnsubscribeFromTopic(topic string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	if c.Topics != nil {
		delete(c.Topics, topic)
		log.Printf("Client %s unsubscribed from topic: %s", c.ID, topic)
	}
}

// UpdateLastSeen updates the last seen timestamp
func (c *Client) UpdateLastSeen() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.LastSeen = time.Now()
}