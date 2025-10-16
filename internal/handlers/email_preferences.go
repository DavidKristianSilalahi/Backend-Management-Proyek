package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"rfc-uat-management/internal/email"
	"rfc-uat-management/internal/middleware"
)

// EmailPreferenceHandler handles email preference operations
type EmailPreferenceHandler struct {
	emailService *email.NotificationEmailService
}

// NewEmailPreferenceHandler creates a new email preference handler
func NewEmailPreferenceHandler(emailService *email.NotificationEmailService) *EmailPreferenceHandler {
	return &EmailPreferenceHandler{
		emailService: emailService,
	}
}

// GetEmailPreferences gets user's email preferences
func (h *EmailPreferenceHandler) GetEmailPreferences(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		// For testing without auth - use default admin user
		var err error
		userID, err = uuid.Parse("fcd6b00f-9da5-4976-8b7e-d043d40e8bc8") // admin user
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
	}

	preferences, err := h.emailService.GetEmailPreferences(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get email preferences",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": preferences,
	})
}

// UpdateEmailPreferences updates user's email preferences
func (h *EmailPreferenceHandler) UpdateEmailPreferences(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		// For testing without auth - use default admin user
		var err error
		userID, err = uuid.Parse("fcd6b00f-9da5-4976-8b7e-d043d40e8bc8")
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
	}

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
			"details": err.Error(),
		})
		return
	}

	// Convert notification_types object to array of enabled types
	var emailTypes []string
	if notifTypes, ok := req["notification_types"].(map[string]interface{}); ok {
		for typeName, enabled := range notifTypes {
			if enabledBool, ok := enabled.(bool); ok && enabledBool {
				emailTypes = append(emailTypes, typeName)
			}
		}
	} else if types, ok := req["email_types"].([]interface{}); ok {
		for _, t := range types {
			if typeStr, ok := t.(string); ok {
				emailTypes = append(emailTypes, typeStr)
			}
		}
	}

	// Get frequency
	frequency := "IMMEDIATE"
	if freq, ok := req["frequency"].(string); ok {
		frequency = freq
	} else if freq, ok := req["email_frequency"].(string); ok {
		frequency = freq
	}

	// Get is_enabled (default true)
	isEnabled := true
	if enabled, ok := req["is_enabled"].(bool); ok {
		isEnabled = enabled
	} else if enabled, ok := req["enable_email_notifications"].(bool); ok {
		isEnabled = enabled
	}

	preferences := &email.EmailPreference{
		UserID:                   userID,
		EnableEmailNotifications: isEnabled,
		EmailTypes:               emailTypes,
		EmailFrequency:           frequency,
		Settings:                 make(map[string]interface{}),
	}

	// Add format to settings if provided
	if format, ok := req["format"].(string); ok {
		preferences.Settings["format"] = format
	}

	if err := h.emailService.UpdateEmailPreferences(preferences); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update email preferences",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Email preferences updated successfully",
		"data":    preferences,
	})
}

// GetAvailableNotificationTypes returns all available notification types
func (h *EmailPreferenceHandler) GetAvailableNotificationTypes(c *gin.Context) {
	notificationTypes := []NotificationType{
		{
			Type:        "RFC_CREATED",
			Name:        "RFC Created",
			Description: "New RFC requests are created",
			Category:    "RFC",
		},
		{
			Type:        "RFC_APPROVED",
			Name:        "RFC Approved",
			Description: "RFC requests are approved",
			Category:    "RFC",
		},
		{
			Type:        "RFC_REJECTED",
			Name:        "RFC Rejected",
			Description: "RFC requests are rejected",
			Category:    "RFC",
		},
		{
			Type:        "RFC_UPDATED",
			Name:        "RFC Updated",
			Description: "RFC requests are updated",
			Category:    "RFC",
		},
		{
			Type:        "TASK_ASSIGNED",
			Name:        "Task Assigned",
			Description: "New tasks are assigned to you",
			Category:    "Task",
		},
		{
			Type:        "TASK_COMPLETED",
			Name:        "Task Completed",
			Description: "Tasks are marked as completed",
			Category:    "Task",
		},
		{
			Type:        "TASK_OVERDUE",
			Name:        "Task Overdue",
			Description: "Tasks become overdue",
			Category:    "Task",
		},
		{
			Type:        "TASK_UPDATED",
			Name:        "Task Updated",
			Description: "Task details are updated",
			Category:    "Task",
		},
		{
			Type:        "UAT_SCHEDULED",
			Name:        "UAT Scheduled",
			Description: "UAT sessions are scheduled",
			Category:    "UAT",
		},
		{
			Type:        "UAT_STARTED",
			Name:        "UAT Started",
			Description: "UAT sessions have started",
			Category:    "UAT",
		},
		{
			Type:        "UAT_COMPLETED",
			Name:        "UAT Completed",
			Description: "UAT sessions are completed",
			Category:    "UAT",
		},
		{
			Type:        "UAT_UPDATED",
			Name:        "UAT Updated",
			Description: "UAT session details are updated",
			Category:    "UAT",
		},
		{
			Type:        "SYSTEM_MAINTENANCE",
			Name:        "System Maintenance",
			Description: "System maintenance notifications",
			Category:    "System",
		},
		{
			Type:        "ANNOUNCEMENT",
			Name:        "Announcements",
			Description: "General system announcements",
			Category:    "System",
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"data": notificationTypes,
	})
}

// TestEmailDelivery sends a test email to verify email configuration
func (h *EmailPreferenceHandler) TestEmailDelivery(c *gin.Context) {
	_, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req TestEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
		return
	}

	if req.Email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email address is required"})
		return
	}

	if err := h.emailService.TestEmailDelivery(req.Email); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to send test email",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Test email sent successfully",
	})
}

// GetEmailStatistics gets email delivery statistics for admin
func (h *EmailPreferenceHandler) GetEmailStatistics(c *gin.Context) {
	// Check if user is admin
	userRoles, exists := middleware.GetUserRoles(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	
	isAdmin := false
	for _, role := range userRoles {
		if role == "admin" {
			isAdmin = true
			break
		}
	}
	
	if !isAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	// This would typically query email statistics from database
	// For now, return mock data structure
	stats := EmailStatistics{
		TotalEmailsSent:     1250,
		EmailsSentToday:     45,
		EmailsSentThisWeek:  320,
		EmailsSentThisMonth: 1200,
		DeliveryRate:        98.5,
		BounceRate:          1.2,
		OpenRate:           72.3,
		FailedEmails:        15,
		ActiveSubscribers:   250,
		UnsubscribeRate:     0.3,
	}

	c.JSON(http.StatusOK, gin.H{
		"data": stats,
	})
}

// BulkUpdateEmailPreferences updates email preferences for multiple users (admin only)
func (h *EmailPreferenceHandler) BulkUpdateEmailPreferences(c *gin.Context) {
	// Check if user is admin
	userRoles, exists := middleware.GetUserRoles(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	
	isAdmin := false
	for _, role := range userRoles {
		if role == "admin" {
			isAdmin = true
			break
		}
	}
	
	if !isAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	var req BulkUpdateEmailPreferencesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
		return
	}

	var results []BulkUpdateResult
	for _, userUpdate := range req.Updates {
		preferences := &email.EmailPreference{
			UserID:               userUpdate.UserID,
			EnableEmailNotifications: userUpdate.EnableEmailNotifications,
			EmailTypes:           userUpdate.EmailTypes,
			EmailFrequency:       userUpdate.EmailFrequency,
			Settings:             userUpdate.Settings,
		}

		err := h.emailService.UpdateEmailPreferences(preferences)
		result := BulkUpdateResult{
			UserID:  userUpdate.UserID,
			Success: err == nil,
		}
		if err != nil {
			result.Error = err.Error()
		}
		results = append(results, result)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Bulk update completed",
		"results": results,
	})
}

// Request/Response structures
type UpdateEmailPreferencesRequest struct {
	EnableEmailNotifications bool                   `json:"enable_email_notifications"`
	EmailTypes           []string               `json:"email_types"`
	EmailFrequency       string                 `json:"email_frequency"` // immediate, daily, weekly
	Settings             map[string]interface{} `json:"settings,omitempty"`
}

type NotificationType struct {
	Type        string `json:"type"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`
}

type TestEmailRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type EmailStatistics struct {
	TotalEmailsSent     int     `json:"total_emails_sent"`
	EmailsSentToday     int     `json:"emails_sent_today"`
	EmailsSentThisWeek  int     `json:"emails_sent_this_week"`
	EmailsSentThisMonth int     `json:"emails_sent_this_month"`
	DeliveryRate        float64 `json:"delivery_rate"`
	BounceRate          float64 `json:"bounce_rate"`
	OpenRate           float64 `json:"open_rate"`
	FailedEmails        int     `json:"failed_emails"`
	ActiveSubscribers   int     `json:"active_subscribers"`
	UnsubscribeRate     float64 `json:"unsubscribe_rate"`
}

type BulkUpdateEmailPreferencesRequest struct {
	Updates []UserEmailPreferenceUpdate `json:"updates"`
}

type UserEmailPreferenceUpdate struct {
	UserID               uuid.UUID              `json:"user_id"`
	EnableEmailNotifications bool               `json:"enable_email_notifications"`
	EmailTypes           []string               `json:"email_types"`
	EmailFrequency       string                 `json:"email_frequency"`
	Settings             map[string]interface{} `json:"settings,omitempty"`
}

type BulkUpdateResult struct {
	UserID  uuid.UUID `json:"user_id"`
	Success bool      `json:"success"`
	Error   string    `json:"error,omitempty"`
}

// RegisterEmailPreferenceRoutes registers email preference routes
func RegisterEmailPreferenceRoutes(router *gin.RouterGroup, handler *EmailPreferenceHandler) {
	emailRoutes := router.Group("/email-preferences")
	{
		emailRoutes.GET("", handler.GetEmailPreferences)
		emailRoutes.PUT("", handler.UpdateEmailPreferences)
		emailRoutes.GET("/notification-types", handler.GetAvailableNotificationTypes)
		emailRoutes.POST("/test", handler.TestEmailDelivery)
		
		// Admin routes
		adminRoutes := emailRoutes.Group("/admin")
		{
			adminRoutes.GET("/statistics", handler.GetEmailStatistics)
			adminRoutes.PUT("/bulk-update", handler.BulkUpdateEmailPreferences)
		}
	}
}