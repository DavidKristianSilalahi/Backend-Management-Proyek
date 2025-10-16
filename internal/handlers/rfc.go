package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"rfc-uat-management/internal/config"
	"rfc-uat-management/internal/database"
	"rfc-uat-management/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

type RFCHandler struct {
	db     *database.DB
	config *config.Config
}

func NewRFCHandler(db *database.DB, cfg *config.Config) *RFCHandler {
	return &RFCHandler{
		db:     db,
		config: cfg,
	}
}

// Helper function to convert interface{} to JSON bytes for JSONB fields
func convertToJSONB(value interface{}) interface{} {
	if value == nil {
		return nil
	}

	var jsonData interface{}

	switch v := value.(type) {
	case string:
		// If it's a string, try to parse as JSON first
		if err := json.Unmarshal([]byte(v), &jsonData); err == nil {
			// It's valid JSON, use parsed data
			jsonData = jsonData
		} else {
			// If parsing fails, wrap in a simple object
			jsonData = map[string]interface{}{"value": v}
		}
	case map[string]interface{}, []interface{}:
		// Already proper JSON structure
		jsonData = v
	default:
		// For other types, wrap in a simple object
		jsonData = map[string]interface{}{"value": value}
	}

	// Convert to JSON bytes for PostgreSQL JSONB
	jsonBytes, err := json.Marshal(jsonData)
	if err != nil {
		// Fallback to null if marshaling fails
		return nil
	}

	return jsonBytes
}

// GetRFCStatuses returns all RFC statuses (public endpoint)
func (h *RFCHandler) GetRFCStatuses(c *gin.Context) {
	query := `
		SELECT id, code, name, description, sequence_order, is_initial, 
		       is_final, is_failure_state, required_role_codes, sla_hours, 
		       color_code, icon, created_at
		FROM rfc_status 
		ORDER BY sequence_order
	`

	rows, err := h.db.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Database error",
			"error":   err.Error(),
		})
		return
	}
	defer rows.Close()

	var statuses []map[string]interface{}
	for rows.Next() {
		var status map[string]interface{} = make(map[string]interface{})
		var id, code, name, description, colorCode, icon, createdAt string
		var sequenceOrder, slaHours int
		var isInitial, isFinal, isFailureState bool
		var requiredRoleCodes pq.StringArray

		if err := rows.Scan(
			&id, &code, &name, &description, &sequenceOrder, &isInitial,
			&isFinal, &isFailureState, &requiredRoleCodes, &slaHours,
			&colorCode, &icon, &createdAt,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to scan status",
				"error":   err.Error(),
			})
			return
		}

		status["id"] = id
		status["code"] = code
		status["name"] = name
		status["description"] = description
		status["sequence_order"] = sequenceOrder
		status["is_initial"] = isInitial
		status["is_final"] = isFinal
		status["is_failure_state"] = isFailureState
		status["required_role_codes"] = requiredRoleCodes
		status["sla_hours"] = slaHours
		status["color_code"] = colorCode
		status["icon"] = icon
		status["created_at"] = createdAt

		statuses = append(statuses, status)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "RFC statuses retrieved successfully",
		"data":    statuses,
	})
}

// GetRFCs handles GET /rfcs with filtering and pagination
func (h *RFCHandler) GetRFCs(c *gin.Context) {
	// Get user from context
	_, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User not found in context",
		})
		return
	}

	// Get query parameters
	status := c.Query("status")
	requestor := c.Query("requestor")
	department := c.Query("department")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset := (page - 1) * limit

	// Build query with filtering
	baseQuery := `
		SELECT 
			r.id, r.rfc_number, r.title, r.description, r.business_reason, 
			r.impact_if_not_done, r.impact_level, r.estimated_start_date, 
			r.estimated_end_date, r.estimated_hours, r.submitted_at, 
			r.approved_at, r.completed_at, r.created_at, r.updated_at,
			u.full_name as requestor_name, u.username as requestor_username,
			d.name as department_name, d.code as department_code,
			a.name as application_name, a.code as application_code,
			s.name as status_name, s.code as status_code, s.color_code as status_color
		FROM rfc_requests r
		JOIN users u ON r.requestor_id = u.id
		JOIN departments d ON r.department_id = d.id
		JOIN applications a ON r.application_id = a.id
		JOIN rfc_status s ON r.current_status_id = s.id
		WHERE 1=1`

	var args []interface{}
	argCount := 0

	// Add filters
	if status != "" {
		argCount++
		baseQuery += fmt.Sprintf(" AND s.code = $%d", argCount)
		args = append(args, status)
	}

	if requestor != "" {
		argCount++
		baseQuery += fmt.Sprintf(" AND r.requestor_id = $%d", argCount)
		args = append(args, requestor)
	}

	if department != "" {
		argCount++
		baseQuery += fmt.Sprintf(" AND r.department_id = $%d", argCount)
		args = append(args, department)
	}

	// Add ordering and pagination
	argCount++
	baseQuery += fmt.Sprintf(" ORDER BY r.created_at DESC LIMIT $%d", argCount)
	args = append(args, limit)

	argCount++
	baseQuery += fmt.Sprintf(" OFFSET $%d", argCount)
	args = append(args, offset)

	rows, err := h.db.Query(baseQuery, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to fetch RFCs",
			"error":   err.Error(),
		})
		return
	}
	defer rows.Close()

	var rfcs []map[string]interface{}

	for rows.Next() {
		var id, rfcNumber, title, description, businessReason, impactIfNotDone, impactLevel string
		var requestorName, requestorUsername, departmentName, departmentCode string
		var applicationName, applicationCode, statusName, statusCode, statusColor string
		var createdAt, updatedAt time.Time
		var estimatedStartDate, estimatedEndDate sql.NullTime
		var submittedAt, approvedAt, completedAt sql.NullTime
		var estimatedHours sql.NullInt32

		err := rows.Scan(
			&id, &rfcNumber, &title, &description,
			&businessReason, &impactIfNotDone, &impactLevel,
			&estimatedStartDate, &estimatedEndDate, &estimatedHours,
			&submittedAt, &approvedAt, &completedAt, &createdAt, &updatedAt,
			&requestorName, &requestorUsername,
			&departmentName, &departmentCode,
			&applicationName, &applicationCode,
			&statusName, &statusCode, &statusColor,
		)
		if err != nil {
			continue
		}

		rfc := map[string]interface{}{
			"id":                 id,
			"rfc_number":         rfcNumber,
			"title":              title,
			"description":        description,
			"business_reason":    businessReason,
			"impact_if_not_done": impactIfNotDone,
			"impact_level":       impactLevel,
			"created_at":         createdAt,
			"updated_at":         updatedAt,
			"requestor_name":     requestorName,
			"requestor_username": requestorUsername,
			"department_name":    departmentName,
			"department_code":    departmentCode,
			"application_name":   applicationName,
			"application_code":   applicationCode,
			"status_name":        statusName,
			"status_code":        statusCode,
			"status_color":       statusColor,
		}

		// Handle nullable fields
		if estimatedStartDate.Valid {
			rfc["estimated_start_date"] = estimatedStartDate.Time.Format("2006-01-02")
		}
		if estimatedEndDate.Valid {
			rfc["estimated_end_date"] = estimatedEndDate.Time.Format("2006-01-02")
		}
		if estimatedHours.Valid {
			rfc["estimated_hours"] = estimatedHours.Int32
		}
		if submittedAt.Valid {
			rfc["submitted_at"] = submittedAt.Time
		}
		if approvedAt.Valid {
			rfc["approved_at"] = approvedAt.Time
		}
		if completedAt.Valid {
			rfc["completed_at"] = completedAt.Time
		}

		rfcs = append(rfcs, rfc)
	}

	// Get total count for pagination
	countQuery := `
		SELECT COUNT(*) 
		FROM rfc_requests r
		JOIN rfc_status s ON r.current_status_id = s.id
		WHERE 1=1`

	var countArgs []interface{}
	countArgCount := 0

	if status != "" {
		countArgCount++
		countQuery += fmt.Sprintf(" AND s.code = $%d", countArgCount)
		countArgs = append(countArgs, status)
	}

	if requestor != "" {
		countArgCount++
		countQuery += fmt.Sprintf(" AND r.requestor_id = $%d", countArgCount)
		countArgs = append(countArgs, requestor)
	}

	if department != "" {
		countArgCount++
		countQuery += fmt.Sprintf(" AND r.department_id = $%d", countArgCount)
		countArgs = append(countArgs, department)
	}

	var total int
	err = h.db.QueryRow(countQuery, countArgs...).Scan(&total)
	if err != nil {
		total = 0
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    rfcs,
		"pagination": gin.H{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": (total + limit - 1) / limit,
		},
		"message": "RFCs retrieved successfully",
	})
}

func (h *RFCHandler) CreateRFC(c *gin.Context) {
	// Get user ID from context
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User not found in context",
		})
		return
	}

	// Parse request body
	var req struct {
		Title               string      `json:"title" binding:"required"`
		Description         string      `json:"description" binding:"required"`
		DepartmentID        string      `json:"department_id" binding:"required"`
		ApplicationID       string      `json:"application_id" binding:"required"`
		ChangeTypeID        *string     `json:"change_type_id"`
		PriorityID          *string     `json:"priority_id"`
		BusinessReason      string      `json:"business_reason" binding:"required"`
		ImpactIfNotDone     string      `json:"impact_if_not_done" binding:"required"`
		ImpactLevel         *string     `json:"impact_level"`
		AffectedModules     interface{} `json:"affected_modules"`
		Dependencies        interface{} `json:"dependencies"`
		RiskAssessment      interface{} `json:"risk_assessment"`
		TestingStrategy     interface{} `json:"testing_strategy"`
		ImplementationTasks interface{} `json:"implementation_tasks"`
		EstimatedStartDate  *string     `json:"estimated_start_date"`
		EstimatedEndDate    *string     `json:"estimated_end_date"`
		EstimatedHours      *int        `json:"estimated_hours"`
		RollbackPlan        *string     `json:"rollback_plan"`
		RecoveryTimeHours   *int        `json:"recovery_time_hours"`
		RequiredDevelopers  interface{} `json:"required_developers"`
		RequiredQA          interface{} `json:"required_qa"`
		RequiredDevops      *bool       `json:"required_devops"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request data",
			"error":   err.Error(),
		})
		return
	}

	// Validate impact_level if provided
	if req.ImpactLevel != nil {
		validLevels := []string{"HIGH", "MEDIUM", "LOW"}
		valid := false
		for _, level := range validLevels {
			if *req.ImpactLevel == level {
				valid = true
				break
			}
		}
		if !valid {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Invalid impact level. Must be HIGH, MEDIUM, or LOW",
				"error":   fmt.Sprintf("Received: %s", *req.ImpactLevel),
			})
			return
		}
	}

	// Get initial status (draft)
	var statusID string
	err := h.db.QueryRow("SELECT id FROM rfc_status WHERE is_initial = true").Scan(&statusID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to get initial status",
			"error":   err.Error(),
		})
		return
	}

	// Insert new RFC
	query := `
		INSERT INTO rfc_requests (
			title, description, requestor_id, department_id, application_id, 
			change_type_id, priority_id, business_reason, impact_if_not_done, 
			impact_level, affected_modules, dependencies, risk_assessment, 
			testing_strategy, implementation_tasks, estimated_start_date, 
			estimated_end_date, estimated_hours, rollback_plan, recovery_time_hours,
			required_developers, required_qa, required_devops, current_status_id
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, 
			$16, $17, $18, $19, $20, $21, $22, $23, $24
		) RETURNING id, rfc_number, created_at`

	var rfcID, rfcNumber string
	var createdAt time.Time

	err = h.db.QueryRow(
		query,
		req.Title, req.Description, userID, req.DepartmentID, req.ApplicationID,
		req.ChangeTypeID, req.PriorityID, req.BusinessReason, req.ImpactIfNotDone,
		req.ImpactLevel, convertToJSONB(req.AffectedModules), convertToJSONB(req.Dependencies),
		convertToJSONB(req.RiskAssessment), convertToJSONB(req.TestingStrategy),
		convertToJSONB(req.ImplementationTasks), req.EstimatedStartDate,
		req.EstimatedEndDate, req.EstimatedHours, req.RollbackPlan, req.RecoveryTimeHours,
		convertToJSONB(req.RequiredDevelopers), convertToJSONB(req.RequiredQA), req.RequiredDevops, statusID,
	).Scan(&rfcID, &rfcNumber, &createdAt)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to create RFC",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data": gin.H{
			"id":         rfcID,
			"rfc_number": rfcNumber,
			"created_at": createdAt,
		},
		"message": "RFC created successfully",
	})
}

func (h *RFCHandler) GetRFCByID(c *gin.Context) {
	// Get user from context
	_, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User not found in context",
		})
		return
	}

	rfcID := c.Param("id")

	query := `
		SELECT 
			r.id, r.rfc_number, r.title, r.description, r.business_reason, 
			r.impact_if_not_done, r.impact_level, r.affected_modules, r.dependencies,
			r.risk_assessment, r.testing_strategy, r.implementation_tasks,
			r.estimated_start_date, r.estimated_end_date, r.estimated_hours, 
			r.rollback_plan, r.recovery_time_hours, r.required_developers, 
			r.required_qa, r.required_devops, r.submitted_at, r.approved_at, 
			r.completed_at, r.created_at, r.updated_at,
			u.full_name as requestor_name, u.username as requestor_username, u.id as requestor_id,
			d.name as department_name, d.code as department_code,
			a.name as application_name, a.code as application_code,
			s.name as status_name, s.code as status_code, s.color_code as status_color,
			ct.name as change_type_name, ct.code as change_type_code,
			pl.name as priority_name, pl.code as priority_code,
			au.full_name as assigned_to_name
		FROM rfc_requests r
		JOIN users u ON r.requestor_id = u.id
		JOIN departments d ON r.department_id = d.id
		JOIN applications a ON r.application_id = a.id
		JOIN rfc_status s ON r.current_status_id = s.id
		LEFT JOIN change_types ct ON r.change_type_id = ct.id
		LEFT JOIN priority_levels pl ON r.priority_id = pl.id
		LEFT JOIN users au ON r.assigned_to_user_id = au.id
		WHERE r.id = $1`

	var rfc map[string]interface{} = make(map[string]interface{})
	var id, rfcNumber, title, description, businessReason, impactIfNotDone string
	var impactLevel, rollbackPlan sql.NullString
	var affectedModules, dependencies, riskAssessment, testingStrategy, implementationTasks []byte
	var requiredDevelopers, requiredQA []byte
	var estimatedStartDate, estimatedEndDate sql.NullTime
	var submittedAt, approvedAt, completedAt sql.NullTime
	var estimatedHours, recoveryTimeHours sql.NullInt32
	var requiredDevops sql.NullBool
	var createdAt, updatedAt time.Time
	var requestorName, requestorUsername, requestorID string
	var departmentName, departmentCode, applicationName, applicationCode string
	var statusName, statusCode, statusColor string
	var changeTypeName, changeTypeCode, priorityName, priorityCode sql.NullString
	var assignedToName sql.NullString

	err := h.db.QueryRow(query, rfcID).Scan(
		&id, &rfcNumber, &title, &description, &businessReason,
		&impactIfNotDone, &impactLevel, &affectedModules, &dependencies,
		&riskAssessment, &testingStrategy, &implementationTasks,
		&estimatedStartDate, &estimatedEndDate, &estimatedHours,
		&rollbackPlan, &recoveryTimeHours, &requiredDevelopers,
		&requiredQA, &requiredDevops, &submittedAt, &approvedAt,
		&completedAt, &createdAt, &updatedAt,
		&requestorName, &requestorUsername, &requestorID,
		&departmentName, &departmentCode,
		&applicationName, &applicationCode,
		&statusName, &statusCode, &statusColor,
		&changeTypeName, &changeTypeCode,
		&priorityName, &priorityCode,
		&assignedToName,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "RFC not found",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to fetch RFC",
				"error":   err.Error(),
			})
		}
		return
	}

	// Build response
	rfc["id"] = id
	rfc["rfc_number"] = rfcNumber
	rfc["title"] = title
	rfc["description"] = description
	rfc["business_reason"] = businessReason
	rfc["impact_if_not_done"] = impactIfNotDone
	rfc["created_at"] = createdAt
	rfc["updated_at"] = updatedAt

	// Requestor info
	rfc["requestor"] = map[string]interface{}{
		"id":       requestorID,
		"name":     requestorName,
		"username": requestorUsername,
	}

	// Department info
	rfc["department"] = map[string]interface{}{
		"name": departmentName,
		"code": departmentCode,
	}

	// Application info
	rfc["application"] = map[string]interface{}{
		"name": applicationName,
		"code": applicationCode,
	}

	// Status info
	rfc["status"] = map[string]interface{}{
		"name":  statusName,
		"code":  statusCode,
		"color": statusColor,
	}

	// Handle nullable fields
	if impactLevel.Valid {
		rfc["impact_level"] = impactLevel.String
	}
	if rollbackPlan.Valid {
		rfc["rollback_plan"] = rollbackPlan.String
	}
	if estimatedStartDate.Valid {
		rfc["estimated_start_date"] = estimatedStartDate.Time.Format("2006-01-02")
	}
	if estimatedEndDate.Valid {
		rfc["estimated_end_date"] = estimatedEndDate.Time.Format("2006-01-02")
	}
	if estimatedHours.Valid {
		rfc["estimated_hours"] = estimatedHours.Int32
	}
	if recoveryTimeHours.Valid {
		rfc["recovery_time_hours"] = recoveryTimeHours.Int32
	}
	if requiredDevops.Valid {
		rfc["required_devops"] = requiredDevops.Bool
	}
	if submittedAt.Valid {
		rfc["submitted_at"] = submittedAt.Time
	}
	if approvedAt.Valid {
		rfc["approved_at"] = approvedAt.Time
	}
	if completedAt.Valid {
		rfc["completed_at"] = completedAt.Time
	}
	if changeTypeName.Valid && changeTypeCode.Valid {
		rfc["change_type"] = map[string]interface{}{
			"name": changeTypeName.String,
			"code": changeTypeCode.String,
		}
	}
	if priorityName.Valid && priorityCode.Valid {
		rfc["priority"] = map[string]interface{}{
			"name": priorityName.String,
			"code": priorityCode.String,
		}
	}
	if assignedToName.Valid {
		rfc["assigned_to"] = assignedToName.String
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    rfc,
		"message": "RFC retrieved successfully",
	})
}

func (h *RFCHandler) UpdateRFC(c *gin.Context) {
	// Get user from context
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User not found in context",
		})
		return
	}

	rfcID := c.Param("id")

	// Parse request body
	var req struct {
		Title               *string                `json:"title"`
		Description         *string                `json:"description"`
		DepartmentID        *string                `json:"department_id"`
		ApplicationID       *string                `json:"application_id"`
		ChangeTypeID        *string                `json:"change_type_id"`
		PriorityID          *string                `json:"priority_id"`
		BusinessReason      *string                `json:"business_reason"`
		ImpactIfNotDone     *string                `json:"impact_if_not_done"`
		ImpactLevel         *string                `json:"impact_level"`
		AffectedModules     map[string]interface{} `json:"affected_modules"`
		Dependencies        map[string]interface{} `json:"dependencies"`
		RiskAssessment      map[string]interface{} `json:"risk_assessment"`
		TestingStrategy     map[string]interface{} `json:"testing_strategy"`
		ImplementationTasks map[string]interface{} `json:"implementation_tasks"`
		EstimatedStartDate  *string                `json:"estimated_start_date"`
		EstimatedEndDate    *string                `json:"estimated_end_date"`
		EstimatedHours      *int                   `json:"estimated_hours"`
		RollbackPlan        *string                `json:"rollback_plan"`
		RecoveryTimeHours   *int                   `json:"recovery_time_hours"`
		RequiredDevelopers  map[string]interface{} `json:"required_developers"`
		RequiredQA          map[string]interface{} `json:"required_qa"`
		RequiredDevops      *bool                  `json:"required_devops"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request data",
			"error":   err.Error(),
		})
		return
	}

	// Check if RFC exists and get current info
	var currentRequestorID, currentStatusCode string
	err := h.db.QueryRow(`
		SELECT r.requestor_id, s.code
		FROM rfc_requests r
		JOIN rfc_status s ON r.current_status_id = s.id
		WHERE r.id = $1
	`, rfcID).Scan(&currentRequestorID, &currentStatusCode)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "RFC not found",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to get RFC info",
				"error":   err.Error(),
			})
		}
		return
	}

	// Business rule: Only requestor can edit RFC, and only in draft status
	if userID.String() != currentRequestorID {
		c.JSON(http.StatusForbidden, gin.H{
			"success": false,
			"message": "Only the RFC requestor can edit this RFC",
		})
		return
	}

	if currentStatusCode != "draft" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "RFC can only be edited in draft status",
		})
		return
	}

	// Build dynamic update query
	setParts := []string{}
	args := []interface{}{}
	argCount := 0

	if req.Title != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("title = $%d", argCount))
		args = append(args, *req.Title)
	}
	if req.Description != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("description = $%d", argCount))
		args = append(args, *req.Description)
	}
	if req.DepartmentID != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("department_id = $%d", argCount))
		args = append(args, *req.DepartmentID)
	}
	if req.ApplicationID != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("application_id = $%d", argCount))
		args = append(args, *req.ApplicationID)
	}
	if req.ChangeTypeID != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("change_type_id = $%d", argCount))
		args = append(args, *req.ChangeTypeID)
	}
	if req.PriorityID != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("priority_id = $%d", argCount))
		args = append(args, *req.PriorityID)
	}
	if req.BusinessReason != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("business_reason = $%d", argCount))
		args = append(args, *req.BusinessReason)
	}
	if req.ImpactIfNotDone != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("impact_if_not_done = $%d", argCount))
		args = append(args, *req.ImpactIfNotDone)
	}
	if req.ImpactLevel != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("impact_level = $%d", argCount))
		args = append(args, *req.ImpactLevel)
	}
	if req.AffectedModules != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("affected_modules = $%d", argCount))
		args = append(args, req.AffectedModules)
	}
	if req.Dependencies != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("dependencies = $%d", argCount))
		args = append(args, req.Dependencies)
	}
	if req.RiskAssessment != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("risk_assessment = $%d", argCount))
		args = append(args, req.RiskAssessment)
	}
	if req.TestingStrategy != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("testing_strategy = $%d", argCount))
		args = append(args, req.TestingStrategy)
	}
	if req.ImplementationTasks != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("implementation_tasks = $%d", argCount))
		args = append(args, req.ImplementationTasks)
	}
	if req.EstimatedStartDate != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("estimated_start_date = $%d", argCount))
		args = append(args, *req.EstimatedStartDate)
	}
	if req.EstimatedEndDate != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("estimated_end_date = $%d", argCount))
		args = append(args, *req.EstimatedEndDate)
	}
	if req.EstimatedHours != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("estimated_hours = $%d", argCount))
		args = append(args, *req.EstimatedHours)
	}
	if req.RollbackPlan != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("rollback_plan = $%d", argCount))
		args = append(args, *req.RollbackPlan)
	}
	if req.RecoveryTimeHours != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("recovery_time_hours = $%d", argCount))
		args = append(args, *req.RecoveryTimeHours)
	}
	if req.RequiredDevelopers != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("required_developers = $%d", argCount))
		args = append(args, req.RequiredDevelopers)
	}
	if req.RequiredQA != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("required_qa = $%d", argCount))
		args = append(args, req.RequiredQA)
	}
	if req.RequiredDevops != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("required_devops = $%d", argCount))
		args = append(args, *req.RequiredDevops)
	}

	if len(setParts) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "No fields to update",
		})
		return
	}

	// Add updated_at
	argCount++
	setParts = append(setParts, fmt.Sprintf("updated_at = $%d", argCount))
	args = append(args, time.Now())

	// Add WHERE clause
	argCount++
	whereClause := fmt.Sprintf(" WHERE id = $%d", argCount)
	args = append(args, rfcID)

	// Execute update
	updateQuery := "UPDATE rfc_requests SET " + fmt.Sprintf("%s", setParts[0])
	for i := 1; i < len(setParts); i++ {
		updateQuery += ", " + setParts[i]
	}
	updateQuery += whereClause

	_, err = h.db.Exec(updateQuery, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to update RFC",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"rfc_id":     rfcID,
			"updated_at": time.Now(),
		},
		"message": "RFC updated successfully",
	})
}

func (h *RFCHandler) DeleteRFC(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{
		"success": false,
		"message": "Delete RFC functionality not implemented yet",
	})
}

func (h *RFCHandler) UpdateStatus(c *gin.Context) {
	// Get user from context
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User not found in context",
		})
		return
	}

	// Debug log to check userID value
	fmt.Printf("DEBUG: userID from middleware: %s\n", userID.String())

	rfcID := c.Param("id")

	// Parse request body
	var req struct {
		StatusCode     string                 `json:"status_code" binding:"required"`
		ChangeReason   string                 `json:"change_reason"`
		ChangeNotes    string                 `json:"change_notes"`
		AdditionalData map[string]interface{} `json:"additional_data"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request data",
			"error":   err.Error(),
		})
		return
	}

	// Start transaction
	tx, err := h.db.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to start transaction",
			"error":   err.Error(),
		})
		return
	}
	defer tx.Rollback()

	// Get current RFC and status
	var currentStatusID, currentStatusCode string
	var requestorID string
	err = tx.QueryRow(`
		SELECT r.current_status_id, s.code, r.requestor_id
		FROM rfc_requests r
		JOIN rfc_status s ON r.current_status_id = s.id
		WHERE r.id = $1
	`, rfcID).Scan(&currentStatusID, &currentStatusCode, &requestorID)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "RFC not found",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to get current RFC status",
				"error":   err.Error(),
			})
		}
		return
	}

	// Check if status change is valid
	if currentStatusCode == req.StatusCode {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "RFC is already in the requested status",
		})
		return
	}

	// Get target status details
	var targetStatusID, targetStatusName string
	var requiredRoles pq.StringArray
	var isInitial, isFinal, isFailureState bool
	var sequenceOrder int

	err = tx.QueryRow(`
		SELECT id, name, required_role_codes, is_initial, is_final, is_failure_state, sequence_order
		FROM rfc_status 
		WHERE code = $1
	`, req.StatusCode).Scan(&targetStatusID, &targetStatusName, &requiredRoles,
		&isInitial, &isFinal, &isFailureState, &sequenceOrder)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Invalid status code",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to get target status",
				"error":   err.Error(),
			})
		}
		return
	}

	// Check if user has required role for this status transition
	hasRequiredRole := false

	// Get user roles from database
	userRoleQuery := `
		SELECT r.code 
		FROM user_roles ur 
		JOIN roles r ON ur.role_id = r.id 
		WHERE ur.user_id = $1
	`
	rows, err := tx.Query(userRoleQuery, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to get user roles",
			"error":   err.Error(),
		})
		return
	}
	defer rows.Close()

	var userRoles []string
	for rows.Next() {
		var roleCode string
		if err := rows.Scan(&roleCode); err != nil {
			continue
		}
		userRoles = append(userRoles, roleCode)
	}

	// Check if user has any required role
	for _, userRole := range userRoles {
		for _, requiredRole := range requiredRoles {
			if userRole == requiredRole {
				hasRequiredRole = true
				break
			}
		}
		if hasRequiredRole {
			break
		}
	}

	if !hasRequiredRole {
		c.JSON(http.StatusForbidden, gin.H{
			"success": false,
			"message": fmt.Sprintf("Insufficient permissions. Required roles: %v", requiredRoles),
		})
		return
	}

	// Additional business rules validation
	if err := h.validateStatusTransition(currentStatusCode, req.StatusCode, userID.String(), requestorID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	// Update RFC status
	var submittedAt, approvedAt, completedAt sql.NullTime
	now := time.Now()

	// Set timestamp based on status
	switch req.StatusCode {
	case "under_review":
		submittedAt = sql.NullTime{Time: now, Valid: true}
	case "approved":
		approvedAt = sql.NullTime{Time: now, Valid: true}
	case "selesai":
		completedAt = sql.NullTime{Time: now, Valid: true}
	}

	updateQuery := `
		UPDATE rfc_requests 
		SET current_status_id = $1, updated_at = $2, assigned_to_user_id = $3`
	args := []interface{}{targetStatusID, now, userID}
	argCount := 3

	if submittedAt.Valid {
		argCount++
		updateQuery += fmt.Sprintf(", submitted_at = $%d", argCount)
		args = append(args, submittedAt.Time)
	}
	if approvedAt.Valid {
		argCount++
		updateQuery += fmt.Sprintf(", approved_at = $%d", argCount)
		args = append(args, approvedAt.Time)
	}
	if completedAt.Valid {
		argCount++
		updateQuery += fmt.Sprintf(", completed_at = $%d", argCount)
		args = append(args, completedAt.Time)
	}

	argCount++
	updateQuery += fmt.Sprintf(" WHERE id = $%d", argCount)
	args = append(args, rfcID)

	fmt.Printf("DEBUG: Executing update query: %s with args: %v\n", updateQuery, args)
	_, err = tx.Exec(updateQuery, args...)
	if err != nil {
		fmt.Printf("DEBUG: Update query error: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to update RFC status in database",
			"error":   err.Error(),
		})
		return
	}

	// Note: Status history is automatically created by database trigger
	// No manual insert needed

	// Commit transaction
	if err = tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to commit transaction",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"rfc_id":      rfcID,
			"from_status": currentStatusCode,
			"to_status":   req.StatusCode,
			"status_name": targetStatusName,
			"changed_by":  userID.String(),
			"changed_at":  now,
		},
		"message": "RFC status updated successfully",
	})
}

// validateStatusTransition checks business rules for status transitions
func (h *RFCHandler) validateStatusTransition(fromStatus, toStatus string, currentUserID string, requestorID string) error {
	// Business rule: Only requestor can submit their own RFC
	if toStatus == "under_review" && currentUserID != requestorID {
		return fmt.Errorf("only the RFC requestor can submit for review")
	}

	// Business rule: Cannot go backwards in normal flow (except to perbaikan)
	statusSequence := map[string]int{
		"draft": 1, "under_review": 2, "approved": 3,
		"on_progress": 4, "ready_to_uat": 5, "perbaikan": 6,
		"selesai": 7, "cancelled": 8,
	}

	fromSeq := statusSequence[fromStatus]
	toSeq := statusSequence[toStatus]

	// Allow progression and special cases
	if toSeq > fromSeq || toStatus == "perbaikan" || toStatus == "cancelled" {
		return nil
	}

	// Allow returning from perbaikan to on_progress
	if fromStatus == "perbaikan" && toStatus == "on_progress" {
		return nil
	}

	return fmt.Errorf("invalid status transition from %s to %s", fromStatus, toStatus)
}

func (h *RFCHandler) GetStatusHistory(c *gin.Context) {
	// Get user from context
	_, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User not found in context",
		})
		return
	}

	rfcID := c.Param("id")

	// Check if RFC exists
	var rfcTitle string
	err := h.db.QueryRow("SELECT title FROM rfc_requests WHERE id = $1", rfcID).Scan(&rfcTitle)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "RFC not found",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to check RFC existence",
				"error":   err.Error(),
			})
		}
		return
	}

	// Get status history
	query := `
		SELECT 
			h.id, h.change_reason, h.change_notes, h.duration_in_previous_status,
			h.additional_data, h.created_at,
			fs.code as from_status_code, fs.name as from_status_name, fs.color_code as from_status_color,
			ts.code as to_status_code, ts.name as to_status_name, ts.color_code as to_status_color,
			u.full_name as changed_by_name, u.username as changed_by_username
		FROM rfc_status_history h
		LEFT JOIN rfc_status fs ON h.from_status_id = fs.id
		JOIN rfc_status ts ON h.to_status_id = ts.id
		JOIN users u ON h.changed_by = u.id
		WHERE h.rfc_id = $1
		ORDER BY h.created_at ASC
	`

	rows, err := h.db.Query(query, rfcID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to fetch status history",
			"error":   err.Error(),
		})
		return
	}
	defer rows.Close()

	var history []map[string]interface{}

	for rows.Next() {
		var historyItem map[string]interface{} = make(map[string]interface{})
		var id, changeReason, changeNotes string
		var additionalData []byte
		var duration sql.NullString
		var createdAt time.Time
		var fromStatusCode, fromStatusName, fromStatusColor sql.NullString
		var toStatusCode, toStatusName, toStatusColor string
		var changedByName, changedByUsername string

		err := rows.Scan(
			&id, &changeReason, &changeNotes, &duration, &additionalData, &createdAt,
			&fromStatusCode, &fromStatusName, &fromStatusColor,
			&toStatusCode, &toStatusName, &toStatusColor,
			&changedByName, &changedByUsername,
		)
		if err != nil {
			continue
		}

		historyItem["id"] = id
		historyItem["change_reason"] = changeReason
		historyItem["change_notes"] = changeNotes
		historyItem["created_at"] = createdAt

		// From status (nullable for initial status)
		if fromStatusCode.Valid {
			historyItem["from_status"] = map[string]interface{}{
				"code":  fromStatusCode.String,
				"name":  fromStatusName.String,
				"color": fromStatusColor.String,
			}
		} else {
			historyItem["from_status"] = nil
		}

		// To status
		historyItem["to_status"] = map[string]interface{}{
			"code":  toStatusCode,
			"name":  toStatusName,
			"color": toStatusColor,
		}

		// Changed by
		historyItem["changed_by"] = map[string]interface{}{
			"name":     changedByName,
			"username": changedByUsername,
		}

		// Duration in previous status
		if duration.Valid {
			historyItem["duration_in_previous_status"] = duration.String
		}

		// Additional data
		if len(additionalData) > 0 {
			historyItem["additional_data"] = string(additionalData)
		}

		history = append(history, historyItem)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"rfc_id":    rfcID,
			"rfc_title": rfcTitle,
			"history":   history,
		},
		"message": "Status history retrieved successfully",
	})
}

func (h *RFCHandler) GetComments(c *gin.Context) {
	rfcID := c.Param("id")

	// Check if RFC exists
	var rfcExists bool
	err := h.db.QueryRow("SELECT EXISTS(SELECT 1 FROM rfc_requests WHERE id = $1)", rfcID).Scan(&rfcExists)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to check RFC existence",
			"error":   err.Error(),
		})
		return
	}

	if !rfcExists {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "RFC not found",
		})
		return
	}

	// Get comments with user information
	rows, err := h.db.Query(`
		SELECT 
			c.id,
			c.comment_text,
			c.created_at,
			u.id as user_id,
			u.full_name as user_name,
			u.username
		FROM rfc_comments c
		JOIN users u ON c.author_id = u.id
		WHERE c.rfc_id = $1
		ORDER BY c.created_at ASC
	`, rfcID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to get comments",
			"error":   err.Error(),
		})
		return
	}
	defer rows.Close()

	var comments []gin.H
	for rows.Next() {
		var (
			commentID string
			comment   string
			createdAt time.Time
			userID    string
			userName  string
			username  string
		)

		err := rows.Scan(
			&commentID,
			&comment,
			&createdAt,
			&userID,
			&userName,
			&username,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to parse comment data",
				"error":   err.Error(),
			})
			return
		}

		commentData := gin.H{
			"id":         commentID,
			"comment":    comment,
			"created_at": createdAt,
			"user": gin.H{
				"id":       userID,
				"name":     userName,
				"username": username,
			},
		}

		comments = append(comments, commentData)
	}

	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Error occurred while processing comments",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Comments retrieved successfully",
		"data":    comments,
	})
}

func (h *RFCHandler) AddComment(c *gin.Context) {
	// Get user from context
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User not found in context",
		})
		return
	}

	rfcID := c.Param("id")

	// Parse request body
	var req struct {
		Comment string `json:"comment" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request data",
			"error":   err.Error(),
		})
		return
	}

	// Check if RFC exists
	var rfcExists bool
	err := h.db.QueryRow("SELECT EXISTS(SELECT 1 FROM rfc_requests WHERE id = $1)", rfcID).Scan(&rfcExists)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to check RFC existence",
			"error":   err.Error(),
		})
		return
	}

	if !rfcExists {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "RFC not found",
		})
		return
	}

	// Insert comment
	var commentID string
	var createdAt time.Time

	err = h.db.QueryRow(`
		INSERT INTO rfc_comments (rfc_id, author_id, comment_text)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`, rfcID, userID, req.Comment).Scan(&commentID, &createdAt)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to add comment",
			"error":   err.Error(),
		})
		return
	}

	// Get user info for response
	var userName, username string
	err = h.db.QueryRow(`
		SELECT full_name, username FROM users WHERE id = $1
	`, userID).Scan(&userName, &username)

	if err != nil {
		userName = "Unknown User"
		username = "unknown"
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Comment added successfully",
		"data": gin.H{
			"id":         commentID,
			"rfc_id":     rfcID,
			"comment":    req.Comment,
			"created_at": createdAt,
			"user": gin.H{
				"id":       userID.String(),
				"name":     userName,
				"username": username,
			},
		},
	})
}

func (h *RFCHandler) GetAttachments(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{
		"success": false,
		"message": "Get attachments functionality not implemented yet",
	})
}

func (h *RFCHandler) UploadAttachment(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{
		"success": false,
		"message": "Upload attachment functionality not implemented yet",
	})
}

func (h *RFCHandler) DeleteAttachment(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{
		"success": false,
		"message": "Delete attachment functionality not implemented yet",
	})
}
