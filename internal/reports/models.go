package reports

import (
	"time"

	"github.com/google/uuid"
)

// ReportType represents the type of report
type ReportType string

const (
	ReportTypeRFCSummary     ReportType = "RFC_SUMMARY"
	ReportTypeTaskProgress   ReportType = "TASK_PROGRESS"
	ReportTypeUATResults     ReportType = "UAT_RESULTS"
	ReportTypeSystemAnalytics ReportType = "SYSTEM_ANALYTICS"
	ReportTypeUserActivity   ReportType = "USER_ACTIVITY"
	ReportTypeDepartmental   ReportType = "DEPARTMENTAL"
	ReportTypeCompliance     ReportType = "COMPLIANCE"
	ReportTypeCustom         ReportType = "CUSTOM"
)

// ReportFormat represents the output format of a report
type ReportFormat string

const (
	FormatPDF   ReportFormat = "PDF"
	FormatExcel ReportFormat = "EXCEL"
	FormatCSV   ReportFormat = "CSV"
	FormatJSON  ReportFormat = "JSON"
)

// ReportFrequency represents how often a report is generated
type ReportFrequency string

const (
	FrequencyOnDemand ReportFrequency = "ON_DEMAND"
	FrequencyDaily    ReportFrequency = "DAILY"
	FrequencyWeekly   ReportFrequency = "WEEKLY"
	FrequencyMonthly  ReportFrequency = "MONTHLY"
	FrequencyQuarterly ReportFrequency = "QUARTERLY"
	FrequencyYearly   ReportFrequency = "YEARLY"
)

// ReportStatus represents the status of report generation
type ReportStatus string

const (
	StatusPending   ReportStatus = "PENDING"
	StatusGenerating ReportStatus = "GENERATING"
	StatusCompleted ReportStatus = "COMPLETED"
	StatusFailed    ReportStatus = "FAILED"
	StatusScheduled ReportStatus = "SCHEDULED"
)

// Report represents a generated or scheduled report
type Report struct {
	ID            uuid.UUID                `json:"id" db:"id"`
	Name          string                   `json:"name" db:"name"`
	Description   string                   `json:"description" db:"description"`
	Type          ReportType               `json:"type" db:"type"`
	Format        ReportFormat             `json:"format" db:"format"`
	Status        ReportStatus             `json:"status" db:"status"`
	Parameters    map[string]interface{}   `json:"parameters" db:"parameters"`
	Filters       map[string]interface{}   `json:"filters" db:"filters"`
	GeneratedBy   uuid.UUID                `json:"generated_by" db:"generated_by"`
	FilePath      *string                  `json:"file_path,omitempty" db:"file_path"`
	FileSize      *int64                   `json:"file_size,omitempty" db:"file_size"`
	DownloadURL   *string                  `json:"download_url,omitempty" db:"download_url"`
	ExpiresAt     *time.Time               `json:"expires_at,omitempty" db:"expires_at"`
	GeneratedAt   *time.Time               `json:"generated_at,omitempty" db:"generated_at"`
	ErrorMessage  *string                  `json:"error_message,omitempty" db:"error_message"`
	CreatedAt     time.Time                `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time                `json:"updated_at" db:"updated_at"`
	
	// Joined fields
	GeneratedByName *string `json:"generated_by_name,omitempty" db:"generated_by_name"`
}

// ReportTemplate represents a reusable report template
type ReportTemplate struct {
	ID            uuid.UUID                `json:"id" db:"id"`
	Name          string                   `json:"name" db:"name"`
	Description   string                   `json:"description" db:"description"`
	Type          ReportType               `json:"type" db:"type"`
	DefaultFormat ReportFormat             `json:"default_format" db:"default_format"`
	Parameters    map[string]interface{}   `json:"parameters" db:"parameters"`
	Filters       map[string]interface{}   `json:"filters" db:"filters"`
	IsActive      bool                     `json:"is_active" db:"is_active"`
	IsPublic      bool                     `json:"is_public" db:"is_public"`
	CreatedBy     uuid.UUID                `json:"created_by" db:"created_by"`
	CreatedAt     time.Time                `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time                `json:"updated_at" db:"updated_at"`
	
	// Joined fields
	CreatedByName *string `json:"created_by_name,omitempty" db:"created_by_name"`
}

// ScheduledReport represents a scheduled recurring report
type ScheduledReport struct {
	ID            uuid.UUID                `json:"id" db:"id"`
	Name          string                   `json:"name" db:"name"`
	Description   string                   `json:"description" db:"description"`
	TemplateID    uuid.UUID                `json:"template_id" db:"template_id"`
	Frequency     ReportFrequency          `json:"frequency" db:"frequency"`
	CronExpression *string                 `json:"cron_expression,omitempty" db:"cron_expression"`
	Parameters    map[string]interface{}   `json:"parameters" db:"parameters"`
	Recipients    []string                 `json:"recipients" db:"recipients"`
	IsActive      bool                     `json:"is_active" db:"is_active"`
	NextRun       *time.Time               `json:"next_run,omitempty" db:"next_run"`
	LastRun       *time.Time               `json:"last_run,omitempty" db:"last_run"`
	LastStatus    *ReportStatus            `json:"last_status,omitempty" db:"last_status"`
	RunCount      int                      `json:"run_count" db:"run_count"`
	CreatedBy     uuid.UUID                `json:"created_by" db:"created_by"`
	CreatedAt     time.Time                `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time                `json:"updated_at" db:"updated_at"`
	
	// Joined fields
	TemplateName  *string `json:"template_name,omitempty" db:"template_name"`
	CreatedByName *string `json:"created_by_name,omitempty" db:"created_by_name"`
}

// ReportData represents the structured data for a report
type ReportData struct {
	Title        string                   `json:"title"`
	Subtitle     string                   `json:"subtitle"`
	GeneratedAt  time.Time                `json:"generated_at"`
	GeneratedBy  string                   `json:"generated_by"`
	Period       ReportPeriod             `json:"period"`
	Summary      ReportSummary            `json:"summary"`
	Sections     []ReportSection          `json:"sections"`
	Charts       []ReportChart            `json:"charts"`
	Tables       []ReportTable            `json:"tables"`
	Metadata     map[string]interface{}   `json:"metadata"`
}

// ReportPeriod represents the time period covered by the report
type ReportPeriod struct {
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	Description string    `json:"description"`
}

// ReportSummary represents key metrics and summary data
type ReportSummary struct {
	TotalItems   int                      `json:"total_items"`
	KeyMetrics   map[string]interface{}   `json:"key_metrics"`
	Highlights   []string                 `json:"highlights"`
	Insights     []string                 `json:"insights"`
}

// ReportSection represents a section of the report
type ReportSection struct {
	ID       string                   `json:"id"`
	Title    string                   `json:"title"`
	Content  string                   `json:"content"`
	Data     map[string]interface{}   `json:"data"`
	Order    int                      `json:"order"`
}

// ReportChart represents chart data for visualization
type ReportChart struct {
	ID       string                   `json:"id"`
	Title    string                   `json:"title"`
	Type     string                   `json:"type"` // bar, line, pie, etc.
	Data     map[string]interface{}   `json:"data"`
	Options  map[string]interface{}   `json:"options"`
	Order    int                      `json:"order"`
}

// ReportTable represents tabular data
type ReportTable struct {
	ID       string                   `json:"id"`
	Title    string                   `json:"title"`
	Headers  []string                 `json:"headers"`
	Rows     [][]interface{}          `json:"rows"`
	Options  map[string]interface{}   `json:"options"`
	Order    int                      `json:"order"`
}

// CreateReportRequest represents a request to generate a report
type CreateReportRequest struct {
	Name        string                   `json:"name" binding:"required"`
	Description string                   `json:"description"`
	Type        ReportType               `json:"type" binding:"required"`
	Format      ReportFormat             `json:"format" binding:"required"`
	Parameters  map[string]interface{}   `json:"parameters"`
	Filters     map[string]interface{}   `json:"filters"`
	ExpiresAt   *time.Time               `json:"expires_at"`
}

// CreateTemplateRequest represents a request to create a report template
type CreateTemplateRequest struct {
	Name          string                   `json:"name" binding:"required"`
	Description   string                   `json:"description"`
	Type          ReportType               `json:"type" binding:"required"`
	DefaultFormat ReportFormat             `json:"default_format" binding:"required"`
	Parameters    map[string]interface{}   `json:"parameters"`
	Filters       map[string]interface{}   `json:"filters"`
	IsPublic      bool                     `json:"is_public"`
}

// CreateScheduledReportRequest represents a request to create a scheduled report
type CreateScheduledReportRequest struct {
	Name           string                   `json:"name" binding:"required"`
	Description    string                   `json:"description"`
	TemplateID     uuid.UUID                `json:"template_id" binding:"required"`
	Frequency      ReportFrequency          `json:"frequency" binding:"required"`
	CronExpression *string                  `json:"cron_expression"`
	Parameters     map[string]interface{}   `json:"parameters"`
	Recipients     []string                 `json:"recipients"`
}

// ReportListResponse represents a paginated list of reports
type ReportListResponse struct {
	Reports []Report `json:"reports"`
	Total   int      `json:"total"`
	Page    int      `json:"page"`
	Limit   int      `json:"limit"`
}

// ReportTemplateListResponse represents a paginated list of report templates
type ReportTemplateListResponse struct {
	Templates []ReportTemplate `json:"templates"`
	Total     int              `json:"total"`
	Page      int              `json:"page"`
	Limit     int              `json:"limit"`
}

// ScheduledReportListResponse represents a paginated list of scheduled reports
type ScheduledReportListResponse struct {
	ScheduledReports []ScheduledReport `json:"scheduled_reports"`
	Total            int               `json:"total"`
	Page             int               `json:"page"`
	Limit            int               `json:"limit"`
}