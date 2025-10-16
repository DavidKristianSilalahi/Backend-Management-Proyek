package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"rfc-uat-management/internal/scheduler"
)

type ScheduledReportsHandler struct {
	schedulerService *scheduler.SchedulerService
}

func NewScheduledReportsHandler(schedulerService *scheduler.SchedulerService) *ScheduledReportsHandler {
	return &ScheduledReportsHandler{
		schedulerService: schedulerService,
	}
}

// CreateScheduledReport creates a new scheduled report
func (h *ScheduledReportsHandler) CreateScheduledReport(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req scheduler.CreateScheduledReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	job, err := h.schedulerService.CreateScheduledReport(req, userID.(uuid.UUID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Scheduled report created successfully",
		"data":    job,
	})
}

// GetScheduledReports retrieves scheduled reports with pagination
func (h *ScheduledReportsHandler) GetScheduledReports(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// Parse pagination parameters
	limitStr := c.DefaultQuery("limit", "10")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	jobs, total, err := h.schedulerService.GetScheduledReports(userID.(uuid.UUID), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": jobs,
		"pagination": gin.H{
			"total":  total,
			"limit":  limit,
			"offset": offset,
			"pages":  (total + limit - 1) / limit,
		},
	})
}

// GetScheduledReport retrieves a specific scheduled report
func (h *ScheduledReportsHandler) GetScheduledReport(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID"})
		return
	}

	job, err := h.schedulerService.GetScheduledReport(id, userID.(uuid.UUID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Scheduled report not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": job})
}

// UpdateScheduledReport updates an existing scheduled report
func (h *ScheduledReportsHandler) UpdateScheduledReport(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID"})
		return
	}

	var req scheduler.UpdateScheduledReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	job, err := h.schedulerService.UpdateScheduledReport(id, req, userID.(uuid.UUID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Scheduled report updated successfully",
		"data":    job,
	})
}

// DeleteScheduledReport deletes a scheduled report
func (h *ScheduledReportsHandler) DeleteScheduledReport(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID"})
		return
	}

	err = h.schedulerService.DeleteScheduledReport(id, userID.(uuid.UUID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Scheduled report deleted successfully"})
}

// ToggleScheduledReport toggles active status of a scheduled report
func (h *ScheduledReportsHandler) ToggleScheduledReport(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID"})
		return
	}

	var req struct {
		IsActive bool `json:"is_active"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	job, err := h.schedulerService.ToggleScheduledReport(id, req.IsActive, userID.(uuid.UUID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	status := "deactivated"
	if req.IsActive {
		status = "activated"
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Scheduled report " + status + " successfully",
		"data":    job,
	})
}

// RunScheduledReport manually triggers a scheduled report
func (h *ScheduledReportsHandler) RunScheduledReport(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID"})
		return
	}

	reportID, err := h.schedulerService.RunScheduledReport(id, userID.(uuid.UUID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "Scheduled report triggered successfully",
		"report_id": reportID,
	})
}

// GetSchedulerStatus returns scheduler service status and statistics
func (h *ScheduledReportsHandler) GetSchedulerStatus(c *gin.Context) {
	_, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// Check if user is admin
	role, exists := c.Get("role")
	if !exists || role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
		return
	}

	status, err := h.schedulerService.GetStatus()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": status})
}

// GetFrequencyOptions returns available frequency options for scheduled reports
func (h *ScheduledReportsHandler) GetFrequencyOptions(c *gin.Context) {
	frequencies := []struct {
		Value       string `json:"value"`
		Label       string `json:"label"`
		Description string `json:"description"`
		CronExpr    string `json:"cron_expression"`
	}{
		{
			Value:       "HOURLY",
			Label:       "Hourly",
			Description: "Every hour",
			CronExpr:    "0 0 * * * *",
		},
		{
			Value:       "DAILY",
			Label:       "Daily",
			Description: "Every day at 8:00 AM",
			CronExpr:    "0 0 8 * * *",
		},
		{
			Value:       "WEEKLY",
			Label:       "Weekly",
			Description: "Every Monday at 8:00 AM",
			CronExpr:    "0 0 8 * * 1",
		},
		{
			Value:       "MONTHLY",
			Label:       "Monthly",
			Description: "First day of each month at 8:00 AM",
			CronExpr:    "0 0 8 1 * *",
		},
		{
			Value:       "QUARTERLY",
			Label:       "Quarterly",
			Description: "First day of quarter (Jan, Apr, Jul, Oct) at 8:00 AM",
			CronExpr:    "0 0 8 1 1,4,7,10 *",
		},
	}

	c.JSON(http.StatusOK, gin.H{"data": frequencies})
}