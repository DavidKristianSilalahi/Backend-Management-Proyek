package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"rfc-uat-management/internal/workflow"
)

// WorkflowHandler handles workflow-related HTTP requests
type WorkflowHandler struct {
	engine      *workflow.WorkflowEngine
	matrixService *workflow.ApprovalMatrixService
}

// NewWorkflowHandler creates a new workflow handler
func NewWorkflowHandler(engine *workflow.WorkflowEngine, matrixService *workflow.ApprovalMatrixService) *WorkflowHandler {
	return &WorkflowHandler{
		engine:        engine,
		matrixService: matrixService,
	}
}

// Workflow Definition endpoints

// CreateWorkflowDefinition creates a new workflow definition
func (wh *WorkflowHandler) CreateWorkflowDefinition(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req workflow.CreateWorkflowDefinitionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	definition, err := wh.engine.CreateDefinition(&req, userID.(uuid.UUID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Workflow definition created successfully",
		"data":    definition,
	})
}

// GetWorkflowDefinition retrieves a workflow definition
func (wh *WorkflowHandler) GetWorkflowDefinition(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID"})
		return
	}

	definition, err := wh.engine.GetDefinition(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Workflow definition not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": definition})
}

// ListWorkflowDefinitions lists workflow definitions
func (wh *WorkflowHandler) ListWorkflowDefinitions(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "10")
	offsetStr := c.DefaultQuery("offset", "0")
	activeOnly := c.Query("active_only") == "true"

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

	definitions, total, err := wh.engine.ListDefinitions(activeOnly, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": definitions,
		"pagination": gin.H{
			"total":  total,
			"limit":  limit,
			"offset": offset,
			"pages":  (total + limit - 1) / limit,
		},
	})
}

// UpdateWorkflowDefinition updates a workflow definition
func (wh *WorkflowHandler) UpdateWorkflowDefinition(c *gin.Context) {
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

	var req workflow.UpdateWorkflowDefinitionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	definition, err := wh.engine.UpdateDefinition(id, &req, userID.(uuid.UUID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Workflow definition updated successfully",
		"data":    definition,
	})
}

// DeleteWorkflowDefinition deletes a workflow definition
func (wh *WorkflowHandler) DeleteWorkflowDefinition(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID"})
		return
	}

	err = wh.engine.DeleteDefinition(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Workflow definition deleted successfully"})
}

// Workflow Instance endpoints

// StartWorkflow starts a new workflow instance
func (wh *WorkflowHandler) StartWorkflow(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req workflow.StartWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	instance, err := wh.engine.StartWorkflow(
		req.DefinitionID, 
		req.EntityID, 
		req.EntityType, 
		req.Context, 
		userID.(uuid.UUID),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Workflow started successfully",
		"data":    instance,
	})
}

// StartWorkflowFromMatrix starts a workflow using approval matrix
func (wh *WorkflowHandler) StartWorkflowFromMatrix(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req workflow.StartWorkflowFromMatrixRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Find matching approval matrix
	matrix, err := wh.matrixService.FindMatchingMatrix(req.Context)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No matching approval matrix found"})
		return
	}

	// Generate workflow from matrix
	definition, err := wh.matrixService.GenerateWorkflowFromMatrix(matrix, req.Context)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate workflow"})
		return
	}

	// Save the generated workflow definition
	definition.CreatedBy = userID.(uuid.UUID)
	if err := wh.engine.SaveDefinition(definition); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save workflow definition"})
		return
	}

	// Start the workflow instance
	instance, err := wh.engine.StartWorkflow(
		definition.ID,
		req.EntityID,
		req.EntityType,
		req.Context,
		userID.(uuid.UUID),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Workflow started from matrix successfully",
		"data": gin.H{
			"instance":   instance,
			"definition": definition,
			"matrix":     matrix,
		},
	})
}

// GetWorkflowInstance retrieves a workflow instance
func (wh *WorkflowHandler) GetWorkflowInstance(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID"})
		return
	}

	instance, err := wh.engine.GetInstance(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Workflow instance not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": instance})
}

// ListWorkflowInstances lists workflow instances
func (wh *WorkflowHandler) ListWorkflowInstances(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "10")
	offsetStr := c.DefaultQuery("offset", "0")
	status := c.Query("status")
	entityType := c.Query("entity_type")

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

	filters := make(map[string]interface{})
	if status != "" {
		filters["status"] = status
	}
	if entityType != "" {
		filters["entity_type"] = entityType
	}

	instances, total, err := wh.engine.ListInstances(filters, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": instances,
		"pagination": gin.H{
			"total":  total,
			"limit":  limit,
			"offset": offset,
			"pages":  (total + limit - 1) / limit,
		},
	})
}

// ProcessApproval processes an approval action
func (wh *WorkflowHandler) ProcessApproval(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	idStr := c.Param("id")
	instanceID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID"})
		return
	}

	var req workflow.ProcessApprovalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = wh.engine.ProcessApproval(
		instanceID,
		userID.(uuid.UUID),
		req.Action,
		req.Comments,
		req.Metadata,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get updated instance
	instance, _ := wh.engine.GetInstance(instanceID)

	c.JSON(http.StatusOK, gin.H{
		"message": "Approval processed successfully",
		"data":    instance,
	})
}

// GetWorkflowHistory retrieves workflow history
func (wh *WorkflowHandler) GetWorkflowHistory(c *gin.Context) {
	idStr := c.Param("id")
	instanceID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID"})
		return
	}

	history, err := wh.engine.GetInstanceHistory(instanceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": history})
}

// CancelWorkflow cancels a workflow instance
func (wh *WorkflowHandler) CancelWorkflow(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	idStr := c.Param("id")
	instanceID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID"})
		return
	}

	var req struct {
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = wh.engine.CancelWorkflow(instanceID, userID.(uuid.UUID), req.Reason)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Workflow canceled successfully"})
}

// Approval Matrix endpoints

// CreateApprovalMatrix creates a new approval matrix
func (wh *WorkflowHandler) CreateApprovalMatrix(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var matrix workflow.ApprovalMatrix
	if err := c.ShouldBindJSON(&matrix); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := wh.matrixService.CreateMatrix(&matrix, userID.(uuid.UUID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Approval matrix created successfully",
		"data":    matrix,
	})
}

// GetApprovalMatrix retrieves an approval matrix
func (wh *WorkflowHandler) GetApprovalMatrix(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID"})
		return
	}

	matrix, err := wh.matrixService.GetMatrix(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Approval matrix not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": matrix})
}

// ListApprovalMatrices lists approval matrices
func (wh *WorkflowHandler) ListApprovalMatrices(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "10")
	offsetStr := c.DefaultQuery("offset", "0")
	activeOnly := c.Query("active_only") == "true"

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

	matrices, total, err := wh.matrixService.ListMatrices(activeOnly, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": matrices,
		"pagination": gin.H{
			"total":  total,
			"limit":  limit,
			"offset": offset,
			"pages":  (total + limit - 1) / limit,
		},
	})
}

// UpdateApprovalMatrix updates an approval matrix
func (wh *WorkflowHandler) UpdateApprovalMatrix(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID"})
		return
	}

	var matrix workflow.ApprovalMatrix
	if err := c.ShouldBindJSON(&matrix); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	matrix.ID = id
	err = wh.matrixService.UpdateMatrix(&matrix)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Approval matrix updated successfully",
		"data":    matrix,
	})
}

// DeleteApprovalMatrix deletes an approval matrix
func (wh *WorkflowHandler) DeleteApprovalMatrix(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID"})
		return
	}

	err = wh.matrixService.DeleteMatrix(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Approval matrix deleted successfully"})
}

// TestApprovalMatrix tests an approval matrix against context
func (wh *WorkflowHandler) TestApprovalMatrix(c *gin.Context) {
	var req struct {
		Context map[string]interface{} `json:"context"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	matrix, err := wh.matrixService.FindMatchingMatrix(req.Context)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "No matching matrix found"})
		return
	}

	// Generate workflow preview
	workflow, err := wh.matrixService.GenerateWorkflowFromMatrix(matrix, req.Context)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate workflow"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"matrix":   matrix,
			"workflow": workflow,
		},
	})
}

// Admin endpoints

// GetWorkflowMetrics returns workflow analytics
func (wh *WorkflowHandler) GetWorkflowMetrics(c *gin.Context) {
	// Check admin access
	role, exists := c.Get("role")
	if !exists || role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
		return
	}

	metrics, err := wh.engine.GetMetrics()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": metrics})
}

// GetPendingApprovals returns pending approvals for user
func (wh *WorkflowHandler) GetPendingApprovals(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	limitStr := c.DefaultQuery("limit", "10")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	approvals, total, err := wh.engine.GetPendingApprovals(userID.(uuid.UUID), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": approvals,
		"pagination": gin.H{
			"total":  total,
			"limit":  limit,
			"offset": offset,
			"pages":  (total + limit - 1) / limit,
		},
	})
}

// GetWorkflowStepTemplates returns available step templates
func (wh *WorkflowHandler) GetWorkflowStepTemplates(c *gin.Context) {
	templates := []gin.H{
		{
			"id":   "approval",
			"name": "Approval Step",
			"type": "APPROVAL",
			"description": "Standard approval step requiring user or role approval",
			"template": gin.H{
				"type":           "APPROVAL",
				"approval_count": 1,
				"is_parallel":    false,
				"sla_hours":      24,
			},
		},
		{
			"id":   "review",
			"name": "Review Step", 
			"type": "REVIEW",
			"description": "Review step for information gathering",
			"template": gin.H{
				"type":           "REVIEW",
				"approval_count": 1,
				"is_parallel":    false,
				"sla_hours":      48,
			},
		},
		{
			"id":   "validation",
			"name": "Validation Step",
			"type": "VALIDATION",
			"description": "Automated or manual validation step",
			"template": gin.H{
				"type":           "VALIDATION",
				"approval_count": 1,
				"auto_advance":   false,
				"sla_hours":      12,
			},
		},
		{
			"id":   "notification",
			"name": "Notification Step",
			"type": "NOTIFICATION",
			"description": "Send notifications without approval requirement",
			"template": gin.H{
				"type":         "NOTIFICATION",
				"auto_advance": true,
				"sla_hours":    1,
			},
		},
	}

	c.JSON(http.StatusOK, gin.H{"data": templates})
}