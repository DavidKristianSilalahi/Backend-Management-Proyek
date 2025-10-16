package websocket

import (
	"log"
	"time"

	"rfc-uat-management/internal/database"
)

// DashboardStats represents real-time dashboard statistics
type DashboardStats struct {
	RFCStats      []StatusCount      `json:"rfc_stats"`
	TaskStats     []TaskStatusCount  `json:"task_stats"`
	UATStats      []UATStatusCount   `json:"uat_stats"`
	OverallStats  OverallStats       `json:"overall_stats"`
	RecentActivity []ActivityItem    `json:"recent_activity"`
	Timestamp     time.Time          `json:"timestamp"`
}

// StatusCount represents count by status
type StatusCount struct {
	StatusName string `json:"status_name"`
	ColorCode  string `json:"color_code"`
	Count      int    `json:"count"`
}

// TaskStatusCount represents task status counts
type TaskStatusCount struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
}

// UATStatusCount represents UAT status counts
type UATStatusCount struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
}

// OverallStats represents overall system statistics
type OverallStats struct {
	TotalRFCs        int `json:"total_rfcs"`
	TotalTasks       int `json:"total_tasks"`
	TotalUATSessions int `json:"total_uat_sessions"`
	ActiveUsers      int `json:"active_users"`
}

// ActivityItem represents a recent activity item
type ActivityItem struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"`
	Description string    `json:"description"`
	UserName    string    `json:"user_name"`
	Timestamp   time.Time `json:"timestamp"`
	EntityID    string    `json:"entity_id"`
	EntityType  string    `json:"entity_type"`
}

// DashboardBroadcaster manages real-time dashboard statistics broadcasting
type DashboardBroadcaster struct {
	db        *database.DB
	wsHandler *WebSocketHandler
	ticker    *time.Ticker
	stopChan  chan bool
}

// NewDashboardBroadcaster creates a new dashboard broadcaster
func NewDashboardBroadcaster(db *database.DB, wsHandler *WebSocketHandler) *DashboardBroadcaster {
	return &DashboardBroadcaster{
		db:        db,
		wsHandler: wsHandler,
		stopChan:  make(chan bool),
	}
}

// Start begins broadcasting dashboard statistics
func (db *DashboardBroadcaster) Start(interval time.Duration) {
	db.ticker = time.NewTicker(interval)
	
	go func() {
		// Send initial stats immediately
		db.broadcastStats()
		
		for {
			select {
			case <-db.ticker.C:
				db.broadcastStats()
			case <-db.stopChan:
				return
			}
		}
	}()
	
	log.Printf("Dashboard broadcaster started with interval: %v", interval)
}

// Stop stops the dashboard broadcaster
func (db *DashboardBroadcaster) Stop() {
	if db.ticker != nil {
		db.ticker.Stop()
	}
	close(db.stopChan)
	log.Println("Dashboard broadcaster stopped")
}

// BroadcastNow immediately broadcasts current dashboard statistics
func (db *DashboardBroadcaster) BroadcastNow() {
	db.broadcastStats()
}

// broadcastStats fetches and broadcasts current dashboard statistics
func (db *DashboardBroadcaster) broadcastStats() {
	stats, err := db.fetchDashboardStats()
	if err != nil {
		log.Printf("Error fetching dashboard stats: %v", err)
		return
	}

	db.wsHandler.BroadcastDashboardUpdate(stats)
}

// fetchDashboardStats fetches current dashboard statistics from database
func (db *DashboardBroadcaster) fetchDashboardStats() (*DashboardStats, error) {
	stats := &DashboardStats{
		Timestamp: time.Now(),
	}

	// Fetch RFC stats
	rfcStats, err := db.fetchRFCStats()
	if err != nil {
		return nil, err
	}
	stats.RFCStats = rfcStats

	// Fetch Task stats
	taskStats, err := db.fetchTaskStats()
	if err != nil {
		return nil, err
	}
	stats.TaskStats = taskStats

	// Fetch UAT stats
	uatStats, err := db.fetchUATStats()
	if err != nil {
		return nil, err
	}
	stats.UATStats = uatStats

	// Fetch overall stats
	overallStats, err := db.fetchOverallStats()
	if err != nil {
		return nil, err
	}
	stats.OverallStats = *overallStats

	// Fetch recent activity
	activity, err := db.fetchRecentActivity()
	if err != nil {
		return nil, err
	}
	stats.RecentActivity = activity

	return stats, nil
}

// fetchRFCStats fetches RFC statistics by status
func (db *DashboardBroadcaster) fetchRFCStats() ([]StatusCount, error) {
	query := `
		SELECT 
			rs.name as status_name,
			rs.color_code,
			COUNT(r.id) as count
		FROM rfc_status_lookup rs
		LEFT JOIN rfc_requests r ON rs.id = r.current_status_id
		GROUP BY rs.id, rs.name, rs.color_code, rs.sequence_order
		ORDER BY rs.sequence_order
	`

	rows, err := db.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []StatusCount
	for rows.Next() {
		var stat StatusCount
		if err := rows.Scan(&stat.StatusName, &stat.ColorCode, &stat.Count); err != nil {
			return nil, err
		}
		stats = append(stats, stat)
	}

	return stats, nil
}

// fetchTaskStats fetches task statistics by status
func (db *DashboardBroadcaster) fetchTaskStats() ([]TaskStatusCount, error) {
	query := `
		SELECT status, COUNT(*) as count
		FROM development_tasks
		GROUP BY status
		ORDER BY 
			CASE status
				WHEN 'TODO' THEN 1
				WHEN 'IN_PROGRESS' THEN 2
				WHEN 'REVIEW' THEN 3
				WHEN 'DONE' THEN 4
			END
	`

	rows, err := db.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []TaskStatusCount
	for rows.Next() {
		var stat TaskStatusCount
		if err := rows.Scan(&stat.Status, &stat.Count); err != nil {
			return nil, err
		}
		stats = append(stats, stat)
	}

	return stats, nil
}

// fetchUATStats fetches UAT statistics by status
func (db *DashboardBroadcaster) fetchUATStats() ([]UATStatusCount, error) {
	query := `
		SELECT status, COUNT(*) as count
		FROM uat_sessions
		GROUP BY status
		ORDER BY 
			CASE status
				WHEN 'PLANNED' THEN 1
				WHEN 'IN_PROGRESS' THEN 2
				WHEN 'COMPLETED' THEN 3
				WHEN 'CANCELLED' THEN 4
			END
	`

	rows, err := db.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []UATStatusCount
	for rows.Next() {
		var stat UATStatusCount
		if err := rows.Scan(&stat.Status, &stat.Count); err != nil {
			return nil, err
		}
		stats = append(stats, stat)
	}

	return stats, nil
}

// fetchOverallStats fetches overall system statistics
func (db *DashboardBroadcaster) fetchOverallStats() (*OverallStats, error) {
	stats := &OverallStats{}

	// Total RFCs
	err := db.db.QueryRow("SELECT COUNT(*) FROM rfc_requests").Scan(&stats.TotalRFCs)
	if err != nil {
		return nil, err
	}

	// Total Tasks
	err = db.db.QueryRow("SELECT COUNT(*) FROM development_tasks").Scan(&stats.TotalTasks)
	if err != nil {
		return nil, err
	}

	// Total UAT Sessions
	err = db.db.QueryRow("SELECT COUNT(*) FROM uat_sessions").Scan(&stats.TotalUATSessions)
	if err != nil {
		return nil, err
	}

	// Active users (from WebSocket connections)
	if db.wsHandler != nil && db.wsHandler.hub != nil {
		stats.ActiveUsers = db.wsHandler.hub.GetClientCount()
	}

	return stats, nil
}

// fetchRecentActivity fetches recent system activity
func (db *DashboardBroadcaster) fetchRecentActivity() ([]ActivityItem, error) {
	query := `
		SELECT 
			'rfc' as type,
			r.id::text,
			'RFC ' || r.rfc_number || ' - ' || rs.name as description,
			COALESCE(u.username, 'Unknown') as user_name,
			r.updated_at,
			r.id::text as entity_id,
			'rfc' as entity_type
		FROM rfc_requests r
		JOIN rfc_status_lookup rs ON r.current_status_id = rs.id
		JOIN users u ON r.requestor_id = u.id
		WHERE r.updated_at > NOW() - INTERVAL '24 hours'
		
		UNION ALL
		
		SELECT 
			'task' as type,
			t.id::text,
			'Task: ' || t.title as description,
			COALESCE(u.username, 'Unassigned') as user_name,
			t.updated_at,
			t.id::text as entity_id,
			'task' as entity_type
		FROM development_tasks t
		LEFT JOIN users u ON t.assigned_to_id = u.id
		WHERE t.updated_at > NOW() - INTERVAL '24 hours'
		
		UNION ALL
		
		SELECT 
			'uat' as type,
			us.id::text,
			'UAT Session: ' || us.session_name as description,
			COALESCE(u.username, 'Unassigned') as user_name,
			us.updated_at,
			us.id::text as entity_id,
			'uat' as entity_type
		FROM uat_sessions us
		LEFT JOIN users u ON us.scheduled_by_id = u.id
		WHERE us.updated_at > NOW() - INTERVAL '24 hours'
		
		ORDER BY updated_at DESC
		LIMIT 10
	`

	rows, err := db.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var activities []ActivityItem
	for rows.Next() {
		var activity ActivityItem
		var updatedAt time.Time
		
		if err := rows.Scan(
			&activity.Type,
			&activity.ID,
			&activity.Description,
			&activity.UserName,
			&updatedAt,
			&activity.EntityID,
			&activity.EntityType,
		); err != nil {
			return nil, err
		}
		
		activity.Timestamp = updatedAt
		activities = append(activities, activity)
	}

	return activities, nil
}