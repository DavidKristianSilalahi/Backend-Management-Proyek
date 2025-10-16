package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"rfc-uat-management/internal/config"
	"rfc-uat-management/internal/database"
	"rfc-uat-management/internal/email"
	"rfc-uat-management/internal/middleware"
	"rfc-uat-management/internal/models"
	"rfc-uat-management/internal/websocket"
)

type NotificationHandler struct {
	db             *database.DB
	config         *config.Config
	eventPublisher *websocket.EventPublisher
	emailService   *email.NotificationEmailService
}

func NewNotificationHandler(db *database.DB, cfg *config.Config, eventPublisher *websocket.EventPublisher, emailService *email.NotificationEmailService) *NotificationHandler {
	return &NotificationHandler{
		db:             db,
		config:         cfg,
		eventPublisher: eventPublisher,
		emailService:   emailService,
	}
}

// GetNotifications returns paginated list of notifications for the authenticated user
func (h *NotificationHandler) GetNotifications(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User ID not found in token",
		})
		return
	}

	// Parse query parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	unreadOnly, _ := strconv.ParseBool(c.DefaultQuery("unread_only", "false"))
	notificationType := c.Query("type")

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	// Build query conditions
	conditions := []string{"recipient_id = $1"}
	args := []interface{}{userID}
	argIndex := 2

	if unreadOnly {
		conditions = append(conditions, fmt.Sprintf("is_read = FALSE"))
	}

	if notificationType != "" {
		conditions = append(conditions, fmt.Sprintf("type = $%d", argIndex))
		args = append(args, notificationType)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + fmt.Sprintf("%s", conditions[0])
		for i := 1; i < len(conditions); i++ {
			whereClause += " AND " + conditions[i]
		}
	}

	// Get notifications
	query := fmt.Sprintf(`
		SELECT 
			n.id, n.recipient_id, n.sender_id, n.title, n.message, n.type, n.priority,
			n.entity_type, n.entity_id, n.data, n.is_read, n.read_at,
			n.action_url, n.expires_at, n.created_at, n.updated_at,
			s.full_name as sender_name
		FROM notifications n
		LEFT JOIN users s ON n.sender_id = s.id
		%s
		ORDER BY 
			CASE 
				WHEN n.priority = 'URGENT' THEN 1
				WHEN n.priority = 'HIGH' THEN 2
				WHEN n.priority = 'NORMAL' THEN 3
				WHEN n.priority = 'LOW' THEN 4
			END,
			n.created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, limit, offset)

	rows, err := h.db.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to get notifications",
			"error":   err.Error(),
		})
		return
	}
	defer rows.Close()

	var notifications []models.Notification
	for rows.Next() {
		var n models.Notification
		var dataBytes []byte

		err := rows.Scan(
			&n.ID, &n.RecipientID, &n.SenderID, &n.Title, &n.Message, &n.Type, &n.Priority,
			&n.EntityType, &n.EntityID, &dataBytes, &n.IsRead, &n.ReadAt,
			&n.ActionURL, &n.ExpiresAt, &n.CreatedAt, &n.UpdatedAt, &n.SenderName,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to scan notification",
				"error":   err.Error(),
			})
			return
		}

		// Parse JSON data
		if dataBytes != nil {
			if err := json.Unmarshal(dataBytes, &n.Data); err != nil {
				// Log error but continue
				n.Data = nil
			}
		}

		notifications = append(notifications, n)
	}

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM notifications %s", whereClause)
	var total int
	err = h.db.QueryRow(countQuery, args[:len(args)-2]...).Scan(&total)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to get notification count",
			"error":   err.Error(),
		})
		return
	}

	// Get notification stats
	stats, err := h.getNotificationStats(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to get notification stats",
			"error":   err.Error(),
		})
		return
	}

	response := models.NotificationListResponse{
		Notifications: notifications,
		Total:         total,
		Page:          page,
		Limit:         limit,
		Stats:         *stats,
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    response,
	})
}

// CreateNotification creates a new notification
func (h *NotificationHandler) CreateNotification(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User ID not found in token",
		})
		return
	}

	var req models.CreateNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request format",
			"error":   err.Error(),
		})
		return
	}

	// Log the request for debugging
	fmt.Printf("Notification request: Type=%s, Priority=%s, Title=%s\n", req.Type, req.Priority, req.Title)

	// Set default priority if not specified
	if req.Priority == "" {
		req.Priority = models.PriorityNormal
	}

	// Validate notification type
	validTypes := []models.NotificationType{
		models.NotificationRFCCreated, models.NotificationRFCSubmitted, models.NotificationRFCUpdated,
		models.NotificationRFCApproved, models.NotificationRFCRejected,
		models.NotificationTaskAssigned, models.NotificationTaskCompleted,
		models.NotificationUATScheduled, models.NotificationUATCompleted,
		models.NotificationSystemAlert, models.NotificationSystemMaintenance, models.NotificationGeneral,
	}
	
	isValidType := false
	for _, validType := range validTypes {
		if req.Type == validType {
			isValidType = true
			break
		}
	}
	
	if !isValidType {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid notification type",
			"error":   fmt.Sprintf("Type must be one of: %v", validTypes),
		})
		return
	}

	// Validate recipient exists
	var recipientExists bool
	checkQuery := "SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)"
	err := h.db.QueryRow(checkQuery, req.RecipientID).Scan(&recipientExists)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to validate recipient",
			"error":   err.Error(),
		})
		return
	}
	
	if !recipientExists {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid recipient_id",
			"error":   "The specified recipient_id does not exist in the system",
		})
		return
	}

	// Create notification
	notification, err := h.createNotificationRecord(userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to create notification",
			"error":   err.Error(),
		})
		return
	}

	// Broadcast notification via WebSocket
	h.broadcastNotificationToUser(notification)

	// Send email notification if service is available
	if h.emailService != nil {
		go func() {
			if err := h.emailService.ProcessNotificationEmail(notification); err != nil {
				// Log error but don't fail the request
				fmt.Printf("Failed to send email notification: %v\n", err)
			}
		}()
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Notification created successfully",
		"data":    notification,
	})
}

// BulkCreateNotifications creates notifications for multiple recipients
func (h *NotificationHandler) BulkCreateNotifications(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User ID not found in token",
		})
		return
	}

	var req models.BulkNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request format",
			"error":   err.Error(),
		})
		return
	}

	// Set default priority if not specified
	if req.Priority == "" {
		req.Priority = models.PriorityNormal
	}

	var createdNotifications []models.Notification
	var errors []string

	// Create notification for each recipient
	for _, recipientID := range req.RecipientIDs {
		singleReq := models.CreateNotificationRequest{
			RecipientID: recipientID,
			Title:       req.Title,
			Message:     req.Message,
			Type:        req.Type,
			Priority:    req.Priority,
			EntityType:  req.EntityType,
			EntityID:    req.EntityID,
			Data:        req.Data,
			ActionURL:   req.ActionURL,
			ExpiresAt:   req.ExpiresAt,
		}

		notification, err := h.createNotificationRecord(userID, &singleReq)
		if err != nil {
			errors = append(errors, fmt.Sprintf("Failed to create notification for user %s: %v", recipientID, err))
			continue
		}

		createdNotifications = append(createdNotifications, *notification)
		
		// Broadcast notification via WebSocket
		h.broadcastNotificationToUser(notification)
	}

	// Send bulk email notifications if service is available
	if h.emailService != nil && len(createdNotifications) > 0 {
		go func() {
			notifications := make([]*models.Notification, len(createdNotifications))
			for i := range createdNotifications {
				notifications[i] = &createdNotifications[i]
			}
			if err := h.emailService.ProcessBulkEmailNotifications(notifications); err != nil {
				// Log error but don't fail the request
				fmt.Printf("Failed to send bulk email notifications: %v\n", err)
			}
		}()
	}

	response := gin.H{
		"success": len(errors) == 0,
		"message": fmt.Sprintf("Created %d notifications", len(createdNotifications)),
		"data": gin.H{
			"created": len(createdNotifications),
			"failed":  len(errors),
			"notifications": createdNotifications,
		},
	}

	if len(errors) > 0 {
		response["errors"] = errors
	}

	statusCode := http.StatusCreated
	if len(errors) > 0 {
		if len(createdNotifications) == 0 {
			statusCode = http.StatusInternalServerError
		} else {
			statusCode = http.StatusPartialContent
		}
	}

	c.JSON(statusCode, response)
}

// MarkNotificationsRead marks notifications as read
func (h *NotificationHandler) MarkNotificationsRead(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User ID not found in token",
		})
		return
	}

	var req models.MarkNotificationsReadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request format",
			"error":   err.Error(),
		})
		return
	}

	var query string
	var args []interface{}
	now := time.Now()

	if req.MarkAll {
		// Mark all unread notifications as read for this user
		query = `
			UPDATE notifications 
			SET is_read = TRUE, read_at = $1, updated_at = $1
			WHERE recipient_id = $2 AND is_read = FALSE
		`
		args = []interface{}{now, userID}
	} else {
		// Mark specific notifications as read
		if len(req.NotificationIDs) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "No notification IDs provided",
			})
			return
		}

		placeholders := make([]string, len(req.NotificationIDs))
		args = []interface{}{now, userID}
		for i, id := range req.NotificationIDs {
			placeholders[i] = fmt.Sprintf("$%d", i+3)
			args = append(args, id)
		}

		query = fmt.Sprintf(`
			UPDATE notifications 
			SET is_read = TRUE, read_at = $1, updated_at = $1
			WHERE recipient_id = $2 AND id IN (%s) AND is_read = FALSE
		`, strings.Join(placeholders, ", "))
	}

	result, err := h.db.Exec(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to mark notifications as read",
			"error":   err.Error(),
		})
		return
	}

	rowsAffected, _ := result.RowsAffected()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": fmt.Sprintf("Marked %d notifications as read", rowsAffected),
		"data": gin.H{
			"updated_count": rowsAffected,
		},
	})
}

// DeleteNotification deletes a notification
func (h *NotificationHandler) DeleteNotification(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User ID not found in token",
		})
		return
	}

	notificationID := c.Param("id")
	if notificationID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Notification ID is required",
		})
		return
	}

	id, err := uuid.Parse(notificationID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid notification ID format",
		})
		return
	}

	// Only allow users to delete their own notifications
	result, err := h.db.Exec(`
		DELETE FROM notifications 
		WHERE id = $1 AND recipient_id = $2
	`, id, userID)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to delete notification",
			"error":   err.Error(),
		})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Notification not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Notification deleted successfully",
	})
}

// GetNotificationStats returns notification statistics for the user
func (h *NotificationHandler) GetNotificationStats(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User ID not found in token",
		})
		return
	}

	stats, err := h.getNotificationStats(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to get notification stats",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    stats,
	})
}

// Helper methods

func (h *NotificationHandler) createNotificationRecord(senderID uuid.UUID, req *models.CreateNotificationRequest) (*models.Notification, error) {
	id := uuid.New()
	now := time.Now()

	// Serialize data to JSON string
	var dataJSON *string
	if req.Data != nil {
		dataBytes, err := json.Marshal(req.Data)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal notification data: %w", err)
		}
		dataStr := string(dataBytes)
		dataJSON = &dataStr
	}

	query := `
		INSERT INTO notifications (
			id, recipient_id, sender_id, title, message, type, priority,
			entity_type, entity_id, data, action_url, expires_at,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
		) RETURNING id, created_at
	`

	var notification models.Notification
	err := h.db.QueryRow(query,
		id, req.RecipientID, senderID, req.Title, req.Message, req.Type, req.Priority,
		req.EntityType, req.EntityID, dataJSON, req.ActionURL, req.ExpiresAt,
		now, now,
	).Scan(&notification.ID, &notification.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to insert notification: %w", err)
	}

	// Set the rest of the fields
	notification.RecipientID = req.RecipientID
	notification.SenderID = &senderID
	notification.Title = req.Title
	notification.Message = req.Message
	notification.Type = req.Type
	notification.Priority = req.Priority
	notification.EntityType = req.EntityType
	notification.EntityID = req.EntityID
	notification.Data = req.Data
	notification.ActionURL = req.ActionURL
	notification.ExpiresAt = req.ExpiresAt
	notification.IsRead = false
	notification.UpdatedAt = now

	return &notification, nil
}

func (h *NotificationHandler) getNotificationStats(userID uuid.UUID) (*models.NotificationStats, error) {
	stats := &models.NotificationStats{
		ByType:     make(map[models.NotificationType]int),
		ByPriority: make(map[models.NotificationPriority]int),
	}

	// Get total and unread count
	err := h.db.QueryRow(`
		SELECT 
			COUNT(*) as total,
			COALESCE(SUM(CASE WHEN is_read = FALSE THEN 1 ELSE 0 END), 0) as unread
		FROM notifications 
		WHERE recipient_id = $1
	`, userID).Scan(&stats.Total, &stats.Unread)

	if err != nil {
		return nil, err
	}

	// Get count by type
	rows, err := h.db.Query(`
		SELECT type, COUNT(*) 
		FROM notifications 
		WHERE recipient_id = $1 
		GROUP BY type
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var notifType models.NotificationType
		var count int
		if err := rows.Scan(&notifType, &count); err == nil {
			stats.ByType[notifType] = count
		}
	}

	// Get count by priority
	rows, err = h.db.Query(`
		SELECT priority, COUNT(*) 
		FROM notifications 
		WHERE recipient_id = $1 
		GROUP BY priority
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var priority models.NotificationPriority
		var count int
		if err := rows.Scan(&priority, &count); err == nil {
			stats.ByPriority[priority] = count
		}
	}

	// Get recent count (last 24 hours)
	err = h.db.QueryRow(`
		SELECT COUNT(*) 
		FROM notifications 
		WHERE recipient_id = $1 AND created_at > NOW() - INTERVAL '24 hours'
	`, userID).Scan(&stats.RecentCount)

	if err != nil {
		return nil, err
	}

	return stats, nil
}

func (h *NotificationHandler) broadcastNotificationToUser(notification *models.Notification) {
	if h.eventPublisher != nil {
		// Publish notification event for real-time delivery
		h.eventPublisher.PublishUserEvent(
			websocket.EventType("notification_created"),
			notification.RecipientID.String(),
			"",
			map[string]interface{}{
				"notification_id": notification.ID,
				"type":           notification.Type,
				"priority":       notification.Priority,
				"title":          notification.Title,
				"message":        notification.Message,
				"created_at":     notification.CreatedAt,
			},
		)
	}
}