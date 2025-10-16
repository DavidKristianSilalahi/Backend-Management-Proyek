package routes

import (
	"github.com/gin-gonic/gin"

	"rfc-uat-management/internal/config"
	"rfc-uat-management/internal/handlers"
	"rfc-uat-management/internal/middleware"
)

// SetupRoutes configures all API routes
func SetupRoutes(router *gin.Engine, h *handlers.Handlers, cfg *config.Config) {
	// API version 1
	v1 := router.Group("/api/v1")

	// Public routes (no authentication required)
	public := v1.Group("/public")
	{
		// Authentication
		public.POST("/auth/login", h.Auth.Login)
		public.POST("/auth/logout", h.Auth.Logout)
		public.POST("/auth/refresh", h.Auth.RefreshToken)

		// Public lookup data
		public.GET("/lookup/departments", h.User.GetDepartments)
		public.GET("/lookup/applications", h.User.GetApplications)
		public.GET("/lookup/status", h.RFC.GetRFCStatuses)
		
		// Email Preferences (temporarily public for testing)
		public.GET("/email-preferences", h.EmailPreferences.GetEmailPreferences)
		public.PUT("/email-preferences", h.EmailPreferences.UpdateEmailPreferences)
	}

	// Protected routes (authentication required)
	protected := v1.Group("")
	protected.Use(middleware.AuthMiddleware(cfg))
	{
		// User management
		users := protected.Group("/users")
		{
			users.GET("/profile", h.User.GetProfile)
			users.PUT("/profile", h.User.UpdateProfile)
			users.GET("/roles", h.User.GetUserRoles)
		}

		// Dashboard
		dashboard := protected.Group("/dashboard")
		{
			dashboard.GET("/stats", h.Dashboard.GetStats)
			dashboard.GET("/recent-rfcs", h.Dashboard.GetRecentRFCs)
			dashboard.GET("/my-tasks", h.Dashboard.GetMyTasks)
		}

		// RFC Management
		rfcs := protected.Group("/rfcs")
		{
			// Basic CRUD
			rfcs.GET("", h.RFC.GetRFCs)
			rfcs.POST("", h.RFC.CreateRFC)
			rfcs.GET("/:id", h.RFC.GetRFCByID)
			rfcs.PUT("/:id", h.RFC.UpdateRFC)
			rfcs.DELETE("/:id", h.RFC.DeleteRFC)

			// Status management
			rfcs.POST("/:id/status", h.RFC.UpdateStatus)
			rfcs.GET("/:id/history", h.RFC.GetStatusHistory)

			// Comments
			rfcs.GET("/:id/comments", h.RFC.GetComments)
			rfcs.POST("/:id/comments", h.RFC.AddComment)

			// Attachments
			rfcs.GET("/:id/attachments", h.RFC.GetAttachments)
			rfcs.POST("/:id/attachments", h.RFC.UploadAttachment)
			rfcs.DELETE("/attachments/:attachmentId", h.RFC.DeleteAttachment)
		}

		// Development Tasks
		tasks := protected.Group("/tasks")
		{
			tasks.GET("", h.Task.GetTasks)
			tasks.POST("", h.Task.CreateTask)
			tasks.GET("/:id", h.Task.GetTaskByID)
			tasks.PUT("/:id", h.Task.UpdateTask)
			tasks.DELETE("/:id", h.Task.DeleteTask)
			tasks.POST("/:id/progress", h.Task.UpdateProgress)
		}

		// UAT Management
		uat := protected.Group("/uat")
		{
			// Sessions
			uat.GET("/sessions", h.UAT.GetSessions)
			uat.POST("/sessions", h.UAT.CreateSession)
			uat.GET("/sessions/:id", h.UAT.GetSessionByID)
			uat.PUT("/sessions/:id", h.UAT.UpdateSession)
			uat.DELETE("/sessions/:id", h.UAT.DeleteSession)

			// Test cases
			uat.GET("/sessions/:id/test-cases", h.UAT.GetTestCases)
			uat.POST("/sessions/:id/test-cases", h.UAT.CreateTestCase)
			uat.PUT("/test-cases/:id", h.UAT.UpdateTestCase)
			uat.DELETE("/test-cases/:id", h.UAT.DeleteTestCase)
		}

		// Notifications
		notifications := protected.Group("/notifications")
		{
			notifications.GET("", h.Notification.GetNotifications)
			notifications.POST("", h.Notification.CreateNotification)
			notifications.POST("/bulk", h.Notification.BulkCreateNotifications)
			notifications.PUT("/mark-read", h.Notification.MarkNotificationsRead)
			notifications.GET("/stats", h.Notification.GetNotificationStats)
			notifications.DELETE("/:id", h.Notification.DeleteNotification)
		}

		// Email Preferences
		emailPrefs := protected.Group("/email-preferences")
		{
			emailPrefs.GET("", h.EmailPreferences.GetEmailPreferences)
			emailPrefs.PUT("", h.EmailPreferences.UpdateEmailPreferences)
			emailPrefs.GET("/notification-types", h.EmailPreferences.GetAvailableNotificationTypes)
			emailPrefs.POST("/test", h.EmailPreferences.TestEmailDelivery)
			
			// Admin routes for email management
			adminEmailRoutes := emailPrefs.Group("/admin")
			{
				adminEmailRoutes.GET("/statistics", h.EmailPreferences.GetEmailStatistics)
				adminEmailRoutes.PUT("/bulk-update", h.EmailPreferences.BulkUpdateEmailPreferences)
			}
		}

		// Reports
		reports := protected.Group("/reports")
		{
			reports.GET("", h.Reports.ListReports)
			reports.POST("", h.Reports.CreateReport)
			reports.GET("/:id", h.Reports.GetReport)
			reports.DELETE("/:id", h.Reports.DeleteReport)
			reports.GET("/:id/download", h.Reports.DownloadReport)
			
			// Report templates
			reports.GET("/templates", h.Reports.ListTemplates)
			reports.POST("/templates", h.Reports.CreateTemplate)
			reports.GET("/templates/:id", h.Reports.GetTemplate)
			
			// Report configuration
			reports.GET("/types", h.Reports.GetReportTypes)
			reports.GET("/formats", h.Reports.GetReportFormats)
			
			// Admin routes
			adminReportRoutes := reports.Group("/admin")
			{
				adminReportRoutes.GET("/statistics", h.Reports.GetReportStatistics)
			}
		}
		
		// Scheduled Reports
		if h.ScheduledReports != nil {
			scheduled := protected.Group("/scheduled-reports")
			{
				// CRUD operations
				scheduled.POST("", h.ScheduledReports.CreateScheduledReport)
				scheduled.GET("", h.ScheduledReports.GetScheduledReports)
				scheduled.GET("/:id", h.ScheduledReports.GetScheduledReport)
				scheduled.PUT("/:id", h.ScheduledReports.UpdateScheduledReport)
				scheduled.DELETE("/:id", h.ScheduledReports.DeleteScheduledReport)
				
				// Actions
				scheduled.POST("/:id/toggle", h.ScheduledReports.ToggleScheduledReport)
				scheduled.POST("/:id/run", h.ScheduledReports.RunScheduledReport)
				
				// Configuration
				scheduled.GET("/frequencies", h.ScheduledReports.GetFrequencyOptions)
				
				// Admin routes
				adminScheduledRoutes := scheduled.Group("/admin")
				adminScheduledRoutes.Use(middleware.RoleMiddleware("admin"))
				{
					adminScheduledRoutes.GET("/status", h.ScheduledReports.GetSchedulerStatus)
				}
			}
		}

		// WebSocket endpoints
		ws := protected.Group("/ws")
		{
			ws.GET("/dashboard", h.WSHandler.HandleWebSocket)
			ws.GET("/notifications", h.WSHandler.HandleWebSocket)
			ws.GET("/activity", h.WSHandler.HandleWebSocket)
		}

		// Real-time API endpoints
		realtime := protected.Group("/realtime")
		{
			realtime.GET("/stats", h.Dashboard.GetStats) // Returns same as dashboard stats but for real-time consumption
			realtime.GET("/online-users", func(c *gin.Context) {
				users := h.WSHub.GetOnlineUsers()
				c.JSON(200, gin.H{
					"success": true,
					"data":    users,
					"count":   len(users),
				})
			})
		}

		// Admin routes (restricted access)
		admin := protected.Group("/admin")
		admin.Use(middleware.RoleMiddleware("admin", "koordinator_psid"))
		{
			// User management
			admin.GET("/users", h.User.GetAllUsers)
			admin.POST("/users", h.User.CreateUser)
			admin.PUT("/users/:id", h.User.UpdateUser)
			admin.DELETE("/users/:id", h.User.DeleteUser)
			admin.POST("/users/:id/roles", h.User.AssignRole)
			admin.DELETE("/users/:id/roles/:roleId", h.User.RemoveRole)

			// System management
			admin.GET("/roles", h.User.GetAllRoles)
			admin.GET("/departments", h.User.GetAllDepartments)
			admin.GET("/applications", h.User.GetAllApplications)
		}
	}

	// Setup workflow routes
	SetupWorkflowRoutes(router, h.Workflow, cfg)
	SetupWorkflowIntegrationRoutes(router, h.Workflow, cfg)
	SetupWorkflowWebhookRoutes(router, h.Workflow)

	// Setup digital signature routes
	SetupDigitalSignatureRoutes(v1, h.DigitalSignature, cfg)
	SetupDigitalSignaturePublicRoutes(v1, h.DigitalSignature)
}
