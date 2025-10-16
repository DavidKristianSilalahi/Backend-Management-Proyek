package workflow

import (
	"fmt"
	
	"github.com/google/uuid"
)

// CreateWorkflowDefinitionRequest represents request to create workflow definition
type CreateWorkflowDefinitionRequest struct {
	Name           string                 `json:"name" binding:"required,min=3,max=100"`
	Description    string                 `json:"description" binding:"max=500"`
	Category       string                 `json:"category" binding:"required"`
	Steps          []WorkflowStep         `json:"steps" binding:"required,min=1"`
	IsActive       bool                   `json:"is_active"`
	DefaultSLAHours int                   `json:"default_sla_hours" binding:"min=1,max=8760"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
	Permissions    []WorkflowPermission   `json:"permissions,omitempty"`
}

// UpdateWorkflowDefinitionRequest represents request to update workflow definition
type UpdateWorkflowDefinitionRequest struct {
	Name           *string                `json:"name,omitempty" binding:"omitempty,min=3,max=100"`
	Description    *string                `json:"description,omitempty" binding:"omitempty,max=500"`
	Category       *string                `json:"category,omitempty"`
	Steps          []WorkflowStep         `json:"steps,omitempty" binding:"omitempty,min=1"`
	IsActive       *bool                  `json:"is_active,omitempty"`
	DefaultSLAHours *int                  `json:"default_sla_hours,omitempty" binding:"omitempty,min=1,max=8760"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
	Permissions    []WorkflowPermission   `json:"permissions,omitempty"`
}

// StartWorkflowRequest represents request to start workflow
type StartWorkflowRequest struct {
	DefinitionID uuid.UUID              `json:"definition_id" binding:"required"`
	EntityID     uuid.UUID              `json:"entity_id" binding:"required"`
	EntityType   string                 `json:"entity_type" binding:"required"`
	Context      map[string]interface{} `json:"context,omitempty"`
	Priority     *WorkflowPriority      `json:"priority,omitempty"`
	SLAOverride  *int                   `json:"sla_override,omitempty" binding:"omitempty,min=1,max=8760"`
}

// StartWorkflowFromMatrixRequest represents request to start workflow from approval matrix
type StartWorkflowFromMatrixRequest struct {
	EntityID   uuid.UUID              `json:"entity_id" binding:"required"`
	EntityType string                 `json:"entity_type" binding:"required"`
	Context    map[string]interface{} `json:"context" binding:"required"`
	Priority   *WorkflowPriority      `json:"priority,omitempty"`
}

// ProcessApprovalRequest represents request to process approval
type ProcessApprovalRequest struct {
	Action   ApprovalAction         `json:"action" binding:"required"`
	Comments string                 `json:"comments" binding:"max=1000"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// BulkApprovalRequest represents request for bulk approval processing
type BulkApprovalRequest struct {
	InstanceIDs []uuid.UUID            `json:"instance_ids" binding:"required,min=1,max=50"`
	Action      ApprovalAction         `json:"action" binding:"required"`
	Comments    string                 `json:"comments" binding:"max=1000"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// BulkApprovalResponse represents response for bulk approval
type BulkApprovalResponse struct {
	TotalProcessed int                    `json:"total_processed"`
	Successful     []uuid.UUID            `json:"successful"`
	Failed         []BulkApprovalFailure  `json:"failed"`
}

// BulkApprovalFailure represents failed bulk approval
type BulkApprovalFailure struct {
	InstanceID uuid.UUID `json:"instance_id"`
	Error      string    `json:"error"`
}

// WorkflowSearchRequest represents search request for workflows
type WorkflowSearchRequest struct {
	Query        string                 `json:"query" binding:"max=255"`
	Status       []WorkflowStatus       `json:"status,omitempty"`
	Priority     []WorkflowPriority     `json:"priority,omitempty"`
	EntityType   []string               `json:"entity_type,omitempty"`
	Category     []string               `json:"category,omitempty"`
	CreatedBy    []uuid.UUID            `json:"created_by,omitempty"`
	AssignedTo   []uuid.UUID            `json:"assigned_to,omitempty"`
	DateFrom     *string                `json:"date_from,omitempty"`
	DateTo       *string                `json:"date_to,omitempty"`
	SLABreach    *bool                  `json:"sla_breach,omitempty"`
	Tags         []string               `json:"tags,omitempty"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
	Limit        int                    `json:"limit" binding:"min=1,max=100"`
	Offset       int                    `json:"offset" binding:"min=0"`
	SortBy       string                 `json:"sort_by" binding:"omitempty,oneof=created_at updated_at priority status sla_due_date"`
	SortOrder    string                 `json:"sort_order" binding:"omitempty,oneof=asc desc"`
}

// ApprovalMatrixTestRequest represents request to test approval matrix
type ApprovalMatrixTestRequest struct {
	EntityType string                 `json:"entity_type" binding:"required"`
	Context    map[string]interface{} `json:"context" binding:"required"`
}

// WorkflowMetricsRequest represents request for workflow metrics
type WorkflowMetricsRequest struct {
	DateFrom   *string  `json:"date_from,omitempty"`
	DateTo     *string  `json:"date_to,omitempty"`
	Category   []string `json:"category,omitempty"`
	EntityType []string `json:"entity_type,omitempty"`
	GroupBy    string   `json:"group_by" binding:"omitempty,oneof=day week month category entity_type status"`
}

// DelegateApprovalRequest represents request to delegate approval
type DelegateApprovalRequest struct {
	DelegateToID uuid.UUID `json:"delegate_to_id" binding:"required"`
	Reason       string    `json:"reason" binding:"required,max=500"`
	StartDate    *string   `json:"start_date,omitempty"`
	EndDate      *string   `json:"end_date,omitempty"`
}

// EscalateWorkflowRequest represents request to escalate workflow
type EscalateWorkflowRequest struct {
	EscalateToID uuid.UUID `json:"escalate_to_id" binding:"required"`
	Reason       string    `json:"reason" binding:"required,max=500"`
	Urgent       bool      `json:"urgent"`
}

// WorkflowCommentRequest represents request to add comment to workflow
type WorkflowCommentRequest struct {
	Comment    string                 `json:"comment" binding:"required,max=1000"`
	IsInternal bool                   `json:"is_internal"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

// WorkflowAttachmentRequest represents request to add attachment to workflow
type WorkflowAttachmentRequest struct {
	FileName    string `json:"file_name" binding:"required,max=255"`
	FileSize    int64  `json:"file_size" binding:"required,min=1"`
	ContentType string `json:"content_type" binding:"required"`
	Description string `json:"description" binding:"max=500"`
}

// WorkflowNotificationRequest represents request for workflow notifications
type WorkflowNotificationRequest struct {
	UserIDs     []uuid.UUID `json:"user_ids" binding:"required"`
	Subject     string      `json:"subject" binding:"required,max=255"`
	Message     string      `json:"message" binding:"required,max=1000"`
	NotifyEmail bool        `json:"notify_email"`
	NotifyPush  bool        `json:"notify_push"`
}

// CreateApprovalMatrixRequest represents request to create approval matrix
type CreateApprovalMatrixRequest struct {
	Name        string                  `json:"name" binding:"required,min=3,max=100"`
	Description string                  `json:"description" binding:"max=500"`
	EntityType  string                  `json:"entity_type" binding:"required"`
	Conditions  []ApprovalCondition     `json:"conditions" binding:"required"`
	Levels      []ApprovalLevel         `json:"levels" binding:"required,min=1"`
	IsActive    bool                    `json:"is_active"`
	Priority    int                     `json:"priority" binding:"min=1,max=100"`
	Metadata    map[string]interface{}  `json:"metadata,omitempty"`
}

// UpdateApprovalMatrixRequest represents request to update approval matrix
type UpdateApprovalMatrixRequest struct {
	Name        *string                 `json:"name,omitempty" binding:"omitempty,min=3,max=100"`
	Description *string                 `json:"description,omitempty" binding:"omitempty,max=500"`
	EntityType  *string                 `json:"entity_type,omitempty"`
	Conditions  []ApprovalCondition     `json:"conditions,omitempty"`
	Levels      []ApprovalLevel         `json:"levels,omitempty" binding:"omitempty,min=1"`
	IsActive    *bool                   `json:"is_active,omitempty"`
	Priority    *int                    `json:"priority,omitempty" binding:"omitempty,min=1,max=100"`
	Metadata    map[string]interface{}  `json:"metadata,omitempty"`
}

// WorkflowTemplateRequest represents request for workflow template operations
type WorkflowTemplateRequest struct {
	TemplateName string                 `json:"template_name" binding:"required"`
	Parameters   map[string]interface{} `json:"parameters,omitempty"`
}

// Response models

// WorkflowInstanceResponse represents workflow instance with additional data
type WorkflowInstanceResponse struct {
	*WorkflowInstance
	Definition      *WorkflowDefinition  `json:"definition,omitempty"`
	CurrentApprovers []UserInfo          `json:"current_approvers,omitempty"`
	History         []WorkflowHistory    `json:"history,omitempty"`
	Comments        []WorkflowComment    `json:"comments,omitempty"`
	Attachments     []WorkflowAttachment `json:"attachments,omitempty"`
	SLAStatus       SLAStatusInfo        `json:"sla_status"`
}

// PendingApprovalResponse represents pending approval with context
type PendingApprovalResponse struct {
	InstanceID      uuid.UUID            `json:"instance_id"`
	WorkflowName    string               `json:"workflow_name"`
	EntityType      string               `json:"entity_type"`
	EntityID        uuid.UUID            `json:"entity_id"`
	CurrentStep     string               `json:"current_step"`
	StepType        StepType             `json:"step_type"`
	Priority        WorkflowPriority     `json:"priority"`
	Status          WorkflowStatus       `json:"status"`
	CreatedAt       string               `json:"created_at"`
	SLADueDate      *string              `json:"sla_due_date,omitempty"`
	SLAStatus       SLAStatus            `json:"sla_status"`
	RequesterInfo   UserInfo             `json:"requester_info"`
	Context         map[string]interface{} `json:"context,omitempty"`
	CanApprove      bool                 `json:"can_approve"`
	CanDelegate     bool                 `json:"can_delegate"`
}

// WorkflowMetricsResponse represents workflow analytics data
type WorkflowMetricsResponse struct {
	Overview        MetricsOverview       `json:"overview"`
	StatusBreakdown map[string]int        `json:"status_breakdown"`
	SLAMetrics      SLAMetrics            `json:"sla_metrics"`
	TrendData       []MetricsTrend        `json:"trend_data,omitempty"`
	TopCategories   []CategoryMetrics     `json:"top_categories"`
	PerformanceData PerformanceMetrics    `json:"performance"`
}

// Supporting types for responses

// UserInfo represents user information in responses
type UserInfo struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Email    string    `json:"email"`
	Role     string    `json:"role,omitempty"`
	Position string    `json:"position,omitempty"`
}

// SLAStatusInfo provides detailed SLA information
type SLAStatusInfo struct {
	Status        SLAStatus `json:"status"`
	DueDate       *string   `json:"due_date,omitempty"`
	TimeRemaining *int      `json:"time_remaining,omitempty"` // minutes
	BreachTime    *string   `json:"breach_time,omitempty"`
}

// WorkflowComment represents comments on workflow
type WorkflowComment struct {
	ID         uuid.UUID              `json:"id"`
	InstanceID uuid.UUID              `json:"instance_id"`
	UserID     uuid.UUID              `json:"user_id"`
	UserInfo   UserInfo               `json:"user_info"`
	Comment    string                 `json:"comment"`
	IsInternal bool                   `json:"is_internal"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt  string                 `json:"created_at"`
}

// WorkflowAttachment represents attachments on workflow
type WorkflowAttachment struct {
	ID          uuid.UUID `json:"id"`
	InstanceID  uuid.UUID `json:"instance_id"`
	FileName    string    `json:"file_name"`
	FileSize    int64     `json:"file_size"`
	ContentType string    `json:"content_type"`
	Description string    `json:"description,omitempty"`
	UploadedBy  UserInfo  `json:"uploaded_by"`
	UploadedAt  string    `json:"uploaded_at"`
	DownloadURL string    `json:"download_url"`
}

// Metrics types

// MetricsOverview provides high-level metrics
type MetricsOverview struct {
	TotalWorkflows     int     `json:"total_workflows"`
	ActiveWorkflows    int     `json:"active_workflows"`
	CompletedWorkflows int     `json:"completed_workflows"`
	OverdueWorkflows   int     `json:"overdue_workflows"`
	AvgProcessingTime  float64 `json:"avg_processing_time_hours"`
	SLAComplianceRate  float64 `json:"sla_compliance_rate"`
}

// SLAMetrics provides SLA-related metrics
type SLAMetrics struct {
	OnTime      int     `json:"on_time"`
	NearBreach  int     `json:"near_breach"`
	Breached    int     `json:"breached"`
	ComplianceRate float64 `json:"compliance_rate"`
}

// MetricsTrend represents trend data point
type MetricsTrend struct {
	Date      string `json:"date"`
	Count     int    `json:"count"`
	Completed int    `json:"completed"`
	SLABreach int    `json:"sla_breach"`
}

// CategoryMetrics represents metrics by category
type CategoryMetrics struct {
	Category string  `json:"category"`
	Count    int     `json:"count"`
	AvgTime  float64 `json:"avg_time_hours"`
}

// PerformanceMetrics represents performance data
type PerformanceMetrics struct {
	FastestWorkflow  float64 `json:"fastest_workflow_hours"`
	SlowestWorkflow  float64 `json:"slowest_workflow_hours"`
	MedianTime       float64 `json:"median_time_hours"`
	P95Time          float64 `json:"p95_time_hours"`
}

// Validation helpers

// Validate validates CreateWorkflowDefinitionRequest
func (r *CreateWorkflowDefinitionRequest) Validate() error {
	if len(r.Steps) == 0 {
		return NewValidationError("steps", "At least one step is required")
	}

	for i, step := range r.Steps {
		if step.Name == "" {
			return NewValidationError("steps", "Step %d: name is required", i)
		}
		if step.Type == "" {
			return NewValidationError("steps", "Step %d: type is required", i)
		}
	}

	return nil
}

// Validate validates StartWorkflowRequest
func (r *StartWorkflowRequest) Validate() error {
	if r.DefinitionID == uuid.Nil {
		return NewValidationError("definition_id", "Definition ID is required")
	}
	if r.EntityID == uuid.Nil {
		return NewValidationError("entity_id", "Entity ID is required")
	}
	if r.EntityType == "" {
		return NewValidationError("entity_type", "Entity type is required")
	}
	return nil
}

// Validate validates ProcessApprovalRequest
func (r *ProcessApprovalRequest) Validate() error {
	if r.Action == "" {
		return NewValidationError("action", "Action is required")
	}
	if !r.Action.IsValid() {
		return NewValidationError("action", "Invalid action")
	}
	return nil
}

// Error types

// ValidationError represents validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e ValidationError) Error() string {
	return e.Message
}

// NewValidationError creates new validation error
func NewValidationError(field, format string, args ...interface{}) *ValidationError {
	return &ValidationError{
		Field:   field,
		Message: fmt.Sprintf(format, args...),
	}
}