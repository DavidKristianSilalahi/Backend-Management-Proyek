package models

import (
	"time"

	"github.com/google/uuid"
)

// NotificationType represents the type of notification
type NotificationType string

const (
	NotificationRFCCreated      NotificationType = "RFC_CREATED"
	NotificationRFCSubmitted    NotificationType = "RFC_SUBMITTED"
	NotificationRFCUpdated      NotificationType = "RFC_UPDATED"
	NotificationRFCApproved     NotificationType = "RFC_APPROVED"
	NotificationRFCRejected     NotificationType = "RFC_REJECTED"
	NotificationTaskAssigned    NotificationType = "TASK_ASSIGNED"
	NotificationTaskCompleted   NotificationType = "TASK_COMPLETED"
	NotificationUATScheduled    NotificationType = "UAT_SCHEDULED"
	NotificationUATCompleted    NotificationType = "UAT_COMPLETED"
	NotificationSystemAlert     NotificationType = "SYSTEM_ALERT"
	NotificationSystemMaintenance NotificationType = "SYSTEM_MAINTENANCE"
	NotificationGeneral        NotificationType = "GENERAL"
)

// NotificationPriority represents the priority of notification
type NotificationPriority string

const (
	PriorityLow    NotificationPriority = "LOW"
	PriorityNormal NotificationPriority = "NORMAL"
	PriorityHigh   NotificationPriority = "HIGH"
	PriorityUrgent NotificationPriority = "URGENT"
)

// DeliveryMethod represents how notification should be delivered
type DeliveryMethod string

const (
	DeliveryInApp DeliveryMethod = "IN_APP"
	DeliveryEmail DeliveryMethod = "EMAIL"
	DeliveryBoth  DeliveryMethod = "BOTH"
	DeliveryNone  DeliveryMethod = "NONE"
)

// Notification represents a system notification
type Notification struct {
	ID           uuid.UUID            `json:"id" db:"id"`
	RecipientID  uuid.UUID            `json:"recipient_id" db:"recipient_id"`
	SenderID     *uuid.UUID           `json:"sender_id,omitempty" db:"sender_id"`
	Title        string               `json:"title" db:"title"`
	Message      string               `json:"message" db:"message"`
	Type         NotificationType     `json:"type" db:"type"`
	Priority     NotificationPriority `json:"priority" db:"priority"`
	EntityType   *string              `json:"entity_type,omitempty" db:"entity_type"`
	EntityID     *string              `json:"entity_id,omitempty" db:"entity_id"`
	Data         map[string]interface{} `json:"data,omitempty" db:"data"`
	IsRead       bool                 `json:"is_read" db:"is_read"`
	ReadAt       *time.Time           `json:"read_at,omitempty" db:"read_at"`
	ActionURL    *string              `json:"action_url,omitempty" db:"action_url"`
	ExpiresAt    *time.Time           `json:"expires_at,omitempty" db:"expires_at"`
	CreatedAt    time.Time            `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time            `json:"updated_at" db:"updated_at"`

	// Joined fields
	SenderName    *string `json:"sender_name,omitempty" db:"sender_name"`
	RecipientName string  `json:"recipient_name,omitempty" db:"recipient_name"`
}

// NotificationPreference represents user notification preferences
type NotificationPreference struct {
	ID               uuid.UUID          `json:"id" db:"id"`
	UserID           uuid.UUID          `json:"user_id" db:"user_id"`
	NotificationType NotificationType   `json:"notification_type" db:"notification_type"`
	DeliveryMethod   DeliveryMethod     `json:"delivery_method" db:"delivery_method"`
	IsEnabled        bool               `json:"is_enabled" db:"is_enabled"`
	CreatedAt        time.Time          `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at" db:"updated_at"`
}

// ActivityLog represents an activity log entry
type ActivityLog struct {
	ID          uuid.UUID              `json:"id" db:"id"`
	UserID      *uuid.UUID             `json:"user_id,omitempty" db:"user_id"`
	EntityType  string                 `json:"entity_type" db:"entity_type"`
	EntityID    string                 `json:"entity_id" db:"entity_id"`
	Action      string                 `json:"action" db:"action"`
	Description string                 `json:"description" db:"description"`
	OldValues   map[string]interface{} `json:"old_values,omitempty" db:"old_values"`
	NewValues   map[string]interface{} `json:"new_values,omitempty" db:"new_values"`
	Metadata    map[string]interface{} `json:"metadata,omitempty" db:"metadata"`
	IPAddress   *string                `json:"ip_address,omitempty" db:"ip_address"`
	UserAgent   *string                `json:"user_agent,omitempty" db:"user_agent"`
	CreatedAt   time.Time              `json:"created_at" db:"created_at"`

	// Joined fields
	UserName *string `json:"user_name,omitempty" db:"user_name"`
}

// CreateNotificationRequest represents a request to create a notification
type CreateNotificationRequest struct {
	RecipientID  uuid.UUID                `json:"recipient_id" binding:"required"`
	Title        string                   `json:"title" binding:"required"`
	Message      string                   `json:"message" binding:"required"`
	Type         NotificationType         `json:"type" binding:"required"`
	Priority     NotificationPriority     `json:"priority,omitempty"`
	EntityType   *string                  `json:"entity_type,omitempty"`
	EntityID     *string                  `json:"entity_id,omitempty"`
	Data         map[string]interface{}   `json:"data,omitempty"`
	ActionURL    *string                  `json:"action_url,omitempty"`
	ExpiresAt    *time.Time               `json:"expires_at,omitempty"`
}

// BulkNotificationRequest represents a request to create notifications for multiple recipients
type BulkNotificationRequest struct {
	RecipientIDs []uuid.UUID              `json:"recipient_ids" binding:"required"`
	Title        string                   `json:"title" binding:"required"`
	Message      string                   `json:"message" binding:"required"`
	Type         NotificationType         `json:"type" binding:"required"`
	Priority     NotificationPriority     `json:"priority,omitempty"`
	EntityType   *string                  `json:"entity_type,omitempty"`
	EntityID     *string                  `json:"entity_id,omitempty"`
	Data         map[string]interface{}   `json:"data,omitempty"`
	ActionURL    *string                  `json:"action_url,omitempty"`
	ExpiresAt    *time.Time               `json:"expires_at,omitempty"`
}

// NotificationStats represents notification statistics
type NotificationStats struct {
	Total       int `json:"total"`
	Unread      int `json:"unread"`
	ByType      map[NotificationType]int     `json:"by_type"`
	ByPriority  map[NotificationPriority]int `json:"by_priority"`
	RecentCount int `json:"recent_count"` // Count in last 24 hours
}

// NotificationListResponse represents paginated notification list
type NotificationListResponse struct {
	Notifications []Notification      `json:"notifications"`
	Total         int                 `json:"total"`
	Page          int                 `json:"page"`
	Limit         int                 `json:"limit"`
	Stats         NotificationStats   `json:"stats"`
}

// MarkNotificationsReadRequest represents request to mark notifications as read
type MarkNotificationsReadRequest struct {
	NotificationIDs []uuid.UUID `json:"notification_ids,omitempty"`
	MarkAll         bool        `json:"mark_all,omitempty"`
}