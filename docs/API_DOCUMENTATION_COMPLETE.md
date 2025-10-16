# Management Proyek BKN - Complete API Documentation

## Base Configuration
- **Base URL**: `http://localhost:8080`
- **Database**: PostgreSQL `psidpm`
- **Authentication**: Bearer Token (JWT)

## Authentication Setup

### 1. Login
```http
POST /api/v1/public/auth/login
Content-Type: application/json

{
  "username": "admin",
  "password": "password123"
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": "uuid",
      "name": "Admin User",
      "email": "admin@bkn.go.id"
    }
  }
}
```

**Note**: Copy the `token` value and use it in all protected endpoints as:
```
Authorization: Bearer YOUR_TOKEN_HERE
```

---

## 🔔 Real-time Dashboard & Notifications

### Dashboard Endpoints

#### Get Dashboard Statistics
```http
GET /api/v1/dashboard/stats
Authorization: Bearer YOUR_TOKEN_HERE
```

**Response:**
```json
{
  "success": true,
  "data": {
    "total_rfcs": 150,
    "pending_rfcs": 25,
    "approved_rfcs": 100,
    "rejected_rfcs": 15,
    "total_tasks": 75,
    "completed_tasks": 60,
    "pending_tasks": 15,
    "active_uat_sessions": 5,
    "total_users": 50
  }
}
```

#### Get Recent RFCs
```http
GET /api/v1/dashboard/recent-rfcs
Authorization: Bearer YOUR_TOKEN_HERE
```

#### Get My Tasks
```http
GET /api/v1/dashboard/my-tasks
Authorization: Bearer YOUR_TOKEN_HERE
```

#### Real-time Stats (Same data for WebSocket simulation)
```http
GET /api/v1/realtime/stats
Authorization: Bearer YOUR_TOKEN_HERE
```

#### Get Online Users
```http
GET /api/v1/realtime/online-users
Authorization: Bearer YOUR_TOKEN_HERE
```

### Notification Endpoints

#### Get Notifications
```http
GET /api/v1/notifications
Authorization: Bearer YOUR_TOKEN_HERE
```

**Query Parameters:**
- `limit`: Number of notifications (default: 20)
- `offset`: Pagination offset (default: 0)
- `type`: Notification type filter
- `read`: Filter by read status (true/false)

#### Create Notification
```http
POST /api/v1/notifications
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
  "title": "New RFC Submitted",
  "message": "RFC-2024-001 has been submitted for review",
  "type": "RFC_SUBMITTED",
  "recipient_id": "user-uuid-here",
  "metadata": {
    "rfc_id": "rfc-uuid-here",
    "priority": "HIGH"
  }
}
```

#### Bulk Create Notifications
```http
POST /api/v1/notifications/bulk
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
  "title": "System Maintenance",
  "message": "Scheduled maintenance on Sunday",
  "type": "SYSTEM_MAINTENANCE",
  "recipient_ids": ["user1-uuid", "user2-uuid"],
  "metadata": {
    "maintenance_date": "2024-01-15T02:00:00Z"
  }
}
```

#### Mark Notifications as Read
```http
PUT /api/v1/notifications/mark-read
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
  "notification_ids": ["notif1-uuid", "notif2-uuid"]
}
```

#### Get Notification Statistics
```http
GET /api/v1/notifications/stats
Authorization: Bearer YOUR_TOKEN_HERE
```

#### Delete Notification
```http
DELETE /api/v1/notifications/{notification_id}
Authorization: Bearer YOUR_TOKEN_HERE
```

---

## 📊 Automated Reporting System

### Report Management

#### List Available Reports
```http
GET /api/v1/reports
Authorization: Bearer YOUR_TOKEN_HERE
```

**Query Parameters:**
- `type`: Report type filter
- `status`: Report status filter
- `limit`: Number of reports (default: 20)
- `offset`: Pagination offset

#### Create Report
```http
POST /api/v1/reports
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
  "name": "Monthly RFC Summary",
  "type": "RFC_SUMMARY",
  "format": "PDF",
  "parameters": {
    "date_from": "2024-01-01",
    "date_to": "2024-01-31",
    "include_charts": true,
    "group_by": "status"
  },
  "template_id": "template-uuid-here"
}
```

#### Get Report Details
```http
GET /api/v1/reports/{report_id}
Authorization: Bearer YOUR_TOKEN_HERE
```

#### Delete Report
```http
DELETE /api/v1/reports/{report_id}
Authorization: Bearer YOUR_TOKEN_HERE
```

#### Download Report
```http
GET /api/v1/reports/{report_id}/download
Authorization: Bearer YOUR_TOKEN_HERE
```

### Report Templates

#### List Report Templates
```http
GET /api/v1/reports/templates
Authorization: Bearer YOUR_TOKEN_HERE
```

#### Create Report Template
```http
POST /api/v1/reports/templates
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
  "name": "RFC Status Report Template",
  "type": "RFC_SUMMARY",
  "description": "Standard template for RFC status reporting",
  "template_content": {
    "sections": ["summary", "details", "charts"],
    "format": "PDF",
    "styling": {
      "header_color": "#1f2937",
      "font_size": 12
    }
  }
}
```

#### Get Report Template
```http
GET /api/v1/reports/templates/{template_id}
Authorization: Bearer YOUR_TOKEN_HERE
```

### Report Configuration

#### Get Report Types
```http
GET /api/v1/reports/types
Authorization: Bearer YOUR_TOKEN_HERE
```

#### Get Report Formats
```http
GET /api/v1/reports/formats
Authorization: Bearer YOUR_TOKEN_HERE
```

### Scheduled Reports

#### Create Scheduled Report
```http
POST /api/v1/scheduled-reports
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
  "name": "Weekly RFC Report",
  "report_template_id": "template-uuid-here",
  "frequency": "WEEKLY",
  "schedule_config": {
    "day_of_week": "MONDAY",
    "time": "09:00"
  },
  "parameters": {
    "include_charts": true,
    "email_recipients": ["manager@bkn.go.id"]
  },
  "is_active": true
}
```

#### Get Scheduled Reports
```http
GET /api/v1/scheduled-reports
Authorization: Bearer YOUR_TOKEN_HERE
```

#### Get Scheduled Report Details
```http
GET /api/v1/scheduled-reports/{scheduled_report_id}
Authorization: Bearer YOUR_TOKEN_HERE
```

#### Update Scheduled Report
```http
PUT /api/v1/scheduled-reports/{scheduled_report_id}
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
  "name": "Updated Weekly RFC Report",
  "frequency": "MONTHLY",
  "is_active": false
}
```

#### Toggle Scheduled Report
**Fungsi**: Mengaktifkan atau menonaktifkan jadwal laporan otomatis

```http
POST /api/v1/scheduled-reports/{scheduled_report_id}/toggle
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
  "is_active": false
}
```

**Request Body:**
```json
{
  "is_active": true   // true = aktifkan, false = nonaktifkan
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "2cd8cd5d-09f0-4fc1-81c7-f2cafe0efea5",
    "name": "Weekly RFC Report",
    "is_active": false,
    "next_run": null,
    "updated_at": "2025-10-09T09:32:02Z"
  },
  "message": "Scheduled report toggled successfully"
}
```

#### Run Scheduled Report Manually
```http
POST /api/v1/scheduled-reports/{scheduled_report_id}/run
Authorization: Bearer YOUR_TOKEN_HERE
```

#### Get Frequency Options
```http
GET /api/v1/scheduled-reports/frequencies
Authorization: Bearer YOUR_TOKEN_HERE
```

---

## 🔄 RFC Workflow Refinement System

### Workflow Definitions

#### Create Workflow Definition
```http
POST /api/v1/workflows/definitions
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
  "name": "RFC Review Process",
  "description": "Standard RFC review and approval workflow",
  "category": "RFC_MANAGEMENT",
  "default_sla_hours": 48,
  "steps": [
    {
      "step_id": "initial_review",
      "name": "Initial Review",
      "type": "APPROVAL",
      "required_approvals": 1,
      "auto_assign": true,
      "timeout_hours": 24,
      "escalation_rules": [
        {
          "condition": "TIMEOUT",
          "action": "ESCALATE_TO_MANAGER"
        }
      ]
    },
    {
      "step_id": "technical_review",
      "name": "Technical Review",
      "type": "APPROVAL",
      "required_approvals": 2,
      "auto_assign": false,
      "timeout_hours": 48
    }
  ],
  "is_active": true,
  "metadata": {
    "department": "IT",
    "priority": "HIGH"
  },
  "permissions": [
    {
      "role": "manager",
      "actions": ["view", "approve", "reject"]
    }
  ]
}
```

#### List Workflow Definitions
```http
GET /api/v1/workflows/definitions
Authorization: Bearer YOUR_TOKEN_HERE
```

**Query Parameters:**
- `entity_type`: Filter by entity type
- `is_active`: Filter by active status
- `limit`: Number of results
- `offset`: Pagination offset

#### Get Workflow Definition
```http
GET /api/v1/workflows/definitions/{definition_id}
Authorization: Bearer YOUR_TOKEN_HERE
```

#### Update Workflow Definition
```http
PUT /api/v1/workflows/definitions/{definition_id}
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
  "name": "Updated RFC Review Process",
  "description": "Enhanced RFC review workflow",
  "is_active": true
}
```

#### Delete Workflow Definition
```http
DELETE /api/v1/workflows/definitions/{definition_id}
Authorization: Bearer YOUR_TOKEN_HERE
```

### Workflow Instances

#### Start Workflow Instance
```http
POST /api/v1/workflows/instances
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
  "definition_id": "workflow-definition-uuid",
  "entity_id": "rfc-uuid-here",
  "entity_type": "RFC",
  "initiated_by": "user-uuid-here",
  "context": {
    "rfc_title": "New API Endpoint Implementation",
    "priority": "HIGH",
    "department": "IT"
  }
}
```

#### List Workflow Instances
```http
GET /api/v1/workflows/instances
Authorization: Bearer YOUR_TOKEN_HERE
```

**Query Parameters:**
- `entity_type`: Filter by entity type
- `entity_id`: Filter by specific entity
- `status`: Filter by workflow status
- `assigned_to`: Filter by assignee
- `limit`: Number of results
- `offset`: Pagination offset

#### Get Workflow Instance
```http
GET /api/v1/workflows/instances/{instance_id}
Authorization: Bearer YOUR_TOKEN_HERE
```

#### Update Workflow Instance
```http
PUT /api/v1/workflows/instances/{instance_id}
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
  "status": "PAUSED",
  "context": {
    "pause_reason": "Awaiting additional information"
  }
}
```

#### Cancel Workflow Instance
```http
POST /api/v1/workflows/instances/{instance_id}/cancel
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
  "reason": "Requirements changed, workflow no longer needed"
}
```

### Workflow Approvals

#### Process Approval
```http
POST /api/v1/workflows/approvals/{approval_id}/process
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
  "decision": "APPROVED",
  "comments": "All requirements met, approved for next step",
  "attachments": []
}
```

**Decision Options:** `APPROVED`, `REJECTED`, `NEEDS_INFO`

#### Get My Pending Approvals
```http
GET /api/v1/workflows/approvals/pending
Authorization: Bearer YOUR_TOKEN_HERE
```

#### Get Approval History
```http
GET /api/v1/workflows/instances/{instance_id}/approvals
Authorization: Bearer YOUR_TOKEN_HERE
```

#### Delegate Approval
```http
POST /api/v1/workflows/approvals/{approval_id}/delegate
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
  "delegate_to": "user-uuid-here",
  "reason": "Out of office until next week",
  "return_date": "2024-01-20T00:00:00Z"
}
```

### Approval Matrix

#### Create Approval Matrix
```http
POST /api/v1/workflows/approval-matrix
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
  "entity_type": "RFC",
  "name": "RFC High Priority Matrix",
  "rules": [
    {
      "condition": {
        "field": "priority",
        "operator": "EQUALS",
        "value": "HIGH"
      },
      "approvers": [
        {
          "level": 1,
          "user_ids": ["manager1-uuid", "manager2-uuid"],
          "required_count": 1
        },
        {
          "level": 2,
          "user_ids": ["director-uuid"],
          "required_count": 1
        }
      ]
    }
  ],
  "is_active": true
}
```

#### List Approval Matrices
```http
GET /api/v1/workflows/approval-matrix
Authorization: Bearer YOUR_TOKEN_HERE
```

#### Get Approval Matrix
```http
GET /api/v1/workflows/approval-matrix/{matrix_id}
Authorization: Bearer YOUR_TOKEN_HERE
```

### Workflow Integration

#### RFC Workflow Integration
```http
POST /api/v1/workflows/integrations/rfc/{rfc_id}/start
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
  "workflow_type": "REVIEW",
  "priority": "HIGH",
  "auto_assign": true
}
```

#### Task Workflow Integration
```http
POST /api/v1/workflows/integrations/task/{task_id}/start
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
  "workflow_type": "APPROVAL",
  "department": "IT"
}
```

### Webhook Configuration

#### Create Webhook
```http
POST /api/v1/workflows/webhooks
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
  "name": "RFC Status Notification",
  "url": "https://external-system.com/webhook/rfc-status",
  "events": ["WORKFLOW_COMPLETED", "APPROVAL_REQUIRED"],
  "entity_types": ["RFC"],
  "is_active": true,
  "headers": {
    "Authorization": "Bearer external-token",
    "Content-Type": "application/json"
  }
}
```

#### List Webhooks
```http
GET /api/v1/workflows/webhooks
Authorization: Bearer YOUR_TOKEN_HERE
```

#### Test Webhook
```http
POST /api/v1/workflows/webhooks/{webhook_id}/test
Authorization: Bearer YOUR_TOKEN_HERE
```

---

## 🔐 TTE Digital Signature Integration

### Certificate Management

#### Create Digital Certificate
```http
POST /api/v1/digital-signature/certificates
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
  "certificate_type": "PERSONAL",
  "tte_provider_id": "BSRE",
  "subject": {
    "common_name": "John Doe",
    "organization": "BKN",
    "organizational_unit": "IT Department",
    "country": "ID",
    "state": "DKI Jakarta",
    "locality": "Jakarta"
  },
  "validity_years": 2
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "cert-uuid-here",
    "user_id": "user-uuid",
    "certificate_type": "PERSONAL",
    "status": "ACTIVE",
    "tte_provider_id": "BSRE",
    "subject": {...},
    "validity_years": 2,
    "message": "Certificate creation is not yet implemented - this is a stub"
  }
}
```

#### List User Certificates
```http
GET /api/v1/digital-signature/certificates
Authorization: Bearer YOUR_TOKEN_HERE
```

**Query Parameters:**
- `status`: Filter by certificate status (ACTIVE, EXPIRED, REVOKED)

#### Get Certificate Details
```http
GET /api/v1/digital-signature/certificates/{certificate_id}
Authorization: Bearer YOUR_TOKEN_HERE
```

#### Revoke Certificate
```http
PUT /api/v1/digital-signature/certificates/{certificate_id}/revoke
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
  "reason": "Certificate compromised"
}
```

### Document Management

#### Upload Document for Signing
```http
POST /api/v1/digital-signature/documents
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: multipart/form-data

document: [FILE] (PDF, DOC, DOCX)
entity_type: RFC
entity_id: rfc-uuid-here
document_type: CONTRACT
title: RFC Agreement Document
description: Main agreement document for RFC implementation
required_signers: ["user1-uuid", "user2-uuid", "user3-uuid"]
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "doc-uuid-here",
    "entity_id": "rfc-uuid",
    "entity_type": "RFC",
    "file_name": "rfc-agreement.pdf",
    "file_size": 1024576,
    "document_type": "CONTRACT",
    "title": "RFC Agreement Document",
    "status": "DRAFT",
    "created_by": "user-uuid",
    "message": "Document upload is not yet implemented - this is a stub"
  }
}
```

#### List Documents
```http
GET /api/v1/digital-signature/documents
Authorization: Bearer YOUR_TOKEN_HERE
```

**Query Parameters:**
- `entity_type`: Filter by entity type
- `entity_id`: Filter by specific entity
- `status`: Filter by signature status
- `limit`: Number of results (default: 20)
- `offset`: Pagination offset

#### Get Document Details
```http
GET /api/v1/digital-signature/documents/{document_id}
Authorization: Bearer YOUR_TOKEN_HERE
```

### Document Signing

#### Sign Document
```http
POST /api/v1/digital-signature/documents/{document_id}/sign
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
  "certificate_id": "cert-uuid-here",
  "signature_type": "APPROVAL",
  "position": {
    "page": 1,
    "x": 100,
    "y": 200,
    "width": 150,
    "height": 50
  },
  "workflow_step_id": "approval-step-1"
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "signature-uuid",
    "document_id": "doc-uuid",
    "certificate_id": "cert-uuid",
    "signer_id": "user-uuid",
    "signature_type": "APPROVAL",
    "position": {...},
    "status": "SIGNED",
    "signed_at": "2024-01-01T00:00:00Z",
    "message": "Document signing is not yet implemented - this is a stub"
  }
}
```

### Signing Requests

#### Create Signing Request
```http
POST /api/v1/digital-signature/signing-requests
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
  "document_id": "doc-uuid-here",
  "signer_id": "user-uuid-here",
  "request_type": "MANUAL",
  "priority": "HIGH",
  "signing_method": "RSA_PSS",
  "signature_type": "APPROVAL",
  "position": {
    "page": 1,
    "x": 100,
    "y": 200
  },
  "instructions": "Please sign to approve the RFC implementation",
  "due_date": "2024-01-15T17:00:00Z"
}
```

#### List Signing Requests
```http
GET /api/v1/digital-signature/signing-requests
Authorization: Bearer YOUR_TOKEN_HERE
```

**Query Parameters:**
- `type`: Filter by request type (sent, received)
- `status`: Filter by request status
- `limit`: Number of results
- `offset`: Pagination offset

#### Respond to Signing Request
```http
PUT /api/v1/digital-signature/signing-requests/{request_id}/respond
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
  "action": "ACCEPT",
  "certificate_id": "cert-uuid-here",
  "response_message": "Approved - all requirements are met"
}
```

**Action Options:** `ACCEPT`, `REJECT`

### Signature Verification

#### Verify Document Signatures
```http
GET /api/v1/digital-signature/documents/{document_id}/verify
Authorization: Bearer YOUR_TOKEN_HERE
```

**Response:**
```json
{
  "success": true,
  "data": {
    "document": {
      "id": "doc-uuid"
    },
    "verification_result": {
      "document_id": "doc-uuid",
      "is_valid": true,
      "signature_count": 0,
      "verified_count": 0,
      "verification_time": "2024-01-01T00:00:00Z",
      "message": "Document verification is not yet implemented - this is a stub"
    }
  }
}
```

#### Verify Specific Signature
```http
GET /api/v1/digital-signature/signatures/{signature_id}/verify
Authorization: Bearer YOUR_TOKEN_HERE
```

#### Public Document Verification (No Auth Required)
```http
GET /api/v1/public/digital-signature/documents/{document_id}/verify
```

#### Public Signature Verification (No Auth Required)
```http
GET /api/v1/public/digital-signature/signatures/{signature_id}/verify
```

---

## 📧 Email Preferences (Supporting System)

#### Get Email Preferences
```http
GET /api/v1/email-preferences
Authorization: Bearer YOUR_TOKEN_HERE
```

#### Update Email Preferences
```http
PUT /api/v1/email-preferences
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
  "notification_types": {
    "RFC_SUBMITTED": true,
    "RFC_APPROVED": true,
    "RFC_REJECTED": false,
    "WORKFLOW_ASSIGNED": true,
    "SIGNATURE_REQUIRED": true
  },
  "frequency": "IMMEDIATE",
  "format": "HTML"
}
```

#### Test Email Delivery
```http
POST /api/v1/email-preferences/test
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
  "email": "test@bkn.go.id",
  "type": "RFC_SUBMITTED"
}
```

---

## 🔧 Common Response Formats

### Success Response
```json
{
  "success": true,
  "data": { ... },
  "message": "Optional success message"
}
```

### Error Response
```json
{
  "success": false,
  "message": "Error description",
  "error": "Detailed error information"
}
```

### Paginated Response
```json
{
  "success": true,
  "data": {
    "items": [ ... ],
    "total": 150,
    "limit": 20,
    "offset": 0,
    "has_more": true
  }
}
```

---

## 📝 Testing Notes

1. **Authentication Required**: Most endpoints require Bearer token authentication
2. **Database**: All data is stored in PostgreSQL database `psidpm`
3. **File Uploads**: Use `multipart/form-data` for document uploads
4. **UUIDs**: All ID parameters expect valid UUID format
5. **Timestamps**: Use ISO 8601 format (`2024-01-01T00:00:00Z`)

## 🏃‍♂️ Quick Start Testing Sequence

1. **Login** → Get authentication token
2. **Dashboard** → Verify basic connectivity
3. **Create Report** → Test reporting system
4. **Create Workflow** → Test workflow system
5. **Upload Document** → Test digital signature system
6. **Create Notification** → Test real-time system

This comprehensive API documentation covers all four major systems and provides complete examples for Postman testing!