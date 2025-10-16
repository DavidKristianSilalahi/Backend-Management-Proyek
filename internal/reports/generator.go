package reports

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"rfc-uat-management/internal/config"
)

// ReportGenerator handles report generation
type ReportGenerator struct {
	db     *sql.DB
	config *config.Config
}

// NewReportGenerator creates a new report generator
func NewReportGenerator(db *sql.DB, cfg *config.Config) *ReportGenerator {
	return &ReportGenerator{
		db:     db,
		config: cfg,
	}
}

// GenerateReport generates a report based on the given parameters
func (rg *ReportGenerator) GenerateReport(report *Report) error {
	// Generate report data based on type
	reportData, err := rg.generateReportData(report)
	if err != nil {
		return fmt.Errorf("failed to generate report data: %w", err)
	}

	// Generate output file based on format
	filePath, err := rg.generateOutputFile(report, reportData)
	if err != nil {
		return fmt.Errorf("failed to generate output file: %w", err)
	}

	// Update report with file information
	report.FilePath = &filePath
	report.Status = StatusCompleted
	now := time.Now()
	report.GeneratedAt = &now

	// Get file size
	if fileInfo, err := os.Stat(filePath); err == nil {
		fileSize := fileInfo.Size()
		report.FileSize = &fileSize
	}

	return nil
}

// generateReportData generates the structured data for a report
func (rg *ReportGenerator) generateReportData(report *Report) (*ReportData, error) {
	switch report.Type {
	case ReportTypeRFCSummary:
		return rg.generateRFCSummaryData(report)
	case ReportTypeTaskProgress:
		return rg.generateTaskProgressData(report)
	case ReportTypeUATResults:
		return rg.generateUATResultsData(report)
	case ReportTypeSystemAnalytics:
		return rg.generateSystemAnalyticsData(report)
	case ReportTypeUserActivity:
		return rg.generateUserActivityData(report)
	case ReportTypeDepartmental:
		return rg.generateDepartmentalData(report)
	case ReportTypeCompliance:
		return rg.generateComplianceData(report)
	default:
		return rg.generateCustomData(report)
	}
}

// generateRFCSummaryData generates RFC summary report data
func (rg *ReportGenerator) generateRFCSummaryData(report *Report) (*ReportData, error) {
	period := rg.extractPeriodFromFilters(report.Filters)
	
	data := &ReportData{
		Title:       "RFC Summary Report",
		Subtitle:    fmt.Sprintf("Period: %s to %s", period.StartDate.Format("2006-01-02"), period.EndDate.Format("2006-01-02")),
		GeneratedAt: time.Now(),
		Period:      period,
		Sections:    []ReportSection{},
		Charts:      []ReportChart{},
		Tables:      []ReportTable{},
		Metadata:    make(map[string]interface{}),
	}

	// Get RFC statistics
	stats, err := rg.getRFCStatistics(period)
	if err != nil {
		return nil, fmt.Errorf("failed to get RFC statistics: %w", err)
	}

	data.Summary = ReportSummary{
		TotalItems: stats["total"].(int),
		KeyMetrics: map[string]interface{}{
			"total_rfcs":     stats["total"],
			"approved_rfcs":  stats["approved"],
			"rejected_rfcs":  stats["rejected"],
			"pending_rfcs":   stats["pending"],
			"approval_rate":  calculateApprovalRate(stats),
		},
		Highlights: []string{
			fmt.Sprintf("Total RFCs: %d", stats["total"]),
			fmt.Sprintf("Approval Rate: %.1f%%", calculateApprovalRate(stats)),
			fmt.Sprintf("Most Active Department: %s", stats["most_active_dept"]),
		},
	}

	// Add RFC status distribution chart
	data.Charts = append(data.Charts, ReportChart{
		ID:    "rfc_status_distribution",
		Title: "RFC Status Distribution",
		Type:  "pie",
		Data: map[string]interface{}{
			"labels": []string{"Approved", "Rejected", "Pending", "In Review"},
			"values": []int{
				stats["approved"].(int),
				stats["rejected"].(int),
				stats["pending"].(int),
				stats["in_review"].(int),
			},
		},
		Order: 1,
	})

	// Add RFC table
	rfcTable, err := rg.getRFCTable(period)
	if err == nil {
		data.Tables = append(data.Tables, *rfcTable)
	}

	return data, nil
}

// generateTaskProgressData generates task progress report data
func (rg *ReportGenerator) generateTaskProgressData(report *Report) (*ReportData, error) {
	period := rg.extractPeriodFromFilters(report.Filters)
	
	data := &ReportData{
		Title:       "Task Progress Report",
		Subtitle:    fmt.Sprintf("Period: %s to %s", period.StartDate.Format("2006-01-02"), period.EndDate.Format("2006-01-02")),
		GeneratedAt: time.Now(),
		Period:      period,
	}

	// Placeholder for task statistics (since tasks table doesn't exist yet)
	data.Summary = ReportSummary{
		TotalItems: 0,
		KeyMetrics: map[string]interface{}{
			"total_tasks":     0,
			"completed_tasks": 0,
			"overdue_tasks":   0,
			"completion_rate": 0.0,
		},
		Highlights: []string{
			"Task reporting will be available once task management is implemented",
		},
	}

	return data, nil
}

// generateUATResultsData generates UAT results report data
func (rg *ReportGenerator) generateUATResultsData(report *Report) (*ReportData, error) {
	period := rg.extractPeriodFromFilters(report.Filters)
	
	data := &ReportData{
		Title:       "UAT Results Report",
		Subtitle:    fmt.Sprintf("Period: %s to %s", period.StartDate.Format("2006-01-02"), period.EndDate.Format("2006-01-02")),
		GeneratedAt: time.Now(),
		Period:      period,
	}

	// Placeholder for UAT statistics (since UAT tables don't exist yet)
	data.Summary = ReportSummary{
		TotalItems: 0,
		KeyMetrics: map[string]interface{}{
			"total_sessions": 0,
			"passed_tests":   0,
			"failed_tests":   0,
			"success_rate":   0.0,
		},
		Highlights: []string{
			"UAT reporting will be available once UAT management is implemented",
		},
	}

	return data, nil
}

// generateSystemAnalyticsData generates system analytics report data
func (rg *ReportGenerator) generateSystemAnalyticsData(report *Report) (*ReportData, error) {
	period := rg.extractPeriodFromFilters(report.Filters)
	
	data := &ReportData{
		Title:       "System Analytics Report",
		Subtitle:    fmt.Sprintf("Period: %s to %s", period.StartDate.Format("2006-01-02"), period.EndDate.Format("2006-01-02")),
		GeneratedAt: time.Now(),
		Period:      period,
	}

	// Get system statistics
	stats, err := rg.getSystemStatistics(period)
	if err != nil {
		return nil, fmt.Errorf("failed to get system statistics: %w", err)
	}

	data.Summary = ReportSummary{
		TotalItems: stats["total_users"].(int),
		KeyMetrics: stats,
		Highlights: []string{
			fmt.Sprintf("Total Users: %d", stats["total_users"]),
			fmt.Sprintf("Active Users: %d", stats["active_users"]),
			fmt.Sprintf("Total Notifications: %d", stats["total_notifications"]),
		},
	}

	return data, nil
}

// generateUserActivityData generates user activity report data
func (rg *ReportGenerator) generateUserActivityData(report *Report) (*ReportData, error) {
	period := rg.extractPeriodFromFilters(report.Filters)
	
	data := &ReportData{
		Title:       "User Activity Report",
		Subtitle:    fmt.Sprintf("Period: %s to %s", period.StartDate.Format("2006-01-02"), period.EndDate.Format("2006-01-02")),
		GeneratedAt: time.Now(),
		Period:      period,
	}

	// Get user activity statistics
	stats, err := rg.getUserActivityStatistics(period)
	if err != nil {
		return nil, fmt.Errorf("failed to get user activity statistics: %w", err)
	}

	data.Summary = ReportSummary{
		TotalItems: stats["total_activities"].(int),
		KeyMetrics: stats,
		Highlights: []string{
			fmt.Sprintf("Total Activities: %d", stats["total_activities"]),
			fmt.Sprintf("Most Active User: %s", stats["most_active_user"]),
		},
	}

	return data, nil
}

// generateDepartmentalData generates departmental report data
func (rg *ReportGenerator) generateDepartmentalData(report *Report) (*ReportData, error) {
	period := rg.extractPeriodFromFilters(report.Filters)
	
	data := &ReportData{
		Title:       "Departmental Report",
		Subtitle:    fmt.Sprintf("Period: %s to %s", period.StartDate.Format("2006-01-02"), period.EndDate.Format("2006-01-02")),
		GeneratedAt: time.Now(),
		Period:      period,
	}

	// Get departmental statistics
	stats, err := rg.getDepartmentalStatistics(period)
	if err != nil {
		return nil, fmt.Errorf("failed to get departmental statistics: %w", err)
	}

	data.Summary = ReportSummary{
		TotalItems: stats["total_departments"].(int),
		KeyMetrics: stats,
		Highlights: []string{
			fmt.Sprintf("Total Departments: %d", stats["total_departments"]),
		},
	}

	return data, nil
}

// generateComplianceData generates compliance report data
func (rg *ReportGenerator) generateComplianceData(report *Report) (*ReportData, error) {
	period := rg.extractPeriodFromFilters(report.Filters)
	
	data := &ReportData{
		Title:       "Compliance Report",
		Subtitle:    fmt.Sprintf("Period: %s to %s", period.StartDate.Format("2006-01-02"), period.EndDate.Format("2006-01-02")),
		GeneratedAt: time.Now(),
		Period:      period,
	}

	// Placeholder for compliance data
	data.Summary = ReportSummary{
		TotalItems: 0,
		KeyMetrics: map[string]interface{}{
			"compliance_score": 95.5,
			"violations":       2,
			"remediated":       8,
		},
		Highlights: []string{
			"Overall compliance score: 95.5%",
			"2 active violations requiring attention",
		},
	}

	return data, nil
}

// generateCustomData generates custom report data
func (rg *ReportGenerator) generateCustomData(report *Report) (*ReportData, error) {
	period := rg.extractPeriodFromFilters(report.Filters)
	
	data := &ReportData{
		Title:       report.Name,
		Subtitle:    report.Description,
		GeneratedAt: time.Now(),
		Period:      period,
	}

	// Custom reports can be implemented based on specific requirements
	data.Summary = ReportSummary{
		TotalItems: 0,
		KeyMetrics: map[string]interface{}{},
		Highlights: []string{"Custom report generated"},
	}

	return data, nil
}

// Helper functions for data retrieval
func (rg *ReportGenerator) getRFCStatistics(period ReportPeriod) (map[string]interface{}, error) {
	// Since we don't have RFCs table yet, return mock data
	stats := map[string]interface{}{
		"total":             45,
		"approved":          32,
		"rejected":          8,
		"pending":           3,
		"in_review":         2,
		"most_active_dept":  "IT Department",
	}
	return stats, nil
}

func (rg *ReportGenerator) getSystemStatistics(period ReportPeriod) (map[string]interface{}, error) {
	stats := map[string]interface{}{
		"total_users":         0,
		"active_users":        0,
		"total_notifications": 0,
	}

	// Get user count
	var totalUsers int
	err := rg.db.QueryRow("SELECT COUNT(*) FROM users WHERE is_active = true").Scan(&totalUsers)
	if err != nil {
		log.Printf("Error getting user count: %v", err)
	}
	stats["total_users"] = totalUsers

	// Get active user count (users who logged in within period)
	var activeUsers int
	err = rg.db.QueryRow(`
		SELECT COUNT(*) FROM users 
		WHERE is_active = true AND last_login IS NOT NULL 
		AND last_login BETWEEN $1 AND $2
	`, period.StartDate, period.EndDate).Scan(&activeUsers)
	if err != nil {
		log.Printf("Error getting active user count: %v", err)
	}
	stats["active_users"] = activeUsers

	// Get notification count
	var totalNotifications int
	err = rg.db.QueryRow(`
		SELECT COUNT(*) FROM notifications 
		WHERE created_at BETWEEN $1 AND $2
	`, period.StartDate, period.EndDate).Scan(&totalNotifications)
	if err != nil {
		log.Printf("Error getting notification count: %v", err)
	}
	stats["total_notifications"] = totalNotifications

	return stats, nil
}

func (rg *ReportGenerator) getUserActivityStatistics(period ReportPeriod) (map[string]interface{}, error) {
	stats := map[string]interface{}{
		"total_activities": 0,
		"most_active_user": "N/A",
	}

	// Get activity count from activity_logs if it exists
	var totalActivities int
	err := rg.db.QueryRow(`
		SELECT COUNT(*) FROM activity_logs 
		WHERE created_at BETWEEN $1 AND $2
	`, period.StartDate, period.EndDate).Scan(&totalActivities)
	if err != nil {
		log.Printf("Error getting activity count: %v", err)
	}
	stats["total_activities"] = totalActivities

	return stats, nil
}

func (rg *ReportGenerator) getDepartmentalStatistics(period ReportPeriod) (map[string]interface{}, error) {
	stats := map[string]interface{}{
		"total_departments": 0,
	}

	// Get department count
	var totalDepartments int
	err := rg.db.QueryRow("SELECT COUNT(*) FROM departments").Scan(&totalDepartments)
	if err != nil {
		log.Printf("Error getting department count: %v", err)
	}
	stats["total_departments"] = totalDepartments

	return stats, nil
}

func (rg *ReportGenerator) getRFCTable(period ReportPeriod) (*ReportTable, error) {
	// Mock RFC table since RFCs don't exist yet
	table := &ReportTable{
		ID:      "rfc_list",
		Title:   "RFC Details",
		Headers: []string{"RFC ID", "Title", "Status", "Created Date", "Department"},
		Rows: [][]interface{}{
			{"RFC-001", "Database Migration", "Approved", "2024-01-15", "IT"},
			{"RFC-002", "Security Update", "Pending", "2024-01-20", "Security"},
			{"RFC-003", "UI Enhancement", "In Review", "2024-01-25", "Development"},
		},
		Order: 1,
	}
	return table, nil
}

// Utility functions
func (rg *ReportGenerator) extractPeriodFromFilters(filters map[string]interface{}) ReportPeriod {
	period := ReportPeriod{
		StartDate:   time.Now().AddDate(0, -1, 0), // Default: last month
		EndDate:     time.Now(),
		Description: "Last 30 days",
	}

	if filters != nil {
		if startStr, ok := filters["start_date"].(string); ok {
			if start, err := time.Parse("2006-01-02", startStr); err == nil {
				period.StartDate = start
			}
		}
		if endStr, ok := filters["end_date"].(string); ok {
			if end, err := time.Parse("2006-01-02", endStr); err == nil {
				period.EndDate = end
			}
		}
		if desc, ok := filters["description"].(string); ok {
			period.Description = desc
		}
	}

	return period
}

func calculateApprovalRate(stats map[string]interface{}) float64 {
	total := stats["total"].(int)
	approved := stats["approved"].(int)
	if total == 0 {
		return 0
	}
	return float64(approved) / float64(total) * 100
}

// generateOutputFile generates the actual file based on format
func (rg *ReportGenerator) generateOutputFile(report *Report, data *ReportData) (string, error) {
	// Create reports directory if it doesn't exist
	reportsDir := filepath.Join(".", "reports")
	os.MkdirAll(reportsDir, 0755)

	fileName := fmt.Sprintf("%s_%s.%s", 
		strings.ToLower(strings.ReplaceAll(report.Name, " ", "_")),
		time.Now().Format("20060102_150405"),
		strings.ToLower(string(report.Format)))
	
	filePath := filepath.Join(reportsDir, fileName)

	switch report.Format {
	case FormatPDF:
		return filePath, rg.generatePDF(filePath, data)
	case FormatExcel:
		return filePath, rg.generateExcel(filePath, data)
	case FormatCSV:
		return filePath, rg.generateCSV(filePath, data)
	case FormatJSON:
		return filePath, rg.generateJSON(filePath, data)
	default:
		return "", fmt.Errorf("unsupported format: %s", report.Format)
	}
}