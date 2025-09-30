package handlers

import (
	"rfc-uat-management/internal/config"
	"rfc-uat-management/internal/database"
)

// Handlers holds all the HTTP handlers with their dependencies
type Handlers struct {
	DB     *database.DB
	Config *config.Config
	
	// Individual handler groups
	Auth   *AuthHandler
	User   *UserHandler
	RFC    *RFCHandler
	Task   *TaskHandler
	UAT    *UATHandler
	Dashboard *DashboardHandler
}

// NewHandlers creates a new Handlers instance with all dependencies
func NewHandlers(db *database.DB, cfg *config.Config) *Handlers {
	return &Handlers{
		DB:     db,
		Config: cfg,
		Auth:   NewAuthHandler(db, cfg),
		User:   NewUserHandler(db, cfg),
		RFC:    NewRFCHandler(db, cfg),
		Task:   NewTaskHandler(db, cfg),
		UAT:    NewUATHandler(db, cfg),
		Dashboard: NewDashboardHandler(db, cfg),
	}
}