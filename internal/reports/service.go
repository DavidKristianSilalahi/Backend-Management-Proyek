package reports

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"

	"rfc-uat-management/internal/config"
)

// ReportService handles report operations
type ReportService struct {
	db        *sql.DB
	config    *config.Config
	generator *ReportGenerator
}

// NewReportService creates a new report service
func NewReportService(db *sql.DB, cfg *config.Config) *ReportService {
	return &ReportService{
		db:        db,
		config:    cfg,
		generator: NewReportGenerator(db, cfg),
	}
}

// CreateReport creates and generates a new report
func (rs *ReportService) CreateReport(userID uuid.UUID, req *CreateReportRequest) (*Report, error) {
	report := &Report{
		ID:          uuid.New(),
		Name:        req.Name,
		Description: req.Description,
		Type:        req.Type,
		Format:      req.Format,
		Status:      StatusPending,
		Parameters:  req.Parameters,
		Filters:     req.Filters,
		GeneratedBy: userID,
		ExpiresAt:   req.ExpiresAt,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Save report to database
	err := rs.saveReport(report)
	if err != nil {
		return nil, fmt.Errorf("failed to save report: %w", err)
	}

	// Generate report asynchronously
	go func() {
		report.Status = StatusGenerating
		rs.updateReportStatus(report)

		if err := rs.generator.GenerateReport(report); err != nil {
			report.Status = StatusFailed
			errorMsg := err.Error()
			report.ErrorMessage = &errorMsg
			log.Printf("Failed to generate report %s: %v", report.ID, err)
		}

		rs.updateReportStatus(report)
	}()

	return report, nil
}

// GetReport retrieves a report by ID
func (rs *ReportService) GetReport(reportID uuid.UUID, userID uuid.UUID) (*Report, error) {
	report := &Report{}
	
	query := `
		SELECT r.id, r.name, r.description, r.type, r.format, r.status, 
		       r.parameters, r.filters, r.generated_by, r.file_path, 
		       r.file_size, r.download_url, r.expires_at, r.generated_at, 
		       r.error_message, r.created_at, r.updated_at, u.full_name
		FROM reports r
		LEFT JOIN users u ON r.generated_by = u.id
		WHERE r.id = $1 AND r.generated_by = $2
	`

	var parametersJSON, filtersJSON []byte
	var generatedByName sql.NullString

	err := rs.db.QueryRow(query, reportID, userID).Scan(
		&report.ID, &report.Name, &report.Description, &report.Type, &report.Format,
		&report.Status, &parametersJSON, &filtersJSON, &report.GeneratedBy,
		&report.FilePath, &report.FileSize, &report.DownloadURL, &report.ExpiresAt,
		&report.GeneratedAt, &report.ErrorMessage, &report.CreatedAt, &report.UpdatedAt,
		&generatedByName,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("report not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get report: %w", err)
	}

	// Parse JSON fields
	if len(parametersJSON) > 0 {
		json.Unmarshal(parametersJSON, &report.Parameters)
	}
	if len(filtersJSON) > 0 {
		json.Unmarshal(filtersJSON, &report.Filters)
	}
	if generatedByName.Valid {
		report.GeneratedByName = &generatedByName.String
	}

	return report, nil
}

// ListReports retrieves reports with pagination
func (rs *ReportService) ListReports(userID uuid.UUID, page, limit int, reportType ReportType) (*ReportListResponse, error) {
	offset := (page - 1) * limit

	// Build query with optional type filter
	query := `
		SELECT r.id, r.name, r.description, r.type, r.format, r.status,
		       r.file_size, r.generated_at, r.created_at, u.full_name
		FROM reports r
		LEFT JOIN users u ON r.generated_by = u.id
		WHERE r.generated_by = $1
	`
	countQuery := `SELECT COUNT(*) FROM reports WHERE generated_by = $1`
	args := []interface{}{userID}

	if reportType != "" {
		query += " AND r.type = $2"
		countQuery += " AND type = $2"
		args = append(args, reportType)
	}

	query += " ORDER BY r.created_at DESC LIMIT $" + fmt.Sprintf("%d", len(args)+1) + " OFFSET $" + fmt.Sprintf("%d", len(args)+2)
	args = append(args, limit, offset)

	// Get total count
	var total int
	countArgs := args[:len(args)-2] // Remove limit and offset
	err := rs.db.QueryRow(countQuery, countArgs...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to get report count: %w", err)
	}

	// Get reports
	rows, err := rs.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query reports: %w", err)
	}
	defer rows.Close()

	var reports []Report
	for rows.Next() {
		var report Report
		var generatedByName sql.NullString

		err := rows.Scan(
			&report.ID, &report.Name, &report.Description, &report.Type, &report.Format,
			&report.Status, &report.FileSize, &report.GeneratedAt, &report.CreatedAt,
			&generatedByName,
		)
		if err != nil {
			log.Printf("Error scanning report: %v", err)
			continue
		}

		if generatedByName.Valid {
			report.GeneratedByName = &generatedByName.String
		}

		reports = append(reports, report)
	}

	return &ReportListResponse{
		Reports: reports,
		Total:   total,
		Page:    page,
		Limit:   limit,
	}, nil
}

// DeleteReport deletes a report
func (rs *ReportService) DeleteReport(reportID uuid.UUID, userID uuid.UUID) error {
	query := `DELETE FROM reports WHERE id = $1 AND generated_by = $2`
	result, err := rs.db.Exec(query, reportID, userID)
	if err != nil {
		return fmt.Errorf("failed to delete report: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("report not found or access denied")
	}

	return nil
}

// CreateTemplate creates a new report template
func (rs *ReportService) CreateTemplate(userID uuid.UUID, req *CreateTemplateRequest) (*ReportTemplate, error) {
	template := &ReportTemplate{
		ID:            uuid.New(),
		Name:          req.Name,
		Description:   req.Description,
		Type:          req.Type,
		DefaultFormat: req.DefaultFormat,
		Parameters:    req.Parameters,
		Filters:       req.Filters,
		IsActive:      true,
		IsPublic:      req.IsPublic,
		CreatedBy:     userID,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	err := rs.saveTemplate(template)
	if err != nil {
		return nil, fmt.Errorf("failed to save template: %w", err)
	}

	return template, nil
}

// GetTemplate retrieves a template by ID
func (rs *ReportService) GetTemplate(templateID uuid.UUID) (*ReportTemplate, error) {
	template := &ReportTemplate{}
	
	query := `
		SELECT t.id, t.name, t.description, t.type, t.default_format,
		       t.parameters, t.filters, t.is_active, t.is_public,
		       t.created_by, t.created_at, t.updated_at, u.full_name
		FROM report_templates t
		LEFT JOIN users u ON t.created_by = u.id
		WHERE t.id = $1 AND (t.is_public = true OR t.is_active = true)
	`

	var parametersJSON, filtersJSON []byte
	var createdByName sql.NullString

	err := rs.db.QueryRow(query, templateID).Scan(
		&template.ID, &template.Name, &template.Description, &template.Type,
		&template.DefaultFormat, &parametersJSON, &filtersJSON,
		&template.IsActive, &template.IsPublic, &template.CreatedBy,
		&template.CreatedAt, &template.UpdatedAt, &createdByName,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("template not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get template: %w", err)
	}

	// Parse JSON fields
	if len(parametersJSON) > 0 {
		json.Unmarshal(parametersJSON, &template.Parameters)
	}
	if len(filtersJSON) > 0 {
		json.Unmarshal(filtersJSON, &template.Filters)
	}
	if createdByName.Valid {
		template.CreatedByName = &createdByName.String
	}

	return template, nil
}

// ListTemplates retrieves templates with pagination
func (rs *ReportService) ListTemplates(page, limit int, reportType ReportType) (*ReportTemplateListResponse, error) {
	offset := (page - 1) * limit

	// Build query
	query := `
		SELECT t.id, t.name, t.description, t.type, t.default_format,
		       t.is_active, t.is_public, t.created_at, u.full_name
		FROM report_templates t
		LEFT JOIN users u ON t.created_by = u.id
		WHERE t.is_active = true AND t.is_public = true
	`
	countQuery := `SELECT COUNT(*) FROM report_templates WHERE is_active = true AND is_public = true`
	args := []interface{}{}

	if reportType != "" {
		query += " AND t.type = $1"
		countQuery += " AND type = $1"
		args = append(args, reportType)
	}

	query += " ORDER BY t.created_at DESC LIMIT $" + fmt.Sprintf("%d", len(args)+1) + " OFFSET $" + fmt.Sprintf("%d", len(args)+2)
	args = append(args, limit, offset)

	// Get total count
	var total int
	countArgs := args[:len(args)-2] // Remove limit and offset
	err := rs.db.QueryRow(countQuery, countArgs...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to get template count: %w", err)
	}

	// Get templates
	rows, err := rs.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query templates: %w", err)
	}
	defer rows.Close()

	var templates []ReportTemplate
	for rows.Next() {
		var template ReportTemplate
		var createdByName sql.NullString

		err := rows.Scan(
			&template.ID, &template.Name, &template.Description, &template.Type,
			&template.DefaultFormat, &template.IsActive, &template.IsPublic,
			&template.CreatedAt, &createdByName,
		)
		if err != nil {
			log.Printf("Error scanning template: %v", err)
			continue
		}

		if createdByName.Valid {
			template.CreatedByName = &createdByName.String
		}

		templates = append(templates, template)
	}

	return &ReportTemplateListResponse{
		Templates: templates,
		Total:     total,
		Page:      page,
		Limit:     limit,
	}, nil
}

// Private helper methods
func (rs *ReportService) saveReport(report *Report) error {
	parametersJSON, _ := json.Marshal(report.Parameters)
	filtersJSON, _ := json.Marshal(report.Filters)

	query := `
		INSERT INTO reports (id, name, description, type, format, status, parameters, 
		                    filters, generated_by, expires_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`

	_, err := rs.db.Exec(query,
		report.ID, report.Name, report.Description, report.Type, report.Format,
		report.Status, parametersJSON, filtersJSON, report.GeneratedBy,
		report.ExpiresAt, report.CreatedAt, report.UpdatedAt,
	)

	return err
}

func (rs *ReportService) updateReportStatus(report *Report) error {
	query := `
		UPDATE reports 
		SET status = $1, file_path = $2, file_size = $3, download_url = $4,
		    generated_at = $5, error_message = $6, updated_at = $7
		WHERE id = $8
	`

	_, err := rs.db.Exec(query,
		report.Status, report.FilePath, report.FileSize, report.DownloadURL,
		report.GeneratedAt, report.ErrorMessage, time.Now(), report.ID,
	)

	return err
}

func (rs *ReportService) saveTemplate(template *ReportTemplate) error {
	parametersJSON, _ := json.Marshal(template.Parameters)
	filtersJSON, _ := json.Marshal(template.Filters)

	query := `
		INSERT INTO report_templates (id, name, description, type, default_format,
		                             parameters, filters, is_active, is_public,
		                             created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`

	_, err := rs.db.Exec(query,
		template.ID, template.Name, template.Description, template.Type,
		template.DefaultFormat, parametersJSON, filtersJSON, template.IsActive,
		template.IsPublic, template.CreatedBy, template.CreatedAt, template.UpdatedAt,
	)

	return err
}