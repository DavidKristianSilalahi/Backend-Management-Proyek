package email

import (
	"bytes"
	"fmt"
	"html/template"
	"net/smtp"
	"strings"
	"time"

	"rfc-uat-management/internal/config"
)

// EmailService handles email sending functionality
type EmailService struct {
	config *config.Config
	auth   smtp.Auth
}

// EmailTemplate represents an email template
type EmailTemplate struct {
	Subject  string
	HTMLBody string
	TextBody string
}

// EmailData represents data to be used in email templates
type EmailData struct {
	RecipientName string
	SenderName    string
	Title         string
	Message       string
	ActionURL     string
	SystemName    string
	Timestamp     time.Time
	
	// RFC-specific data
	RFCNumber     string
	RFCTitle      string
	RFCStatus     string
	
	// Task-specific data
	TaskTitle     string
	TaskStatus    string
	TaskDeadline  *time.Time
	
	// UAT-specific data
	UATSessionName string
	UATStatus      string
	UATScheduledDate *time.Time
	
	// Additional metadata
	Metadata map[string]interface{}
}

// NewEmailService creates a new email service
func NewEmailService(cfg *config.Config) *EmailService {
	var auth smtp.Auth
	if cfg.Email.SMTPUser != "" && cfg.Email.SMTPPassword != "" {
		auth = smtp.PlainAuth("", cfg.Email.SMTPUser, cfg.Email.SMTPPassword, cfg.Email.SMTPHost)
	}

	return &EmailService{
		config: cfg,
		auth:   auth,
	}
}

// SendEmail sends an email using SMTP
func (es *EmailService) SendEmail(to []string, subject, htmlBody, textBody string) error {
	if es.config.Email.SMTPHost == "" {
		return fmt.Errorf("SMTP not configured")
	}

	from := es.config.Email.SMTPUser
	if from == "" {
		return fmt.Errorf("SMTP user not configured")
	}

	// Create message
	msg := es.buildMessage(from, to, subject, htmlBody, textBody)

	// Send email
	addr := fmt.Sprintf("%s:%d", es.config.Email.SMTPHost, es.config.Email.SMTPPort)
	err := smtp.SendMail(addr, es.auth, from, to, []byte(msg))
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}

// SendTemplateEmail sends an email using a template
func (es *EmailService) SendTemplateEmail(to []string, templateName string, data EmailData) error {
	emailTemplate, err := es.getTemplate(templateName)
	if err != nil {
		return fmt.Errorf("failed to get template: %w", err)
	}

	// Parse and execute HTML template
	htmlTemplate, err := template.New("html").Parse(emailTemplate.HTMLBody)
	if err != nil {
		return fmt.Errorf("failed to parse HTML template: %w", err)
	}

	var htmlBuffer bytes.Buffer
	if err := htmlTemplate.Execute(&htmlBuffer, data); err != nil {
		return fmt.Errorf("failed to execute HTML template: %w", err)
	}

	// Parse and execute text template
	textTemplate, err := template.New("text").Parse(emailTemplate.TextBody)
	if err != nil {
		return fmt.Errorf("failed to parse text template: %w", err)
	}

	var textBuffer bytes.Buffer
	if err := textTemplate.Execute(&textBuffer, data); err != nil {
		return fmt.Errorf("failed to execute text template: %w", err)
	}

	// Parse subject template
	subjectTemplate, err := template.New("subject").Parse(emailTemplate.Subject)
	if err != nil {
		return fmt.Errorf("failed to parse subject template: %w", err)
	}

	var subjectBuffer bytes.Buffer
	if err := subjectTemplate.Execute(&subjectBuffer, data); err != nil {
		return fmt.Errorf("failed to execute subject template: %w", err)
	}

	return es.SendEmail(to, subjectBuffer.String(), htmlBuffer.String(), textBuffer.String())
}

// SendRFCNotification sends RFC-related email notification
func (es *EmailService) SendRFCNotification(to []string, notificationType string, data EmailData) error {
	templateName := fmt.Sprintf("rfc_%s", notificationType)
	return es.SendTemplateEmail(to, templateName, data)
}

// SendTaskNotification sends task-related email notification
func (es *EmailService) SendTaskNotification(to []string, notificationType string, data EmailData) error {
	templateName := fmt.Sprintf("task_%s", notificationType)
	return es.SendTemplateEmail(to, templateName, data)
}

// SendUATNotification sends UAT-related email notification
func (es *EmailService) SendUATNotification(to []string, notificationType string, data EmailData) error {
	templateName := fmt.Sprintf("uat_%s", notificationType)
	return es.SendTemplateEmail(to, templateName, data)
}

// SendBulkEmails sends emails to multiple recipients
func (es *EmailService) SendBulkEmails(emails []string, subject, htmlBody, textBody string, batchSize int) error {
	if batchSize <= 0 {
		batchSize = 50 // Default batch size
	}

	for i := 0; i < len(emails); i += batchSize {
		end := i + batchSize
		if end > len(emails) {
			end = len(emails)
		}

		batch := emails[i:end]
		if err := es.SendEmail(batch, subject, htmlBody, textBody); err != nil {
			return fmt.Errorf("failed to send batch starting at index %d: %w", i, err)
		}

		// Small delay between batches to avoid overwhelming the SMTP server
		time.Sleep(100 * time.Millisecond)
	}

	return nil
}

// buildMessage builds the email message
func (es *EmailService) buildMessage(from string, to []string, subject, htmlBody, textBody string) string {
	msg := fmt.Sprintf("From: %s\r\n", from)
	msg += fmt.Sprintf("To: %s\r\n", strings.Join(to, ","))
	msg += fmt.Sprintf("Subject: %s\r\n", subject)
	msg += "MIME-Version: 1.0\r\n"
	msg += "Content-Type: multipart/alternative; boundary=\"boundary123\"\r\n"
	msg += "\r\n"

	// Text version
	if textBody != "" {
		msg += "--boundary123\r\n"
		msg += "Content-Type: text/plain; charset=\"UTF-8\"\r\n"
		msg += "\r\n"
		msg += textBody + "\r\n"
	}

	// HTML version
	if htmlBody != "" {
		msg += "--boundary123\r\n"
		msg += "Content-Type: text/html; charset=\"UTF-8\"\r\n"
		msg += "\r\n"
		msg += htmlBody + "\r\n"
	}

	msg += "--boundary123--\r\n"
	return msg
}

// getTemplate returns email template by name
func (es *EmailService) getTemplate(templateName string) (*EmailTemplate, error) {
	templates := map[string]*EmailTemplate{
		"rfc_created": {
			Subject: "🆕 RFC Created: {{.RFCNumber}} - {{.RFCTitle}}",
			HTMLBody: `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>RFC Created</title>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: #007bff; color: white; padding: 20px; border-radius: 8px 8px 0 0; }
        .content { background: #f8f9fa; padding: 20px; }
        .footer { background: #6c757d; color: white; padding: 15px; border-radius: 0 0 8px 8px; text-align: center; }
        .btn { background: #28a745; color: white; padding: 10px 20px; text-decoration: none; border-radius: 4px; display: inline-block; margin: 10px 0; }
        .info-box { background: white; padding: 15px; border-left: 4px solid #007bff; margin: 15px 0; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🆕 New RFC Created</h1>
        </div>
        <div class="content">
            <p>Hello {{.RecipientName}},</p>
            <p>A new Request for Change (RFC) has been created and requires your attention.</p>
            
            <div class="info-box">
                <h3>RFC Details:</h3>
                <p><strong>RFC Number:</strong> {{.RFCNumber}}</p>
                <p><strong>Title:</strong> {{.RFCTitle}}</p>
                <p><strong>Status:</strong> {{.RFCStatus}}</p>
                <p><strong>Created:</strong> {{.Timestamp.Format "January 2, 2006 at 3:04 PM"}}</p>
            </div>

            <p>{{.Message}}</p>

            {{if .ActionURL}}
            <a href="{{.ActionURL}}" class="btn">View RFC Details</a>
            {{end}}
        </div>
        <div class="footer">
            <p>{{.SystemName}} - Automated Notification System</p>
            <p><small>This is an automated message, please do not reply.</small></p>
        </div>
    </div>
</body>
</html>`,
			TextBody: `
RFC Created: {{.RFCNumber}} - {{.RFCTitle}}

Hello {{.RecipientName}},

A new Request for Change (RFC) has been created and requires your attention.

RFC Details:
- RFC Number: {{.RFCNumber}}
- Title: {{.RFCTitle}}
- Status: {{.RFCStatus}}
- Created: {{.Timestamp.Format "January 2, 2006 at 3:04 PM"}}

{{.Message}}

{{if .ActionURL}}
View RFC Details: {{.ActionURL}}
{{end}}

---
{{.SystemName}} - Automated Notification System
This is an automated message, please do not reply.
`,
		},

		"rfc_approved": {
			Subject: "✅ RFC Approved: {{.RFCNumber}} - {{.RFCTitle}}",
			HTMLBody: `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>RFC Approved</title>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: #28a745; color: white; padding: 20px; border-radius: 8px 8px 0 0; }
        .content { background: #f8f9fa; padding: 20px; }
        .footer { background: #6c757d; color: white; padding: 15px; border-radius: 0 0 8px 8px; text-align: center; }
        .btn { background: #007bff; color: white; padding: 10px 20px; text-decoration: none; border-radius: 4px; display: inline-block; margin: 10px 0; }
        .success-box { background: #d4edda; border: 1px solid #c3e6cb; color: #155724; padding: 15px; border-radius: 4px; margin: 15px 0; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>✅ RFC Approved</h1>
        </div>
        <div class="content">
            <p>Hello {{.RecipientName}},</p>
            
            <div class="success-box">
                <h3>🎉 Great News!</h3>
                <p>RFC {{.RFCNumber}} has been approved and is ready for implementation.</p>
            </div>

            <p><strong>RFC Title:</strong> {{.RFCTitle}}</p>
            <p><strong>Approved On:</strong> {{.Timestamp.Format "January 2, 2006 at 3:04 PM"}}</p>
            
            <p>{{.Message}}</p>

            {{if .ActionURL}}
            <a href="{{.ActionURL}}" class="btn">View Implementation Details</a>
            {{end}}
        </div>
        <div class="footer">
            <p>{{.SystemName}} - Automated Notification System</p>
        </div>
    </div>
</body>
</html>`,
			TextBody: `
RFC Approved: {{.RFCNumber}} - {{.RFCTitle}}

Hello {{.RecipientName}},

Great News! RFC {{.RFCNumber}} has been approved and is ready for implementation.

RFC Details:
- RFC Number: {{.RFCNumber}}
- Title: {{.RFCTitle}}
- Approved On: {{.Timestamp.Format "January 2, 2006 at 3:04 PM"}}

{{.Message}}

{{if .ActionURL}}
View Implementation Details: {{.ActionURL}}
{{end}}

---
{{.SystemName}} - Automated Notification System
`,
		},

		"task_assigned": {
			Subject: "📋 Task Assigned: {{.TaskTitle}}",
			HTMLBody: `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Task Assigned</title>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: #ffc107; color: #212529; padding: 20px; border-radius: 8px 8px 0 0; }
        .content { background: #f8f9fa; padding: 20px; }
        .footer { background: #6c757d; color: white; padding: 15px; border-radius: 0 0 8px 8px; text-align: center; }
        .btn { background: #007bff; color: white; padding: 10px 20px; text-decoration: none; border-radius: 4px; display: inline-block; margin: 10px 0; }
        .task-box { background: white; padding: 15px; border-left: 4px solid #ffc107; margin: 15px 0; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>📋 New Task Assignment</h1>
        </div>
        <div class="content">
            <p>Hello {{.RecipientName}},</p>
            <p>A new task has been assigned to you.</p>
            
            <div class="task-box">
                <h3>Task Details:</h3>
                <p><strong>Task:</strong> {{.TaskTitle}}</p>
                <p><strong>Status:</strong> {{.TaskStatus}}</p>
                {{if .TaskDeadline}}
                <p><strong>Deadline:</strong> {{.TaskDeadline.Format "January 2, 2006"}}</p>
                {{end}}
                <p><strong>Assigned:</strong> {{.Timestamp.Format "January 2, 2006 at 3:04 PM"}}</p>
            </div>

            <p>{{.Message}}</p>

            {{if .ActionURL}}
            <a href="{{.ActionURL}}" class="btn">View Task Details</a>
            {{end}}
        </div>
        <div class="footer">
            <p>{{.SystemName}} - Automated Notification System</p>
        </div>
    </div>
</body>
</html>`,
			TextBody: `
Task Assigned: {{.TaskTitle}}

Hello {{.RecipientName}},

A new task has been assigned to you.

Task Details:
- Task: {{.TaskTitle}}
- Status: {{.TaskStatus}}
{{if .TaskDeadline}}
- Deadline: {{.TaskDeadline.Format "January 2, 2006"}}
{{end}}
- Assigned: {{.Timestamp.Format "January 2, 2006 at 3:04 PM"}}

{{.Message}}

{{if .ActionURL}}
View Task Details: {{.ActionURL}}
{{end}}

---
{{.SystemName}} - Automated Notification System
`,
		},

		"uat_scheduled": {
			Subject: "🧪 UAT Session Scheduled: {{.UATSessionName}}",
			HTMLBody: `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>UAT Scheduled</title>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: #17a2b8; color: white; padding: 20px; border-radius: 8px 8px 0 0; }
        .content { background: #f8f9fa; padding: 20px; }
        .footer { background: #6c757d; color: white; padding: 15px; border-radius: 0 0 8px 8px; text-align: center; }
        .btn { background: #28a745; color: white; padding: 10px 20px; text-decoration: none; border-radius: 4px; display: inline-block; margin: 10px 0; }
        .uat-box { background: white; padding: 15px; border-left: 4px solid #17a2b8; margin: 15px 0; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🧪 UAT Session Scheduled</h1>
        </div>
        <div class="content">
            <p>Hello {{.RecipientName}},</p>
            <p>A User Acceptance Testing (UAT) session has been scheduled.</p>
            
            <div class="uat-box">
                <h3>UAT Session Details:</h3>
                <p><strong>Session:</strong> {{.UATSessionName}}</p>
                <p><strong>Status:</strong> {{.UATStatus}}</p>
                {{if .UATScheduledDate}}
                <p><strong>Scheduled Date:</strong> {{.UATScheduledDate.Format "January 2, 2006 at 3:04 PM"}}</p>
                {{end}}
                <p><strong>Created:</strong> {{.Timestamp.Format "January 2, 2006 at 3:04 PM"}}</p>
            </div>

            <p>{{.Message}}</p>

            {{if .ActionURL}}
            <a href="{{.ActionURL}}" class="btn">View UAT Details</a>
            {{end}}
        </div>
        <div class="footer">
            <p>{{.SystemName}} - Automated Notification System</p>
        </div>
    </div>
</body>
</html>`,
			TextBody: `
UAT Session Scheduled: {{.UATSessionName}}

Hello {{.RecipientName}},

A User Acceptance Testing (UAT) session has been scheduled.

UAT Session Details:
- Session: {{.UATSessionName}}
- Status: {{.UATStatus}}
{{if .UATScheduledDate}}
- Scheduled Date: {{.UATScheduledDate.Format "January 2, 2006 at 3:04 PM"}}
{{end}}
- Created: {{.Timestamp.Format "January 2, 2006 at 3:04 PM"}}

{{.Message}}

{{if .ActionURL}}
View UAT Details: {{.ActionURL}}
{{end}}

---
{{.SystemName}} - Automated Notification System
`,
		},

		"general": {
			Subject: "📧 {{.Title}}",
			HTMLBody: `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>{{.Title}}</title>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: #6c757d; color: white; padding: 20px; border-radius: 8px 8px 0 0; }
        .content { background: #f8f9fa; padding: 20px; }
        .footer { background: #6c757d; color: white; padding: 15px; border-radius: 0 0 8px 8px; text-align: center; }
        .btn { background: #007bff; color: white; padding: 10px 20px; text-decoration: none; border-radius: 4px; display: inline-block; margin: 10px 0; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>📧 {{.Title}}</h1>
        </div>
        <div class="content">
            <p>Hello {{.RecipientName}},</p>
            <p>{{.Message}}</p>
            
            {{if .ActionURL}}
            <a href="{{.ActionURL}}" class="btn">View Details</a>
            {{end}}
        </div>
        <div class="footer">
            <p>{{.SystemName}} - Automated Notification System</p>
            <p><small>Sent on {{.Timestamp.Format "January 2, 2006 at 3:04 PM"}}</small></p>
        </div>
    </div>
</body>
</html>`,
			TextBody: `
{{.Title}}

Hello {{.RecipientName}},

{{.Message}}

{{if .ActionURL}}
View Details: {{.ActionURL}}
{{end}}

---
{{.SystemName}} - Automated Notification System
Sent on {{.Timestamp.Format "January 2, 2006 at 3:04 PM"}}
`,
		},
	}

	template, exists := templates[templateName]
	if !exists {
		return templates["general"], nil // Fallback to general template
	}

	return template, nil
}

// IsConfigured checks if email service is properly configured
func (es *EmailService) IsConfigured() bool {
	return es.config.Email.SMTPHost != "" && es.config.Email.SMTPUser != "" && es.config.Email.SMTPPassword != ""
}

// TestConnection tests the SMTP connection
func (es *EmailService) TestConnection() error {
	if !es.IsConfigured() {
		return fmt.Errorf("email service not configured")
	}

	addr := fmt.Sprintf("%s:%d", es.config.Email.SMTPHost, es.config.Email.SMTPPort)
	client, err := smtp.Dial(addr)
	if err != nil {
		return fmt.Errorf("failed to connect to SMTP server: %w", err)
	}
	defer client.Close()

	if es.auth != nil {
		if err := client.Auth(es.auth); err != nil {
			return fmt.Errorf("SMTP authentication failed: %w", err)
		}
	}

	return nil
}