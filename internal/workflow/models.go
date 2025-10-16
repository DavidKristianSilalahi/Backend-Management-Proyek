package workflow

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// WorkflowDefinition represents a workflow template
type WorkflowDefinition struct {
	ID              uuid.UUID             `json:"id" db:"id"`
	Name            string                `json:"name" db:"name"`
	Description     string                `json:"description" db:"description"`
	Category        string                `json:"category" db:"category"`
	Version         int                   `json:"version" db:"version"`
	IsActive        bool                  `json:"is_active" db:"is_active"`
	DefaultSLAHours int                   `json:"default_sla_hours" db:"default_sla_hours"`
	Conditions      []Condition           `json:"conditions" db:"conditions"`
	Steps           []WorkflowStep        `json:"steps" db:"steps"`
	SLA             SLAConfig             `json:"sla" db:"sla"`
	Metadata        map[string]interface{} `json:"metadata" db:"metadata"`
	Permissions     []WorkflowPermission  `json:"permissions" db:"permissions"`
	CreatedBy       uuid.UUID             `json:"created_by" db:"created_by"`
	CreatedAt       time.Time             `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time             `json:"updated_at" db:"updated_at"`
}

// WorkflowStep represents a single step in workflow
type WorkflowStep struct {
	ID               string            `json:"id"`
	Name             string            `json:"name"`
	Type             StepType          `json:"type"`
	RequiredRoles    []string          `json:"required_roles"`
	RequiredUsers    []uuid.UUID       `json:"required_users,omitempty"`
	ApprovalCount    int               `json:"approval_count"`
	IsParallel       bool              `json:"is_parallel"`
	AutoAdvance      bool              `json:"auto_advance"`
	Conditions       []StepCondition   `json:"conditions,omitempty"`
	NextSteps        []string          `json:"next_steps"`
	OnApprove        []Action          `json:"on_approve,omitempty"`
	OnReject         []Action          `json:"on_reject,omitempty"`
	SLAHours         int               `json:"sla_hours"`
	EscalationRules  []EscalationRule  `json:"escalation_rules,omitempty"`
	NotificationTemplate string        `json:"notification_template,omitempty"`
}

// StepType defines the type of workflow step
type StepType string

const (
	StepTypeApproval     StepType = "APPROVAL"
	StepTypeReview       StepType = "REVIEW"
	StepTypeValidation   StepType = "VALIDATION"
	StepTypeNotification StepType = "NOTIFICATION"
	StepTypeCondition    StepType = "CONDITION"
	StepTypeParallel     StepType = "PARALLEL"
	StepTypeEnd          StepType = "END"
)

// Condition represents workflow trigger conditions
type Condition struct {
	Field    string      `json:"field"`
	Operator string      `json:"operator"`
	Value    interface{} `json:"value"`
	LogicOp  string      `json:"logic_op,omitempty"` // AND, OR
}

// StepCondition for conditional routing within workflow
type StepCondition struct {
	Expression string `json:"expression"`
	NextStep   string `json:"next_step"`
}

// Action represents actions to perform on workflow events
type Action struct {
	Type       ActionType             `json:"type"`
	Parameters map[string]interface{} `json:"parameters"`
}

// ActionType defines available workflow actions
type ActionType string

const (
	ActionSendEmail        ActionType = "SEND_EMAIL"
	ActionSendNotification ActionType = "SEND_NOTIFICATION"
	ActionUpdateField      ActionType = "UPDATE_FIELD"
	ActionCreateTask       ActionType = "CREATE_TASK"
	ActionWebhook          ActionType = "WEBHOOK"
	ActionScript           ActionType = "SCRIPT"
)

// SLAConfig defines SLA settings for workflow
type SLAConfig struct {
	TotalHours     int                  `json:"total_hours"`
	BusinessHours  bool                 `json:"business_hours_only"`
	Holidays       []time.Time          `json:"holidays,omitempty"`
	Notifications  []SLANotification    `json:"notifications"`
	EscalationPath []EscalationLevel    `json:"escalation_path"`
}

// SLANotification for SLA breach warnings
type SLANotification struct {
	PercentThreshold int      `json:"percent_threshold"`
	Recipients       []string `json:"recipients"`
	Template         string   `json:"template"`
}

// EscalationLevel defines escalation hierarchy
type EscalationLevel struct {
	Level       int         `json:"level"`
	Hours       int         `json:"hours"`
	Recipients  []uuid.UUID `json:"recipients"`
	Actions     []Action    `json:"actions"`
}

// EscalationRule for step-level escalations
type EscalationRule struct {
	Hours      int         `json:"hours"`
	Recipients []uuid.UUID `json:"recipients"`
	Actions    []Action    `json:"actions"`
}

// WorkflowInstance represents an active workflow execution
type WorkflowInstance struct {
	ID                uuid.UUID                `json:"id" db:"id"`
	DefinitionID      uuid.UUID                `json:"definition_id" db:"definition_id"`
	EntityID          uuid.UUID                `json:"entity_id" db:"entity_id"`
	EntityType        string                   `json:"entity_type" db:"entity_type"`
	CurrentStep       string                   `json:"current_step" db:"current_step"`
	Status            WorkflowStatus           `json:"status" db:"status"`
	Context           map[string]interface{}   `json:"context" db:"context"`
	StepStates        map[string]StepState     `json:"step_states" db:"step_states"`
	StartedAt         time.Time                `json:"started_at" db:"started_at"`
	CompletedAt       *time.Time               `json:"completed_at" db:"completed_at"`
	SLABreached       bool                     `json:"sla_breached" db:"sla_breached"`
	SLABreachedAt     *time.Time               `json:"sla_breached_at" db:"sla_breached_at"`
	CreatedBy         uuid.UUID                `json:"created_by" db:"created_by"`
	CreatedAt         time.Time                `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time                `json:"updated_at" db:"updated_at"`
}

// WorkflowStatus represents the status of workflow instance
type WorkflowStatus string

const (
	StatusPending   WorkflowStatus = "PENDING"
	StatusActive    WorkflowStatus = "ACTIVE"
	StatusCompleted WorkflowStatus = "COMPLETED"
	StatusRejected  WorkflowStatus = "REJECTED"
	StatusCanceled  WorkflowStatus = "CANCELED"
	StatusEscalated WorkflowStatus = "ESCALATED"
)

// StepState represents the state of a workflow step
type StepState struct {
	Status       StepStatus        `json:"status"`
	Approvals    []Approval        `json:"approvals"`
	StartedAt    *time.Time        `json:"started_at"`
	CompletedAt  *time.Time        `json:"completed_at"`
	SLADeadline  *time.Time        `json:"sla_deadline"`
	Escalations  []EscalationEvent `json:"escalations"`
	Metadata     map[string]interface{} `json:"metadata"`
}

// StepStatus represents status of individual workflow step
type StepStatus string

const (
	StepStatusPending    StepStatus = "PENDING"
	StepStatusActive     StepStatus = "ACTIVE"
	StepStatusCompleted  StepStatus = "COMPLETED"
	StepStatusSkipped    StepStatus = "SKIPPED"
	StepStatusRejected   StepStatus = "REJECTED"
	StepStatusEscalated  StepStatus = "ESCALATED"
)

// Approval represents an approval action
type Approval struct {
	ID          uuid.UUID   `json:"id"`
	UserID      uuid.UUID   `json:"user_id"`
	UserName    string      `json:"user_name"`
	Action      ApprovalAction `json:"action"`
	Comments    string      `json:"comments"`
	CreatedAt   time.Time   `json:"created_at"`
	IPAddress   string      `json:"ip_address,omitempty"`
	UserAgent   string      `json:"user_agent,omitempty"`
}

// ApprovalAction represents approval actions
type ApprovalAction string

const (
	ActionApprove  ApprovalAction = "APPROVE"
	ActionReject   ApprovalAction = "REJECT"
	ActionDelegate ApprovalAction = "DELEGATE"
	ActionRequest  ApprovalAction = "REQUEST_INFO"
)

// IsValid checks if the approval action is valid
func (a ApprovalAction) IsValid() bool {
	switch a {
	case ActionApprove, ActionReject, ActionDelegate, ActionRequest:
		return true
	default:
		return false
	}
}

// WorkflowPriority represents the priority level of a workflow
type WorkflowPriority string

const (
	PriorityLow      WorkflowPriority = "LOW"
	PriorityNormal   WorkflowPriority = "NORMAL"
	PriorityHigh     WorkflowPriority = "HIGH"
	PriorityCritical WorkflowPriority = "CRITICAL"
)

// SLAStatus represents the SLA status of a workflow
type SLAStatus string

const (
	SLAStatusOnTime     SLAStatus = "ON_TIME"
	SLAStatusNearBreach SLAStatus = "NEAR_BREACH"  
	SLAStatusBreached   SLAStatus = "BREACHED"
)

// EscalationEvent represents an escalation occurrence
type EscalationEvent struct {
	Level      int         `json:"level"`
	TriggeredAt time.Time  `json:"triggered_at"`
	Recipients []uuid.UUID `json:"recipients"`
	Actions    []Action    `json:"actions"`
	Resolved   bool        `json:"resolved"`
}

// WorkflowHistory represents workflow execution history
type WorkflowHistory struct {
	ID           uuid.UUID              `json:"id" db:"id"`
	InstanceID   uuid.UUID              `json:"instance_id" db:"instance_id"`
	StepID       string                 `json:"step_id" db:"step_id"`
	Action       string                 `json:"action" db:"action"`
	UserID       *uuid.UUID             `json:"user_id" db:"user_id"`
	UserName     string                 `json:"user_name" db:"user_name"`
	Comments     string                 `json:"comments" db:"comments"`
	FromStatus   string                 `json:"from_status" db:"from_status"`
	ToStatus     string                 `json:"to_status" db:"to_status"`
	Metadata     map[string]interface{} `json:"metadata" db:"metadata"`
	CreatedAt    time.Time              `json:"created_at" db:"created_at"`
}

// ApprovalMatrix defines approval requirements based on conditions
type ApprovalMatrix struct {
	ID          uuid.UUID             `json:"id" db:"id"`
	Name        string                `json:"name" db:"name"`
	Description string                `json:"description" db:"description"`
	Priority    int                   `json:"priority" db:"priority"`
	Conditions  []MatrixCondition     `json:"conditions" db:"conditions"`
	Approvers   []ApproverRequirement `json:"approvers" db:"approvers"`
	IsActive    bool                  `json:"is_active" db:"is_active"`
	CreatedBy   uuid.UUID             `json:"created_by" db:"created_by"`
	CreatedAt   time.Time             `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time             `json:"updated_at" db:"updated_at"`
}

// MatrixCondition for approval matrix matching
type MatrixCondition struct {
	Field    string      `json:"field"`
	Operator string      `json:"operator"`
	Value    interface{} `json:"value"`
}

// ApproverRequirement defines who can approve
type ApproverRequirement struct {
	Type         ApproverType `json:"type"`
	RoleID       *uuid.UUID   `json:"role_id,omitempty"`
	UserID       *uuid.UUID   `json:"user_id,omitempty"`
	DepartmentID *uuid.UUID   `json:"department_id,omitempty"`
	MinCount     int          `json:"min_count"`
	IsRequired   bool         `json:"is_required"`
	Order        int          `json:"order"`
}

// ApprovalCondition defines conditions for approval matrix matching
type ApprovalCondition = MatrixCondition

// ApprovalLevel defines approval levels in matrix
type ApprovalLevel struct {
	Level         int                   `json:"level"`
	Name          string                `json:"name"`
	Description   string                `json:"description"`
	RequiredCount int                   `json:"required_count"`
	IsParallel    bool                  `json:"is_parallel"`
	Approvers     []ApproverRequirement `json:"approvers"`
	SLAHours      int                   `json:"sla_hours"`
}

// WorkflowPermission defines permissions for workflow access
type WorkflowPermission struct {
	ID       uuid.UUID         `json:"id"`
	Type     PermissionType    `json:"type"`
	RoleID   *uuid.UUID        `json:"role_id,omitempty"`
	UserID   *uuid.UUID        `json:"user_id,omitempty"`
	Actions  []PermissionAction `json:"actions"`
}

// PermissionType represents permission types
type PermissionType string

const (
	PermissionTypeRole PermissionType = "ROLE"
	PermissionTypeUser PermissionType = "USER"
)

// PermissionAction represents allowed actions
type PermissionAction string

const (
	PermissionView     PermissionAction = "VIEW"
	PermissionStart    PermissionAction = "START"
	PermissionApprove  PermissionAction = "APPROVE"
	PermissionCancel   PermissionAction = "CANCEL"
	PermissionDelegate PermissionAction = "DELEGATE"
)

// ApproverType defines types of approvers
type ApproverType string

const (
	ApproverTypeRole       ApproverType = "ROLE"
	ApproverTypeUser       ApproverType = "USER"
	ApproverTypeDepartment ApproverType = "DEPARTMENT"
	ApproverTypeManager    ApproverType = "MANAGER"
	ApproverTypeAny        ApproverType = "ANY"
)



// WorkflowMetrics for monitoring and analytics
type WorkflowMetrics struct {
	DefinitionID      uuid.UUID `json:"definition_id"`
	DefinitionName    string    `json:"definition_name"`
	TotalInstances    int       `json:"total_instances"`
	CompletedCount    int       `json:"completed_count"`
	RejectedCount     int       `json:"rejected_count"`
	EscalatedCount    int       `json:"escalated_count"`
	AvgCompletionTime float64   `json:"avg_completion_time_hours"`
	SLABreachCount    int       `json:"sla_breach_count"`
	SLAComplianceRate float64   `json:"sla_compliance_rate"`
}

// Custom JSON marshal/unmarshal for complex fields
func (wd *WorkflowDefinition) MarshalConditions() ([]byte, error) {
	return json.Marshal(wd.Conditions)
}

func (wd *WorkflowDefinition) UnmarshalConditions(data []byte) error {
	return json.Unmarshal(data, &wd.Conditions)
}

func (wd *WorkflowDefinition) MarshalSteps() ([]byte, error) {
	return json.Marshal(wd.Steps)
}

func (wd *WorkflowDefinition) UnmarshalSteps(data []byte) error {
	return json.Unmarshal(data, &wd.Steps)
}

func (wd *WorkflowDefinition) MarshalSLA() ([]byte, error) {
	return json.Marshal(wd.SLA)
}

func (wd *WorkflowDefinition) UnmarshalSLA(data []byte) error {
	return json.Unmarshal(data, &wd.SLA)
}

// Helper methods for workflow validation
func (wd *WorkflowDefinition) ValidateDefinition() error {
	if wd.Name == "" {
		return fmt.Errorf("workflow name is required")
	}
	
	if len(wd.Steps) == 0 {
		return fmt.Errorf("workflow must have at least one step")
	}
	
	// Validate step references
	stepIDs := make(map[string]bool)
	for _, step := range wd.Steps {
		if step.ID == "" {
			return fmt.Errorf("step ID is required")
		}
		stepIDs[step.ID] = true
	}
	
	// Validate next step references
	for _, step := range wd.Steps {
		for _, nextStep := range step.NextSteps {
			if !stepIDs[nextStep] && nextStep != "END" {
				return fmt.Errorf("invalid next step reference: %s", nextStep)
			}
		}
	}
	
	return nil
}

func (wi *WorkflowInstance) GetCurrentStepState() *StepState {
	if state, exists := wi.StepStates[wi.CurrentStep]; exists {
		return &state
	}
	return nil
}

func (wi *WorkflowInstance) IsCompleted() bool {
	return wi.Status == StatusCompleted || wi.Status == StatusRejected || wi.Status == StatusCanceled
}

func (wi *WorkflowInstance) IsSLABreached() bool {
	return wi.SLABreached || wi.SLABreachedAt != nil
}

// Business rules validation
func (ss *StepState) CanUserApprove(userID uuid.UUID, roles []string, step *WorkflowStep) bool {
	// Check if user already approved/rejected
	for _, approval := range ss.Approvals {
		if approval.UserID == userID {
			return false
		}
	}
	
	// Check role requirements
	if len(step.RequiredRoles) > 0 {
		hasRole := false
		for _, userRole := range roles {
			for _, requiredRole := range step.RequiredRoles {
				if userRole == requiredRole {
					hasRole = true
					break
				}
			}
		}
		if !hasRole {
			return false
		}
	}
	
	// Check specific user requirements
	if len(step.RequiredUsers) > 0 {
		hasUser := false
		for _, requiredUser := range step.RequiredUsers {
			if requiredUser == userID {
				hasUser = true
				break
			}
		}
		if !hasUser {
			return false
		}
	}
	
	return true
}

func (ss *StepState) IsApprovalComplete(step *WorkflowStep) bool {
	approvalCount := 0
	for _, approval := range ss.Approvals {
		if approval.Action == ActionApprove {
			approvalCount++
		}
	}
	
	return approvalCount >= step.ApprovalCount
}

func (ss *StepState) IsRejected() bool {
	for _, approval := range ss.Approvals {
		if approval.Action == ActionReject {
			return true
		}
	}
	return false
}