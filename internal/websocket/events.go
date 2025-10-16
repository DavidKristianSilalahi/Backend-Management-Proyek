package websocket

import (
	"log"
	"sync"
	"time"
)

// EventType represents different types of events
type EventType string

const (
	EventRFCCreated    EventType = "rfc_created"
	EventRFCUpdated    EventType = "rfc_updated" 
	EventRFCApproved   EventType = "rfc_approved"
	EventRFCRejected   EventType = "rfc_rejected"
	EventTaskCreated   EventType = "task_created"
	EventTaskUpdated   EventType = "task_updated"
	EventTaskCompleted EventType = "task_completed"
	EventUATCreated    EventType = "uat_created"
	EventUATUpdated    EventType = "uat_updated"
	EventUATCompleted  EventType = "uat_completed"
	EventUserLogin     EventType = "user_login"
	EventUserLogout    EventType = "user_logout"
)

// Event represents a system event
type Event struct {
	ID        string                 `json:"id"`
	Type      EventType              `json:"type"`
	Data      map[string]interface{} `json:"data"`
	UserID    string                 `json:"user_id"`
	UserRole  string                 `json:"user_role"`
	Timestamp time.Time              `json:"timestamp"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// EventHandler is a function that handles events
type EventHandler func(event Event)

// EventPublisher manages event publishing and subscription
type EventPublisher struct {
	handlers map[EventType][]EventHandler
	mu       sync.RWMutex
	wsHub    *Hub
}

// NewEventPublisher creates a new event publisher
func NewEventPublisher(hub *Hub) *EventPublisher {
	return &EventPublisher{
		handlers: make(map[EventType][]EventHandler),
		wsHub:    hub,
	}
}

// Subscribe adds an event handler for a specific event type
func (ep *EventPublisher) Subscribe(eventType EventType, handler EventHandler) {
	ep.mu.Lock()
	defer ep.mu.Unlock()
	
	ep.handlers[eventType] = append(ep.handlers[eventType], handler)
	log.Printf("Subscribed handler for event type: %s", eventType)
}

// Publish publishes an event to all subscribers
func (ep *EventPublisher) Publish(event Event) {
	ep.mu.RLock()
	handlers := ep.handlers[event.Type]
	ep.mu.RUnlock()

	// Log the event
	log.Printf("Publishing event: %s by user %s", event.Type, event.UserID)

	// Execute handlers
	for _, handler := range handlers {
		go handler(event) // Execute handlers concurrently
	}

	// Broadcast to WebSocket clients
	ep.broadcastEvent(event)
}

// broadcastEvent broadcasts event to appropriate WebSocket clients
func (ep *EventPublisher) broadcastEvent(event Event) {
	message := Message{
		Type:      "system_event",
		Data:      event,
		Timestamp: time.Now(),
		UserID:    event.UserID,
	}

	// Broadcast based on event type
	switch event.Type {
	case EventRFCCreated, EventRFCUpdated, EventRFCApproved, EventRFCRejected:
		ep.wsHub.BroadcastToTopic("rfc", message)
		// Also notify admins and QA
		ep.wsHub.BroadcastToRole("admin", message)
		ep.wsHub.BroadcastToRole("QA", message)

	case EventTaskCreated, EventTaskUpdated, EventTaskCompleted:
		ep.wsHub.BroadcastToTopic("tasks", message)
		// Notify task assignee if available
		if assigneeID, ok := event.Data["assignee_id"].(string); ok {
			ep.wsHub.BroadcastToUser(assigneeID, message)
		}

	case EventUATCreated, EventUATUpdated, EventUATCompleted:
		ep.wsHub.BroadcastToTopic("uat", message)
		ep.wsHub.BroadcastToRole("QA", message)

	case EventUserLogin, EventUserLogout:
		ep.wsHub.BroadcastToTopic("user_presence", message)

	default:
		// Broadcast to all clients for unknown events
		ep.wsHub.BroadcastMessage(message)
	}
}

// PublishRFCEvent publishes RFC-related events
func (ep *EventPublisher) PublishRFCEvent(eventType EventType, rfcID, userID, userRole string, data map[string]interface{}) {
	event := Event{
		ID:        generateEventID(),
		Type:      eventType,
		Data:      data,
		UserID:    userID,
		UserRole:  userRole,
		Timestamp: time.Now(),
		Metadata: map[string]interface{}{
			"rfc_id": rfcID,
		},
	}
	ep.Publish(event)
}

// PublishTaskEvent publishes task-related events
func (ep *EventPublisher) PublishTaskEvent(eventType EventType, taskID, userID, userRole string, data map[string]interface{}) {
	event := Event{
		ID:        generateEventID(),
		Type:      eventType,
		Data:      data,
		UserID:    userID,
		UserRole:  userRole,
		Timestamp: time.Now(),
		Metadata: map[string]interface{}{
			"task_id": taskID,
		},
	}
	ep.Publish(event)
}

// PublishUATEvent publishes UAT-related events
func (ep *EventPublisher) PublishUATEvent(eventType EventType, sessionID, userID, userRole string, data map[string]interface{}) {
	event := Event{
		ID:        generateEventID(),
		Type:      eventType,
		Data:      data,
		UserID:    userID,
		UserRole:  userRole,
		Timestamp: time.Now(),
		Metadata: map[string]interface{}{
			"uat_session_id": sessionID,
		},
	}
	ep.Publish(event)
}

// PublishUserEvent publishes user-related events
func (ep *EventPublisher) PublishUserEvent(eventType EventType, userID, userRole string, data map[string]interface{}) {
	event := Event{
		ID:        generateEventID(),
		Type:      eventType,
		Data:      data,
		UserID:    userID,
		UserRole:  userRole,
		Timestamp: time.Now(),
	}
	ep.Publish(event)
}

// SetupDefaultHandlers sets up default event handlers
func (ep *EventPublisher) SetupDefaultHandlers() {
	// RFC Event Handlers
	ep.Subscribe(EventRFCCreated, func(event Event) {
		log.Printf("RFC Created: %v", event.Data)
		// Here you could add additional logic like sending emails
	})

	ep.Subscribe(EventRFCApproved, func(event Event) {
		log.Printf("RFC Approved: %v", event.Data)
		// Trigger task creation, send notifications, etc.
	})

	// Task Event Handlers
	ep.Subscribe(EventTaskCompleted, func(event Event) {
		log.Printf("Task Completed: %v", event.Data)
		// Update project progress, notify stakeholders
	})

	// UAT Event Handlers
	ep.Subscribe(EventUATCompleted, func(event Event) {
		log.Printf("UAT Session Completed: %v", event.Data)
		// Generate reports, notify managers
	})

	// User Event Handlers
	ep.Subscribe(EventUserLogin, func(event Event) {
		log.Printf("User Login: %s (%s)", event.UserID, event.UserRole)
		// Track user activity, update presence
	})

	ep.Subscribe(EventUserLogout, func(event Event) {
		log.Printf("User Logout: %s", event.UserID)
		// Update user presence
	})
}

// generateEventID generates a unique event ID
func generateEventID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(6)
}

// randomString generates a random string of specified length
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(b)
}

// GetEventHistory returns recent events (this could be stored in database)
func (ep *EventPublisher) GetEventHistory(eventType EventType, limit int) []Event {
	// This is a placeholder - in production, you'd fetch from database
	// For now, return empty slice
	return []Event{}
}