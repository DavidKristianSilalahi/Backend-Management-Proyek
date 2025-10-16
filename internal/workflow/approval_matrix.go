package workflow

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"time"

	"github.com/google/uuid"
)

// ApprovalMatrixService manages approval matrix configurations
type ApprovalMatrixService struct {
	db *sql.DB
}

// NewApprovalMatrixService creates a new approval matrix service
func NewApprovalMatrixService(db *sql.DB) *ApprovalMatrixService {
	return &ApprovalMatrixService{db: db}
}

// CreateMatrix creates a new approval matrix
func (ams *ApprovalMatrixService) CreateMatrix(matrix *ApprovalMatrix, createdBy uuid.UUID) error {
	matrix.ID = uuid.New()
	matrix.CreatedBy = createdBy
	matrix.CreatedAt = time.Now()
	matrix.UpdatedAt = time.Now()
	
	// Validate matrix
	if err := ams.validateMatrix(matrix); err != nil {
		return fmt.Errorf("invalid matrix: %w", err)
	}
	
	conditionsJSON, _ := json.Marshal(matrix.Conditions)
	approversJSON, _ := json.Marshal(matrix.Approvers)
	
	query := `
		INSERT INTO approval_matrices 
		(id, name, description, priority, conditions, approvers, is_active, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	
	_, err := ams.db.Exec(query,
		matrix.ID, matrix.Name, matrix.Description, matrix.Priority,
		conditionsJSON, approversJSON, matrix.IsActive,
		matrix.CreatedBy, matrix.CreatedAt, matrix.UpdatedAt,
	)
	
	return err
}

// GetMatrix retrieves approval matrix by ID
func (ams *ApprovalMatrixService) GetMatrix(matrixID uuid.UUID) (*ApprovalMatrix, error) {
	query := `
		SELECT id, name, description, priority, conditions, approvers, is_active,
		       created_by, created_at, updated_at
		FROM approval_matrices 
		WHERE id = $1
	`
	
	var matrix ApprovalMatrix
	var conditionsJSON, approversJSON []byte
	
	err := ams.db.QueryRow(query, matrixID).Scan(
		&matrix.ID, &matrix.Name, &matrix.Description, &matrix.Priority,
		&conditionsJSON, &approversJSON, &matrix.IsActive,
		&matrix.CreatedBy, &matrix.CreatedAt, &matrix.UpdatedAt,
	)
	
	if err != nil {
		return nil, err
	}
	
	json.Unmarshal(conditionsJSON, &matrix.Conditions)
	json.Unmarshal(approversJSON, &matrix.Approvers)
	
	return &matrix, nil
}

// ListMatrices lists all approval matrices
func (ams *ApprovalMatrixService) ListMatrices(activeOnly bool, limit, offset int) ([]*ApprovalMatrix, int, error) {
	// Count total
	countQuery := "SELECT COUNT(*) FROM approval_matrices"
	if activeOnly {
		countQuery += " WHERE is_active = true"
	}
	
	var total int
	ams.db.QueryRow(countQuery).Scan(&total)
	
	// Get matrices
	query := `
		SELECT id, name, description, priority, conditions, approvers, is_active,
		       created_by, created_at, updated_at
		FROM approval_matrices
	`
	if activeOnly {
		query += " WHERE is_active = true"
	}
	query += " ORDER BY priority DESC, created_at DESC LIMIT $1 OFFSET $2"
	
	rows, err := ams.db.Query(query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	
	var matrices []*ApprovalMatrix
	for rows.Next() {
		var matrix ApprovalMatrix
		var conditionsJSON, approversJSON []byte
		
		err := rows.Scan(
			&matrix.ID, &matrix.Name, &matrix.Description, &matrix.Priority,
			&conditionsJSON, &approversJSON, &matrix.IsActive,
			&matrix.CreatedBy, &matrix.CreatedAt, &matrix.UpdatedAt,
		)
		if err != nil {
			continue
		}
		
		json.Unmarshal(conditionsJSON, &matrix.Conditions)
		json.Unmarshal(approversJSON, &matrix.Approvers)
		
		matrices = append(matrices, &matrix)
	}
	
	return matrices, total, nil
}

// UpdateMatrix updates an existing approval matrix
func (ams *ApprovalMatrixService) UpdateMatrix(matrix *ApprovalMatrix) error {
	// Validate matrix
	if err := ams.validateMatrix(matrix); err != nil {
		return fmt.Errorf("invalid matrix: %w", err)
	}
	
	matrix.UpdatedAt = time.Now()
	
	conditionsJSON, _ := json.Marshal(matrix.Conditions)
	approversJSON, _ := json.Marshal(matrix.Approvers)
	
	query := `
		UPDATE approval_matrices 
		SET name = $1, description = $2, priority = $3, conditions = $4, 
		    approvers = $5, is_active = $6, updated_at = $7
		WHERE id = $8
	`
	
	_, err := ams.db.Exec(query,
		matrix.Name, matrix.Description, matrix.Priority,
		conditionsJSON, approversJSON, matrix.IsActive, matrix.UpdatedAt,
		matrix.ID,
	)
	
	return err
}

// DeleteMatrix deletes an approval matrix
func (ams *ApprovalMatrixService) DeleteMatrix(matrixID uuid.UUID) error {
	_, err := ams.db.Exec("DELETE FROM approval_matrices WHERE id = $1", matrixID)
	return err
}

// FindMatchingMatrix finds the best matching approval matrix for given context
func (ams *ApprovalMatrixService) FindMatchingMatrix(context map[string]interface{}) (*ApprovalMatrix, error) {
	matrices, _, err := ams.ListMatrices(true, 1000, 0) // Get all active matrices
	if err != nil {
		return nil, err
	}
	
	var matchingMatrices []*ApprovalMatrix
	
	// Find all matrices that match the context
	for _, matrix := range matrices {
		if ams.evaluateMatrixConditions(matrix.Conditions, context) {
			matchingMatrices = append(matchingMatrices, matrix)
		}
	}
	
	if len(matchingMatrices) == 0 {
		return nil, fmt.Errorf("no matching approval matrix found")
	}
	
	// Sort by priority (highest first)
	sort.Slice(matchingMatrices, func(i, j int) bool {
		return matchingMatrices[i].Priority > matchingMatrices[j].Priority
	})
	
	return matchingMatrices[0], nil
}

// GenerateWorkflowFromMatrix creates a workflow definition from approval matrix
func (ams *ApprovalMatrixService) GenerateWorkflowFromMatrix(matrix *ApprovalMatrix, entityContext map[string]interface{}) (*WorkflowDefinition, error) {
	workflow := &WorkflowDefinition{
		ID:          uuid.New(),
		Name:        fmt.Sprintf("Auto-generated: %s", matrix.Name),
		Description: fmt.Sprintf("Workflow generated from approval matrix: %s", matrix.Description),
		Version:     1,
		IsActive:    true,
		Conditions:  []Condition{}, // Will be copied from matrix if needed
		Steps:       []WorkflowStep{},
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	
	// Sort approvers by order
	sort.Slice(matrix.Approvers, func(i, j int) bool {
		return matrix.Approvers[i].Order < matrix.Approvers[j].Order
	})
	
	// Create workflow steps from approver requirements
	stepCounter := 0
	
	for _, approver := range matrix.Approvers {
		stepCounter++
		stepID := fmt.Sprintf("step_%d", stepCounter)
		
		step := WorkflowStep{
			ID:            stepID,
			Name:          ams.generateStepName(approver),
			Type:          StepTypeApproval,
			ApprovalCount: approver.MinCount,
			IsParallel:    false, // Can be enhanced to support parallel approvals
			SLAHours:      ams.calculateSLAHours(approver, entityContext),
		}
		
		// Set required roles/users based on approver type
		switch approver.Type {
		case ApproverTypeRole:
			if approver.RoleID != nil {
				roleName, err := ams.getRoleName(*approver.RoleID)
				if err == nil {
					step.RequiredRoles = []string{roleName}
				}
			}
		case ApproverTypeUser:
			if approver.UserID != nil {
				step.RequiredUsers = []uuid.UUID{*approver.UserID}
			}
		case ApproverTypeDepartment:
			if approver.DepartmentID != nil {
				departmentUsers, err := ams.getDepartmentUsers(*approver.DepartmentID)
				if err == nil {
					step.RequiredUsers = departmentUsers
				}
			}
		case ApproverTypeManager:
			// Get manager of the requesting user
			if requesterID, ok := entityContext["created_by"].(uuid.UUID); ok {
				managerID, err := ams.getUserManager(requesterID)
				if err == nil {
					step.RequiredUsers = []uuid.UUID{managerID}
				}
			}
		}
		
		// Set next step
		if stepCounter < len(matrix.Approvers) {
			step.NextSteps = []string{fmt.Sprintf("step_%d", stepCounter+1)}
		} else {
			step.NextSteps = []string{"END"}
		}
		
		// Add notifications and actions
		step.OnApprove = []Action{
			{
				Type: ActionSendNotification,
				Parameters: map[string]interface{}{
					"title":   fmt.Sprintf("Step '%s' Approved", step.Name),
					"message": "Your approval has been recorded",
				},
			},
		}
		
		step.OnReject = []Action{
			{
				Type: ActionSendNotification,
				Parameters: map[string]interface{}{
					"title":   fmt.Sprintf("Step '%s' Rejected", step.Name),
					"message": "The request has been rejected",
				},
			},
		}
		
		workflow.Steps = append(workflow.Steps, step)
	}
	
	// Set SLA configuration
	workflow.SLA = SLAConfig{
		TotalHours:    ams.calculateTotalSLA(matrix.Approvers, entityContext),
		BusinessHours: true,
		Notifications: []SLANotification{
			{
				PercentThreshold: 75,
				Recipients:       []string{}, // Will be filled based on context
				Template:         "sla_warning",
			},
			{
				PercentThreshold: 100,
				Recipients:       []string{}, // Will be filled based on context
				Template:         "sla_breach",
			},
		},
		EscalationPath: ams.generateEscalationPath(matrix, entityContext),
	}
	
	return workflow, nil
}

// Helper methods

func (ams *ApprovalMatrixService) validateMatrix(matrix *ApprovalMatrix) error {
	if matrix.Name == "" {
		return fmt.Errorf("matrix name is required")
	}
	
	if len(matrix.Conditions) == 0 {
		return fmt.Errorf("matrix must have at least one condition")
	}
	
	if len(matrix.Approvers) == 0 {
		return fmt.Errorf("matrix must have at least one approver")
	}
	
	// Validate approver requirements
	for i, approver := range matrix.Approvers {
		if approver.MinCount <= 0 {
			return fmt.Errorf("approver %d: min_count must be greater than 0", i)
		}
		
		switch approver.Type {
		case ApproverTypeRole:
			if approver.RoleID == nil {
				return fmt.Errorf("approver %d: role_id required for role type", i)
			}
		case ApproverTypeUser:
			if approver.UserID == nil {
				return fmt.Errorf("approver %d: user_id required for user type", i)
			}
		case ApproverTypeDepartment:
			if approver.DepartmentID == nil {
				return fmt.Errorf("approver %d: department_id required for department type", i)
			}
		}
	}
	
	return nil
}

func (ams *ApprovalMatrixService) evaluateMatrixConditions(conditions []MatrixCondition, context map[string]interface{}) bool {
	for _, condition := range conditions {
		if !ams.evaluateCondition(condition, context) {
			return false
		}
	}
	return true
}

func (ams *ApprovalMatrixService) evaluateCondition(condition MatrixCondition, context map[string]interface{}) bool {
	value, exists := context[condition.Field]
	if !exists {
		return false
	}
	
	switch condition.Operator {
	case "eq":
		return value == condition.Value
	case "ne":
		return value != condition.Value
	case "gt":
		return ams.compareNumbers(value, condition.Value, ">")
	case "lt":
		return ams.compareNumbers(value, condition.Value, "<")
	case "gte":
		return ams.compareNumbers(value, condition.Value, ">=")
	case "lte":
		return ams.compareNumbers(value, condition.Value, "<=")
	case "in":
		if valueStr, ok := value.(string); ok {
			if conditionSlice, ok := condition.Value.([]interface{}); ok {
				for _, item := range conditionSlice {
					if itemStr, ok := item.(string); ok && itemStr == valueStr {
						return true
					}
				}
			}
		}
		return false
	case "contains":
		if valueStr, ok := value.(string); ok {
			if conditionStr, ok := condition.Value.(string); ok {
				return contains(valueStr, conditionStr)
			}
		}
		return false
	default:
		return false
	}
}

func (ams *ApprovalMatrixService) compareNumbers(a, b interface{}, operator string) bool {
	var aFloat, bFloat float64
	var ok bool
	
	if aFloat, ok = a.(float64); !ok {
		if aInt, ok := a.(int); ok {
			aFloat = float64(aInt)
		} else {
			return false
		}
	}
	
	if bFloat, ok = b.(float64); !ok {
		if bInt, ok := b.(int); ok {
			bFloat = float64(bInt)
		} else {
			return false
		}
	}
	
	switch operator {
	case ">":
		return aFloat > bFloat
	case "<":
		return aFloat < bFloat
	case ">=":
		return aFloat >= bFloat
	case "<=":
		return aFloat <= bFloat
	}
	
	return false
}

func (ams *ApprovalMatrixService) generateStepName(approver ApproverRequirement) string {
	switch approver.Type {
	case ApproverTypeRole:
		if approver.RoleID != nil {
			roleName, err := ams.getRoleName(*approver.RoleID)
			if err == nil {
				return fmt.Sprintf("%s Approval", roleName)
			}
		}
		return "Role Approval"
	case ApproverTypeUser:
		if approver.UserID != nil {
			userName, err := ams.getUserName(*approver.UserID)
			if err == nil {
				return fmt.Sprintf("%s Approval", userName)
			}
		}
		return "User Approval"
	case ApproverTypeDepartment:
		if approver.DepartmentID != nil {
			deptName, err := ams.getDepartmentName(*approver.DepartmentID)
			if err == nil {
				return fmt.Sprintf("%s Department Approval", deptName)
			}
		}
		return "Department Approval"
	case ApproverTypeManager:
		return "Manager Approval"
	default:
		return "Approval Step"
	}
}

func (ams *ApprovalMatrixService) calculateSLAHours(approver ApproverRequirement, context map[string]interface{}) int {
	// Base SLA hours based on approver type
	baseSLA := 24 // 24 hours default
	
	switch approver.Type {
	case ApproverTypeUser:
		baseSLA = 8 // 8 hours for specific users
	case ApproverTypeManager:
		baseSLA = 12 // 12 hours for managers
	case ApproverTypeDepartment:
		baseSLA = 48 // 48 hours for department approvals
	case ApproverTypeRole:
		baseSLA = 24 // 24 hours for role-based approvals
	}
	
	// Adjust based on priority/urgency
	if priority, ok := context["priority"].(string); ok {
		switch priority {
		case "high":
			baseSLA = baseSLA / 2
		case "urgent":
			baseSLA = baseSLA / 4
		case "low":
			baseSLA = baseSLA * 2
		}
	}
	
	if baseSLA < 2 {
		baseSLA = 2 // Minimum 2 hours
	}
	
	return baseSLA
}

func (ams *ApprovalMatrixService) calculateTotalSLA(approvers []ApproverRequirement, context map[string]interface{}) int {
	total := 0
	for _, approver := range approvers {
		total += ams.calculateSLAHours(approver, context)
	}
	
	// Add buffer time (20%)
	return int(float64(total) * 1.2)
}

func (ams *ApprovalMatrixService) generateEscalationPath(matrix *ApprovalMatrix, context map[string]interface{}) []EscalationLevel {
	var escalationPath []EscalationLevel
	
	// Level 1: Notify immediate supervisor
	level1 := EscalationLevel{
		Level: 1,
		Hours: 24,
		Actions: []Action{
			{
				Type: ActionSendNotification,
				Parameters: map[string]interface{}{
					"title":   "SLA Warning - Level 1",
					"message": "Workflow approval is overdue",
				},
			},
		},
	}
	
	// Add supervisor if available
	if createdBy, ok := context["created_by"].(uuid.UUID); ok {
		if supervisor, err := ams.getUserManager(createdBy); err == nil {
			level1.Recipients = []uuid.UUID{supervisor}
		}
	}
	
	escalationPath = append(escalationPath, level1)
	
	// Level 2: Notify department head
	level2 := EscalationLevel{
		Level: 2,
		Hours: 48,
		Actions: []Action{
			{
				Type: ActionSendEmail,
				Parameters: map[string]interface{}{
					"subject": "SLA Breach Alert - Level 2",
					"body":    "A workflow approval has breached SLA and requires immediate attention",
				},
			},
		},
	}
	
	escalationPath = append(escalationPath, level2)
	
	return escalationPath
}

// Database helper methods

func (ams *ApprovalMatrixService) getRoleName(roleID uuid.UUID) (string, error) {
	var name string
	err := ams.db.QueryRow("SELECT name FROM roles WHERE id = $1", roleID).Scan(&name)
	return name, err
}

func (ams *ApprovalMatrixService) getUserName(userID uuid.UUID) (string, error) {
	var name string
	err := ams.db.QueryRow("SELECT COALESCE(full_name, username) FROM users WHERE id = $1", userID).Scan(&name)
	return name, err
}

func (ams *ApprovalMatrixService) getDepartmentName(deptID uuid.UUID) (string, error) {
	var name string
	err := ams.db.QueryRow("SELECT name FROM departments WHERE id = $1", deptID).Scan(&name)
	return name, err
}

func (ams *ApprovalMatrixService) getDepartmentUsers(deptID uuid.UUID) ([]uuid.UUID, error) {
	query := "SELECT id FROM users WHERE department_id = $1 AND is_active = true"
	rows, err := ams.db.Query(query, deptID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var users []uuid.UUID
	for rows.Next() {
		var userID uuid.UUID
		if err := rows.Scan(&userID); err != nil {
			continue
		}
		users = append(users, userID)
	}
	
	return users, nil
}

func (ams *ApprovalMatrixService) getUserManager(userID uuid.UUID) (uuid.UUID, error) {
	var managerID uuid.UUID
	err := ams.db.QueryRow("SELECT manager_id FROM users WHERE id = $1", userID).Scan(&managerID)
	return managerID, err
}

// Utility functions
func contains(s, substr string) bool {
	return len(substr) <= len(s) && (s == substr || s[0:len(substr)] == substr || s[len(s)-len(substr):] == substr)
}

// Predefined matrix templates for common scenarios
func (ams *ApprovalMatrixService) CreateDefaultMatrices(createdBy uuid.UUID) error {
	matrices := []*ApprovalMatrix{
		{
			Name:        "Low Impact RFC",
			Description: "Approval matrix for low impact RFCs",
			Priority:    100,
			Conditions: []MatrixCondition{
				{Field: "impact_level", Operator: "eq", Value: "low"},
				{Field: "estimated_cost", Operator: "lt", Value: 1000000}, // < 1M
			},
			Approvers: []ApproverRequirement{
				{
					Type:       ApproverTypeManager,
					MinCount:   1,
					IsRequired: true,
					Order:      1,
				},
			},
			IsActive: true,
		},
		{
			Name:        "Medium Impact RFC",
			Description: "Approval matrix for medium impact RFCs",
			Priority:    200,
			Conditions: []MatrixCondition{
				{Field: "impact_level", Operator: "eq", Value: "medium"},
				{Field: "estimated_cost", Operator: "lt", Value: 10000000}, // < 10M
			},
			Approvers: []ApproverRequirement{
				{
					Type:       ApproverTypeManager,
					MinCount:   1,
					IsRequired: true,
					Order:      1,
				},
				{
					Type:       ApproverTypeRole, // Would need to get role ID
					MinCount:   1,
					IsRequired: true,
					Order:      2,
				},
			},
			IsActive: true,
		},
		{
			Name:        "High Impact RFC",
			Description: "Approval matrix for high impact RFCs",
			Priority:    300,
			Conditions: []MatrixCondition{
				{Field: "impact_level", Operator: "eq", Value: "high"},
			},
			Approvers: []ApproverRequirement{
				{
					Type:       ApproverTypeManager,
					MinCount:   1,
					IsRequired: true,
					Order:      1,
				},
				{
					Type:       ApproverTypeRole, // koordinator_psid
					MinCount:   1,
					IsRequired: true,
					Order:      2,
				},
				{
					Type:       ApproverTypeRole, // kapokja
					MinCount:   1,
					IsRequired: true,
					Order:      3,
				},
			},
			IsActive: true,
		},
	}
	
	for _, matrix := range matrices {
		if err := ams.CreateMatrix(matrix, createdBy); err != nil {
			log.Printf("Error creating default matrix %s: %v", matrix.Name, err)
		}
	}
	
	return nil
}