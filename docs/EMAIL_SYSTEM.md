# Email Notification System Documentation

## Overview

The RFC UAT Management System now includes a comprehensive email notification system that automatically sends email notifications to users based on their preferences and system events.

## Features

### 1. Email Service (`internal/email/service.go`)

**Core Capabilities:**
- SMTP integration with authentication
- HTML and text email templates
- Template-based email sending
- Bulk email processing
- Connection testing and validation

**Email Templates:**
- `rfc_created`: New RFC notifications
- `rfc_approved`: RFC approval notifications  
- `task_assigned`: Task assignment notifications
- `uat_scheduled`: UAT session scheduling notifications
- `general`: Generic notification template

**Key Functions:**
- `SendEmail()`: Send simple emails
- `SendTemplateEmail()`: Send emails using templates
- `SendRFCNotification()`: RFC-specific emails
- `SendTaskNotification()`: Task-specific emails
- `SendUATNotification()`: UAT-specific emails
- `SendBulkEmails()`: Batch email processing

### 2. Notification Email Service (`internal/email/notification_service.go`)

**Integration Features:**
- Automatic email processing for notifications
- User email preference filtering
- Bulk notification processing
- Digest email generation (daily/weekly)
- Template selection based on notification type

**Key Functions:**
- `ProcessNotificationEmail()`: Process single notification
- `ProcessBulkEmailNotifications()`: Process multiple notifications
- `SendDigestEmail()`: Send summary emails
- `GetEmailPreferences()`: Retrieve user preferences
- `UpdateEmailPreferences()`: Update user preferences

### 3. Email Preferences API (`internal/handlers/email_preferences.go`)

**API Endpoints:**

#### User Endpoints:
- `GET /api/v1/email-preferences` - Get user's email preferences
- `PUT /api/v1/email-preferences` - Update email preferences
- `GET /api/v1/email-preferences/notification-types` - List available notification types
- `POST /api/v1/email-preferences/test` - Send test email

#### Admin Endpoints:
- `GET /api/v1/email-preferences/admin/statistics` - Email delivery statistics
- `PUT /api/v1/email-preferences/admin/bulk-update` - Bulk update preferences

## Configuration

### Environment Variables

Add the following to your `.env` file:

```env
# Email Configuration (SMTP)
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=your-email@gmail.com
SMTP_PASSWORD=your-app-specific-password
```

### Supported SMTP Providers:

**Gmail:**
```env
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=your-gmail@gmail.com
SMTP_PASSWORD=your-app-specific-password
```

**Outlook:**
```env
SMTP_HOST=smtp-mail.outlook.com
SMTP_PORT=587
SMTP_USER=your-email@outlook.com
SMTP_PASSWORD=your-password
```

**Yahoo Mail:**
```env
SMTP_HOST=smtp.mail.yahoo.com
SMTP_PORT=587
SMTP_USER=your-email@yahoo.com
SMTP_PASSWORD=your-app-password
```

## Database Schema

The email system uses the existing `notification_preferences` table:

```sql
CREATE TABLE notification_preferences (
    user_id UUID PRIMARY KEY REFERENCES users(id),
    email_enabled BOOLEAN DEFAULT true,
    email_types JSONB DEFAULT '[]'::jsonb,
    email_frequency VARCHAR(20) DEFAULT 'immediate',
    settings JSONB DEFAULT '{}'::jsonb,
    last_email_sent TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
```

## Usage Examples

### 1. Update Email Preferences

```bash
curl -X PUT http://localhost:8080/api/v1/email-preferences \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "enable_email_notifications": true,
    "email_types": ["RFC_CREATED", "TASK_ASSIGNED", "UAT_SCHEDULED"],
    "email_frequency": "immediate",
    "settings": {
      "digest_time": "09:00",
      "timezone": "UTC"
    }
  }'
```

### 2. Get Available Notification Types

```bash
curl -X GET http://localhost:8080/api/v1/email-preferences/notification-types \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

Response:
```json
{
  "data": [
    {
      "type": "RFC_CREATED",
      "name": "RFC Created",
      "description": "New RFC requests are created",
      "category": "RFC"
    },
    {
      "type": "TASK_ASSIGNED", 
      "name": "Task Assigned",
      "description": "New tasks are assigned to you",
      "category": "Task"
    }
  ]
}
```

### 3. Send Test Email

```bash
curl -X POST http://localhost:8080/api/v1/email-preferences/test \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com"
  }'
```

## Email Frequency Options

### Immediate
- Emails sent instantly when notifications are created
- Real-time delivery for urgent notifications

### Daily Digest
- Single email per day with summary of notifications
- Sent at configured time (default 09:00 UTC)

### Weekly Digest  
- Weekly summary email sent on configured day
- Contains all notifications from the past week

## Notification Type Categories

### RFC Notifications
- `RFC_CREATED`: New RFC requests
- `RFC_APPROVED`: RFC approvals
- `RFC_REJECTED`: RFC rejections
- `RFC_UPDATED`: RFC modifications

### Task Notifications
- `TASK_ASSIGNED`: New task assignments
- `TASK_COMPLETED`: Task completions
- `TASK_OVERDUE`: Overdue tasks
- `TASK_UPDATED`: Task modifications

### UAT Notifications
- `UAT_SCHEDULED`: UAT session scheduling
- `UAT_STARTED`: UAT session start
- `UAT_COMPLETED`: UAT session completion
- `UAT_UPDATED`: UAT session modifications

### System Notifications
- `SYSTEM_MAINTENANCE`: Maintenance alerts
- `ANNOUNCEMENT`: General announcements

## Email Template Structure

All email templates include:
- Responsive HTML design
- Plain text fallback
- Dynamic content based on notification data
- Consistent branding
- Action buttons for relevant actions

### Template Variables

Common variables available in all templates:
- `{{.RecipientName}}`: User's name
- `{{.SenderName}}`: System name
- `{{.Title}}`: Notification title
- `{{.Message}}`: Notification message
- `{{.SystemName}}`: Application name
- `{{.Timestamp}}`: Creation timestamp
- `{{.ActionURL}}`: Link to related resource

Specific variables per notification type:
- RFC: `{{.RFCNumber}}`, `{{.RFCTitle}}`, `{{.RFCStatus}}`
- Task: `{{.TaskTitle}}`, `{{.TaskStatus}}`, `{{.TaskDeadline}}`
- UAT: `{{.UATSessionName}}`, `{{.UATStatus}}`, `{{.UATScheduledDate}}`

## Integration with Notification System

The email system is automatically integrated with the existing notification system:

1. **Automatic Sending**: When notifications are created via the API, emails are automatically sent to users based on their preferences
2. **Async Processing**: Email sending happens in background goroutines to avoid blocking API responses
3. **Error Handling**: Email failures are logged but don't affect notification creation
4. **Preference Filtering**: Only sends emails to users who have enabled email notifications for specific types

## Admin Features

### Email Statistics
```bash
curl -X GET http://localhost:8080/api/v1/email-preferences/admin/statistics \
  -H "Authorization: Bearer ADMIN_JWT_TOKEN"
```

### Bulk Update Preferences
```bash
curl -X PUT http://localhost:8080/api/v1/email-preferences/admin/bulk-update \
  -H "Authorization: Bearer ADMIN_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "updates": [
      {
        "user_id": 1,
        "enable_email_notifications": false,
        "email_types": [],
        "email_frequency": "weekly"
      }
    ]
  }'
```

## Security Considerations

1. **SMTP Authentication**: Uses secure authentication for email sending
2. **TLS Encryption**: Email transmission encrypted via TLS
3. **Input Validation**: All email addresses validated before sending
4. **Rate Limiting**: Batch processing prevents SMTP server overload
5. **Permission Checks**: Admin functions require proper role validation

## Error Handling

The system handles various email-related errors:
- SMTP connection failures
- Authentication errors
- Invalid email addresses
- Template parsing errors
- Network timeouts

All errors are logged with detailed information for debugging while maintaining user experience.

## Testing

### Test Email Configuration
Use the test endpoint to verify SMTP configuration:

```bash
curl -X POST http://localhost:8080/api/v1/email-preferences/test \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"email": "your-test-email@example.com"}'
```

### Development Mode
In development, email sending can be disabled by not configuring SMTP settings. The system will gracefully handle missing configuration without breaking functionality.

## Performance Considerations

1. **Async Processing**: Email sending happens asynchronously
2. **Batch Processing**: Bulk emails processed in configurable batch sizes
3. **Rate Limiting**: Built-in delays between batches
4. **Connection Pooling**: Efficient SMTP connection management
5. **Template Caching**: Email templates cached for performance

This comprehensive email system provides enterprise-grade notification capabilities while maintaining flexibility and user control over their notification preferences.