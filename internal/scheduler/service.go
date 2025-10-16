package scheduler

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/robfig/cron/v3"

	"rfc-uat-management/internal/email"
	"rfc-uat-management/internal/reports"
)

type SchedulerService struct {
	cron           *cron.Cron
	db             *sql.DB
	reportService  *reports.ReportService
	emailService   *email.EmailService
	stopChan       chan struct{}
	wg             sync.WaitGroup
	runningJobs    map[uuid.UUID]context.CancelFunc
	mu             sync.RWMutex
}

type ScheduledReportJob struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	TemplateID   uuid.UUID `json:"template_id"`
	Frequency    string    `json:"frequency"`
	CronExpr     string    `json:"cron_expression"`
	Parameters   map[string]interface{} `json:"parameters"`
	Recipients   []string  `json:"recipients"`
	IsActive     bool      `json:"is_active"`
	NextRun      *time.Time `json:"next_run"`
	LastRun      *time.Time `json:"last_run"`
	LastStatus   string    `json:"last_status"`
	RunCount     int       `json:"run_count"`
	CreatedBy    uuid.UUID `json:"created_by"`
}

type JobStatus struct {
	Status      string    `json:"status"`
	Message     string    `json:"message"`
	ExecutedAt  time.Time `json:"executed_at"`
	Duration    string    `json:"duration"`
	ReportID    *uuid.UUID `json:"report_id,omitempty"`
}

func NewSchedulerService(db *sql.DB, reportService *reports.ReportService, emailService *email.EmailService) *SchedulerService {
	cronInstance := cron.New() // Standard 5-field cron format (minute hour day month day-of-week)
	
	return &SchedulerService{
		cron:          cronInstance,
		db:            db,
		reportService: reportService,
		emailService:  emailService,
		stopChan:      make(chan struct{}),
		runningJobs:   make(map[uuid.UUID]context.CancelFunc),
	}
}

func (s *SchedulerService) Start() error {
	log.Println("Starting scheduler service...")
	
	// Load existing scheduled reports
	if err := s.loadScheduledReports(); err != nil {
		return fmt.Errorf("failed to load scheduled reports: %w", err)
	}
	
	s.cron.Start()
	
	// Start cleanup job for expired reports (runs daily at 2 AM)
	_, err := s.cron.AddFunc("0 0 2 * * *", s.cleanupExpiredReports)
	if err != nil {
		return fmt.Errorf("failed to add cleanup job: %w", err)
	}
	
	log.Println("Scheduler service started successfully")
	return nil
}

func (s *SchedulerService) Stop() {
	log.Println("Stopping scheduler service...")
	
	close(s.stopChan)
	s.cron.Stop()
	
	// Cancel all running jobs
	s.mu.Lock()
	for jobID, cancelFunc := range s.runningJobs {
		log.Printf("Cancelling running job: %s", jobID)
		cancelFunc()
	}
	s.mu.Unlock()
	
	s.wg.Wait()
	log.Println("Scheduler service stopped")
}

func (s *SchedulerService) loadScheduledReports() error {
	query := `
		SELECT id, name, template_id, frequency, cron_expression, 
		       parameters, recipients, is_active, next_run, created_by
		FROM scheduled_reports 
		WHERE is_active = true
	`
	
	rows, err := s.db.Query(query)
	if err != nil {
		return err
	}
	defer rows.Close()
	
	for rows.Next() {
		var job ScheduledReportJob
		var parametersJSON, recipientsJSON []byte
		var nextRun sql.NullTime
		
		err := rows.Scan(
			&job.ID, &job.Name, &job.TemplateID, &job.Frequency,
			&job.CronExpr, &parametersJSON, &recipientsJSON,
			&job.IsActive, &nextRun, &job.CreatedBy,
		)
		if err != nil {
			log.Printf("Error scanning scheduled report: %v", err)
			continue
		}
		
		// Parse JSON fields
		if err := json.Unmarshal(parametersJSON, &job.Parameters); err != nil {
			log.Printf("Error parsing parameters for job %s: %v", job.ID, err)
			job.Parameters = make(map[string]interface{})
		}
		
		if err := json.Unmarshal(recipientsJSON, &job.Recipients); err != nil {
			log.Printf("Error parsing recipients for job %s: %v", job.ID, err)
			job.Recipients = []string{}
		}
		
		if nextRun.Valid {
			job.NextRun = &nextRun.Time
		}
		
		// Add to cron scheduler
		if err := s.addJobToCron(&job); err != nil {
			log.Printf("Error adding job %s to cron: %v", job.ID, err)
		}
	}
	
	return rows.Err()
}

func (s *SchedulerService) addJobToCron(job *ScheduledReportJob) error {
	cronExpr := job.CronExpr
	if cronExpr == "" {
		cronExpr = s.frequencyToCronExpr(job.Frequency)
	}
	
	_, err := s.cron.AddFunc(cronExpr, func() {
		s.executeReportJob(job)
	})
	
	if err != nil {
		return err
	}
	
	// Update next run time
	schedule, err := cron.ParseStandard(cronExpr)
	if err != nil {
		return err
	}
	
	nextRun := schedule.Next(time.Now())
	
	_, err = s.db.Exec(`
		UPDATE scheduled_reports 
		SET next_run = $1, updated_at = NOW()
		WHERE id = $2
	`, nextRun, job.ID)
	
	return err
}

func (s *SchedulerService) executeReportJob(job *ScheduledReportJob) {
	startTime := time.Now()
	jobID := job.ID
	
	log.Printf("Executing scheduled report job: %s", job.Name)
	
	// Create cancellable context
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	
	// Track running job
	s.mu.Lock()
	s.runningJobs[jobID] = cancel
	s.mu.Unlock()
	
	defer func() {
		s.mu.Lock()
		delete(s.runningJobs, jobID)
		s.mu.Unlock()
	}()
	
	s.wg.Add(1)
	defer s.wg.Done()
	
	// Get template
	template, err := s.reportService.GetTemplate(job.TemplateID)
	if err != nil {
		s.updateJobStatus(job.ID, "FAILED", fmt.Sprintf("Failed to get template: %v", err), startTime, nil)
		return
	}
	
	// Create report request
	request := reports.CreateReportRequest{
		Name:        fmt.Sprintf("%s - %s", job.Name, time.Now().Format("2006-01-02 15:04")),
		Description: fmt.Sprintf("Automated report generated from template: %s", template.Name),
		Type:        template.Type,
		Format:      template.DefaultFormat,
		Parameters:  job.Parameters,
		Filters:     template.Filters,
	}
	
	// Generate report
	report, err := s.reportService.CreateReport(job.CreatedBy, &request)
	if err != nil {
		s.updateJobStatus(job.ID, "FAILED", fmt.Sprintf("Failed to create report: %v", err), startTime, nil)
		return
	}
	
	// Wait for report generation (with timeout)
	maxWait := 25 * time.Minute
	checkInterval := 10 * time.Second
	elapsed := time.Duration(0)
	
	for elapsed < maxWait {
		select {
		case <-ctx.Done():
			s.updateJobStatus(job.ID, "CANCELLED", "Job was cancelled", startTime, &report.ID)
			return
		case <-time.After(checkInterval):
			// Check report status
			currentReport, err := s.reportService.GetReport(report.ID, job.CreatedBy)
			if err != nil {
				s.updateJobStatus(job.ID, "FAILED", fmt.Sprintf("Failed to check report status: %v", err), startTime, &report.ID)
				return
			}
			
			if currentReport.Status == "COMPLETED" {
				// Send email notifications
				if len(job.Recipients) > 0 {
					s.sendReportNotifications(currentReport, job.Recipients, job.Name)
				}
				
				s.updateJobStatus(job.ID, "COMPLETED", "Report generated and sent successfully", startTime, &report.ID)
				return
			} else if currentReport.Status == "FAILED" {
				s.updateJobStatus(job.ID, "FAILED", fmt.Sprintf("Report generation failed: %s", currentReport.ErrorMessage), startTime, &report.ID)
				return
			}
			
			elapsed += checkInterval
		}
	}
	
	s.updateJobStatus(job.ID, "TIMEOUT", "Report generation timed out", startTime, &report.ID)
}

func (s *SchedulerService) sendReportNotifications(report *reports.Report, recipients []string, jobName string) {
	subject := fmt.Sprintf("Automated Report: %s", jobName)
	
	body := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Automated Report</title>
</head>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333;">
    <div style="max-width: 600px; margin: 0 auto; padding: 20px;">
        <h2 style="color: #2c5aa0;">Automated Report Generated</h2>
        <p>Hello,</p>
        <p>Your scheduled report <strong>%s</strong> has been generated successfully.</p>
        
        <div style="background-color: #f8f9fa; padding: 15px; border-radius: 5px; margin: 20px 0;">
            <h3 style="margin-top: 0;">Report Details:</h3>
            <ul style="margin: 10px 0;">
                <li><strong>Name:</strong> %s</li>
                <li><strong>Type:</strong> %s</li>
                <li><strong>Format:</strong> %s</li>
                <li><strong>Generated:</strong> %s</li>
                <li><strong>File Size:</strong> %s</li>
            </ul>
        </div>
        
        <p>You can download the report using the link below:</p>
        <p style="text-align: center; margin: 30px 0;">
            <a href="%s" 
               style="background-color: #007bff; color: white; padding: 12px 24px; 
                      text-decoration: none; border-radius: 5px; display: inline-block;">
                Download Report
            </a>
        </p>
        
        <p style="font-size: 12px; color: #666; margin-top: 30px;">
            This is an automated message from the RFC Management System. 
            Please do not reply to this email.
        </p>
    </div>
</body>
</html>
	`, jobName, report.Name, report.Type, report.Format, 
	   report.GeneratedAt.Format("2006-01-02 15:04:05"), 
	   s.formatFileSize(*report.FileSize), report.DownloadURL)
	
	// Send to all recipients at once
	err := s.emailService.SendEmail(recipients, subject, body, "")
	if err != nil {
		log.Printf("Failed to send report notification: %v", err)
	} else {
		log.Printf("Report notification sent to %d recipients", len(recipients))
	}
}

func (s *SchedulerService) updateJobStatus(jobID uuid.UUID, status, message string, startTime time.Time, reportID *uuid.UUID) {
	duration := time.Since(startTime)
	
	_, err := s.db.Exec(`
		UPDATE scheduled_reports 
		SET last_run = $1, last_status = $2, run_count = run_count + 1, updated_at = NOW()
		WHERE id = $3
	`, startTime, status, jobID)
	
	if err != nil {
		log.Printf("Failed to update job status for %s: %v", jobID, err)
	}
	
	log.Printf("Job %s completed with status %s in %v", jobID, status, duration)
}

func (s *SchedulerService) frequencyToCronExpr(frequency string) string {
	switch strings.ToUpper(frequency) {
	case "HOURLY":
		return "0 * * * *" // Every hour at minute 0
	case "DAILY":
		return "0 8 * * *" // Daily at 8 AM
	case "WEEKLY":
		return "0 8 * * 1" // Weekly on Monday at 8 AM
	case "MONTHLY":
		return "0 8 1 * *" // Monthly on 1st at 8 AM
	case "QUARTERLY":
		return "0 8 1 1,4,7,10 *" // Quarterly (Jan, Apr, Jul, Oct) at 8 AM
	default:
		return "0 8 * * *" // Default to daily at 8 AM
	}
}

func (s *SchedulerService) formatFileSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(size)/float64(div), "KMGTPE"[exp])
}

func (s *SchedulerService) cleanupExpiredReports() {
	log.Println("Running cleanup for expired reports...")
	
	_, err := s.db.Exec(`
		DELETE FROM reports 
		WHERE expires_at IS NOT NULL 
		AND expires_at < NOW()
		AND status = 'COMPLETED'
	`)
	
	if err != nil {
		log.Printf("Error during cleanup: %v", err)
	} else {
		log.Println("Expired reports cleanup completed")
	}
}

// Public methods for managing scheduled reports

func (s *SchedulerService) CreateScheduledReport(req CreateScheduledReportRequest, userID uuid.UUID) (*ScheduledReportJob, error) {
	id := uuid.New()
	
	parametersJSON, _ := json.Marshal(req.Parameters)
	recipientsJSON, _ := json.Marshal(req.Recipients)
	
	cronExpr := req.CronExpression
	if cronExpr == "" {
		cronExpr = s.frequencyToCronExpr(req.Frequency)
	}
	
	// Validate cron expression
	schedule, err := cron.ParseStandard(cronExpr)
	if err != nil {
		return nil, fmt.Errorf("invalid cron expression: %w", err)
	}
	
	nextRun := schedule.Next(time.Now())
	
	_, err = s.db.Exec(`
		INSERT INTO scheduled_reports 
		(id, name, description, template_id, frequency, cron_expression, 
		 parameters, recipients, is_active, next_run, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, id, req.Name, req.Description, req.TemplateID, req.Frequency,
		cronExpr, parametersJSON, recipientsJSON, true, nextRun, userID)
	
	if err != nil {
		return nil, err
	}
	
	job := &ScheduledReportJob{
		ID:           id,
		Name:         req.Name,
		Description:  req.Description,
		TemplateID:   req.TemplateID,
		Frequency:    req.Frequency,
		CronExpr:     cronExpr,
		Parameters:   req.Parameters,
		Recipients:   req.Recipients,
		IsActive:     true,
		NextRun:      &nextRun,
		RunCount:     0,
		CreatedBy:    userID,
	}
	
	// Add to cron scheduler
	if err := s.addJobToCron(job); err != nil {
		return nil, fmt.Errorf("failed to schedule job: %w", err)
	}
	
	return job, nil
}

func (s *SchedulerService) GetScheduledReports(userID uuid.UUID, limit, offset int) ([]ScheduledReportJob, int, error) {
	// Count total
	var total int
	err := s.db.QueryRow(`
		SELECT COUNT(*) FROM scheduled_reports 
		WHERE created_by = $1
	`, userID).Scan(&total)
	
	if err != nil {
		return nil, 0, err
	}
	
	// Get reports with pagination
	query := `
		SELECT id, name, description, template_id, frequency, cron_expression,
		       parameters, recipients, is_active, next_run, last_run, last_status, run_count
		FROM scheduled_reports 
		WHERE created_by = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	
	rows, err := s.db.Query(query, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	
	var jobs []ScheduledReportJob
	for rows.Next() {
		var job ScheduledReportJob
		var description string
		var parametersJSON, recipientsJSON []byte
		var nextRun, lastRun sql.NullTime
		var lastStatus sql.NullString
		var runCount int
		
		err := rows.Scan(
			&job.ID, &job.Name, &description, &job.TemplateID, &job.Frequency,
			&job.CronExpr, &parametersJSON, &recipientsJSON,
			&job.IsActive, &nextRun, &lastRun, &lastStatus, &runCount,
		)
		if err != nil {
			continue
		}
		
		// Set the description field
		job.Description = description
		job.RunCount = runCount
		
		// Parse JSON fields
		json.Unmarshal(parametersJSON, &job.Parameters)
		json.Unmarshal(recipientsJSON, &job.Recipients)
		
		if nextRun.Valid {
			job.NextRun = &nextRun.Time
		}
		if lastRun.Valid {
			job.LastRun = &lastRun.Time
		}
		if lastStatus.Valid {
			job.LastStatus = lastStatus.String
		}
		
		job.CreatedBy = userID
		jobs = append(jobs, job)
	}
	
	return jobs, total, rows.Err()
}

type CreateScheduledReportRequest struct {
	Name           string                 `json:"name" validate:"required"`
	Description    string                 `json:"description"`
	TemplateID     uuid.UUID              `json:"template_id" validate:"required"`
	Frequency      string                 `json:"frequency" validate:"required"`
	CronExpression string                 `json:"cron_expression"`
	Parameters     map[string]interface{} `json:"parameters"`
	Recipients     []string               `json:"recipients" validate:"required"`
}

type UpdateScheduledReportRequest struct {
	Name           string                 `json:"name"`
	Description    string                 `json:"description"`
	Frequency      string                 `json:"frequency"`
	CronExpression string                 `json:"cron_expression"`
	Parameters     map[string]interface{} `json:"parameters"`
	Recipients     []string               `json:"recipients"`
}

type SchedulerStatus struct {
	IsRunning       bool                    `json:"is_running"`
	ActiveJobs      int                     `json:"active_jobs"`
	RunningJobs     int                     `json:"running_jobs"`
	TotalScheduled  int                     `json:"total_scheduled"`
	LastCleanup     *time.Time              `json:"last_cleanup"`
	NextScheduled   []ScheduledJobSummary   `json:"next_scheduled"`
}

type ScheduledJobSummary struct {
	ID      uuid.UUID  `json:"id"`
	Name    string     `json:"name"`
	NextRun *time.Time `json:"next_run"`
}

func (s *SchedulerService) GetScheduledReport(id, userID uuid.UUID) (*ScheduledReportJob, error) {
	query := `
		SELECT id, name, description, template_id, frequency, cron_expression,
		       parameters, recipients, is_active, next_run, last_run, last_status, run_count
		FROM scheduled_reports 
		WHERE id = $1 AND created_by = $2
	`
	
	var job ScheduledReportJob
	var description string
	var parametersJSON, recipientsJSON []byte
	var nextRun, lastRun sql.NullTime
	var lastStatus sql.NullString
	var runCount int
	
	err := s.db.QueryRow(query, id, userID).Scan(
		&job.ID, &job.Name, &description, &job.TemplateID, &job.Frequency,
		&job.CronExpr, &parametersJSON, &recipientsJSON,
		&job.IsActive, &nextRun, &lastRun, &lastStatus, &runCount,
	)
	
	if err != nil {
		return nil, err
	}
	
	// Set the description and run count
	job.Description = description
	job.RunCount = runCount
	
	// Parse JSON fields
	json.Unmarshal(parametersJSON, &job.Parameters)
	json.Unmarshal(recipientsJSON, &job.Recipients)
	
	if nextRun.Valid {
		job.NextRun = &nextRun.Time
	}
	if lastRun.Valid {
		job.LastRun = &lastRun.Time
	}
	if lastStatus.Valid {
		job.LastStatus = lastStatus.String
	}
	
	job.CreatedBy = userID
	return &job, nil
}

func (s *SchedulerService) UpdateScheduledReport(id uuid.UUID, req UpdateScheduledReportRequest, userID uuid.UUID) (*ScheduledReportJob, error) {
	// Get current job
	currentJob, err := s.GetScheduledReport(id, userID)
	if err != nil {
		return nil, err
	}
	
	// Update fields
	if req.Name != "" {
		currentJob.Name = req.Name
	}
	if req.Frequency != "" {
		currentJob.Frequency = req.Frequency
	}
	if req.CronExpression != "" {
		currentJob.CronExpr = req.CronExpression
	} else if req.Frequency != "" {
		currentJob.CronExpr = s.frequencyToCronExpr(req.Frequency)
	}
	if req.Parameters != nil {
		currentJob.Parameters = req.Parameters
	}
	if req.Recipients != nil {
		currentJob.Recipients = req.Recipients
	}
	
	parametersJSON, _ := json.Marshal(currentJob.Parameters)
	recipientsJSON, _ := json.Marshal(currentJob.Recipients)
	
	// Validate cron expression
	schedule, err := cron.ParseStandard(currentJob.CronExpr)
	if err != nil {
		return nil, fmt.Errorf("invalid cron expression: %w", err)
	}
	
	nextRun := schedule.Next(time.Now())
	
	_, err = s.db.Exec(`
		UPDATE scheduled_reports 
		SET name = $1, description = $2, frequency = $3, cron_expression = $4,
		    parameters = $5, recipients = $6, next_run = $7, updated_at = NOW()
		WHERE id = $8 AND created_by = $9
	`, currentJob.Name, req.Description, currentJob.Frequency, currentJob.CronExpr,
		parametersJSON, recipientsJSON, nextRun, id, userID)
	
	if err != nil {
		return nil, err
	}
	
	currentJob.NextRun = &nextRun
	
	// TODO: Remove old job from cron and add updated one
	// For now, restart scheduler service to pick up changes
	
	return currentJob, nil
}

func (s *SchedulerService) DeleteScheduledReport(id, userID uuid.UUID) error {
	_, err := s.db.Exec(`
		DELETE FROM scheduled_reports 
		WHERE id = $1 AND created_by = $2
	`, id, userID)
	
	// TODO: Remove job from cron scheduler
	
	return err
}

func (s *SchedulerService) ToggleScheduledReport(id uuid.UUID, isActive bool, userID uuid.UUID) (*ScheduledReportJob, error) {
	_, err := s.db.Exec(`
		UPDATE scheduled_reports 
		SET is_active = $1, updated_at = NOW()
		WHERE id = $2 AND created_by = $3
	`, isActive, id, userID)
	
	if err != nil {
		return nil, err
	}
	
	// TODO: Add/Remove job from cron scheduler based on isActive
	
	return s.GetScheduledReport(id, userID)
}

func (s *SchedulerService) RunScheduledReport(id, userID uuid.UUID) (uuid.UUID, error) {
	job, err := s.GetScheduledReport(id, userID)
	if err != nil {
		return uuid.Nil, err
	}
	
	// Execute the report job asynchronously
	go s.executeReportJob(job)
	
	// Return a placeholder report ID (in practice, this would be generated in executeReportJob)
	return uuid.New(), nil
}

func (s *SchedulerService) GetStatus() (*SchedulerStatus, error) {
	s.mu.RLock()
	runningJobs := len(s.runningJobs)
	s.mu.RUnlock()
	
	// Get total scheduled reports
	var totalScheduled int
	err := s.db.QueryRow("SELECT COUNT(*) FROM scheduled_reports WHERE is_active = true").Scan(&totalScheduled)
	if err != nil {
		return nil, err
	}
	
	// Get next scheduled jobs
	rows, err := s.db.Query(`
		SELECT id, name, next_run 
		FROM scheduled_reports 
		WHERE is_active = true AND next_run IS NOT NULL 
		ORDER BY next_run ASC 
		LIMIT 5
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var nextScheduled []ScheduledJobSummary
	for rows.Next() {
		var summary ScheduledJobSummary
		var nextRun sql.NullTime
		
		err := rows.Scan(&summary.ID, &summary.Name, &nextRun)
		if err != nil {
			continue
		}
		
		if nextRun.Valid {
			summary.NextRun = &nextRun.Time
		}
		
		nextScheduled = append(nextScheduled, summary)
	}
	
	status := &SchedulerStatus{
		IsRunning:       true, // TODO: Track actual running state
		ActiveJobs:      totalScheduled,
		RunningJobs:     runningJobs,
		TotalScheduled:  totalScheduled,
		NextScheduled:   nextScheduled,
	}
	
	return status, nil
}