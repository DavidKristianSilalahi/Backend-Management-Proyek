package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"rfc-uat-management/internal/middleware"
	"rfc-uat-management/internal/reports"
)

// ReportHandler handles report operations
type ReportHandler struct {
	reportService *reports.ReportService
}

// NewReportHandler creates a new report handler
func NewReportHandler(reportService *reports.ReportService) *ReportHandler {
	return &ReportHandler{
		reportService: reportService,
	}
}

// CreateReport creates a new report
func (h *ReportHandler) CreateReport(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req reports.CreateReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
		return
	}

	report, err := h.reportService.CreateReport(userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create report"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Report creation initiated",
		"data":    report,
	})
}

// GetReport retrieves a specific report
func (h *ReportHandler) GetReport(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	reportIDStr := c.Param("id")
	reportID, err := uuid.Parse(reportIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid report ID"})
		return
	}

	report, err := h.reportService.GetReport(reportID, userID)
	if err != nil {
		if err.Error() == "report not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Report not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get report"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": report,
	})
}

// ListReports lists user's reports with pagination
func (h *ReportHandler) ListReports(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// Parse query parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	reportTypeStr := c.Query("type")

	var reportType reports.ReportType
	if reportTypeStr != "" {
		reportType = reports.ReportType(reportTypeStr)
	}

	response, err := h.reportService.ListReports(userID, page, limit, reportType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list reports"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": response,
	})
}

// DeleteReport deletes a report
func (h *ReportHandler) DeleteReport(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	reportIDStr := c.Param("id")
	reportID, err := uuid.Parse(reportIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid report ID"})
		return
	}

	err = h.reportService.DeleteReport(reportID, userID)
	if err != nil {
		if err.Error() == "report not found or access denied" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Report not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete report"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Report deleted successfully",
	})
}

// CreateTemplate creates a new report template
func (h *ReportHandler) CreateTemplate(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req reports.CreateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
		return
	}

	template, err := h.reportService.CreateTemplate(userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create template"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Template created successfully",
		"data":    template,
	})
}

// GetTemplate retrieves a specific template
func (h *ReportHandler) GetTemplate(c *gin.Context) {
	templateIDStr := c.Param("id")
	templateID, err := uuid.Parse(templateIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid template ID"})
		return
	}

	template, err := h.reportService.GetTemplate(templateID)
	if err != nil {
		if err.Error() == "template not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Template not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get template"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": template,
	})
}

// ListTemplates lists available report templates
func (h *ReportHandler) ListTemplates(c *gin.Context) {
	// Parse query parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	reportTypeStr := c.Query("type")

	var reportType reports.ReportType
	if reportTypeStr != "" {
		reportType = reports.ReportType(reportTypeStr)
	}

	response, err := h.reportService.ListTemplates(page, limit, reportType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list templates"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": response,
	})
}

// GetReportTypes returns available report types
func (h *ReportHandler) GetReportTypes(c *gin.Context) {
	reportTypes := []map[string]interface{}{
		{
			"type":        "RFC_SUMMARY",
			"name":        "RFC Summary Report",
			"description": "Summary of RFC requests and their statuses",
			"category":    "RFC Management",
		},
		{
			"type":        "TASK_PROGRESS",
			"name":        "Task Progress Report",
			"description": "Overview of task completion and progress",
			"category":    "Task Management",
		},
		{
			"type":        "UAT_RESULTS",
			"name":        "UAT Results Report",
			"description": "User Acceptance Testing results and metrics",
			"category":    "Quality Assurance",
		},
		{
			"type":        "SYSTEM_ANALYTICS",
			"name":        "System Analytics Report",
			"description": "System usage and performance analytics",
			"category":    "Analytics",
		},
		{
			"type":        "USER_ACTIVITY",
			"name":        "User Activity Report",
			"description": "User activity and engagement metrics",
			"category":    "User Management",
		},
		{
			"type":        "DEPARTMENTAL",
			"name":        "Departmental Report",
			"description": "Department-specific metrics and activities",
			"category":    "Organizational",
		},
		{
			"type":        "COMPLIANCE",
			"name":        "Compliance Report",
			"description": "Compliance status and audit trails",
			"category":    "Compliance",
		},
		{
			"type":        "CUSTOM",
			"name":        "Custom Report",
			"description": "User-defined custom reports",
			"category":    "Custom",
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"data": reportTypes,
	})
}

// GetReportFormats returns available report formats
func (h *ReportHandler) GetReportFormats(c *gin.Context) {
	formats := []map[string]interface{}{
		{
			"format":      "PDF",
			"name":        "PDF Document",
			"description": "Portable Document Format for professional reports",
			"mime_type":   "application/pdf",
		},
		{
			"format":      "EXCEL",
			"name":        "Excel Spreadsheet",
			"description": "Microsoft Excel format for data analysis",
			"mime_type":   "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		},
		{
			"format":      "CSV",
			"name":        "CSV File",
			"description": "Comma-separated values for data import/export",
			"mime_type":   "text/csv",
		},
		{
			"format":      "JSON",
			"name":        "JSON Data",
			"description": "JavaScript Object Notation for API integration",
			"mime_type":   "application/json",
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"data": formats,
	})
}

// DownloadReport handles report file downloads
func (h *ReportHandler) DownloadReport(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	reportIDStr := c.Param("id")
	reportID, err := uuid.Parse(reportIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid report ID"})
		return
	}

	report, err := h.reportService.GetReport(reportID, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Report not found"})
		return
	}

	if report.Status != reports.StatusCompleted || report.FilePath == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Report not ready for download"})
		return
	}

	// Set appropriate headers based on format
	var contentType string
	switch report.Format {
	case reports.FormatPDF:
		contentType = "application/pdf"
	case reports.FormatExcel:
		contentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case reports.FormatCSV:
		contentType = "text/csv"
	case reports.FormatJSON:
		contentType = "application/json"
	default:
		contentType = "application/octet-stream"
	}

	c.Header("Content-Type", contentType)
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", 
		fmt.Sprintf("%s.%s", report.Name, strings.ToLower(string(report.Format)))))

	c.File(*report.FilePath)
}

// GetReportStatistics returns reporting statistics for admin
func (h *ReportHandler) GetReportStatistics(c *gin.Context) {
	// Check if user has admin role
	userRoles, exists := middleware.GetUserRoles(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	
	isAdmin := false
	for _, role := range userRoles {
		if role == "admin" {
			isAdmin = true
			break
		}
	}
	
	if !isAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	// This would typically query actual statistics from database
	// For now, return mock data
	stats := map[string]interface{}{
		"total_reports":        125,
		"reports_this_month":   45,
		"reports_this_week":    12,
		"most_popular_type":    "RFC_SUMMARY",
		"most_popular_format":  "PDF",
		"average_generation_time": 2.5,
		"success_rate":         98.2,
		"by_type": map[string]int{
			"RFC_SUMMARY":      35,
			"TASK_PROGRESS":    28,
			"UAT_RESULTS":      22,
			"SYSTEM_ANALYTICS": 18,
			"USER_ACTIVITY":    15,
			"DEPARTMENTAL":     5,
			"COMPLIANCE":       2,
		},
		"by_format": map[string]int{
			"PDF":   60,
			"EXCEL": 35,
			"CSV":   20,
			"JSON":  10,
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"data": stats,
	})
}