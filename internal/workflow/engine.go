package workflow

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"

	"rfc-uat-management/internal/email"
)

// WorkflowEngine manages workflow execution
type WorkflowEngine struct {
	db               *sql.DB
	emailService     *email.EmailService
	notificationFunc func(userID uuid.UUID, title, message string, data map[string]interface{})
	escalationTicker *time.Ticker
	stopChan         chan struct{}
}

// NewWorkflowEngine creates a new workflow engine
func NewWorkflowEngine(db *sql.DB, emailService *email.EmailService, notificationFunc func(uuid.UUID, string, string, map[string]interface{})) *WorkflowEngine {
	engine := &WorkflowEngine{
		db:               db,
		emailService:     emailService,
		notificationFunc: notificationFunc,
		stopChan:         make(chan struct{}),
	}
	
	// Start escalation monitoring
	engine.startEscalationMonitoring()
	
	return engine
}

// Start begins the workflow engine
func (we *WorkflowEngine) Start() {
	log.Println("Workflow engine started")
}

// Stop stops the workflow engine
func (we *WorkflowEngine) Stop() {
	close(we.stopChan)
	if we.escalationTicker != nil {
		we.escalationTicker.Stop()
	}
	log.Println("Workflow engine stopped")
}

// StartWorkflow initiates a new workflow instance
func (we *WorkflowEngine) StartWorkflow(definitionID, entityID uuid.UUID, entityType string, context map[string]interface{}, createdBy uuid.UUID) (*WorkflowInstance, error) {
	// Get workflow definition
	definition, err := we.GetDefinition(definitionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get workflow definition: %w", err)
	}
	
	if !definition.IsActive {
		return nil, fmt.Errorf("workflow definition is not active")
	}
	
	// Check if workflow conditions are met
	if !we.evaluateConditions(definition.Conditions, context) {
		return nil, fmt.Errorf("workflow conditions not met")
	}
	
	// Find first step
	firstStep := we.findFirstStep(definition.Steps)
	if firstStep == nil {
		return nil, fmt.Errorf("no valid first step found")
	}
	
	// Create workflow instance
	instance := &WorkflowInstance{
		ID:           uuid.New(),
		DefinitionID: definitionID,
		EntityID:     entityID,
		EntityType:   entityType,
		CurrentStep:  firstStep.ID,
		Status:       StatusActive,
		Context:      context,
		StepStates:   make(map[string]StepState),
		StartedAt:    time.Now(),
		CreatedBy:    createdBy,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	
	// Initialize step states
	for _, step := range definition.Steps {
		stepState := StepState{
			Status:    StepStatusPending,
			Approvals: []Approval{},
			Metadata:  make(map[string]interface{}),
		}
		
		if step.ID == firstStep.ID {
			stepState.Status = StepStatusActive
			stepState.StartedAt = &instance.StartedAt
			
			// Set SLA deadline
			if step.SLAHours > 0 {
				deadline := time.Now().Add(time.Duration(step.SLAHours) * time.Hour)
				stepState.SLADeadline = &deadline
			}
		}
		
		instance.StepStates[step.ID] = stepState
	}
	
	// Save to database
	if err := we.saveInstance(instance); err != nil {
		return nil, fmt.Errorf("failed to save workflow instance: %w", err)
	}
	
	// Record history
	we.recordHistory(instance.ID, firstStep.ID, "WORKFLOW_STARTED", &createdBy, "System", "", "PENDING", "ACTIVE", nil)
	
	// Send notifications for first step
	we.sendStepNotifications(definition, firstStep, instance)
	
	log.Printf("Started workflow %s for entity %s", definition.Name, entityID)
	
	return instance, nil
}

// ProcessApproval processes an approval action
func (we *WorkflowEngine) ProcessApproval(instanceID, userID uuid.UUID, action ApprovalAction, comments string, metadata map[string]interface{}) error {
	// Get workflow instance and definition
	instance, err := we.GetInstance(instanceID)
	if err != nil {
		return fmt.Errorf("failed to get workflow instance: %w", err)
	}
	
	if instance.IsCompleted() {
		return fmt.Errorf("workflow is already completed")
	}
	
	definition, err := we.GetDefinition(instance.DefinitionID)
	if err != nil {
		return fmt.Errorf("failed to get workflow definition: %w", err)
	}
	
	// Find current step
	var currentStep *WorkflowStep
	for _, step := range definition.Steps {
		if step.ID == instance.CurrentStep {
			currentStep = &step
			break
		}
	}
	
	if currentStep == nil {
		return fmt.Errorf("current step not found: %s", instance.CurrentStep)
	}
	
	// Get current step state
	stepState := instance.StepStates[instance.CurrentStep]
	
	// Validate user can approve
	userRoles, err := we.getUserRoles(userID)
	if err != nil {
		return fmt.Errorf("failed to get user roles: %w", err)
	}
	
	if !stepState.CanUserApprove(userID, userRoles, currentStep) {
		return fmt.Errorf("user not authorized to approve this step")
	}
	
	// Create approval record
	approval := Approval{
		ID:        uuid.New(),
		UserID:    userID,
		Action:    action,
		Comments:  comments,
		CreatedAt: time.Now(),
	}
	
	// Get user name
	userName, _ := we.getUserName(userID)
	approval.UserName = userName
	
	// Add approval to step state
	stepState.Approvals = append(stepState.Approvals, approval)
	
	// Process based on action
	switch action {
	case ActionApprove:
		return we.processApprove(instance, definition, currentStep, &stepState, approval, metadata)
	case ActionReject:
		return we.processReject(instance, definition, currentStep, &stepState, approval, metadata)
	case ActionDelegate:
		return we.processDelegate(instance, definition, currentStep, &stepState, approval, metadata)
	case ActionRequest:
		return we.processRequestInfo(instance, definition, currentStep, &stepState, approval, metadata)
	default:
		return fmt.Errorf("invalid approval action: %s", action)
	}
}

// processApprove handles approval logic
func (we *WorkflowEngine) processApprove(instance *WorkflowInstance, definition *WorkflowDefinition, currentStep *WorkflowStep, stepState *StepState, approval Approval, metadata map[string]interface{}) error {
	// Update step state
	instance.StepStates[instance.CurrentStep] = *stepState
	
	// Record history
	we.recordHistory(instance.ID, currentStep.ID, "APPROVED", &approval.UserID, approval.UserName, approval.Comments, "ACTIVE", "APPROVED", metadata)
	
	// Check if step approval is complete
	if stepState.IsApprovalComplete(currentStep) {
		stepState.Status = StepStatusCompleted
		completedAt := time.Now()
		stepState.CompletedAt = &completedAt
		
		instance.StepStates[instance.CurrentStep] = *stepState
		
		// Execute on_approve actions
		we.executeActions(currentStep.OnApprove, instance, metadata)
		
		// Move to next step
		return we.advanceWorkflow(instance, definition, currentStep)
	}
	
	// Save updated instance
	return we.saveInstance(instance)
}

// processReject handles rejection logic
func (we *WorkflowEngine) processReject(instance *WorkflowInstance, definition *WorkflowDefinition, currentStep *WorkflowStep, stepState *StepState, approval Approval, metadata map[string]interface{}) error {
	stepState.Status = StepStatusRejected
	rejectedAt := time.Now()
	stepState.CompletedAt = &rejectedAt
	
	instance.Status = StatusRejected
	instance.CompletedAt = &rejectedAt
	instance.StepStates[instance.CurrentStep] = *stepState
	
	// Record history
	we.recordHistory(instance.ID, currentStep.ID, "REJECTED", &approval.UserID, approval.UserName, approval.Comments, "ACTIVE", "REJECTED", metadata)
	
	// Execute on_reject actions
	we.executeActions(currentStep.OnReject, instance, metadata)
	
	// Save updated instance
	return we.saveInstance(instance)
}

// processDelegate handles delegation logic
func (we *WorkflowEngine) processDelegate(instance *WorkflowInstance, definition *WorkflowDefinition, currentStep *WorkflowStep, stepState *StepState, approval Approval, metadata map[string]interface{}) error {
	// For delegation, we need to add the delegated user to the step requirements
	if delegateUserID, ok := metadata["delegate_user_id"]; ok {
		if userID, ok := delegateUserID.(string); ok {
			if parsedUserID, err := uuid.Parse(userID); err == nil {
				currentStep.RequiredUsers = append(currentStep.RequiredUsers, parsedUserID)
			}
		}
	}
	
	instance.StepStates[instance.CurrentStep] = *stepState
	
	// Record history
	we.recordHistory(instance.ID, currentStep.ID, "DELEGATED", &approval.UserID, approval.UserName, approval.Comments, "ACTIVE", "ACTIVE", metadata)
	
	// Send notification to delegated user
	if delegateUserID, ok := metadata["delegate_user_id"]; ok {
		if userIDStr, ok := delegateUserID.(string); ok {
			if parsedUserID, err := uuid.Parse(userIDStr); err == nil {
				we.sendDelegationNotification(definition, currentStep, instance, parsedUserID)
			}
		}
	}
	
	return we.saveInstance(instance)
}

// processRequestInfo handles information request logic
func (we *WorkflowEngine) processRequestInfo(instance *WorkflowInstance, definition *WorkflowDefinition, currentStep *WorkflowStep, stepState *StepState, approval Approval, metadata map[string]interface{}) error {
	instance.StepStates[instance.CurrentStep] = *stepState
	
	// Record history
	we.recordHistory(instance.ID, currentStep.ID, "REQUEST_INFO", &approval.UserID, approval.UserName, approval.Comments, "ACTIVE", "ACTIVE", metadata)
	
	// Send notification to requester
	we.sendInfoRequestNotification(definition, currentStep, instance, approval)
	
	return we.saveInstance(instance)
}

// advanceWorkflow moves workflow to next step
func (we *WorkflowEngine) advanceWorkflow(instance *WorkflowInstance, definition *WorkflowDefinition, currentStep *WorkflowStep) error {
	// Determine next step
	nextStepID := we.determineNextStep(currentStep, instance)
	
	if nextStepID == "END" || nextStepID == "" {
		// Workflow completed
		instance.Status = StatusCompleted
		completedAt := time.Now()
		instance.CompletedAt = &completedAt
		
		we.recordHistory(instance.ID, currentStep.ID, "WORKFLOW_COMPLETED", nil, "System", "", "COMPLETED", "COMPLETED", nil)
		
		// Send completion notifications
		we.sendCompletionNotifications(definition, instance)
		
		return we.saveInstance(instance)
	}
	
	// Find next step definition
	var nextStep *WorkflowStep
	for _, step := range definition.Steps {
		if step.ID == nextStepID {
			nextStep = &step
			break
		}
	}
	
	if nextStep == nil {
		return fmt.Errorf("next step not found: %s", nextStepID)
	}
	
	// Update instance current step
	instance.CurrentStep = nextStepID
	
	// Update step states
	nextStepState := instance.StepStates[nextStepID]
	nextStepState.Status = StepStatusActive
	startedAt := time.Now()
	nextStepState.StartedAt = &startedAt
	
	// Set SLA deadline
	if nextStep.SLAHours > 0 {
		deadline := time.Now().Add(time.Duration(nextStep.SLAHours) * time.Hour)
		nextStepState.SLADeadline = &deadline
	}
	
	instance.StepStates[nextStepID] = nextStepState
	
	// Record history
	we.recordHistory(instance.ID, nextStepID, "STEP_STARTED", nil, "System", "", "PENDING", "ACTIVE", nil)
	
	// Send notifications for new step
	we.sendStepNotifications(definition, nextStep, instance)
	
	return we.saveInstance(instance)
}

// Helper methods

func (we *WorkflowEngine) findFirstStep(steps []WorkflowStep) *WorkflowStep {
	// Look for step with no incoming references
	referencedSteps := make(map[string]bool)
	for _, step := range steps {
		for _, nextStep := range step.NextSteps {
			referencedSteps[nextStep] = true
		}
	}
	
	for _, step := range steps {
		if !referencedSteps[step.ID] {
			return &step
		}
	}
	
	return nil
}

func (we *WorkflowEngine) evaluateConditions(conditions []Condition, context map[string]interface{}) bool {
	if len(conditions) == 0 {
		return true
	}
	
	// Simple condition evaluation - in production this would be more sophisticated
	for _, condition := range conditions {
		value, exists := context[condition.Field]
		if !exists {
			return false
		}
		
		switch condition.Operator {
		case "eq":
			if value != condition.Value {
				return false
			}
		case "ne":
			if value == condition.Value {
				return false
			}
		case "gt":
			if !we.compareNumbers(value, condition.Value, ">") {
				return false
			}
		case "lt":
			if !we.compareNumbers(value, condition.Value, "<") {
				return false
			}
		case "gte":
			if !we.compareNumbers(value, condition.Value, ">=") {
				return false
			}
		case "lte":
			if !we.compareNumbers(value, condition.Value, "<=") {
				return false
			}
		case "contains":
			if valueStr, ok := value.(string); ok {
				if conditionStr, ok := condition.Value.(string); ok {
					if !strings.Contains(valueStr, conditionStr) {
						return false
					}
				}
			}
		}
	}
	
	return true
}

func (we *WorkflowEngine) compareNumbers(a, b interface{}, operator string) bool {
	// Simple numeric comparison - would need proper type handling in production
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

func (we *WorkflowEngine) determineNextStep(currentStep *WorkflowStep, instance *WorkflowInstance) string {
	if len(currentStep.NextSteps) == 0 {
		return "END"
	}
	
	if len(currentStep.NextSteps) == 1 {
		return currentStep.NextSteps[0]
	}
	
	// Evaluate conditions for multiple next steps
	for _, condition := range currentStep.Conditions {
		if we.evaluateExpression(condition.Expression, instance.Context) {
			return condition.NextStep
		}
	}
	
	// Default to first next step
	return currentStep.NextSteps[0]
}

func (we *WorkflowEngine) evaluateExpression(expression string, context map[string]interface{}) bool {
	// Simple expression evaluation - would use proper expression parser in production
	// For now, just check if context contains the expression as a key with true value
	if value, exists := context[expression]; exists {
		if boolValue, ok := value.(bool); ok {
			return boolValue
		}
	}
	return false
}

func (we *WorkflowEngine) executeActions(actions []Action, instance *WorkflowInstance, metadata map[string]interface{}) {
	for _, action := range actions {
		switch action.Type {
		case ActionSendEmail:
			we.executeEmailAction(action, instance, metadata)
		case ActionSendNotification:
			we.executeNotificationAction(action, instance, metadata)
		case ActionUpdateField:
			we.executeUpdateFieldAction(action, instance, metadata)
		case ActionCreateTask:
			we.executeCreateTaskAction(action, instance, metadata)
		// Add more action types as needed
		}
	}
}

func (we *WorkflowEngine) executeEmailAction(action Action, instance *WorkflowInstance, metadata map[string]interface{}) {
	if recipients, ok := action.Parameters["recipients"]; ok {
		if recipientList, ok := recipients.([]string); ok {
			subject := "Workflow Notification"
			if s, ok := action.Parameters["subject"].(string); ok {
				subject = s
			}
			
			body := "Workflow action executed"
			if b, ok := action.Parameters["body"].(string); ok {
				body = b
			}
			
			we.emailService.SendEmail(recipientList, subject, body, "")
		}
	}
}

func (we *WorkflowEngine) executeNotificationAction(action Action, instance *WorkflowInstance, metadata map[string]interface{}) {
	if userID, ok := action.Parameters["user_id"]; ok {
		if userIDStr, ok := userID.(string); ok {
			if parsedUserID, err := uuid.Parse(userIDStr); err == nil {
				title := "Workflow Notification"
				if t, ok := action.Parameters["title"].(string); ok {
					title = t
				}
				
				message := "Workflow action executed"
				if m, ok := action.Parameters["message"].(string); ok {
					message = m
				}
				
				data := make(map[string]interface{})
				if d, ok := action.Parameters["data"].(map[string]interface{}); ok {
					data = d
				}
				
				if we.notificationFunc != nil {
					we.notificationFunc(parsedUserID, title, message, data)
				}
			}
		}
	}
}

func (we *WorkflowEngine) executeUpdateFieldAction(action Action, instance *WorkflowInstance, metadata map[string]interface{}) {
	if field, ok := action.Parameters["field"].(string); ok {
		if value, ok := action.Parameters["value"]; ok {
			instance.Context[field] = value
		}
	}
}

func (we *WorkflowEngine) executeCreateTaskAction(action Action, instance *WorkflowInstance, metadata map[string]interface{}) {
	// This would integrate with task management system
	log.Printf("Creating task for workflow instance %s", instance.ID)
}

// Database operations

func (we *WorkflowEngine) saveInstance(instance *WorkflowInstance) error {
	contextJSON, _ := json.Marshal(instance.Context)
	stepStatesJSON, _ := json.Marshal(instance.StepStates)
	
	query := `
		INSERT INTO workflow_instances 
		(id, definition_id, entity_id, entity_type, current_step, status, context, step_states, 
		 started_at, completed_at, sla_breached, sla_breached_at, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		ON CONFLICT (id) DO UPDATE SET
		current_step = EXCLUDED.current_step,
		status = EXCLUDED.status,
		context = EXCLUDED.context,
		step_states = EXCLUDED.step_states,
		completed_at = EXCLUDED.completed_at,
		sla_breached = EXCLUDED.sla_breached,
		sla_breached_at = EXCLUDED.sla_breached_at,
		updated_at = EXCLUDED.updated_at
	`
	
	_, err := we.db.Exec(query,
		instance.ID, instance.DefinitionID, instance.EntityID, instance.EntityType,
		instance.CurrentStep, instance.Status, contextJSON, stepStatesJSON,
		instance.StartedAt, instance.CompletedAt, instance.SLABreached, instance.SLABreachedAt,
		instance.CreatedBy, instance.CreatedAt, instance.UpdatedAt,
	)
	
	return err
}

func (we *WorkflowEngine) recordHistory(instanceID uuid.UUID, stepID, action string, userID *uuid.UUID, userName, comments, fromStatus, toStatus string, metadata map[string]interface{}) {
	metadataJSON, _ := json.Marshal(metadata)
	
	query := `
		INSERT INTO workflow_history 
		(id, instance_id, step_id, action, user_id, user_name, comments, from_status, to_status, metadata, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	
	we.db.Exec(query,
		uuid.New(), instanceID, stepID, action, userID, userName, comments,
		fromStatus, toStatus, metadataJSON, time.Now(),
	)
}

// Notification methods
func (we *WorkflowEngine) sendStepNotifications(definition *WorkflowDefinition, step *WorkflowStep, instance *WorkflowInstance) {
	// Get users who can approve this step
	approvers, err := we.getStepApprovers(step, instance)
	if err != nil {
		log.Printf("Error getting step approvers: %v", err)
		return
	}
	
	// Send notifications to approvers
	for _, approver := range approvers {
		title := fmt.Sprintf("Approval Required: %s", definition.Name)
		message := fmt.Sprintf("Step '%s' requires your approval", step.Name)
		data := map[string]interface{}{
			"workflow_instance_id": instance.ID,
			"step_id":             step.ID,
			"entity_type":         instance.EntityType,
			"entity_id":           instance.EntityID,
		}
		
		if we.notificationFunc != nil {
			we.notificationFunc(approver, title, message, data)
		}
	}
}

func (we *WorkflowEngine) sendDelegationNotification(definition *WorkflowDefinition, step *WorkflowStep, instance *WorkflowInstance, delegateUserID uuid.UUID) {
	title := fmt.Sprintf("Delegated Approval: %s", definition.Name)
	message := fmt.Sprintf("You have been delegated to approve step '%s'", step.Name)
	data := map[string]interface{}{
		"workflow_instance_id": instance.ID,
		"step_id":             step.ID,
		"entity_type":         instance.EntityType,
		"entity_id":           instance.EntityID,
		"is_delegated":        true,
	}
	
	if we.notificationFunc != nil {
		we.notificationFunc(delegateUserID, title, message, data)
	}
}

func (we *WorkflowEngine) sendInfoRequestNotification(definition *WorkflowDefinition, step *WorkflowStep, instance *WorkflowInstance, approval Approval) {
	title := fmt.Sprintf("Information Requested: %s", definition.Name)
	message := fmt.Sprintf("Additional information requested for step '%s': %s", step.Name, approval.Comments)
	data := map[string]interface{}{
		"workflow_instance_id": instance.ID,
		"step_id":             step.ID,
		"entity_type":         instance.EntityType,
		"entity_id":           instance.EntityID,
		"requested_by":        approval.UserID,
	}
	
	if we.notificationFunc != nil {
		we.notificationFunc(instance.CreatedBy, title, message, data)
	}
}

func (we *WorkflowEngine) sendCompletionNotifications(definition *WorkflowDefinition, instance *WorkflowInstance) {
	title := fmt.Sprintf("Workflow Completed: %s", definition.Name)
	message := "Workflow has been successfully completed"
	data := map[string]interface{}{
		"workflow_instance_id": instance.ID,
		"entity_type":         instance.EntityType,
		"entity_id":           instance.EntityID,
		"status":              instance.Status,
	}
	
	if we.notificationFunc != nil {
		we.notificationFunc(instance.CreatedBy, title, message, data)
	}
}

// Helper database queries
func (we *WorkflowEngine) getUserRoles(userID uuid.UUID) ([]string, error) {
	query := `
		SELECT r.name 
		FROM user_roles ur 
		JOIN roles r ON ur.role_id = r.id 
		WHERE ur.user_id = $1
	`
	
	rows, err := we.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var roles []string
	for rows.Next() {
		var role string
		if err := rows.Scan(&role); err != nil {
			continue
		}
		roles = append(roles, role)
	}
	
	return roles, nil
}

func (we *WorkflowEngine) getUserName(userID uuid.UUID) (string, error) {
	var name string
	err := we.db.QueryRow("SELECT COALESCE(full_name, username, '') FROM users WHERE id = $1", userID).Scan(&name)
	return name, err
}

func (we *WorkflowEngine) getStepApprovers(step *WorkflowStep, instance *WorkflowInstance) ([]uuid.UUID, error) {
	var approvers []uuid.UUID
	
	// Add specific users
	approvers = append(approvers, step.RequiredUsers...)
	
	// Add users with required roles
	for _, role := range step.RequiredRoles {
		query := `
			SELECT u.id 
			FROM users u 
			JOIN user_roles ur ON u.id = ur.user_id 
			JOIN roles r ON ur.role_id = r.id 
			WHERE r.name = $1 AND u.is_active = true
		`
		
		rows, err := we.db.Query(query, role)
		if err != nil {
			continue
		}
		
		for rows.Next() {
			var userID uuid.UUID
			if err := rows.Scan(&userID); err != nil {
				continue
			}
			
			// Avoid duplicates
			found := false
			for _, existing := range approvers {
				if existing == userID {
					found = true
					break
				}
			}
			if !found {
				approvers = append(approvers, userID)
			}
		}
		rows.Close()
	}
	
	return approvers, nil
}

// Escalation monitoring
func (we *WorkflowEngine) startEscalationMonitoring() {
	we.escalationTicker = time.NewTicker(5 * time.Minute) // Check every 5 minutes
	
	go func() {
		for {
			select {
			case <-we.escalationTicker.C:
				we.checkEscalations()
			case <-we.stopChan:
				return
			}
		}
	}()
}

func (we *WorkflowEngine) checkEscalations() {
	// Get active workflow instances with SLA deadlines
	query := `
		SELECT id, definition_id, current_step, step_states, sla_breached
		FROM workflow_instances 
		WHERE status = 'ACTIVE' 
		AND NOT sla_breached
	`
	
	rows, err := we.db.Query(query)
	if err != nil {
		log.Printf("Error checking escalations: %v", err)
		return
	}
	defer rows.Close()
	
	for rows.Next() {
		var instanceID, definitionID uuid.UUID
		var currentStep string
		var stepStatesJSON []byte
		var slaBreached bool
		
		if err := rows.Scan(&instanceID, &definitionID, &currentStep, &stepStatesJSON, &slaBreached); err != nil {
			continue
		}
		
		if slaBreached {
			continue
		}
		
		var stepStates map[string]StepState
		if err := json.Unmarshal(stepStatesJSON, &stepStates); err != nil {
			continue
		}
		
		if stepState, exists := stepStates[currentStep]; exists {
			if stepState.SLADeadline != nil && time.Now().After(*stepState.SLADeadline) {
				// SLA breached
				we.handleSLABreach(instanceID, currentStep)
			}
		}
	}
}

// GetDefinition retrieves workflow definition by ID
func (we *WorkflowEngine) GetDefinition(definitionID uuid.UUID) (*WorkflowDefinition, error) {
	query := `
		SELECT id, name, description, category, version, is_active, default_sla_hours, 
		       conditions, steps, sla, metadata, permissions, created_by, created_at, updated_at
		FROM workflow_definitions 
		WHERE id = $1
	`
	
	var definition WorkflowDefinition
	var conditionsJSON, stepsJSON, slaJSON, metadataJSON, permissionsJSON []byte
	
	err := we.db.QueryRow(query, definitionID).Scan(
		&definition.ID, &definition.Name, &definition.Description, &definition.Category,
		&definition.Version, &definition.IsActive, &definition.DefaultSLAHours,
		&conditionsJSON, &stepsJSON, &slaJSON, &metadataJSON, &permissionsJSON,
		&definition.CreatedBy, &definition.CreatedAt, &definition.UpdatedAt,
	)
	
	if err != nil {
		return nil, err
	}
	
	// Unmarshal JSON fields
	json.Unmarshal(conditionsJSON, &definition.Conditions)
	json.Unmarshal(stepsJSON, &definition.Steps)
	json.Unmarshal(slaJSON, &definition.SLA)
	json.Unmarshal(metadataJSON, &definition.Metadata)
	json.Unmarshal(permissionsJSON, &definition.Permissions)
	
	return &definition, nil
}

// GetInstance retrieves workflow instance by ID
func (we *WorkflowEngine) GetInstance(instanceID uuid.UUID) (*WorkflowInstance, error) {
	query := `
		SELECT id, definition_id, entity_id, entity_type, current_step, status, 
		       context, step_states, started_at, completed_at, sla_breached, 
		       sla_breached_at, created_by, created_at, updated_at
		FROM workflow_instances 
		WHERE id = $1
	`
	
	var instance WorkflowInstance
	var contextJSON, stepStatesJSON []byte
	
	err := we.db.QueryRow(query, instanceID).Scan(
		&instance.ID, &instance.DefinitionID, &instance.EntityID, &instance.EntityType,
		&instance.CurrentStep, &instance.Status, &contextJSON, &stepStatesJSON,
		&instance.StartedAt, &instance.CompletedAt, &instance.SLABreached,
		&instance.SLABreachedAt, &instance.CreatedBy, &instance.CreatedAt, &instance.UpdatedAt,
	)
	
	if err != nil {
		return nil, err
	}
	
	// Unmarshal JSON fields
	json.Unmarshal(contextJSON, &instance.Context)
	json.Unmarshal(stepStatesJSON, &instance.StepStates)
	
	return &instance, nil
}

// handleSLABreach handles SLA breach events
func (we *WorkflowEngine) handleSLABreach(instanceID uuid.UUID, stepID string) {
	// Mark instance as SLA breached
	now := time.Now()
	query := `
		UPDATE workflow_instances 
		SET sla_breached = true, sla_breached_at = $1, updated_at = $1
		WHERE id = $2
	`
	
	we.db.Exec(query, now, instanceID)
	
	// Record history
	we.recordHistory(instanceID, stepID, "SLA_BREACHED", nil, "System", "SLA deadline exceeded", "ACTIVE", "ESCALATED", nil)
	
	// Send escalation notifications
	instance, err := we.GetInstance(instanceID)
	if err != nil {
		log.Printf("Error getting instance for SLA breach: %v", err)
		return
	}
	
	definition, err := we.GetDefinition(instance.DefinitionID)
	if err != nil {
		log.Printf("Error getting definition for SLA breach: %v", err)
		return
	}
	
	// Send notifications to escalation path
	for _, escalationLevel := range definition.SLA.EscalationPath {
		title := fmt.Sprintf("SLA Breach Alert: %s", definition.Name)
		message := fmt.Sprintf("Workflow step '%s' has breached SLA", stepID)
		data := map[string]interface{}{
			"workflow_instance_id": instanceID,
			"step_id":             stepID,
			"escalation_level":    escalationLevel.Level,
			"sla_breached_at":     now,
		}
		
		for _, recipient := range escalationLevel.Recipients {
			if we.notificationFunc != nil {
				we.notificationFunc(recipient, title, message, data)
			}
		}
		
		// Execute escalation actions
		we.executeActions(escalationLevel.Actions, instance, data)
	}
	
	log.Printf("SLA breach handled for workflow instance %s, step %s", instanceID, stepID)
}

// Workflow Definition CRUD Methods

// CreateDefinition creates a new workflow definition
func (we *WorkflowEngine) CreateDefinition(req *CreateWorkflowDefinitionRequest, userID uuid.UUID) (*WorkflowDefinition, error) {
	definition := &WorkflowDefinition{
		ID:             uuid.New(),
		Name:           req.Name,
		Description:    req.Description,
		Category:       req.Category,
		Steps:          req.Steps,
		IsActive:       req.IsActive,
		DefaultSLAHours: req.DefaultSLAHours,
		Metadata:       req.Metadata,
		Permissions:    req.Permissions,
		CreatedBy:      userID,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	return definition, we.SaveDefinition(definition)
}

// SaveDefinition saves a workflow definition to database
func (we *WorkflowEngine) SaveDefinition(definition *WorkflowDefinition) error {
	stepsJSON, _ := json.Marshal(definition.Steps)
	metadataJSON, _ := json.Marshal(definition.Metadata)
	permissionsJSON, _ := json.Marshal(definition.Permissions)

	query := `
		INSERT INTO workflow_definitions 
		(id, name, description, category, steps, is_active, default_sla_hours, metadata, permissions, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		ON CONFLICT (id) DO UPDATE SET
		name = EXCLUDED.name,
		description = EXCLUDED.description,
		category = EXCLUDED.category,
		steps = EXCLUDED.steps,
		is_active = EXCLUDED.is_active,
		default_sla_hours = EXCLUDED.default_sla_hours,
		metadata = EXCLUDED.metadata,
		permissions = EXCLUDED.permissions,
		updated_at = EXCLUDED.updated_at`

	_, err := we.db.Exec(query, definition.ID, definition.Name, definition.Description, 
		definition.Category, stepsJSON, definition.IsActive, definition.DefaultSLAHours,
		metadataJSON, permissionsJSON, definition.CreatedBy, definition.CreatedAt, definition.UpdatedAt)

	return err
}

// ListDefinitions lists workflow definitions with pagination
func (we *WorkflowEngine) ListDefinitions(activeOnly bool, limit, offset int) ([]WorkflowDefinition, int, error) {
	whereClause := ""
	args := []interface{}{limit, offset}
	
	if activeOnly {
		whereClause = "WHERE is_active = true"
	}

	// Get total count
	countQuery := "SELECT COUNT(*) FROM workflow_definitions " + whereClause
	var total int
	err := we.db.QueryRow(countQuery).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get definitions
	query := `
		SELECT id, name, description, category, steps, is_active, 
		       default_sla_hours, metadata, permissions, created_by, created_at, updated_at
		FROM workflow_definitions ` + whereClause + `
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2`

	rows, err := we.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var definitions []WorkflowDefinition
	for rows.Next() {
		var def WorkflowDefinition
		var stepsJSON, metadataJSON, permissionsJSON []byte

		err := rows.Scan(&def.ID, &def.Name, &def.Description, &def.Category,
			&stepsJSON, &def.IsActive, &def.DefaultSLAHours,
			&metadataJSON, &permissionsJSON, &def.CreatedBy, &def.CreatedAt, &def.UpdatedAt)
		if err != nil {
			continue
		}

		json.Unmarshal(stepsJSON, &def.Steps)
		json.Unmarshal(metadataJSON, &def.Metadata)
		json.Unmarshal(permissionsJSON, &def.Permissions)

		definitions = append(definitions, def)
	}

	return definitions, total, nil
}

// UpdateDefinition updates an existing workflow definition
func (we *WorkflowEngine) UpdateDefinition(id uuid.UUID, req *UpdateWorkflowDefinitionRequest, userID uuid.UUID) (*WorkflowDefinition, error) {
	// Get existing definition
	definition, err := we.GetDefinition(id)
	if err != nil {
		return nil, err
	}

	// Update fields if provided
	if req.Name != nil {
		definition.Name = *req.Name
	}
	if req.Description != nil {
		definition.Description = *req.Description
	}
	if req.Category != nil {
		definition.Category = *req.Category
	}
	if req.Steps != nil {
		definition.Steps = req.Steps
	}
	if req.IsActive != nil {
		definition.IsActive = *req.IsActive
	}
	if req.DefaultSLAHours != nil {
		definition.DefaultSLAHours = *req.DefaultSLAHours
	}
	if req.Metadata != nil {
		definition.Metadata = req.Metadata
	}
	if req.Permissions != nil {
		definition.Permissions = req.Permissions
	}

	definition.UpdatedAt = time.Now()

	return definition, we.SaveDefinition(definition)
}

// DeleteDefinition deletes a workflow definition
func (we *WorkflowEngine) DeleteDefinition(id uuid.UUID) error {
	// Check if there are active instances
	var count int
	err := we.db.QueryRow(`
		SELECT COUNT(*) FROM workflow_instances 
		WHERE definition_id = $1 AND status IN ('PENDING', 'ACTIVE')`, id).Scan(&count)
	if err != nil {
		return err
	}

	if count > 0 {
		return fmt.Errorf("cannot delete workflow definition with active instances")
	}

	_, err = we.db.Exec("DELETE FROM workflow_definitions WHERE id = $1", id)
	return err
}

// Workflow Instance Query Methods

// ListInstances lists workflow instances with filtering
func (we *WorkflowEngine) ListInstances(filters map[string]interface{}, limit, offset int) ([]WorkflowInstance, int, error) {
	whereClause := "WHERE 1=1"
	args := []interface{}{limit, offset}
	argIndex := 3

	// Build dynamic WHERE clause
	if status, ok := filters["status"]; ok {
		whereClause += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, status)
		argIndex++
	}
	
	if entityType, ok := filters["entity_type"]; ok {
		whereClause += fmt.Sprintf(" AND entity_type = $%d", argIndex)
		args = append(args, entityType)
		argIndex++
	}

	// Get total count
	countQuery := "SELECT COUNT(*) FROM workflow_instances " + whereClause
	var total int
	// For count query, we need to rebuild args without limit/offset and adjust parameter numbers
	countArgs := []interface{}{}
	countWhereClause := "WHERE 1=1"
	countArgIndex := 1
	
	if status, ok := filters["status"]; ok {
		countWhereClause += fmt.Sprintf(" AND status = $%d", countArgIndex)
		countArgs = append(countArgs, status)
		countArgIndex++
	}
	
	if entityType, ok := filters["entity_type"]; ok {
		countWhereClause += fmt.Sprintf(" AND entity_type = $%d", countArgIndex)
		countArgs = append(countArgs, entityType)
		countArgIndex++
	}
	
	countQuery = "SELECT COUNT(*) FROM workflow_instances " + countWhereClause
	err := we.db.QueryRow(countQuery, countArgs...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get instances
	query := `
		SELECT id, definition_id, entity_id, entity_type, current_step, status,
		       context, step_states, started_at, completed_at, sla_breached, sla_breached_at,
		       created_by, created_at, updated_at
		FROM workflow_instances ` + whereClause + `
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2`

	rows, err := we.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var instances []WorkflowInstance
	for rows.Next() {
		var instance WorkflowInstance
		var contextJSON, stepStatesJSON []byte

		err := rows.Scan(&instance.ID, &instance.DefinitionID, &instance.EntityID,
			&instance.EntityType, &instance.CurrentStep, &instance.Status,
			&contextJSON, &stepStatesJSON, &instance.StartedAt, &instance.CompletedAt,
			&instance.SLABreached, &instance.SLABreachedAt, &instance.CreatedBy,
			&instance.CreatedAt, &instance.UpdatedAt)
		if err != nil {
			continue
		}

		json.Unmarshal(contextJSON, &instance.Context)
		json.Unmarshal(stepStatesJSON, &instance.StepStates)

		instances = append(instances, instance)
	}

	return instances, total, nil
}

// GetInstanceHistory retrieves workflow history for an instance
func (we *WorkflowEngine) GetInstanceHistory(instanceID uuid.UUID) ([]WorkflowHistory, error) {
	query := `
		SELECT id, instance_id, step_id, action, user_id, user_name, comments,
		       from_status, to_status, metadata, created_at
		FROM workflow_history
		WHERE instance_id = $1
		ORDER BY created_at DESC`

	rows, err := we.db.Query(query, instanceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []WorkflowHistory
	for rows.Next() {
		var entry WorkflowHistory
		var metadataJSON []byte

		err := rows.Scan(&entry.ID, &entry.InstanceID, &entry.StepID, &entry.Action,
			&entry.UserID, &entry.UserName, &entry.Comments, &entry.FromStatus,
			&entry.ToStatus, &metadataJSON, &entry.CreatedAt)
		if err != nil {
			continue
		}

		json.Unmarshal(metadataJSON, &entry.Metadata)
		history = append(history, entry)
	}

	return history, nil
}

// CancelWorkflow cancels a workflow instance
func (we *WorkflowEngine) CancelWorkflow(instanceID, userID uuid.UUID, reason string) error {
	instance, err := we.GetInstance(instanceID)
	if err != nil {
		return err
	}

	if instance.Status == StatusCompleted || instance.Status == StatusCanceled {
		return fmt.Errorf("workflow is already %s", instance.Status)
	}

	instance.Status = StatusCanceled
	now := time.Now()
	instance.CompletedAt = &now
	instance.UpdatedAt = now

	err = we.saveInstance(instance)
	if err != nil {
		return err
	}

	// Record history
	metadata := map[string]interface{}{
		"reason": reason,
	}
	we.recordHistory(instanceID, instance.CurrentStep, "CANCEL", &userID, "", reason, 
		string(StatusActive), string(StatusCanceled), metadata)

	return nil
}

// GetMetrics returns workflow analytics
func (we *WorkflowEngine) GetMetrics() (map[string]interface{}, error) {
	metrics := make(map[string]interface{})

	// Total workflows
	var total int
	we.db.QueryRow("SELECT COUNT(*) FROM workflow_instances").Scan(&total)
	metrics["total_workflows"] = total

	// Status breakdown
	statusQuery := `
		SELECT status, COUNT(*) 
		FROM workflow_instances 
		GROUP BY status`
	rows, err := we.db.Query(statusQuery)
	if err == nil {
		statusBreakdown := make(map[string]int)
		for rows.Next() {
			var status string
			var count int
			rows.Scan(&status, &count)
			statusBreakdown[status] = count
		}
		rows.Close()
		metrics["status_breakdown"] = statusBreakdown
	}

	// SLA metrics
	var slaBreached int
	we.db.QueryRow("SELECT COUNT(*) FROM workflow_instances WHERE sla_breached = true").Scan(&slaBreached)
	metrics["sla_breached"] = slaBreached

	// Average processing time
	var avgTime sql.NullFloat64
	we.db.QueryRow(`
		SELECT AVG(EXTRACT(EPOCH FROM (completed_at - started_at))/3600) 
		FROM workflow_instances 
		WHERE completed_at IS NOT NULL`).Scan(&avgTime)
	if avgTime.Valid {
		metrics["avg_processing_time_hours"] = avgTime.Float64
	}

	return metrics, nil
}

// GetPendingApprovals returns pending approvals for a user
func (we *WorkflowEngine) GetPendingApprovals(userID uuid.UUID, limit, offset int) ([]map[string]interface{}, int, error) {
	// This is a complex query that would need to check workflow step assignments
	// For now, return empty result
	var approvals []map[string]interface{}
	total := 0

	return approvals, total, nil
}