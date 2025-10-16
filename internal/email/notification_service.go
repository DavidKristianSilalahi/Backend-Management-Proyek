package email

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"database/sql"

	"github.com/google/uuid"

	"rfc-uat-management/internal/config"
	"rfc-uat-management/internal/models"
)

// NotificationEmailService handles email notifications for the system
type NotificationEmailService struct {
	emailService *EmailService
	db           *sql.DB
	config       *config.Config
}

// EmailPreference represents user email preferences
type EmailPreference struct {
	UserID               uuid.UUID              `json:"user_id"`
	EnableEmailNotifications bool               `json:"enable_email_notifications"`
	EmailTypes           []string               `json:"email_types"` // RFC_CREATED, TASK_ASSIGNED, etc.
	EmailFrequency       string                 `json:"email_frequency"` // immediate, daily, weekly
	LastEmailSent        *time.Time             `json:"last_email_sent,omitempty"`
	Settings             map[string]interface{} `json:"settings,omitempty"`
}

// NewNotificationEmailService creates a new notification email service
func NewNotificationEmailService(cfg *config.Config, db *sql.DB) *NotificationEmailService {
	return &NotificationEmailService{
		emailService: NewEmailService(cfg),
		db:           db,
		config:       cfg,
	}
}

// ProcessNotificationEmail processes and sends email notifications
func (nes *NotificationEmailService) ProcessNotificationEmail(notification *models.Notification) error {
	if !nes.emailService.IsConfigured() {
		log.Println("Email service not configured, skipping email notification")
		return nil
	}

	// Get recipient email preferences
	recipients, err := nes.getEmailRecipients(notification)
	if err != nil {
		return fmt.Errorf("failed to get email recipients: %w", err)
	}

	if len(recipients) == 0 {
		log.Printf("No email recipients for notification %d", notification.ID)
		return nil
	}

	// Build email data from notification
	emailData := nes.buildEmailData(notification)

	// Send emails based on notification type
	return nes.sendNotificationEmails(recipients, string(notification.Type), emailData)
}

// getEmailRecipients gets users who should receive email notifications
func (nes *NotificationEmailService) getEmailRecipients(notification *models.Notification) ([]string, error) {
	var emails []string

	// Simplified query - just check if user has valid email
	// In a production system, you would check notification preferences
	query := `
		SELECT u.email
		FROM users u
		WHERE u.id = $1
		AND u.email IS NOT NULL AND u.email != ''
	`

	rows, err := nes.db.Query(query, notification.RecipientID)
	if err != nil {
		return nil, fmt.Errorf("failed to query email recipients: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var email string
		if err := rows.Scan(&email); err != nil {
			log.Printf("Error scanning email: %v", err)
			continue
		}
		emails = append(emails, email)
	}

	return emails, nil
}

// buildEmailData builds email data from notification
func (nes *NotificationEmailService) buildEmailData(notification *models.Notification) EmailData {
	data := EmailData{
		RecipientName: "User", // Will be personalized per recipient
		SenderName:    "RFC UAT Management System",
		Title:         notification.Title,
		Message:       notification.Message,
		SystemName:    "RFC UAT Management System",
		Timestamp:     notification.CreatedAt,
		Metadata:      make(map[string]interface{}),
	}

	// Parse notification data if available
	if notification.Data != nil {
		data.Metadata = notification.Data

		// Extract specific data based on notification type
		switch string(notification.Type) {
		case "RFC_CREATED", "RFC_APPROVED", "RFC_REJECTED":
			if rfcNumber, ok := notification.Data["rfc_number"].(string); ok {
				data.RFCNumber = rfcNumber
			}
			if rfcTitle, ok := notification.Data["rfc_title"].(string); ok {
				data.RFCTitle = rfcTitle
			}
			if rfcStatus, ok := notification.Data["rfc_status"].(string); ok {
				data.RFCStatus = rfcStatus
			}

		case "TASK_ASSIGNED", "TASK_COMPLETED", "TASK_OVERDUE":
			if taskTitle, ok := notification.Data["task_title"].(string); ok {
				data.TaskTitle = taskTitle
			}
			if taskStatus, ok := notification.Data["task_status"].(string); ok {
				data.TaskStatus = taskStatus
			}
			if taskDeadline, ok := notification.Data["task_deadline"].(string); ok {
				if t, err := time.Parse(time.RFC3339, taskDeadline); err == nil {
					data.TaskDeadline = &t
				}
			}

		case "UAT_SCHEDULED", "UAT_STARTED", "UAT_COMPLETED":
			if uatName, ok := notification.Data["uat_session_name"].(string); ok {
				data.UATSessionName = uatName
			}
			if uatStatus, ok := notification.Data["uat_status"].(string); ok {
				data.UATStatus = uatStatus
			}
			if uatDate, ok := notification.Data["uat_scheduled_date"].(string); ok {
				if t, err := time.Parse(time.RFC3339, uatDate); err == nil {
					data.UATScheduledDate = &t
				}
			}
		}

		// Set action URL if available
		if actionURL, ok := notification.Data["action_url"].(string); ok {
			data.ActionURL = actionURL
		}
	}

	return data
}

// sendNotificationEmails sends emails based on notification type
func (nes *NotificationEmailService) sendNotificationEmails(recipients []string, notificationType string, data EmailData) error {
	// Personalize and send emails
	for _, email := range recipients {
		// Get recipient name if possible
		recipientName := nes.getRecipientName(email)
		if recipientName != "" {
			data.RecipientName = recipientName
		}

		// Determine template based on notification type
		templateName := nes.getTemplateNameForNotificationType(notificationType)

		// Send email
		if err := nes.emailService.SendTemplateEmail([]string{email}, templateName, data); err != nil {
			log.Printf("Failed to send email to %s: %v", email, err)
			continue
		}

		log.Printf("Email sent successfully to %s for notification type %s", email, notificationType)
	}

	return nil
}

// getRecipientName gets recipient name by email
func (nes *NotificationEmailService) getRecipientName(email string) string {
	var name string
	query := `SELECT name FROM users WHERE email = $1`
	if err := nes.db.QueryRow(query, email).Scan(&name); err != nil {
		return ""
	}
	return name
}

// getTemplateNameForNotificationType maps notification types to email templates
func (nes *NotificationEmailService) getTemplateNameForNotificationType(notificationType string) string {
	templateMap := map[string]string{
		"RFC_CREATED":     "rfc_created",
		"RFC_APPROVED":    "rfc_approved",
		"RFC_REJECTED":    "rfc_created", // Use same template as created
		"RFC_UPDATED":     "rfc_created",
		
		"TASK_ASSIGNED":   "task_assigned",
		"TASK_COMPLETED":  "task_assigned", // Use same template
		"TASK_OVERDUE":    "task_assigned",
		"TASK_UPDATED":    "task_assigned",
		
		"UAT_SCHEDULED":   "uat_scheduled",
		"UAT_STARTED":     "uat_scheduled", // Use same template
		"UAT_COMPLETED":   "uat_scheduled",
		"UAT_UPDATED":     "uat_scheduled",
		
		"SYSTEM_MAINTENANCE": "general",
		"ANNOUNCEMENT":       "general",
	}

	if template, exists := templateMap[notificationType]; exists {
		return template
	}

	return "general" // Default template
}

// ProcessBulkEmailNotifications processes multiple notifications for bulk email sending
func (nes *NotificationEmailService) ProcessBulkEmailNotifications(notifications []*models.Notification) error {
	if !nes.emailService.IsConfigured() {
		return fmt.Errorf("email service not configured")
	}

	for _, notification := range notifications {
		if err := nes.ProcessNotificationEmail(notification); err != nil {
			log.Printf("Failed to process email for notification %d: %v", notification.ID, err)
			continue
		}
	}

	return nil
}

// SendDigestEmail sends daily/weekly digest emails
func (nes *NotificationEmailService) SendDigestEmail(userID uuid.UUID, notifications []*models.Notification, digestType string) error {
	if !nes.emailService.IsConfigured() {
		return fmt.Errorf("email service not configured")
	}

	// Get user email
	var email, name string
	query := `SELECT email, name FROM users WHERE id = $1`
	if err := nes.db.QueryRow(query, userID).Scan(&email, &name); err != nil {
		return fmt.Errorf("failed to get user email: %w", err)
	}

	// Build digest data
	emailData := EmailData{
		RecipientName: name,
		SenderName:    "RFC UAT Management System",
		Title:         fmt.Sprintf("Your %s Digest", strings.Title(digestType)),
		Message:       nes.buildDigestMessage(notifications, digestType),
		SystemName:    "RFC UAT Management System",
		Timestamp:     time.Now(),
	}

	// Send digest email using general template
	return nes.emailService.SendTemplateEmail([]string{email}, "general", emailData)
}

// buildDigestMessage builds digest message content
func (nes *NotificationEmailService) buildDigestMessage(notifications []*models.Notification, digestType string) string {
	if len(notifications) == 0 {
		return fmt.Sprintf("You have no new notifications in your %s digest.", digestType)
	}

	message := fmt.Sprintf("Here's your %s digest with %d notifications:\n\n", digestType, len(notifications))

	// Group notifications by type
	notificationGroups := make(map[string][]*models.Notification)
	for _, notif := range notifications {
		notificationGroups[string(notif.Type)] = append(notificationGroups[string(notif.Type)], notif)
	}

	// Build message by groups
	for notifType, notifs := range notificationGroups {
		message += fmt.Sprintf("%s (%d):\n", strings.ReplaceAll(notifType, "_", " "), len(notifs))
		for _, notif := range notifs {
			message += fmt.Sprintf("  • %s\n", notif.Title)
		}
		message += "\n"
	}

	return message
}

// GetEmailPreferences gets user email preferences
func (nes *NotificationEmailService) GetEmailPreferences(userID uuid.UUID) (*EmailPreference, error) {
	var pref EmailPreference
	var emailTypes []byte
	var settings []byte

	query := `
		SELECT user_id, email_enabled, email_types, email_frequency, settings, last_email_sent
		FROM notification_preferences 
		WHERE user_id = $1
	`

	var lastEmailSent sql.NullTime
	err := nes.db.QueryRow(query, userID).Scan(
		&pref.UserID,
		&pref.EnableEmailNotifications,
		&emailTypes,
		&pref.EmailFrequency,
		&settings,
		&lastEmailSent,
	)

	if err == sql.ErrNoRows {
		// Return default preferences
		return &EmailPreference{
			UserID:               userID,
			EnableEmailNotifications: true,
			EmailTypes:           []string{},
			EmailFrequency:       "immediate",
			Settings:             make(map[string]interface{}),
		}, nil
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get email preferences: %w", err)
	}

	// Parse JSON fields
	if len(emailTypes) > 0 {
		if err := json.Unmarshal(emailTypes, &pref.EmailTypes); err != nil {
			log.Printf("Failed to parse email types: %v", err)
		}
	}

	if len(settings) > 0 {
		if err := json.Unmarshal(settings, &pref.Settings); err != nil {
			log.Printf("Failed to parse settings: %v", err)
		}
	}

	if lastEmailSent.Valid {
		pref.LastEmailSent = &lastEmailSent.Time
	}

	return &pref, nil
}

// UpdateEmailPreferences updates user email preferences
func (nes *NotificationEmailService) UpdateEmailPreferences(pref *EmailPreference) error {
	// Serialize JSON fields
	emailTypesJSON, err := json.Marshal(pref.EmailTypes)
	if err != nil {
		return fmt.Errorf("failed to marshal email types: %w", err)
	}

	settingsJSON, err := json.Marshal(pref.Settings)
	if err != nil {
		return fmt.Errorf("failed to marshal settings: %w", err)
	}

	query := `
		INSERT INTO notification_preferences (
			user_id, email_enabled, email_types, email_frequency, settings, updated_at
		) VALUES ($1, $2, $3, $4, $5, NOW())
		ON CONFLICT (user_id) DO UPDATE SET
			email_enabled = EXCLUDED.email_enabled,
			email_types = EXCLUDED.email_types,
			email_frequency = EXCLUDED.email_frequency,
			settings = EXCLUDED.settings,
			updated_at = NOW()
	`

	_, err = nes.db.Exec(query,
		pref.UserID,
		pref.EnableEmailNotifications,
		emailTypesJSON,
		pref.EmailFrequency,
		settingsJSON,
	)

	if err != nil {
		return fmt.Errorf("failed to update email preferences: %w", err)
	}

	return nil
}

// TestEmailDelivery sends a test email to verify configuration
func (nes *NotificationEmailService) TestEmailDelivery(recipientEmail string) error {
	if !nes.emailService.IsConfigured() {
		return fmt.Errorf("email service not configured")
	}

	emailData := EmailData{
		RecipientName: "Test User",
		SenderName:    "RFC UAT Management System",
		Title:         "Email Service Test",
		Message:       "This is a test email to verify that the email service is working correctly. If you receive this email, the configuration is successful.",
		SystemName:    "RFC UAT Management System",
		Timestamp:     time.Now(),
	}

	return nes.emailService.SendTemplateEmail([]string{recipientEmail}, "general", emailData)
}