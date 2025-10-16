package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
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

type TaskHandler struct {
	db     *database.DB
	config *config.Config
}

func NewTaskHandler(db *database.DB, cfg *config.Config) *TaskHandler {
	return &TaskHandler{
		db:     db,
		config: cfg,
	}
}

// GetTasks handles GET /api/v1/tasks - Get tasks with filtering and pagination
func (h *TaskHandler) GetTasks(c *gin.Context) {
	// Get user context from JWT middleware
	_, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User not authenticated",
		})
		return
	}

	// Parse query parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	status := c.Query("status")
	rfcID := c.Query("rfc_id")
	assignedTo := c.Query("assigned_to")
	taskType := c.Query("task_type")

	// Calculate offset
	offset := (page - 1) * limit

	// Build query with filters
	baseQuery := `
		SELECT 
			t.id, t.rfc_id, t.sprint_id, t.title, t.description, t.task_type,
			t.assigned_to_id, t.assigned_by_id, t.assigned_at, t.status,
			t.estimated_hours, t.actual_hours, t.progress_percentage,
			t.depends_on_task_ids, t.started_at, t.completed_at, t.created_at, t.updated_at,
			r.rfc_number, r.title as rfc_title,
			u_assigned.full_name as assigned_to_name,
			u_assigned_by.full_name as assigned_by_name
		FROM development_tasks t
		LEFT JOIN rfc_requests r ON t.rfc_id = r.id
		LEFT JOIN users u_assigned ON t.assigned_to_id = u_assigned.id
		LEFT JOIN users u_assigned_by ON t.assigned_by_id = u_assigned_by.id
		WHERE 1=1`

	countQuery := "SELECT COUNT(*) FROM development_tasks t WHERE 1=1"

	args := []interface{}{}
	argCount := 0

	// Add filters
	if status != "" {
		argCount++
		baseQuery += " AND t.status = $" + strconv.Itoa(argCount)
		countQuery += " AND t.status = $" + strconv.Itoa(argCount)
		args = append(args, status)
	}

	if rfcID != "" {
		argCount++
		baseQuery += " AND t.rfc_id = $" + strconv.Itoa(argCount)
		countQuery += " AND t.rfc_id = $" + strconv.Itoa(argCount)
		args = append(args, rfcID)
	}

	if assignedTo != "" {
		argCount++
		baseQuery += " AND t.assigned_to_id = $" + strconv.Itoa(argCount)
		countQuery += " AND t.assigned_to_id = $" + strconv.Itoa(argCount)
		args = append(args, assignedTo)
	}

	if taskType != "" {
		argCount++
		baseQuery += " AND t.task_type = $" + strconv.Itoa(argCount)
		countQuery += " AND t.task_type = $" + strconv.Itoa(argCount)
		args = append(args, taskType)
	}

	// Get total count
	var total int
	err := h.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		log.Printf("Error counting tasks: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to count tasks",
		})
		return
	}

	// Add pagination
	baseQuery += " ORDER BY t.created_at DESC"
	argCount++
	baseQuery += " LIMIT $" + strconv.Itoa(argCount)
	args = append(args, limit)
	argCount++
	baseQuery += " OFFSET $" + strconv.Itoa(argCount)
	args = append(args, offset)

	// Execute query
	rows, err := h.db.Query(baseQuery, args...)
	if err != nil {
		log.Printf("Error querying tasks: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to retrieve tasks",
		})
		return
	}
	defer rows.Close()

	var tasks []gin.H
	for rows.Next() {
		var task models.DevelopmentTask
		var rfcNumber, rfcTitle, assignedToName, assignedByName sql.NullString

		err := rows.Scan(
			&task.ID, &task.RFCID, &task.SprintID, &task.Title, &task.Description, &task.TaskType,
			&task.AssignedToID, &task.AssignedByID, &task.AssignedAt, &task.Status,
			&task.EstimatedHours, &task.ActualHours, &task.ProgressPercentage,
			&task.DependsOnTaskIDs, &task.StartedAt, &task.CompletedAt, &task.CreatedAt, &task.UpdatedAt,
			&rfcNumber, &rfcTitle, &assignedToName, &assignedByName,
		)
		if err != nil {
			log.Printf("Error scanning task: %v", err)
			continue
		}

		taskData := gin.H{
			"id":                  task.ID,
			"rfc_id":              task.RFCID,
			"sprint_id":           task.SprintID,
			"title":               task.Title,
			"description":         task.Description,
			"task_type":           task.TaskType,
			"assigned_to_id":      task.AssignedToID,
			"assigned_by_id":      task.AssignedByID,
			"assigned_at":         task.AssignedAt,
			"status":              task.Status,
			"estimated_hours":     task.EstimatedHours,
			"actual_hours":        task.ActualHours,
			"progress_percentage": task.ProgressPercentage,
			"depends_on_task_ids": task.DependsOnTaskIDs,
			"started_at":          task.StartedAt,
			"completed_at":        task.CompletedAt,
			"created_at":          task.CreatedAt,
			"updated_at":          task.UpdatedAt,
			"rfc": gin.H{
				"rfc_number": rfcNumber.String,
				"title":      rfcTitle.String,
			},
			"assigned_to": assignedToName.String,
			"assigned_by": assignedByName.String,
		}

		tasks = append(tasks, taskData)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Tasks retrieved successfully",
		"data": gin.H{
			"tasks": tasks,
			"pagination": gin.H{
				"current_page": page,
				"per_page":     limit,
				"total":        total,
				"total_pages":  (total + limit - 1) / limit,
			},
		},
	})
}

// CreateTask handles POST /api/v1/tasks - Create a new development task
func (h *TaskHandler) CreateTask(c *gin.Context) {
	// Get user context from JWT middleware
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User not authenticated",
		})
		return
	}

	// Parse request body
	var req struct {
		RFCID            string   `json:"rfc_id" binding:"required"`
		SprintID         *string  `json:"sprint_id"`
		Title            string   `json:"title" binding:"required"`
		Description      *string  `json:"description"`
		TaskType         *string  `json:"task_type"`
		AssignedToID     *string  `json:"assigned_to_id"`
		EstimatedHours   *float64 `json:"estimated_hours"`
		DependsOnTaskIDs []string `json:"depends_on_task_ids"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request data",
			"error":   err.Error(),
		})
		return
	}

	// Validate RFC exists
	rfcUUID, err := uuid.Parse(req.RFCID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid RFC ID format",
		})
		return
	}

	var rfcExists bool
	err = h.db.QueryRow("SELECT EXISTS(SELECT 1 FROM rfc_requests WHERE id = $1)", rfcUUID).Scan(&rfcExists)
	if err != nil {
		log.Printf("Error checking RFC existence: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to validate RFC",
		})
		return
	}

	if !rfcExists {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "RFC not found",
		})
		return
	}

	// Validate assigned user if provided
	var assignedToUUID *uuid.UUID
	if req.AssignedToID != nil && *req.AssignedToID != "" {
		assignedUUID, err := uuid.Parse(*req.AssignedToID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Invalid assigned user ID format",
			})
			return
		}

		var userExists bool
		err = h.db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)", assignedUUID).Scan(&userExists)
		if err != nil {
			log.Printf("Error checking user existence: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to validate assigned user",
			})
			return
		}

		if !userExists {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Assigned user not found",
			})
			return
		}
		assignedToUUID = &assignedUUID
	}

	// Parse sprint ID if provided
	var sprintUUID *uuid.UUID
	if req.SprintID != nil && *req.SprintID != "" {
		sprintParsed, err := uuid.Parse(*req.SprintID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Invalid sprint ID format",
			})
			return
		}
		sprintUUID = &sprintParsed
	}

	// Start transaction
	tx, err := h.db.Begin()
	if err != nil {
		log.Printf("Error starting transaction: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to create task",
		})
		return
	}
	defer tx.Rollback()

	// Create new task
	taskID := uuid.New()
	createdByUUID := userID.(uuid.UUID)
	now := time.Now()

	var assignedAt *time.Time
	if assignedToUUID != nil {
		assignedAt = &now
	}

	// Convert depends_on_task_ids to JSON
	var dependsOnTaskIDs []byte
	if len(req.DependsOnTaskIDs) > 0 {
		dependsOnTaskIDs, err = json.Marshal(req.DependsOnTaskIDs)
		if err != nil {
			log.Printf("Error marshaling depends_on_task_ids: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to process task dependencies",
			})
			return
		}
	} else {
		dependsOnTaskIDs = []byte("[]")
	}

	_, err = tx.Exec(`
		INSERT INTO development_tasks (
			id, rfc_id, sprint_id, title, description, task_type,
			assigned_to_id, assigned_by_id, assigned_at, status,
			estimated_hours, actual_hours, progress_percentage,
			depends_on_task_ids, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16
		)`,
		taskID, rfcUUID, sprintUUID, req.Title, req.Description, req.TaskType,
		assignedToUUID, &createdByUUID, assignedAt, "TODO",
		req.EstimatedHours, 0.0, 0, dependsOnTaskIDs, now, now,
	)

	if err != nil {
		log.Printf("Error creating task: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to create task",
		})
		return
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		log.Printf("Error committing transaction: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to create task",
		})
		return
	}

	// Return created task
	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Task created successfully",
		"data": gin.H{
			"id":                  taskID,
			"rfc_id":              rfcUUID,
			"sprint_id":           sprintUUID,
			"title":               req.Title,
			"description":         req.Description,
			"task_type":           req.TaskType,
			"assigned_to_id":      assignedToUUID,
			"assigned_by_id":      createdByUUID,
			"assigned_at":         assignedAt,
			"status":              "TODO",
			"estimated_hours":     req.EstimatedHours,
			"actual_hours":        0.0,
			"progress_percentage": 0,
			"depends_on_task_ids": req.DependsOnTaskIDs,
			"created_at":          now,
			"updated_at":          now,
		},
	})
}

// GetTaskByID handles GET /api/v1/tasks/:id - Get a specific task by ID
func (h *TaskHandler) GetTaskByID(c *gin.Context) {
	// Get user context from JWT middleware
	_, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User not authenticated",
		})
		return
	}

	// Parse task ID
	taskID := c.Param("id")
	taskUUID, err := uuid.Parse(taskID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid task ID format",
		})
		return
	}

	// Query task with related data
	query := `
		SELECT 
			t.id, t.rfc_id, t.sprint_id, t.title, t.description, t.task_type,
			t.assigned_to_id, t.assigned_by_id, t.assigned_at, t.status,
			t.estimated_hours, t.actual_hours, t.progress_percentage,
			t.depends_on_task_ids, t.started_at, t.completed_at, t.created_at, t.updated_at,
			r.rfc_number, r.title as rfc_title, r.current_status_id,
			rs.name as rfc_status_name, rs.code as rfc_status_code,
			u_assigned.full_name as assigned_to_name, u_assigned.email as assigned_to_email,
			u_assigned_by.full_name as assigned_by_name, u_assigned_by.email as assigned_by_email
		FROM development_tasks t
		LEFT JOIN rfc_requests r ON t.rfc_id = r.id
		LEFT JOIN rfc_status rs ON r.current_status_id = rs.id
		LEFT JOIN users u_assigned ON t.assigned_to_id = u_assigned.id
		LEFT JOIN users u_assigned_by ON t.assigned_by_id = u_assigned_by.id
		WHERE t.id = $1`

	var task models.DevelopmentTask
	var rfcNumber, rfcTitle, rfcStatusName, rfcStatusCode sql.NullString
	var assignedToName, assignedToEmail, assignedByName, assignedByEmail sql.NullString
	var rfcStatusID sql.NullString

	// Variables for JSON unmarshaling
	var dependsOnTaskIDsJSON []byte

	err = h.db.QueryRow(query, taskUUID).Scan(
		&task.ID, &task.RFCID, &task.SprintID, &task.Title, &task.Description, &task.TaskType,
		&task.AssignedToID, &task.AssignedByID, &task.AssignedAt, &task.Status,
		&task.EstimatedHours, &task.ActualHours, &task.ProgressPercentage,
		&dependsOnTaskIDsJSON, &task.StartedAt, &task.CompletedAt, &task.CreatedAt, &task.UpdatedAt,
		&rfcNumber, &rfcTitle, &rfcStatusID, &rfcStatusName, &rfcStatusCode,
		&assignedToName, &assignedToEmail, &assignedByName, &assignedByEmail,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "Task not found",
			})
		} else {
			log.Printf("Error retrieving task: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to retrieve task",
			})
		}
		return
	}

	// Parse JSONB to string array
	var dependsOnTaskIDs []string
	if dependsOnTaskIDsJSON != nil {
		err = json.Unmarshal(dependsOnTaskIDsJSON, &dependsOnTaskIDs)
		if err != nil {
			log.Printf("Error unmarshaling depends_on_task_ids: %v", err)
			dependsOnTaskIDs = []string{}
		}
	}

	// Set the parsed depends_on_task_ids to the task
	task.DependsOnTaskIDs = dependsOnTaskIDs

	// Get dependent tasks
	dependentTasksQuery := `
		SELECT id, title, status, progress_percentage
		FROM development_tasks
		WHERE id = ANY($1)`

	dependentTasks := []gin.H{}
	if len(task.DependsOnTaskIDs) > 0 {
		rows, err := h.db.Query(dependentTasksQuery, task.DependsOnTaskIDs)
		if err != nil {
			log.Printf("Error querying dependent tasks: %v", err)
		} else {
			defer rows.Close()
			for rows.Next() {
				var depTask struct {
					ID       uuid.UUID `db:"id"`
					Title    string    `db:"title"`
					Status   string    `db:"status"`
					Progress int       `db:"progress_percentage"`
				}
				if err := rows.Scan(&depTask.ID, &depTask.Title, &depTask.Status, &depTask.Progress); err == nil {
					dependentTasks = append(dependentTasks, gin.H{
						"id":                  depTask.ID,
						"title":               depTask.Title,
						"status":              depTask.Status,
						"progress_percentage": depTask.Progress,
					})
				}
			}
		}
	}

	// Prepare response
	taskData := gin.H{
		"id":                  task.ID,
		"rfc_id":              task.RFCID,
		"sprint_id":           task.SprintID,
		"title":               task.Title,
		"description":         task.Description,
		"task_type":           task.TaskType,
		"assigned_to_id":      task.AssignedToID,
		"assigned_by_id":      task.AssignedByID,
		"assigned_at":         task.AssignedAt,
		"status":              task.Status,
		"estimated_hours":     task.EstimatedHours,
		"actual_hours":        task.ActualHours,
		"progress_percentage": task.ProgressPercentage,
		"depends_on_task_ids": task.DependsOnTaskIDs,
		"started_at":          task.StartedAt,
		"completed_at":        task.CompletedAt,
		"created_at":          task.CreatedAt,
		"updated_at":          task.UpdatedAt,
		"rfc": gin.H{
			"id":         task.RFCID,
			"rfc_number": rfcNumber.String,
			"title":      rfcTitle.String,
			"status": gin.H{
				"name": rfcStatusName.String,
				"code": rfcStatusCode.String,
			},
		},
		"assigned_to": gin.H{
			"id":    task.AssignedToID,
			"name":  assignedToName.String,
			"email": assignedToEmail.String,
		},
		"assigned_by": gin.H{
			"id":    task.AssignedByID,
			"name":  assignedByName.String,
			"email": assignedByEmail.String,
		},
		"dependent_tasks": dependentTasks,
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Task retrieved successfully",
		"data":    taskData,
	})
}

// UpdateTask handles PUT /api/v1/tasks/:id - Update a task
func (h *TaskHandler) UpdateTask(c *gin.Context) {
	// Get user context from JWT middleware
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User not authenticated",
		})
		return
	}

	// Parse task ID
	taskID := c.Param("id")
	taskUUID, err := uuid.Parse(taskID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid task ID format",
		})
		return
	}

	// Parse request body
	var req struct {
		Title            *string  `json:"title"`
		Description      *string  `json:"description"`
		TaskType         *string  `json:"task_type"`
		AssignedToID     *string  `json:"assigned_to_id"`
		EstimatedHours   *float64 `json:"estimated_hours"`
		DependsOnTaskIDs []string `json:"depends_on_task_ids"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request data",
			"error":   err.Error(),
		})
		return
	}

	// Check if task exists and get current task data
	var currentTask models.DevelopmentTask
	err = h.db.QueryRow(`
		SELECT id, assigned_to_id, assigned_by_id, status, created_at
		FROM development_tasks WHERE id = $1`, taskUUID).Scan(
		&currentTask.ID, &currentTask.AssignedToID, &currentTask.AssignedByID,
		&currentTask.Status, &currentTask.CreatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "Task not found",
			})
		} else {
			log.Printf("Error retrieving task: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to retrieve task",
			})
		}
		return
	}

	// Authorization: Only assigned user, creator, or pic/coordinator can update
	currentUserID := userID.(uuid.UUID)
	canUpdate := false

	// Check if user is assigned to the task
	if currentTask.AssignedToID != nil && *currentTask.AssignedToID == currentUserID {
		canUpdate = true
	}

	// Check if user is the creator
	if currentTask.AssignedByID != nil && *currentTask.AssignedByID == currentUserID {
		canUpdate = true
	}

	// Check if user has pic or koordinator role
	if !canUpdate {
		var hasPermission bool
		err = h.db.QueryRow(`
			SELECT EXISTS(
				SELECT 1 FROM user_roles ur 
				JOIN roles r ON ur.role_id = r.id 
				WHERE ur.user_id = $1 AND r.code IN ('pic', 'koordinator_psid', 'kapokja')
			)`, currentUserID).Scan(&hasPermission)

		if err != nil {
			log.Printf("Error checking user permissions: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to check permissions",
			})
			return
		}
		canUpdate = hasPermission
	}

	if !canUpdate {
		c.JSON(http.StatusForbidden, gin.H{
			"success": false,
			"message": "You don't have permission to update this task",
		})
		return
	}

	// Validate assigned user if provided
	var assignedToUUID *uuid.UUID
	if req.AssignedToID != nil && *req.AssignedToID != "" {
		assignedUUID, err := uuid.Parse(*req.AssignedToID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Invalid assigned user ID format",
			})
			return
		}

		var userExists bool
		err = h.db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)", assignedUUID).Scan(&userExists)
		if err != nil {
			log.Printf("Error checking user existence: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to validate assigned user",
			})
			return
		}

		if !userExists {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Assigned user not found",
			})
			return
		}
		assignedToUUID = &assignedUUID
	}

	// Start transaction
	tx, err := h.db.Begin()
	if err != nil {
		log.Printf("Error starting transaction: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to update task",
		})
		return
	}
	defer tx.Rollback()

	// Build update query dynamically
	updates := []string{}
	args := []interface{}{}
	argCount := 0

	if req.Title != nil {
		argCount++
		updates = append(updates, "title = $"+strconv.Itoa(argCount))
		args = append(args, *req.Title)
	}

	if req.Description != nil {
		argCount++
		updates = append(updates, "description = $"+strconv.Itoa(argCount))
		args = append(args, *req.Description)
	}

	if req.TaskType != nil {
		argCount++
		updates = append(updates, "task_type = $"+strconv.Itoa(argCount))
		args = append(args, *req.TaskType)
	}

	if req.AssignedToID != nil {
		argCount++
		updates = append(updates, "assigned_to_id = $"+strconv.Itoa(argCount))
		args = append(args, assignedToUUID)

		// Update assigned_at if assignment changed
		if assignedToUUID != currentTask.AssignedToID {
			argCount++
			updates = append(updates, "assigned_at = $"+strconv.Itoa(argCount))
			args = append(args, time.Now())

			argCount++
			updates = append(updates, "assigned_by_id = $"+strconv.Itoa(argCount))
			args = append(args, currentUserID)
		}
	}

	if req.EstimatedHours != nil {
		argCount++
		updates = append(updates, "estimated_hours = $"+strconv.Itoa(argCount))
		args = append(args, *req.EstimatedHours)
	}

	if req.DependsOnTaskIDs != nil {
		argCount++
		updates = append(updates, "depends_on_task_ids = $"+strconv.Itoa(argCount))
		args = append(args, req.DependsOnTaskIDs)
	}

	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "No fields to update",
		})
		return
	}

	// Add updated_at
	argCount++
	updates = append(updates, "updated_at = $"+strconv.Itoa(argCount))
	args = append(args, time.Now())

	// Add WHERE clause
	argCount++
	args = append(args, taskUUID)

	// Execute update
	updateQuery := "UPDATE development_tasks SET " + strings.Join(updates, ", ") + " WHERE id = $" + strconv.Itoa(argCount)
	_, err = tx.Exec(updateQuery, args...)

	if err != nil {
		log.Printf("Error updating task: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to update task",
		})
		return
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		log.Printf("Error committing transaction: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to update task",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Task updated successfully",
		"data": gin.H{
			"id":         taskUUID,
			"updated_at": time.Now(),
		},
	})
}

// DeleteTask handles DELETE /api/v1/tasks/:id - Delete a task
func (h *TaskHandler) DeleteTask(c *gin.Context) {
	// Get user context from JWT middleware
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User not authenticated",
		})
		return
	}

	// Parse task ID
	taskID := c.Param("id")
	taskUUID, err := uuid.Parse(taskID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid task ID format",
		})
		return
	}

	// Check if task exists and get current task data
	var currentTask models.DevelopmentTask
	err = h.db.QueryRow(`
		SELECT id, assigned_by_id, status
		FROM development_tasks WHERE id = $1`, taskUUID).Scan(
		&currentTask.ID, &currentTask.AssignedByID, &currentTask.Status)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "Task not found",
			})
		} else {
			log.Printf("Error retrieving task: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to retrieve task",
			})
		}
		return
	}

	// Authorization: Only creator or pic/coordinator can delete
	currentUserID := userID.(uuid.UUID)
	canDelete := false

	// Check if user is the creator
	if currentTask.AssignedByID != nil && *currentTask.AssignedByID == currentUserID {
		canDelete = true
	}

	// Check if user has pic or koordinator role
	if !canDelete {
		var hasPermission bool
		err = h.db.QueryRow(`
			SELECT EXISTS(
				SELECT 1 FROM user_roles ur 
				JOIN roles r ON ur.role_id = r.id 
				WHERE ur.user_id = $1 AND r.code IN ('pic', 'koordinator_psid', 'kapokja')
			)`, currentUserID).Scan(&hasPermission)

		if err != nil {
			log.Printf("Error checking user permissions: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to check permissions",
			})
			return
		}
		canDelete = hasPermission
	}

	if !canDelete {
		c.JSON(http.StatusForbidden, gin.H{
			"success": false,
			"message": "You don't have permission to delete this task",
		})
		return
	}

	// Don't allow deletion of completed or in-progress tasks
	if currentTask.Status == "completed" || currentTask.Status == "in_progress" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Cannot delete completed or in-progress tasks",
		})
		return
	}

	// Delete the task
	_, err = h.db.Exec("DELETE FROM development_tasks WHERE id = $1", taskUUID)
	if err != nil {
		log.Printf("Error deleting task: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to delete task",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Task deleted successfully",
	})
}

// UpdateProgress handles POST /api/v1/tasks/:id/progress - Update task progress
func (h *TaskHandler) UpdateProgress(c *gin.Context) {
	// Get user context from JWT middleware
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User not authenticated",
		})
		return
	}

	// Parse task ID
	taskID := c.Param("id")
	taskUUID, err := uuid.Parse(taskID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid task ID format",
		})
		return
	}

	// Parse request body
	var req struct {
		Status             *string  `json:"status"`
		ProgressPercentage *int     `json:"progress_percentage"`
		ActualHours        *float64 `json:"actual_hours"`
		Notes              *string  `json:"notes"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request data",
			"error":   err.Error(),
		})
		return
	}

	// Validate status if provided
	validStatuses := []string{"TODO", "IN_PROGRESS", "REVIEW", "DONE"}
	if req.Status != nil {
		valid := false
		for _, status := range validStatuses {
			if *req.Status == status {
				valid = true
				break
			}
		}
		if !valid {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Invalid status. Must be one of: " + strings.Join(validStatuses, ", "),
			})
			return
		}
	}

	// Validate progress percentage
	if req.ProgressPercentage != nil && (*req.ProgressPercentage < 0 || *req.ProgressPercentage > 100) {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Progress percentage must be between 0 and 100",
		})
		return
	}

	// Check if task exists and get current task data
	var currentTask models.DevelopmentTask
	err = h.db.QueryRow(`
		SELECT id, assigned_to_id, assigned_by_id, status, progress_percentage, started_at, completed_at
		FROM development_tasks WHERE id = $1`, taskUUID).Scan(
		&currentTask.ID, &currentTask.AssignedToID, &currentTask.AssignedByID,
		&currentTask.Status, &currentTask.ProgressPercentage, &currentTask.StartedAt, &currentTask.CompletedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "Task not found",
			})
		} else {
			log.Printf("Error retrieving task: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to retrieve task",
			})
		}
		return
	}

	// Authorization: Only assigned user can update progress
	currentUserID := userID.(uuid.UUID)
	if currentTask.AssignedToID == nil || *currentTask.AssignedToID != currentUserID {
		// Allow pic/coordinator to update as well
		var hasPermission bool
		err = h.db.QueryRow(`
			SELECT EXISTS(
				SELECT 1 FROM user_roles ur 
				JOIN roles r ON ur.role_id = r.id 
				WHERE ur.user_id = $1 AND r.code IN ('pic', 'koordinator_psid', 'kapokja')
			)`, currentUserID).Scan(&hasPermission)

		if err != nil {
			log.Printf("Error checking user permissions: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to check permissions",
			})
			return
		}

		if !hasPermission {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"message": "You don't have permission to update this task progress",
			})
			return
		}
	}

	// Start transaction
	tx, err := h.db.Begin()
	if err != nil {
		log.Printf("Error starting transaction: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to update task progress",
		})
		return
	}
	defer tx.Rollback()

	// Build update query dynamically
	updates := []string{}
	args := []interface{}{}
	argCount := 0
	now := time.Now()

	if req.Status != nil {
		argCount++
		updates = append(updates, "status = $"+strconv.Itoa(argCount))
		args = append(args, *req.Status)

		// Handle status-specific logic
		if *req.Status == "in_progress" && currentTask.StartedAt == nil {
			argCount++
			updates = append(updates, "started_at = $"+strconv.Itoa(argCount))
			args = append(args, now)
		}

		if *req.Status == "completed" && currentTask.CompletedAt == nil {
			argCount++
			updates = append(updates, "completed_at = $"+strconv.Itoa(argCount))
			args = append(args, now)

			// Auto-set progress to 100% if completed
			if req.ProgressPercentage == nil {
				argCount++
				updates = append(updates, "progress_percentage = $"+strconv.Itoa(argCount))
				args = append(args, 100)
			}
		}
	}

	if req.ProgressPercentage != nil {
		argCount++
		updates = append(updates, "progress_percentage = $"+strconv.Itoa(argCount))
		args = append(args, *req.ProgressPercentage)

		// Auto-complete if progress is 100%
		if *req.ProgressPercentage == 100 && currentTask.Status != "completed" {
			argCount++
			updates = append(updates, "status = $"+strconv.Itoa(argCount))
			args = append(args, "completed")

			if currentTask.CompletedAt == nil {
				argCount++
				updates = append(updates, "completed_at = $"+strconv.Itoa(argCount))
				args = append(args, now)
			}
		}
	}

	if req.ActualHours != nil {
		argCount++
		updates = append(updates, "actual_hours = $"+strconv.Itoa(argCount))
		args = append(args, *req.ActualHours)
	}

	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "No fields to update",
		})
		return
	}

	// Add updated_at
	argCount++
	updates = append(updates, "updated_at = $"+strconv.Itoa(argCount))
	args = append(args, now)

	// Add WHERE clause
	argCount++
	args = append(args, taskUUID)

	// Execute update
	updateQuery := "UPDATE development_tasks SET " + strings.Join(updates, ", ") + " WHERE id = $" + strconv.Itoa(argCount)
	_, err = tx.Exec(updateQuery, args...)

	if err != nil {
		log.Printf("Error updating task progress: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to update task progress",
		})
		return
	}

	// Log progress update (optional: create task_progress_log table for detailed tracking)
	if req.Notes != nil && *req.Notes != "" {
		_, err = tx.Exec(`
			INSERT INTO task_progress_logs (id, task_id, user_id, status, progress_percentage, actual_hours, notes, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			uuid.New(), taskUUID, currentUserID, req.Status, req.ProgressPercentage, req.ActualHours, *req.Notes, now)

		// Don't fail if progress log insert fails - it's optional
		if err != nil {
			log.Printf("Warning: Failed to insert progress log: %v", err)
		}
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		log.Printf("Error committing transaction: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to update task progress",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Task progress updated successfully",
		"data": gin.H{
			"id":         taskUUID,
			"updated_at": now,
		},
	})
}
