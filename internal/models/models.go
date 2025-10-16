package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// User represents a system user
type User struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	Username     string     `json:"username" db:"username"`
	Email        string     `json:"email" db:"email"`
	PasswordHash string     `json:"-" db:"password_hash"` // Hidden in JSON
	FullName     string     `json:"full_name" db:"full_name"`
	Phone        *string    `json:"phone" db:"phone"`
	DepartmentID *uuid.UUID `json:"department_id" db:"department_id"`
	EmployeeID   *string    `json:"employee_id" db:"employee_id"`
	IsActive     bool       `json:"is_active" db:"is_active"`
	LastLogin    *time.Time `json:"last_login" db:"last_login"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
}

// Department represents an organizational department
type Department struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	Code        string     `json:"code" db:"code"`
	Name        string     `json:"name" db:"name"`
	Description *string    `json:"description" db:"description"`
	ParentID    *uuid.UUID `json:"parent_department_id" db:"parent_department_id"`
	IsActive    bool       `json:"is_active" db:"is_active"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

// Role represents a system role
type Role struct {
	ID          uuid.UUID              `json:"id" db:"id"`
	Code        string                 `json:"code" db:"code"`
	Name        string                 `json:"name" db:"name"`
	Description *string                `json:"description" db:"description"`
	Permissions map[string]interface{} `json:"permissions" db:"permissions"`
	CreatedAt   time.Time              `json:"created_at" db:"created_at"`
}

// UserRole represents user-role assignment
type UserRole struct {
	ID         uuid.UUID  `json:"id" db:"id"`
	UserID     uuid.UUID  `json:"user_id" db:"user_id"`
	RoleID     uuid.UUID  `json:"role_id" db:"role_id"`
	AssignedBy *uuid.UUID `json:"assigned_by" db:"assigned_by"`
	AssignedAt time.Time  `json:"assigned_at" db:"assigned_at"`
	IsActive   bool       `json:"is_active" db:"is_active"`
}

// Application represents a system application
type Application struct {
	ID                uuid.UUID              `json:"id" db:"id"`
	Code              string                 `json:"code" db:"code"`
	Name              string                 `json:"name" db:"name"`
	Description       *string                `json:"description" db:"description"`
	OwnerDepartmentID *uuid.UUID             `json:"owner_department_id" db:"owner_department_id"`
	PICUserID         *uuid.UUID             `json:"pic_user_id" db:"pic_user_id"`
	TechnologyStack   map[string]interface{} `json:"technology_stack" db:"technology_stack"`
	IsActive          bool                   `json:"is_active" db:"is_active"`
	CreatedAt         time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time              `json:"updated_at" db:"updated_at"`
}

// RFCStatus represents RFC status options
type RFCStatus struct {
	ID                uuid.UUID      `json:"id" db:"id"`
	Code              string         `json:"code" db:"code"`
	Name              string         `json:"name" db:"name"`
	Description       *string        `json:"description" db:"description"`
	SequenceOrder     int            `json:"sequence_order" db:"sequence_order"`
	IsInitial         bool           `json:"is_initial" db:"is_initial"`
	IsFinal           bool           `json:"is_final" db:"is_final"`
	IsFailureState    bool           `json:"is_failure_state" db:"is_failure_state"`
	RequiredRoleCodes pq.StringArray `json:"required_role_codes" db:"required_role_codes"`
	SLAHours          *int           `json:"sla_hours" db:"sla_hours"`
	ColorCode         *string        `json:"color_code" db:"color_code"`
	Icon              *string        `json:"icon" db:"icon"`
	CreatedAt         time.Time      `json:"created_at" db:"created_at"`
}

// RFC represents an RFC request
type RFC struct {
	ID                  uuid.UUID              `json:"id" db:"id"`
	RFCNumber           *string                `json:"rfc_number" db:"rfc_number"`
	Title               string                 `json:"title" db:"title"`
	Description         string                 `json:"description" db:"description"`
	RequestorID         uuid.UUID              `json:"requestor_id" db:"requestor_id"`
	DepartmentID        uuid.UUID              `json:"department_id" db:"department_id"`
	ApplicationID       uuid.UUID              `json:"application_id" db:"application_id"`
	ChangeTypeID        *uuid.UUID             `json:"change_type_id" db:"change_type_id"`
	PriorityID          *uuid.UUID             `json:"priority_id" db:"priority_id"`
	BusinessReason      string                 `json:"business_reason" db:"business_reason"`
	ImpactIfNotDone     string                 `json:"impact_if_not_done" db:"impact_if_not_done"`
	ImpactLevel         string                 `json:"impact_level" db:"impact_level"`
	AffectedModules     pq.StringArray         `json:"affected_modules" db:"affected_modules"`
	Dependencies        map[string]interface{} `json:"dependencies" db:"dependencies"`
	RiskAssessment      map[string]interface{} `json:"risk_assessment" db:"risk_assessment"`
	TestingStrategy     map[string]interface{} `json:"testing_strategy" db:"testing_strategy"`
	ImplementationTasks map[string]interface{} `json:"implementation_tasks" db:"implementation_tasks"`
	EstimatedStartDate  *time.Time             `json:"estimated_start_date" db:"estimated_start_date"`
	EstimatedEndDate    *time.Time             `json:"estimated_end_date" db:"estimated_end_date"`
	EstimatedHours      *int                   `json:"estimated_hours" db:"estimated_hours"`
	RollbackPlan        *string                `json:"rollback_plan" db:"rollback_plan"`
	RecoveryTimeHours   *int                   `json:"recovery_time_hours" db:"recovery_time_hours"`
	RequiredDevelopers  map[string]interface{} `json:"required_developers" db:"required_developers"`
	RequiredQA          map[string]interface{} `json:"required_qa" db:"required_qa"`
	RequiredDevops      bool                   `json:"required_devops" db:"required_devops"`
	CurrentStatusID     uuid.UUID              `json:"current_status_id" db:"current_status_id"`
	AssignedToUserID    *uuid.UUID             `json:"assigned_to_user_id" db:"assigned_to_user_id"`
	SubmittedAt         time.Time              `json:"submitted_at" db:"submitted_at"`
	ApprovedAt          *time.Time             `json:"approved_at" db:"approved_at"`
	CompletedAt         *time.Time             `json:"completed_at" db:"completed_at"`
	CreatedAt           time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time              `json:"updated_at" db:"updated_at"`
}

// RFCStatusHistory represents RFC status change history
type RFCStatusHistory struct {
	ID                       uuid.UUID  `json:"id" db:"id"`
	RFCID                    uuid.UUID  `json:"rfc_id" db:"rfc_id"`
	FromStatusID             *uuid.UUID `json:"from_status_id" db:"from_status_id"`
	ToStatusID               uuid.UUID  `json:"to_status_id" db:"to_status_id"`
	ChangedBy                uuid.UUID  `json:"changed_by" db:"changed_by"`
	ChangeReason             *string    `json:"change_reason" db:"change_reason"`
	ChangeNotes              *string    `json:"change_notes" db:"change_notes"`
	DurationInPreviousStatus *string    `json:"duration_in_previous_status" db:"duration_in_previous_status"`
	SLAMet                   *bool      `json:"sla_met" db:"sla_met"`
	AutoTransition           bool       `json:"auto_transition" db:"auto_transition"`
	CreatedAt                time.Time  `json:"created_at" db:"created_at"`
}

// DevelopmentTask represents a development task
type DevelopmentTask struct {
	ID                 uuid.UUID      `json:"id" db:"id"`
	RFCID              uuid.UUID      `json:"rfc_id" db:"rfc_id"`
	SprintID           *uuid.UUID     `json:"sprint_id" db:"sprint_id"`
	Title              string         `json:"title" db:"title"`
	Description        *string        `json:"description" db:"description"`
	TaskType           *string        `json:"task_type" db:"task_type"`
	AssignedToID       *uuid.UUID     `json:"assigned_to_id" db:"assigned_to_id"`
	AssignedByID       *uuid.UUID     `json:"assigned_by_id" db:"assigned_by_id"`
	AssignedAt         *time.Time     `json:"assigned_at" db:"assigned_at"`
	Status             string         `json:"status" db:"status"`
	EstimatedHours     *float64       `json:"estimated_hours" db:"estimated_hours"`
	ActualHours        *float64       `json:"actual_hours" db:"actual_hours"`
	ProgressPercentage int            `json:"progress_percentage" db:"progress_percentage"`
	DependsOnTaskIDs   pq.StringArray `json:"depends_on_task_ids" db:"depends_on_task_ids"`
	StartedAt          *time.Time     `json:"started_at" db:"started_at"`
	CompletedAt        *time.Time     `json:"completed_at" db:"completed_at"`
	CreatedAt          time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at" db:"updated_at"`
}

// UATSession represents a UAT session
type UATSession struct {
	ID                   uuid.UUID `json:"id" db:"id"`
	RFCID                uuid.UUID `json:"rfc_id" db:"rfc_id"`
	SessionName          string    `json:"session_name" db:"session_name"`
	Description          *string   `json:"description" db:"description"`
	ScheduledByID        uuid.UUID `json:"scheduled_by_id" db:"scheduled_by_id"`
	ScheduledDate        time.Time `json:"scheduled_date" db:"scheduled_date"`
	ScheduledTime        *string   `json:"scheduled_time" db:"scheduled_time"`
	DurationHours        *float64  `json:"duration_hours" db:"duration_hours"`
	Status               string    `json:"status" db:"status"`
	OverallResult        *string   `json:"overall_result" db:"overall_result"`
	CompletionPercentage *int      `json:"completion_percentage" db:"completion_percentage"`
	CreatedAt            time.Time `json:"created_at" db:"created_at"`
	UpdatedAt            time.Time `json:"updated_at" db:"updated_at"`
}

// UATTestCase represents a UAT test case
type UATTestCase struct {
	ID             uuid.UUID  `json:"id" db:"id"`
	UATSessionID   uuid.UUID  `json:"uat_session_id" db:"uat_session_id"`
	TestCaseNumber string     `json:"test_case_number" db:"test_case_number"`
	Title          string     `json:"title" db:"title"`
	Description    string     `json:"description" db:"description"`
	Preconditions  *string    `json:"preconditions" db:"preconditions"`
	TestSteps      []byte     `json:"test_steps" db:"test_steps"` // JSONB field
	ExpectedResult string     `json:"expected_result" db:"expected_result"`
	Priority       string     `json:"priority" db:"priority"`
	Category       *string    `json:"category" db:"category"`
	Status         string     `json:"status" db:"status"`
	ActualResult   *string    `json:"actual_result" db:"actual_result"`
	Notes          *string    `json:"notes" db:"notes"`
	TestedByID     *uuid.UUID `json:"tested_by_id" db:"tested_by_id"`
	TestedAt       *time.Time `json:"tested_at" db:"tested_at"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
}

// API Response structs
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   *string     `json:"error,omitempty"`
	Meta    *MetaData   `json:"meta,omitempty"`
}

type MetaData struct {
	Page        int  `json:"page"`
	Limit       int  `json:"limit"`
	Total       int  `json:"total"`
	TotalPages  int  `json:"total_pages"`
	HasNext     bool `json:"has_next"`
	HasPrevious bool `json:"has_previous"`
}

// Request structs
type CreateRFCRequest struct {
	Title              string                 `json:"title" binding:"required,max=255"`
	Description        string                 `json:"description" binding:"required"`
	ApplicationID      uuid.UUID              `json:"application_id" binding:"required"`
	BusinessReason     string                 `json:"business_reason" binding:"required"`
	ImpactIfNotDone    string                 `json:"impact_if_not_done" binding:"required"`
	ImpactLevel        string                 `json:"impact_level" binding:"required,oneof=HIGH MEDIUM LOW"`
	AffectedModules    []string               `json:"affected_modules"`
	Dependencies       map[string]interface{} `json:"dependencies"`
	RiskAssessment     map[string]interface{} `json:"risk_assessment"`
	TestingStrategy    map[string]interface{} `json:"testing_strategy"`
	EstimatedStartDate *time.Time             `json:"estimated_start_date"`
	EstimatedEndDate   *time.Time             `json:"estimated_end_date"`
	EstimatedHours     *int                   `json:"estimated_hours"`
	RollbackPlan       *string                `json:"rollback_plan"`
	RecoveryTimeHours  *int                   `json:"recovery_time_hours"`
}

type UpdateRFCStatusRequest struct {
	StatusID     uuid.UUID `json:"status_id" binding:"required"`
	ChangeReason string    `json:"change_reason"`
	ChangeNotes  string    `json:"change_notes"`
}

type TaskProgressRequest struct {
	ProgressPercentage  int     `json:"progress_percentage" binding:"min=0,max=100"`
	HoursWorked         float64 `json:"hours_worked" binding:"min=0"`
	WorkDescription     string  `json:"work_description" binding:"required"`
	BlockersEncountered *string `json:"blockers_encountered"`
	NextSteps           *string `json:"next_steps"`
}
