package routes

import (
	"github.com/gin-gonic/gin"
	
	"rfc-uat-management/internal/config"
	"rfc-uat-management/internal/handlers"
	"rfc-uat-management/internal/middleware"
)

// SetupWorkflowRoutes sets up workflow-related routes
func SetupWorkflowRoutes(r *gin.Engine, wh *handlers.WorkflowHandler, cfg *config.Config) {
	// Public workflow routes (with auth middleware)
	workflowRoutes := r.Group("/api/v1/workflows")
	workflowRoutes.Use(middleware.AuthMiddleware(cfg))
	
	// Workflow Definition routes
	definitions := workflowRoutes.Group("/definitions")
	{
		definitions.POST("", wh.CreateWorkflowDefinition)
		definitions.GET("", wh.ListWorkflowDefinitions)
		definitions.GET("/:id", wh.GetWorkflowDefinition)
		definitions.PUT("/:id", wh.UpdateWorkflowDefinition)
		definitions.DELETE("/:id", wh.DeleteWorkflowDefinition)
		definitions.GET("/templates", wh.GetWorkflowStepTemplates)
	}

	// Workflow Instance routes
	instances := workflowRoutes.Group("/instances")
	{
		instances.POST("", wh.StartWorkflow)
		instances.POST("/from-matrix", wh.StartWorkflowFromMatrix)
		instances.GET("", wh.ListWorkflowInstances)
		instances.GET("/:id", wh.GetWorkflowInstance)
		instances.POST("/:id/approve", wh.ProcessApproval)
		instances.POST("/:id/cancel", wh.CancelWorkflow)
		instances.GET("/:id/history", wh.GetWorkflowHistory)
	}

	// Approval Matrix routes
	matrices := workflowRoutes.Group("/matrices")
	{
		matrices.POST("", wh.CreateApprovalMatrix)
		matrices.GET("", wh.ListApprovalMatrices)
		matrices.GET("/:id", wh.GetApprovalMatrix)
		matrices.PUT("/:id", wh.UpdateApprovalMatrix)
		matrices.DELETE("/:id", wh.DeleteApprovalMatrix)
		matrices.POST("/test", wh.TestApprovalMatrix)
	}

	// Approval routes
	approvals := workflowRoutes.Group("/approvals")
	{
		approvals.POST("/:id/process", wh.ProcessApproval)
		approvals.GET("/pending", wh.GetPendingApprovals)
	}

	// User-specific routes
	user := workflowRoutes.Group("/user")
	{
		user.GET("/pending-approvals", wh.GetPendingApprovals)
	}

	// Admin routes (require admin role)
	admin := workflowRoutes.Group("/admin")
	admin.Use(middleware.RoleMiddleware("admin"))
	{
		admin.GET("/metrics", wh.GetWorkflowMetrics)
	}
}

// SetupWorkflowIntegrationRoutes sets up workflow integration routes for other modules
func SetupWorkflowIntegrationRoutes(r *gin.Engine, wh *handlers.WorkflowHandler, cfg *config.Config) {
	// Integration routes for RFC system
	rfcIntegration := r.Group("/api/v1/rfc")
	rfcIntegration.Use(middleware.AuthMiddleware(cfg))
	{
		// Trigger workflow for RFC
		rfcIntegration.POST("/:id/workflow/start", wh.StartWorkflowFromMatrix)
		
		// Check RFC workflow status
		rfcIntegration.GET("/:id/workflow/status", func(c *gin.Context) {
			rfcID := c.Param("id")
			// This would be implemented to get workflow status for specific RFC
			c.JSON(200, gin.H{
				"rfc_id": rfcID,
				"message": "RFC workflow status endpoint - to be implemented",
			})
		})
	}

	// Integration routes for other entities
	entityIntegration := r.Group("/api/v1/entities")
	entityIntegration.Use(middleware.AuthMiddleware(cfg))
	{
		// Generic entity workflow trigger
		entityIntegration.POST("/:type/:id/workflow", wh.StartWorkflowFromMatrix)
	}
}

// SetupWorkflowWebhookRoutes sets up webhook routes for external systems
func SetupWorkflowWebhookRoutes(r *gin.Engine, wh *handlers.WorkflowHandler) {
	webhooks := r.Group("/api/v1/webhooks/workflow")
	// Add webhook auth middleware here if needed
	
	{
		// External system notifications
		webhooks.POST("/notification", func(c *gin.Context) {
			// Handle external workflow notifications
			c.JSON(200, gin.H{"message": "Webhook notification received"})
		})
		
		// Status updates from external systems
		webhooks.POST("/status-update", func(c *gin.Context) {
			// Handle workflow status updates from external systems
			c.JSON(200, gin.H{"message": "Status update received"})
		})
	}
}