package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

const (
	// Time allowed to write a message to the peer
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer
	pongWait = 60 * time.Second

	// Send pings to peer with this period. Must be less than pongWait
	pingPeriod = (pongWait * 9) / 10

	// Maximum message size allowed from peer
	maxMessageSize = 512
)

// WebSocketHandler handles WebSocket connections
type WebSocketHandler struct {
	hub *Hub
}

// NewWebSocketHandler creates a new WebSocket handler
func NewWebSocketHandler(hub *Hub) *WebSocketHandler {
	return &WebSocketHandler{
		hub: hub,
	}
}

// HandleWebSocket handles WebSocket upgrade and client management
func (wh *WebSocketHandler) HandleWebSocket(c *gin.Context) {
	// Extract user info from JWT token (assuming middleware sets it)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	userRole, exists := c.Get("user_role") 
	if !exists {
		userRole = "user" // default role
	}

	// Upgrade HTTP connection to WebSocket
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}

	// Create new client
	client := &Client{
		ID:       uuid.New().String(),
		Conn:     conn,
		Send:     make(chan []byte, 256),
		UserID:   userID.(string),
		UserRole: userRole.(string),
		Topics:   make(map[string]bool),
		LastSeen: time.Now(),
	}

	// Register client with hub
	wh.hub.RegisterClient(client)

	// Start goroutines for handling client
	go wh.writePump(client)
	go wh.readPump(client)
}

// readPump pumps messages from the websocket connection to the hub
func (wh *WebSocketHandler) readPump(client *Client) {
	defer func() {
		wh.hub.UnregisterClient(client)
		client.Conn.Close()
	}()

	client.Conn.SetReadLimit(maxMessageSize)
	client.Conn.SetReadDeadline(time.Now().Add(pongWait))
	client.Conn.SetPongHandler(func(string) error {
		client.Conn.SetReadDeadline(time.Now().Add(pongWait))
		client.UpdateLastSeen()
		return nil
	})

	for {
		_, messageBytes, err := client.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		// Update last seen timestamp
		client.UpdateLastSeen()

		// Parse incoming message
		var incomingMsg map[string]interface{}
		if err := json.Unmarshal(messageBytes, &incomingMsg); err != nil {
			log.Printf("Error parsing message: %v", err)
			continue
		}

		// Handle different message types
		wh.handleClientMessage(client, incomingMsg)
	}
}

// writePump pumps messages from the hub to the websocket connection
func (wh *WebSocketHandler) writePump(client *Client) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		client.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-client.Send:
			client.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// The hub closed the channel
				client.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := client.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Add queued messages to current message
			n := len(client.Send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-client.Send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			client.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := client.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// handleClientMessage handles incoming messages from clients
func (wh *WebSocketHandler) handleClientMessage(client *Client, message map[string]interface{}) {
	msgType, ok := message["type"].(string)
	if !ok {
		log.Printf("Invalid message type from client %s", client.ID)
		return
	}

	switch msgType {
	case "subscribe":
		topic, ok := message["topic"].(string)
		if ok {
			client.SubscribeToTopic(topic)
			
			// Send subscription confirmation
			response := Message{
				Type:      "subscribed",
				Topic:     topic,
				Data:      map[string]string{"topic": topic, "status": "subscribed"},
				Timestamp: time.Now(),
			}
			client.SendMessage(response)
		}

	case "unsubscribe":
		topic, ok := message["topic"].(string)
		if ok {
			client.UnsubscribeFromTopic(topic)
			
			// Send unsubscription confirmation
			response := Message{
				Type:      "unsubscribed",
				Topic:     topic,
				Data:      map[string]string{"topic": topic, "status": "unsubscribed"},
				Timestamp: time.Now(),
			}
			client.SendMessage(response)
		}

	case "ping":
		// Respond with pong
		response := Message{
			Type:      "pong",
			Data:      map[string]string{"status": "alive"},
			Timestamp: time.Now(),
		}
		client.SendMessage(response)

	case "get_online_users":
		// Send list of online users
		users := wh.hub.GetOnlineUsers()
		response := Message{
			Type:      "online_users",
			Data:      users,
			Timestamp: time.Now(),
		}
		client.SendMessage(response)

	default:
		log.Printf("Unknown message type '%s' from client %s", msgType, client.ID)
	}
}

// BroadcastDashboardUpdate broadcasts dashboard statistics update
func (wh *WebSocketHandler) BroadcastDashboardUpdate(stats interface{}) {
	message := Message{
		Type:      "dashboard_update",
		Topic:     "dashboard",
		Data:      stats,
		Timestamp: time.Now(),
	}
	wh.hub.BroadcastToTopic("dashboard", message)
}

// BroadcastRFCUpdate broadcasts RFC status update
func (wh *WebSocketHandler) BroadcastRFCUpdate(rfcData interface{}) {
	message := Message{
		Type:      "rfc_update",
		Topic:     "rfc", 
		Data:      rfcData,
		Timestamp: time.Now(),
	}
	wh.hub.BroadcastToTopic("rfc", message)
}

// BroadcastTaskUpdate broadcasts task update
func (wh *WebSocketHandler) BroadcastTaskUpdate(taskData interface{}) {
	message := Message{
		Type:      "task_update",
		Topic:     "tasks",
		Data:      taskData,
		Timestamp: time.Now(),
	}
	wh.hub.BroadcastToTopic("tasks", message)
}

// BroadcastUATUpdate broadcasts UAT session update  
func (wh *WebSocketHandler) BroadcastUATUpdate(uatData interface{}) {
	message := Message{
		Type:      "uat_update",
		Topic:     "uat",
		Data:      uatData,
		Timestamp: time.Now(),
	}
	wh.hub.BroadcastToTopic("uat", message)
}

// BroadcastNotification broadcasts notification to specific user or role
func (wh *WebSocketHandler) BroadcastNotification(userID, role string, notification interface{}) {
	message := Message{
		Type:      "notification",
		Data:      notification,
		Timestamp: time.Now(),
		UserID:    userID,
	}

	if userID != "" {
		wh.hub.BroadcastToUser(userID, message)
	} else if role != "" {
		wh.hub.BroadcastToRole(role, message)
	}
}

// BroadcastActivity broadcasts activity update
func (wh *WebSocketHandler) BroadcastActivity(activity interface{}) {
	message := Message{
		Type:      "activity",
		Topic:     "activity_feed",
		Data:      activity,
		Timestamp: time.Now(),
	}
	wh.hub.BroadcastToTopic("activity_feed", message)
}