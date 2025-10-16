package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"rfc-uat-management/internal/config"
	"rfc-uat-management/internal/database"
	"rfc-uat-management/internal/models"
)

type UATHandler struct {
	db     *database.DB
	config *config.Config
}

func NewUATHandler(db *database.DB, cfg *config.Config) *UATHandler {
	return &UATHandler{
		db:     db,
		config: cfg,
	}
}

// GetSessions retrieves UAT sessions with filtering and pagination
func (h *UATHandler) GetSessions(c *gin.Context) {
	// Get user context from JWT middleware
	_, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Success: false,
			Message: "User not authenticated",
		})
		return
	}

	// Parse query parameters
	rfcID := c.Query("rfc_id")
	status := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset := (page - 1) * limit

	// Build query
	query := `
		SELECT us.id, us.rfc_id, us.session_name, us.description, us.scheduled_by_id,
		       us.scheduled_date, us.scheduled_time, us.duration_hours, us.status,
		       us.overall_result, us.completion_percentage, us.created_at, us.updated_at,
		       u.full_name as scheduled_by_name,
		       rfc.title as rfc_title
		FROM uat_sessions us
		JOIN users u ON us.scheduled_by_id = u.id
		JOIN rfc_requests rfc ON us.rfc_id = rfc.id
		WHERE 1=1`

	args := []interface{}{}
	argCount := 0

	if rfcID != "" {
		argCount++
		query += fmt.Sprintf(" AND us.rfc_id = $%d", argCount)
		args = append(args, rfcID)
	}

	if status != "" {
		argCount++
		query += fmt.Sprintf(" AND us.status = $%d", argCount)
		args = append(args, status)
	}

	query += " ORDER BY us.created_at DESC"

	if limit > 0 {
		argCount++
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, limit)

		argCount++
		query += fmt.Sprintf(" OFFSET $%d", argCount)
		args = append(args, offset)
	}

	rows, err := h.db.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to retrieve UAT sessions",
		})
		return
	}
	defer rows.Close()

	var sessions []map[string]interface{}
	for rows.Next() {
		var session models.UATSession
		var scheduledByName, rfcTitle string

		err := rows.Scan(
			&session.ID, &session.RFCID, &session.SessionName, &session.Description,
			&session.ScheduledByID, &session.ScheduledDate, &session.ScheduledTime,
			&session.DurationHours, &session.Status, &session.OverallResult,
			&session.CompletionPercentage, &session.CreatedAt, &session.UpdatedAt,
			&scheduledByName, &rfcTitle,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.APIResponse{
				Success: false,
				Message: "Failed to scan UAT session data",
			})
			return
		}

		sessionMap := map[string]interface{}{
			"id":                    session.ID,
			"rfc_id":                session.RFCID,
			"rfc_title":             rfcTitle,
			"session_name":          session.SessionName,
			"description":           session.Description,
			"scheduled_by_id":       session.ScheduledByID,
			"scheduled_by_name":     scheduledByName,
			"scheduled_date":        session.ScheduledDate,
			"scheduled_time":        session.ScheduledTime,
			"duration_hours":        session.DurationHours,
			"status":                session.Status,
			"overall_result":        session.OverallResult,
			"completion_percentage": session.CompletionPercentage,
			"created_at":            session.CreatedAt,
			"updated_at":            session.UpdatedAt,
		}
		sessions = append(sessions, sessionMap)
	}

	// Get total count for pagination
	countQuery := `SELECT COUNT(*) FROM uat_sessions us WHERE 1=1`
	countArgs := []interface{}{}
	argCount = 0

	if rfcID != "" {
		argCount++
		countQuery += fmt.Sprintf(" AND us.rfc_id = $%d", argCount)
		countArgs = append(countArgs, rfcID)
	}

	if status != "" {
		argCount++
		countQuery += fmt.Sprintf(" AND us.status = $%d", argCount)
		countArgs = append(countArgs, status)
	}

	var total int
	err = h.db.QueryRow(countQuery, countArgs...).Scan(&total)
	if err != nil {
		total = 0
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "UAT sessions retrieved successfully",
		Data: map[string]interface{}{
			"sessions": sessions,
			"pagination": map[string]interface{}{
				"page":        page,
				"limit":       limit,
				"total":       total,
				"total_pages": (total + limit - 1) / limit,
			},
		},
	})
}

// CreateSession creates a new UAT session
func (h *UATHandler) CreateSession(c *gin.Context) {
	// Get user context from JWT middleware
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Success: false,
			Message: "User not authenticated",
		})
		return
	}

	// Check if user has QA role
	var hasQARole bool
	err := h.db.QueryRow(`
		SELECT EXISTS(
			SELECT 1 FROM user_roles ur 
			JOIN roles r ON ur.role_id = r.id 
			WHERE ur.user_id = $1 AND r.code = 'qa'
		)`, userID).Scan(&hasQARole)

	if err != nil || !hasQARole {
		c.JSON(http.StatusForbidden, models.APIResponse{
			Success: false,
			Message: "Only QA personnel can create UAT sessions",
		})
		return
	}

	var req struct {
		RFCID         uuid.UUID `json:"rfc_id" binding:"required"`
		SessionName   string    `json:"session_name" binding:"required"`
		Description   *string   `json:"description"`
		ScheduledDate time.Time `json:"scheduled_date" binding:"required"`
		ScheduledTime *string   `json:"scheduled_time"`
		DurationHours *float64  `json:"duration_hours"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: fmt.Sprintf("Invalid input: %v", err),
		})
		return
	}

	// Validate RFC exists
	var rfcExists bool
	err = h.db.QueryRow("SELECT EXISTS(SELECT 1 FROM rfc_requests WHERE id = $1)", req.RFCID).Scan(&rfcExists)
	if err != nil || !rfcExists {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "RFC not found",
		})
		return
	}

	// Create UAT session
	sessionID := uuid.New()
	query := `
		INSERT INTO uat_sessions (id, rfc_id, session_name, description, scheduled_by_id, 
		                         scheduled_date, scheduled_time, duration_hours, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'SCHEDULED')
		RETURNING id, created_at, updated_at`

	var createdAt, updatedAt time.Time
	err = h.db.QueryRow(
		query, sessionID, req.RFCID, req.SessionName, req.Description,
		userID, req.ScheduledDate, req.ScheduledTime, req.DurationHours,
	).Scan(&sessionID, &createdAt, &updatedAt)

	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to create UAT session",
		})
		return
	}

	c.JSON(http.StatusCreated, models.APIResponse{
		Success: true,
		Message: "UAT session created successfully",
		Data: map[string]interface{}{
			"id":              sessionID,
			"rfc_id":          req.RFCID,
			"session_name":    req.SessionName,
			"description":     req.Description,
			"scheduled_by_id": userID,
			"scheduled_date":  req.ScheduledDate,
			"scheduled_time":  req.ScheduledTime,
			"duration_hours":  req.DurationHours,
			"status":          "SCHEDULED",
			"created_at":      createdAt,
			"updated_at":      updatedAt,
		},
	})
}

// GetSessionByID retrieves a specific UAT session by ID
func (h *UATHandler) GetSessionByID(c *gin.Context) {
	// Get user context from JWT middleware
	_, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Success: false,
			Message: "User not authenticated",
		})
		return
	}

	sessionID := c.Param("id")
	sessionUUID, err := uuid.Parse(sessionID)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Invalid session ID format",
		})
		return
	}

	query := `
		SELECT us.id, us.rfc_id, us.session_name, us.description, us.scheduled_by_id,
		       us.scheduled_date, us.scheduled_time, us.duration_hours, us.status,
		       us.overall_result, us.completion_percentage, us.created_at, us.updated_at,
		       u.full_name as scheduled_by_name,
		       rfc.title as rfc_title
		FROM uat_sessions us
		JOIN users u ON us.scheduled_by_id = u.id
		JOIN rfc_requests rfc ON us.rfc_id = rfc.id
		WHERE us.id = $1`

	var session models.UATSession
	var scheduledByName, rfcTitle string

	err = h.db.QueryRow(query, sessionUUID).Scan(
		&session.ID, &session.RFCID, &session.SessionName, &session.Description,
		&session.ScheduledByID, &session.ScheduledDate, &session.ScheduledTime,
		&session.DurationHours, &session.Status, &session.OverallResult,
		&session.CompletionPercentage, &session.CreatedAt, &session.UpdatedAt,
		&scheduledByName, &rfcTitle,
	)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, models.APIResponse{
			Success: false,
			Message: "UAT session not found",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to retrieve UAT session",
		})
		return
	}

	// Get test cases count and statistics
	testCaseStats := map[string]int{}
	statsQuery := `
		SELECT status, COUNT(*) 
		FROM uat_test_cases 
		WHERE uat_session_id = $1 
		GROUP BY status`

	rows, err := h.db.Query(statsQuery, sessionUUID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var status string
			var count int
			rows.Scan(&status, &count)
			testCaseStats[status] = count
		}
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "UAT session retrieved successfully",
		Data: map[string]interface{}{
			"id":                    session.ID,
			"rfc_id":                session.RFCID,
			"rfc_title":             rfcTitle,
			"session_name":          session.SessionName,
			"description":           session.Description,
			"scheduled_by_id":       session.ScheduledByID,
			"scheduled_by_name":     scheduledByName,
			"scheduled_date":        session.ScheduledDate,
			"scheduled_time":        session.ScheduledTime,
			"duration_hours":        session.DurationHours,
			"status":                session.Status,
			"overall_result":        session.OverallResult,
			"completion_percentage": session.CompletionPercentage,
			"test_case_stats":       testCaseStats,
			"created_at":            session.CreatedAt,
			"updated_at":            session.UpdatedAt,
		},
	})
}

// UpdateSession updates a UAT session
func (h *UATHandler) UpdateSession(c *gin.Context) {
	// Get user context from JWT middleware
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Success: false,
			Message: "User not authenticated",
		})
		return
	}

	sessionID := c.Param("id")
	sessionUUID, err := uuid.Parse(sessionID)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Invalid session ID format",
		})
		return
	}

	// Check if session exists and get current data
	var currentSession models.UATSession
	err = h.db.QueryRow(
		"SELECT id, scheduled_by_id, status FROM uat_sessions WHERE id = $1",
		sessionUUID,
	).Scan(&currentSession.ID, &currentSession.ScheduledByID, &currentSession.Status)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, models.APIResponse{
			Success: false,
			Message: "UAT session not found",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to retrieve UAT session",
		})
		return
	}

	// Check authorization (only session creator or qa can update)
	var hasQARole bool
	err = h.db.QueryRow(`
		SELECT EXISTS(
			SELECT 1 FROM user_roles ur 
			JOIN roles r ON ur.role_id = r.id 
			WHERE ur.user_id = $1 AND r.code = 'qa'
		)`, userID).Scan(&hasQARole)

	userUUID, ok := userID.(uuid.UUID)
	if !ok {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Invalid user context",
		})
		return
	}

	if currentSession.ScheduledByID != userUUID && !hasQARole {
		c.JSON(http.StatusForbidden, models.APIResponse{
			Success: false,
			Message: "You can only update UAT sessions you created",
		})
		return
	}

	var req struct {
		SessionName          *string    `json:"session_name"`
		Description          *string    `json:"description"`
		ScheduledDate        *time.Time `json:"scheduled_date"`
		ScheduledTime        *string    `json:"scheduled_time"`
		DurationHours        *float64   `json:"duration_hours"`
		Status               *string    `json:"status"`
		OverallResult        *string    `json:"overall_result"`
		CompletionPercentage *int       `json:"completion_percentage"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: fmt.Sprintf("Invalid input: %v", err),
		})
		return
	}

	// Validate status values
	if req.Status != nil {
		validStatuses := []string{"SCHEDULED", "IN_PROGRESS", "COMPLETED", "CANCELLED"}
		valid := false
		for _, status := range validStatuses {
			if *req.Status == status {
				valid = true
				break
			}
		}
		if !valid {
			c.JSON(http.StatusBadRequest, models.APIResponse{
				Success: false,
				Message: "Invalid status. Must be one of: SCHEDULED, IN_PROGRESS, COMPLETED, CANCELLED",
			})
			return
		}
	}

	// Build dynamic update query
	setParts := []string{}
	args := []interface{}{}
	argCount := 0

	if req.SessionName != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("session_name = $%d", argCount))
		args = append(args, *req.SessionName)
	}
	if req.Description != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("description = $%d", argCount))
		args = append(args, *req.Description)
	}
	if req.ScheduledDate != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("scheduled_date = $%d", argCount))
		args = append(args, *req.ScheduledDate)
	}
	if req.Status != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("status = $%d", argCount))
		args = append(args, *req.Status)
	}
	if req.ScheduledTime != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("scheduled_time = $%d", argCount))
		args = append(args, *req.ScheduledTime)
	}
	if req.DurationHours != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("duration_hours = $%d", argCount))
		args = append(args, *req.DurationHours)
	}
	if req.OverallResult != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("overall_result = $%d", argCount))
		args = append(args, *req.OverallResult)
	}
	if req.CompletionPercentage != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("completion_percentage = $%d", argCount))
		args = append(args, *req.CompletionPercentage)
	}

	if len(setParts) == 0 {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "No fields to update",
		})
		return
	}

	// Add updated_at and session ID
	argCount++
	setParts = append(setParts, fmt.Sprintf("updated_at = $%d", argCount))
	args = append(args, time.Now())

	argCount++
	args = append(args, sessionUUID)

	query := fmt.Sprintf("UPDATE uat_sessions SET %s WHERE id = $%d RETURNING id, updated_at",
		strings.Join(setParts, ", "), argCount)

	var updatedID uuid.UUID
	var updatedAt time.Time
	err = h.db.QueryRow(query, args...).Scan(&updatedID, &updatedAt)

	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to update UAT session",
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "UAT session updated successfully",
		Data: map[string]interface{}{
			"id":         updatedID,
			"updated_at": updatedAt,
		},
	})
}

// DeleteSession deletes a UAT session
func (h *UATHandler) DeleteSession(c *gin.Context) {
	// Get user context from JWT middleware
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Success: false,
			Message: "User not authenticated",
		})
		return
	}

	sessionID := c.Param("id")
	sessionUUID, err := uuid.Parse(sessionID)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Invalid session ID format",
		})
		return
	}

	// Check if session exists and get creator
	var scheduledByID uuid.UUID
	var status string
	err = h.db.QueryRow(
		"SELECT scheduled_by_id, status FROM uat_sessions WHERE id = $1",
		sessionUUID,
	).Scan(&scheduledByID, &status)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, models.APIResponse{
			Success: false,
			Message: "UAT session not found",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to retrieve UAT session",
		})
		return
	}

	// Check authorization (only session creator or qa can delete)
	var hasQARole bool
	err = h.db.QueryRow(`
		SELECT EXISTS(
			SELECT 1 FROM user_roles ur 
			JOIN roles r ON ur.role_id = r.id 
			WHERE ur.user_id = $1 AND r.code = 'qa'
		)`, userID).Scan(&hasQARole)

	if scheduledByID.String() != userID.(string) && !hasQARole {
		c.JSON(http.StatusForbidden, models.APIResponse{
			Success: false,
			Message: "You can only delete UAT sessions you created",
		})
		return
	}

	// Don't allow deletion of IN_PROGRESS or COMPLETED sessions
	if status == "IN_PROGRESS" || status == "COMPLETED" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Cannot delete UAT sessions that are in progress or completed",
		})
		return
	}

	// Delete session (CASCADE will delete associated test cases)
	_, err = h.db.Exec("DELETE FROM uat_sessions WHERE id = $1", sessionUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to delete UAT session",
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "UAT session deleted successfully",
	})
}

// GetTestCases retrieves test cases for a UAT session
func (h *UATHandler) GetTestCases(c *gin.Context) {
	// Get user context from JWT middleware
	_, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Success: false,
			Message: "User not authenticated",
		})
		return
	}

	sessionID := c.Param("id")
	sessionUUID, err := uuid.Parse(sessionID)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Invalid session ID format",
		})
		return
	}

	// Verify session exists
	var sessionExists bool
	err = h.db.QueryRow("SELECT EXISTS(SELECT 1 FROM uat_sessions WHERE id = $1)", sessionUUID).Scan(&sessionExists)
	if err != nil || !sessionExists {
		c.JSON(http.StatusNotFound, models.APIResponse{
			Success: false,
			Message: "UAT session not found",
		})
		return
	}

	// Get test cases
	query := `
		SELECT tc.id, tc.uat_session_id, tc.test_case_number, tc.title, tc.description,
		       tc.preconditions, tc.test_steps, tc.expected_result, tc.priority, tc.category,
		       tc.status, tc.actual_result, tc.notes, tc.tested_by_id, tc.tested_at, tc.created_at,
		       u.full_name as tested_by_name
		FROM uat_test_cases tc
		LEFT JOIN users u ON tc.tested_by_id = u.id
		WHERE tc.uat_session_id = $1
		ORDER BY tc.test_case_number`

	rows, err := h.db.Query(query, sessionUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to retrieve test cases",
		})
		return
	}
	defer rows.Close()

	var testCases []map[string]interface{}
	for rows.Next() {
		var testCase models.UATTestCase
		var testedByName sql.NullString

		err := rows.Scan(
			&testCase.ID, &testCase.UATSessionID, &testCase.TestCaseNumber,
			&testCase.Title, &testCase.Description, &testCase.Preconditions,
			&testCase.TestSteps, &testCase.ExpectedResult, &testCase.Priority,
			&testCase.Category, &testCase.Status, &testCase.ActualResult,
			&testCase.Notes, &testCase.TestedByID, &testCase.TestedAt,
			&testCase.CreatedAt, &testedByName,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.APIResponse{
				Success: false,
				Message: "Failed to scan test case data",
			})
			return
		}

		// Parse test steps JSON
		var testSteps interface{}
		if len(testCase.TestSteps) > 0 {
			json.Unmarshal(testCase.TestSteps, &testSteps)
		}

		testCaseMap := map[string]interface{}{
			"id":               testCase.ID,
			"uat_session_id":   testCase.UATSessionID,
			"test_case_number": testCase.TestCaseNumber,
			"title":            testCase.Title,
			"description":      testCase.Description,
			"preconditions":    testCase.Preconditions,
			"test_steps":       testSteps,
			"expected_result":  testCase.ExpectedResult,
			"priority":         testCase.Priority,
			"category":         testCase.Category,
			"status":           testCase.Status,
			"actual_result":    testCase.ActualResult,
			"notes":            testCase.Notes,
			"tested_by_id":     testCase.TestedByID,
			"tested_by_name":   testedByName.String,
			"tested_at":        testCase.TestedAt,
			"created_at":       testCase.CreatedAt,
		}
		testCases = append(testCases, testCaseMap)
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Test cases retrieved successfully",
		Data:    testCases,
	})
}

// CreateTestCase creates a new test case for a UAT session
func (h *UATHandler) CreateTestCase(c *gin.Context) {
	// Get user context from JWT middleware
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Success: false,
			Message: "User not authenticated",
		})
		return
	}

	// Check if user has QA role
	var hasQARole bool
	err := h.db.QueryRow(`
		SELECT EXISTS(
			SELECT 1 FROM user_roles ur 
			JOIN roles r ON ur.role_id = r.id 
			WHERE ur.user_id = $1 AND r.code = 'qa'
		)`, userID).Scan(&hasQARole)

	if err != nil || !hasQARole {
		c.JSON(http.StatusForbidden, models.APIResponse{
			Success: false,
			Message: "Only QA personnel can create test cases",
		})
		return
	}

	sessionID := c.Param("id")
	sessionUUID, err := uuid.Parse(sessionID)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Invalid session ID format",
		})
		return
	}

	// Verify session exists and is not completed
	var sessionStatus string
	err = h.db.QueryRow("SELECT status FROM uat_sessions WHERE id = $1", sessionUUID).Scan(&sessionStatus)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, models.APIResponse{
			Success: false,
			Message: "UAT session not found",
		})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to verify UAT session",
		})
		return
	}

	if sessionStatus == "COMPLETED" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Cannot add test cases to completed UAT session",
		})
		return
	}

	var req struct {
		TestCaseNumber string                   `json:"test_case_number" binding:"required"`
		Title          string                   `json:"title" binding:"required"`
		Description    string                   `json:"description" binding:"required"`
		Preconditions  *string                  `json:"preconditions"`
		TestSteps      []map[string]interface{} `json:"test_steps" binding:"required"`
		ExpectedResult string                   `json:"expected_result" binding:"required"`
		Priority       string                   `json:"priority"`
		Category       *string                  `json:"category"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: fmt.Sprintf("Invalid input: %v", err),
		})
		return
	}

	// Validate priority
	if req.Priority == "" {
		req.Priority = "MEDIUM"
	}

	// Convert test steps to JSON
	testStepsJSON, err := json.Marshal(req.TestSteps)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Invalid test steps format",
		})
		return
	}

	// Create test case
	testCaseID := uuid.New()
	query := `
		INSERT INTO uat_test_cases (id, uat_session_id, test_case_number, title, description,
		                           preconditions, test_steps, expected_result, priority, category, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 'NOT_TESTED')
		RETURNING id, created_at`

	var createdAt time.Time
	err = h.db.QueryRow(
		query, testCaseID, sessionUUID, req.TestCaseNumber, req.Title, req.Description,
		req.Preconditions, testStepsJSON, req.ExpectedResult, req.Priority, req.Category,
	).Scan(&testCaseID, &createdAt)

	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to create test case",
		})
		return
	}

	c.JSON(http.StatusCreated, models.APIResponse{
		Success: true,
		Message: "Test case created successfully",
		Data: map[string]interface{}{
			"id":               testCaseID,
			"uat_session_id":   sessionUUID,
			"test_case_number": req.TestCaseNumber,
			"title":            req.Title,
			"description":      req.Description,
			"preconditions":    req.Preconditions,
			"test_steps":       req.TestSteps,
			"expected_result":  req.ExpectedResult,
			"priority":         req.Priority,
			"category":         req.Category,
			"status":           "NOT_TESTED",
			"created_at":       createdAt,
		},
	})
}

// UpdateTestCase updates a test case (including test execution results)
func (h *UATHandler) UpdateTestCase(c *gin.Context) {
	// Get user context from JWT middleware
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Success: false,
			Message: "User not authenticated",
		})
		return
	}

	testCaseID := c.Param("id")
	testCaseUUID, err := uuid.Parse(testCaseID)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Invalid test case ID format",
		})
		return
	}

	// Check if test case exists
	var sessionStatus string
	err = h.db.QueryRow(`
		SELECT us.status 
		FROM uat_test_cases tc
		JOIN uat_sessions us ON tc.uat_session_id = us.id
		WHERE tc.id = $1`,
		testCaseUUID,
	).Scan(&sessionStatus)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, models.APIResponse{
			Success: false,
			Message: "Test case not found",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to retrieve test case",
		})
		return
	}

	var req struct {
		Title        *string `json:"title"`
		Description  *string `json:"description"`
		Status       *string `json:"status"`
		ActualResult *string `json:"actual_result"`
		Notes        *string `json:"notes"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: fmt.Sprintf("Invalid input: %v", err),
		})
		return
	}

	// Validate status if provided
	if req.Status != nil {
		validStatuses := []string{"NOT_TESTED", "PASS", "FAIL", "BLOCKED"}
		valid := false
		for _, status := range validStatuses {
			if *req.Status == status {
				valid = true
				break
			}
		}
		if !valid {
			c.JSON(http.StatusBadRequest, models.APIResponse{
				Success: false,
				Message: "Invalid status. Must be one of: NOT_TESTED, PASS, FAIL, BLOCKED",
			})
			return
		}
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
	if req.Status != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("status = $%d", argCount))
		args = append(args, *req.Status)

		// If setting status to executed (PASS/FAIL), record tester and time
		if *req.Status == "PASS" || *req.Status == "FAIL" {
			argCount++
			setParts = append(setParts, fmt.Sprintf("tested_by_id = $%d", argCount))
			args = append(args, userID)

			argCount++
			setParts = append(setParts, fmt.Sprintf("tested_at = $%d", argCount))
			args = append(args, time.Now())
		}
	}
	if req.ActualResult != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("actual_result = $%d", argCount))
		args = append(args, *req.ActualResult)
	}
	if req.Notes != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("notes = $%d", argCount))
		args = append(args, *req.Notes)
	}

	if len(setParts) == 0 {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "No fields to update",
		})
		return
	}

	// Add test case ID for WHERE clause
	argCount++
	args = append(args, testCaseUUID)

	query := fmt.Sprintf("UPDATE uat_test_cases SET %s WHERE id = $%d RETURNING id",
		fmt.Sprintf("%s", setParts[0]), argCount)

	for i := 1; i < len(setParts); i++ {
		query = fmt.Sprintf("%s, %s", query[:len(query)-len(fmt.Sprintf(" WHERE id = $%d RETURNING id", argCount))], setParts[i]) + fmt.Sprintf(" WHERE id = $%d RETURNING id", argCount)
	}

	var updatedID uuid.UUID
	err = h.db.QueryRow(query, args...).Scan(&updatedID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to update test case",
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Test case updated successfully",
		Data: map[string]interface{}{
			"id": updatedID,
		},
	})
}

// DeleteTestCase deletes a test case
func (h *UATHandler) DeleteTestCase(c *gin.Context) {
	// Get user context from JWT middleware
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Success: false,
			Message: "User not authenticated",
		})
		return
	}

	// Check if user has QA role
	var hasQARole bool
	err := h.db.QueryRow(`
		SELECT EXISTS(
			SELECT 1 FROM user_roles ur 
			JOIN roles r ON ur.role_id = r.id 
			WHERE ur.user_id = $1 AND r.code = 'qa'
		)`, userID).Scan(&hasQARole)

	if err != nil || !hasQARole {
		c.JSON(http.StatusForbidden, models.APIResponse{
			Success: false,
			Message: "Only QA personnel can delete test cases",
		})
		return
	}

	testCaseID := c.Param("id")
	testCaseUUID, err := uuid.Parse(testCaseID)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Invalid test case ID format",
		})
		return
	}

	// Check if test case exists and get session status
	var sessionStatus string
	err = h.db.QueryRow(`
		SELECT us.status 
		FROM uat_test_cases tc
		JOIN uat_sessions us ON tc.uat_session_id = us.id
		WHERE tc.id = $1`,
		testCaseUUID,
	).Scan(&sessionStatus)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, models.APIResponse{
			Success: false,
			Message: "Test case not found",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to retrieve test case",
		})
		return
	}

	// Don't allow deletion from completed or in-progress sessions
	if sessionStatus == "COMPLETED" || sessionStatus == "IN_PROGRESS" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Message: "Cannot delete test cases from in-progress or completed UAT sessions",
		})
		return
	}

	// Delete test case
	_, err = h.db.Exec("DELETE FROM uat_test_cases WHERE id = $1", testCaseUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Message: "Failed to delete test case",
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Test case deleted successfully",
	})
}
