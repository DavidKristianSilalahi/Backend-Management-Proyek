package handlers

import (
	"github.com/google/uuid"
	
	"rfc-uat-management/internal/config"
	"rfc-uat-management/internal/database"
	"rfc-uat-management/internal/email"
	"rfc-uat-management/internal/reports"
	"rfc-uat-management/internal/scheduler"
	"rfc-uat-management/internal/websocket"
	"rfc-uat-management/internal/workflow"
)// Handlers holds all the HTTP handlers with their dependencies
type Handlers struct {
	DB     *database.DB
	Config *config.Config

	// Individual handler groups
	Auth              *AuthHandler
	User              *UserHandler
	RFC               *RFCHandler
	Task              *TaskHandler
	UAT               *UATHandler
	Dashboard         *DashboardHandler
	Notification      *NotificationHandler
	EmailPreferences  *EmailPreferenceHandler
	Reports           *ReportHandler
	ScheduledReports  *ScheduledReportsHandler
	Workflow          *WorkflowHandler
	DigitalSignature  *DigitalSignatureHandler

	// Services
	EmailService     *email.NotificationEmailService
	ReportService    *reports.ReportService
	SchedulerService *scheduler.SchedulerService
	WorkflowEngine   *workflow.WorkflowEngine
	ApprovalMatrixService *workflow.ApprovalMatrixService

	// WebSocket components
	WSHub               *websocket.Hub
	WSHandler           *websocket.WebSocketHandler
	EventPublisher      *websocket.EventPublisher
	DashboardBroadcaster *websocket.DashboardBroadcaster
}

// NewHandlers creates a new Handlers instance with all dependencies
func NewHandlers(db *database.DB, cfg *config.Config) *Handlers {
	// Initialize WebSocket hub
	wsHub := websocket.NewHub()
	wsHandler := websocket.NewWebSocketHandler(wsHub)
	eventPublisher := websocket.NewEventPublisher(wsHub)
	dashboardBroadcaster := websocket.NewDashboardBroadcaster(db, wsHandler)

	// Setup default event handlers
	eventPublisher.SetupDefaultHandlers()

	// Initialize email services
	notificationEmailService := email.NewNotificationEmailService(cfg, db.DB)
	emailService := email.NewEmailService(cfg)

	// Initialize report service
	reportService := reports.NewReportService(db.DB, cfg)
	
	// Initialize scheduler service
	schedulerService := scheduler.NewSchedulerService(db.DB, reportService, emailService)

	// Initialize workflow services
	workflowEngine := workflow.NewWorkflowEngine(db.DB, emailService, func(userID uuid.UUID, title, message string, metadata map[string]interface{}) {
		// Notification callback - integrate with WebSocket events
		// For now, just log or send via email service
		_ = userID // placeholder
	})
	approvalMatrixService := workflow.NewApprovalMatrixService(db.DB)

	// Start WebSocket hub
	go wsHub.Run()
	
	// Start scheduler service
	go func() {
		if err := schedulerService.Start(); err != nil {
			// Log error but don't stop the application
			// log.Printf("Failed to start scheduler service: %v", err)
		}
	}()

	// Start workflow escalation monitor
	// go workflowEngine.StartEscalationMonitorService()

	return &Handlers{
		DB:               db,
		Config:           cfg,
		Auth:             NewAuthHandler(db, cfg),
		User:             NewUserHandler(db, cfg),
		RFC:              NewRFCHandler(db, cfg),
		Task:             NewTaskHandler(db, cfg),
		UAT:              NewUATHandler(db, cfg),
		Dashboard:        NewDashboardHandler(db, cfg),
		Notification:     NewNotificationHandler(db, cfg, eventPublisher, notificationEmailService),
		EmailPreferences: NewEmailPreferenceHandler(notificationEmailService),
		Reports:          NewReportHandler(reportService),
		ScheduledReports: NewScheduledReportsHandler(schedulerService),
		Workflow:         NewWorkflowHandler(workflowEngine, approvalMatrixService),
		DigitalSignature: NewDigitalSignatureHandler(db, cfg),

		// Services
		EmailService:     notificationEmailService,
		ReportService:    reportService,
		SchedulerService: schedulerService,
		WorkflowEngine:   workflowEngine,
		ApprovalMatrixService: approvalMatrixService,

		// WebSocket components
		WSHub:               wsHub,
		WSHandler:           wsHandler,
		EventPublisher:      eventPublisher,
		DashboardBroadcaster: dashboardBroadcaster,
	}
}
