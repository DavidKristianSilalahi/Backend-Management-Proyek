package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"rfc-uat-management/internal/config"
	"rfc-uat-management/internal/database"
	"rfc-uat-management/internal/middleware"
)

type DashboardHandler struct {
	db     *database.DB
	config *config.Config
}

func NewDashboardHandler(db *database.DB, cfg *config.Config) *DashboardHandler {
	return &DashboardHandler{
		db:     db,
		config: cfg,
	}
}

// GetStats returns dashboard statistics
func (h *DashboardHandler) GetStats(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User ID not found in token",
		})
		return
	}

	// Get RFC counts by status
	rfcStatsQuery := `
		SELECT 
			rs.name as status_name,
			rs.color_code,
			COUNT(r.id) as count
		FROM rfc_status_lookup rs
		LEFT JOIN rfc_requests r ON rs.id = r.current_status_id
		GROUP BY rs.id, rs.name, rs.color_code, rs.sequence_order
		ORDER BY rs.sequence_order
	`

	rows, err := h.db.Query(rfcStatsQuery)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to fetch RFC statistics",
			"error":   err.Error(),
		})
		return
	}
	defer rows.Close()

	var rfcStats []map[string]interface{}
	totalRFCs := 0
	for rows.Next() {
		var statusName, colorCode string
		var count int

		if err := rows.Scan(&statusName, &colorCode, &count); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to scan RFC statistics",
				"error":   err.Error(),
			})
			return
		}

		rfcStats = append(rfcStats, map[string]interface{}{
			"status_name": statusName,
			"color_code":  colorCode,
			"count":       count,
		})
		totalRFCs += count
	}

	// Get user's task statistics
	taskStatsQuery := `
		SELECT 
			status,
			COUNT(*) as count
		FROM development_tasks 
		WHERE assigned_to_id = $1
		GROUP BY status
		ORDER BY 
			CASE status 
				WHEN 'TODO' THEN 1
				WHEN 'IN_PROGRESS' THEN 2
				WHEN 'REVIEW' THEN 3
				WHEN 'DONE' THEN 4
			END
	`

	taskRows, err := h.db.Query(taskStatsQuery, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to fetch task statistics",
			"error":   err.Error(),
		})
		return
	}
	defer taskRows.Close()

	var taskStats []map[string]interface{}
	totalTasks := 0
	for taskRows.Next() {
		var status string
		var count int

		if err := taskRows.Scan(&status, &count); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to scan task statistics",
				"error":   err.Error(),
			})
			return
		}

		taskStats = append(taskStats, map[string]interface{}{
			"status": status,
			"count":  count,
		})
		totalTasks += count
	}

	// Get UAT statistics
	uatStatsQuery := `
		SELECT 
			status,
			COUNT(*) as count
		FROM uat_sessions
		GROUP BY status
		ORDER BY 
			CASE status 
				WHEN 'PLANNED' THEN 1
				WHEN 'IN_PROGRESS' THEN 2
				WHEN 'COMPLETED' THEN 3
				WHEN 'CANCELLED' THEN 4
			END
	`

	uatRows, err := h.db.Query(uatStatsQuery)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to fetch UAT statistics",
			"error":   err.Error(),
		})
		return
	}
	defer uatRows.Close()

	var uatStats []map[string]interface{}
	totalUAT := 0
	for uatRows.Next() {
		var status string
		var count int

		if err := uatRows.Scan(&status, &count); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to scan UAT statistics",
				"error":   err.Error(),
			})
			return
		}

		uatStats = append(uatStats, map[string]interface{}{
			"status": status,
			"count":  count,
		})
		totalUAT += count
	}

	stats := map[string]interface{}{
		"rfc_stats": map[string]interface{}{
			"total":     totalRFCs,
			"by_status": rfcStats,
		},
		"task_stats": map[string]interface{}{
			"total":     totalTasks,
			"by_status": taskStats,
		},
		"uat_stats": map[string]interface{}{
			"total":     totalUAT,
			"by_status": uatStats,
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Dashboard statistics retrieved successfully",
		"data":    stats,
	})
}

// GetRecentRFCs returns recent RFC requests
func (h *DashboardHandler) GetRecentRFCs(c *gin.Context) {
	// Get user roles from context for potential filtering (future implementation)
	_, exists := middleware.GetUserRoles(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User roles not found in token",
		})
		return
	}

	limit := c.DefaultQuery("limit", "10")

	// Build query based on user roles
	query := `
		SELECT 
			r.id, r.rfc_number, r.title, 
			COALESCE(pl.name, 'Unknown') as priority,
			rs.name as status_name, rs.color_code,
			COALESCE(u.username, 'Unknown') as requestor_name,
			COALESCE(d.name, 'Unknown') as department_name,
			COALESCE(a.name, 'Unknown') as application_name,
			r.created_at, r.updated_at
		FROM rfc_requests r
		JOIN rfc_status_lookup rs ON r.current_status_id = rs.id
		LEFT JOIN users u ON r.requestor_id = u.id
		LEFT JOIN departments d ON u.department_id = d.id
		LEFT JOIN applications a ON r.application_id = a.id
		LEFT JOIN priority_levels pl ON r.priority_id = pl.id
		ORDER BY r.updated_at DESC
		LIMIT $1
	`

	rows, err := h.db.Query(query, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to fetch recent RFCs",
			"error":   err.Error(),
		})
		return
	}
	defer rows.Close()

	var rfcs []map[string]interface{}
	for rows.Next() {
		var rfc map[string]interface{} = make(map[string]interface{})
		var id, rfcNumber, title, impactLevel, statusName, colorCode string
		var requestorName, departmentName, applicationName string
		var createdAt, updatedAt string

		if err := rows.Scan(
			&id, &rfcNumber, &title, &impactLevel, &statusName, &colorCode,
			&requestorName, &departmentName, &applicationName,
			&createdAt, &updatedAt,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to scan RFC",
				"error":   err.Error(),
			})
			return
		}

		rfc["id"] = id
		rfc["rfc_number"] = rfcNumber
		rfc["title"] = title
		rfc["impact_level"] = impactLevel
		rfc["status_name"] = statusName
		rfc["color_code"] = colorCode
		rfc["requestor_name"] = requestorName
		rfc["department_name"] = departmentName
		rfc["application_name"] = applicationName
		rfc["created_at"] = createdAt
		rfc["updated_at"] = updatedAt

		rfcs = append(rfcs, rfc)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Recent RFCs retrieved successfully",
		"data":    rfcs,
	})
}

// GetMyTasks returns current user's tasks
func (h *DashboardHandler) GetMyTasks(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User ID not found in token",
		})
		return
	}

	limit := c.DefaultQuery("limit", "10")

	query := `
		SELECT 
			t.id, t.title, t.description, t.status, t.progress_percentage,
			t.estimated_hours, t.actual_hours, t.created_at, t.updated_at,
			r.rfc_number, r.title as rfc_title
		FROM development_tasks t
		JOIN rfc_requests r ON t.rfc_id = r.id
		WHERE t.assigned_to_id = $1 
			AND t.status != 'DONE'
		ORDER BY 
			CASE t.status 
				WHEN 'IN_PROGRESS' THEN 1
				WHEN 'TODO' THEN 2
				WHEN 'REVIEW' THEN 3
			END,
			t.created_at DESC
		LIMIT $2
	`

	rows, err := h.db.Query(query, userID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to fetch user tasks",
			"error":   err.Error(),
		})
		return
	}
	defer rows.Close()

	var tasks []map[string]interface{}
	for rows.Next() {
		var task map[string]interface{} = make(map[string]interface{})
		var id, title, status, rfcNumber, rfcTitle string
		var description, createdAt, updatedAt string
		var progressPercentage int
		var estimatedHours, actualHours *float64

		if err := rows.Scan(
			&id, &title, &description, &status, &progressPercentage,
			&estimatedHours, &actualHours, &createdAt, &updatedAt,
			&rfcNumber, &rfcTitle,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to scan task",
				"error":   err.Error(),
			})
			return
		}

		task["id"] = id
		task["title"] = title
		task["description"] = description
		task["status"] = status
		task["progress_percentage"] = progressPercentage
		task["estimated_hours"] = estimatedHours
		task["actual_hours"] = actualHours
		task["created_at"] = createdAt
		task["updated_at"] = updatedAt
		task["rfc_number"] = rfcNumber
		task["rfc_title"] = rfcTitle

		tasks = append(tasks, task)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "User tasks retrieved successfully",
		"data":    tasks,
	})
}
