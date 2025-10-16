package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"rfc-uat-management/internal/config"
	"rfc-uat-management/internal/database"
	"rfc-uat-management/internal/middleware"
	"rfc-uat-management/internal/models"
)

type UserHandler struct {
	db     *database.DB
	config *config.Config
}

func NewUserHandler(db *database.DB, cfg *config.Config) *UserHandler {
	return &UserHandler{
		db:     db,
		config: cfg,
	}
}

// GetProfile returns the current user's profile
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User ID not found in token",
		})
		return
	}

	var user models.User
	query := `
		SELECT u.id, u.username, u.email, u.full_name, u.phone, 
		       u.department_id, u.employee_id, u.is_active, u.last_login, 
		       u.created_at, u.updated_at, d.name as department_name
		FROM users u
		LEFT JOIN departments d ON u.department_id = d.id
		WHERE u.id = $1
	`

	var departmentName sql.NullString
	err := h.db.QueryRow(query, userID).Scan(
		&user.ID, &user.Username, &user.Email, &user.FullName, &user.Phone,
		&user.DepartmentID, &user.EmployeeID, &user.IsActive, &user.LastLogin,
		&user.CreatedAt, &user.UpdatedAt, &departmentName,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "User not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Database error",
			"error":   err.Error(),
		})
		return
	}

	// Get user roles
	roles, err := h.getUserRoles(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to fetch user roles",
			"error":   err.Error(),
		})
		return
	}

	response := gin.H{
		"user":            user,
		"department_name": departmentName.String,
		"roles":           roles,
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Profile retrieved successfully",
		"data":    response,
	})
}

// UpdateProfile updates the current user's profile
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User ID not found in token",
		})
		return
	}

	type UpdateProfileRequest struct {
		FullName   string  `json:"full_name" binding:"required"`
		Phone      *string `json:"phone"`
		EmployeeID *string `json:"employee_id"`
	}

	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request format",
			"error":   err.Error(),
		})
		return
	}

	query := `
		UPDATE users 
		SET full_name = $1, phone = $2, employee_id = $3, updated_at = NOW()
		WHERE id = $4
	`

	_, err := h.db.Exec(query, req.FullName, req.Phone, req.EmployeeID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to update profile",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Profile updated successfully",
	})
}

// GetUserRoles returns the current user's roles
func (h *UserHandler) GetUserRoles(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User ID not found in token",
		})
		return
	}

	roles, err := h.getUserRoles(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to fetch user roles",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "User roles retrieved successfully",
		"data":    roles,
	})
}

// GetDepartments returns all departments (public endpoint)
func (h *UserHandler) GetDepartments(c *gin.Context) {
	query := `
		SELECT id, code, name, parent_department_id, is_active, created_at, updated_at
		FROM departments 
		WHERE is_active = true
		ORDER BY name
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

	var departments []models.Department
	for rows.Next() {
		var dept models.Department
		err := rows.Scan(
			&dept.ID, &dept.Code, &dept.Name,
			&dept.ParentID, &dept.IsActive, &dept.CreatedAt, &dept.UpdatedAt,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to scan department",
				"error":   err.Error(),
			})
			return
		}
		departments = append(departments, dept)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Departments retrieved successfully",
		"data":    departments,
	})
}

// GetApplications returns all applications (public endpoint)
func (h *UserHandler) GetApplications(c *gin.Context) {
	query := `
		SELECT a.id, a.code, a.name, a.description, 
		       a.owner_department_id, a.pic_user_id, a.technology_stack,
		       a.is_active, a.created_at, a.updated_at,
		       d.name as department_name
		FROM applications a
		LEFT JOIN departments d ON a.owner_department_id = d.id
		WHERE a.is_active = true
		ORDER BY a.name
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

	var applications []map[string]interface{}
	for rows.Next() {
		var app models.Application
		var departmentName sql.NullString
		var technologyStackBytes []byte

		err := rows.Scan(
			&app.ID, &app.Code, &app.Name, &app.Description,
			&app.OwnerDepartmentID, &app.PICUserID, &technologyStackBytes,
			&app.IsActive, &app.CreatedAt, &app.UpdatedAt, &departmentName,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to scan application",
				"error":   err.Error(),
			})
			return
		}

		// Parse JSONB technology_stack
		var technologyStack map[string]interface{}
		if technologyStackBytes != nil {
			json.Unmarshal(technologyStackBytes, &technologyStack)
		}

		appMap := map[string]interface{}{
			"id":                  app.ID,
			"code":                app.Code,
			"name":                app.Name,
			"description":         app.Description,
			"owner_department_id": app.OwnerDepartmentID,
			"pic_user_id":         app.PICUserID,
			"technology_stack":    technologyStack,
			"is_active":           app.IsActive,
			"created_at":          app.CreatedAt,
			"updated_at":          app.UpdatedAt,
			"department_name":     departmentName.String,
		}
		applications = append(applications, appMap)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Applications retrieved successfully",
		"data":    applications,
	})
}

// Admin handlers

// GetAllUsers returns all users (admin only)
func (h *UserHandler) GetAllUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	search := c.Query("search")

	offset := (page - 1) * limit

	// Build query with optional search
	baseQuery := `
		SELECT u.id, u.username, u.email, u.full_name, u.phone, 
		       u.department_id, u.employee_id, u.is_active, u.last_login, 
		       u.created_at, u.updated_at, d.name as department_name
		FROM users u
		LEFT JOIN departments d ON u.department_id = d.id
	`

	countQuery := "SELECT COUNT(*) FROM users u"
	whereClause := ""
	args := []interface{}{}
	argIndex := 1

	if search != "" {
		whereClause = " WHERE (u.full_name ILIKE $" + strconv.Itoa(argIndex) +
			" OR u.username ILIKE $" + strconv.Itoa(argIndex) +
			" OR u.email ILIKE $" + strconv.Itoa(argIndex) + ")"
		args = append(args, "%"+search+"%")
		argIndex++
	}

	// Get total count
	var total int
	err := h.db.QueryRow(countQuery+whereClause, args...).Scan(&total)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to count users",
			"error":   err.Error(),
		})
		return
	}

	// Get users with pagination
	finalQuery := baseQuery + whereClause + " ORDER BY u.created_at DESC LIMIT $" +
		strconv.Itoa(argIndex) + " OFFSET $" + strconv.Itoa(argIndex+1)
	args = append(args, limit, offset)

	rows, err := h.db.Query(finalQuery, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Database error",
			"error":   err.Error(),
		})
		return
	}
	defer rows.Close()

	var users []map[string]interface{}
	for rows.Next() {
		var user models.User
		var departmentName sql.NullString
		err := rows.Scan(
			&user.ID, &user.Username, &user.Email, &user.FullName, &user.Phone,
			&user.DepartmentID, &user.EmployeeID, &user.IsActive, &user.LastLogin,
			&user.CreatedAt, &user.UpdatedAt, &departmentName,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to scan user",
				"error":   err.Error(),
			})
			return
		}

		userMap := map[string]interface{}{
			"id":              user.ID,
			"username":        user.Username,
			"email":           user.Email,
			"full_name":       user.FullName,
			"phone":           user.Phone,
			"department_id":   user.DepartmentID,
			"employee_id":     user.EmployeeID,
			"is_active":       user.IsActive,
			"last_login":      user.LastLogin,
			"created_at":      user.CreatedAt,
			"updated_at":      user.UpdatedAt,
			"department_name": departmentName.String,
		}
		users = append(users, userMap)
	}

	// Calculate pagination metadata
	totalPages := (total + limit - 1) / limit
	meta := models.MetaData{
		Page:        page,
		Limit:       limit,
		Total:       total,
		TotalPages:  totalPages,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Users retrieved successfully",
		"data":    users,
		"meta":    meta,
	})
}

// CreateUser creates a new user (admin only)
func (h *UserHandler) CreateUser(c *gin.Context) {
	// Implementation for creating users
	c.JSON(http.StatusNotImplemented, gin.H{
		"success": false,
		"message": "Create user functionality not implemented yet",
	})
}

// UpdateUser updates a user (admin only)
func (h *UserHandler) UpdateUser(c *gin.Context) {
	// Implementation for updating users
	c.JSON(http.StatusNotImplemented, gin.H{
		"success": false,
		"message": "Update user functionality not implemented yet",
	})
}

// DeleteUser deletes a user (admin only)
func (h *UserHandler) DeleteUser(c *gin.Context) {
	// Implementation for deleting users
	c.JSON(http.StatusNotImplemented, gin.H{
		"success": false,
		"message": "Delete user functionality not implemented yet",
	})
}

// AssignRole assigns a role to a user (admin only)
func (h *UserHandler) AssignRole(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid user ID",
			"error":   err.Error(),
		})
		return
	}

	type AssignRoleRequest struct {
		RoleID string `json:"role_id" binding:"required"`
	}

	var req AssignRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request format",
			"error":   err.Error(),
		})
		return
	}

	roleID, err := uuid.Parse(req.RoleID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid role ID",
			"error":   err.Error(),
		})
		return
	}

	// Check if user exists
	var exists bool
	err = h.db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)", userID).Scan(&exists)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Database error",
			"error":   err.Error(),
		})
		return
	}
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "User not found",
		})
		return
	}

	// Check if role exists
	err = h.db.QueryRow("SELECT EXISTS(SELECT 1 FROM roles WHERE id = $1)", roleID).Scan(&exists)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Database error",
			"error":   err.Error(),
		})
		return
	}
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Role not found",
		})
		return
	}

	// Check if user already has this role
	err = h.db.QueryRow("SELECT EXISTS(SELECT 1 FROM user_roles WHERE user_id = $1 AND role_id = $2 AND is_active = true)", userID, roleID).Scan(&exists)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Database error",
			"error":   err.Error(),
		})
		return
	}
	if exists {
		c.JSON(http.StatusConflict, gin.H{
			"success": false,
			"message": "User already has this role",
		})
		return
	}

	// Assign role to user
	query := `
		INSERT INTO user_roles (id, user_id, role_id, assigned_by, assigned_at, is_active, created_at)
		VALUES ($1, $2, $3, $4, NOW(), true, NOW())
	`
	
	assignedBy, _ := middleware.GetUserID(c)
	_, err = h.db.Exec(query, uuid.New(), userID, roleID, assignedBy)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to assign role",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Role assigned successfully",
	})
}

// RemoveRole removes a role from a user (admin only)
func (h *UserHandler) RemoveRole(c *gin.Context) {
	// Implementation for removing roles
	c.JSON(http.StatusNotImplemented, gin.H{
		"success": false,
		"message": "Remove role functionality not implemented yet",
	})
}

// GetAllRoles returns all roles (admin only)
func (h *UserHandler) GetAllRoles(c *gin.Context) {
	query := `
		SELECT id, code, name, description, permissions, created_at
		FROM roles 
		ORDER BY name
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

	var roles []models.Role
	for rows.Next() {
		var role models.Role
		var permissionsJSON []byte

		err := rows.Scan(
			&role.ID, &role.Code, &role.Name, &role.Description,
			&permissionsJSON, &role.CreatedAt,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to scan role",
				"error":   err.Error(),
			})
			return
		}

		// Parse permissions JSON
		if permissionsJSON != nil {
			err = json.Unmarshal(permissionsJSON, &role.Permissions)
			if err != nil {
				log.Printf("Error unmarshaling permissions: %v", err)
				role.Permissions = make(map[string]interface{})
			}
		} else {
			role.Permissions = make(map[string]interface{})
		}

		roles = append(roles, role)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Roles retrieved successfully",
		"data":    roles,
	})
}

// GetAllDepartments returns all departments (admin only)
func (h *UserHandler) GetAllDepartments(c *gin.Context) {
	h.GetDepartments(c) // Reuse the public endpoint logic
}

// GetAllApplications returns all applications (admin only)
func (h *UserHandler) GetAllApplications(c *gin.Context) {
	h.GetApplications(c) // Reuse the public endpoint logic
}

// Helper functions

func (h *UserHandler) getUserRoles(userID uuid.UUID) ([]map[string]interface{}, error) {
	query := `
		SELECT r.id, r.code, r.name, r.description, ur.assigned_at
		FROM roles r
		JOIN user_roles ur ON r.id = ur.role_id
		WHERE ur.user_id = $1 AND ur.is_active = true
		ORDER BY r.name
	`

	rows, err := h.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []map[string]interface{}
	for rows.Next() {
		var id uuid.UUID
		var code, name string
		var description sql.NullString
		var assignedAt sql.NullTime

		if err := rows.Scan(&id, &code, &name, &description, &assignedAt); err != nil {
			return nil, err
		}

		role := map[string]interface{}{
			"id":          id,
			"code":        code,
			"name":        name,
			"description": description.String,
			"assigned_at": assignedAt.Time,
		}
		roles = append(roles, role)
	}

	return roles, nil
}
