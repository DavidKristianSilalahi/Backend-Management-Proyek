package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"rfc-uat-management/internal/config"

	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

// DB holds the database connection
type DB struct {
	*sql.DB
}

// NewConnection creates a new database connection
func NewConnection(cfg *config.Config) (*DB, error) {
	db, err := sql.Open("postgres", cfg.DatabaseURL())
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Test the connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("Successfully connected to PostgreSQL database")
	return &DB{db}, nil
}

// Close closes the database connection
func (db *DB) Close() error {
	return db.DB.Close()
}

// Health checks the database connection health
func (db *DB) Health() error {
	return db.Ping()
}

// RunMigrations executes the DDL script to create tables
func (db *DB) RunMigrations() error {
	log.Println("Running database migrations...")

	// Read the DDL file
	ddlScript := `
-- Enable necessary extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ============================================================================
-- 1. USER MANAGEMENT & ORGANIZATIONAL STRUCTURE
-- ============================================================================

-- Departments/Units in organization
CREATE TABLE IF NOT EXISTS departments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    code VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    parent_id UUID REFERENCES departments(id),
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- System roles for RBAC
CREATE TABLE IF NOT EXISTS roles (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    code VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    permissions JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Users in the system
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    username VARCHAR(100) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255),
    full_name VARCHAR(255) NOT NULL,
    phone VARCHAR(20),
    department_id UUID REFERENCES departments(id),
    employee_id VARCHAR(50),
    is_active BOOLEAN DEFAULT TRUE,
    last_login TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- User role assignments (many-to-many)
CREATE TABLE IF NOT EXISTS user_roles (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    assigned_by UUID REFERENCES users(id),
    assigned_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    is_active BOOLEAN DEFAULT TRUE,
    UNIQUE(user_id, role_id)
);

-- Applications/Systems being managed
CREATE TABLE IF NOT EXISTS applications (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    code VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    version VARCHAR(50),
    tech_stack VARCHAR(255),
    owner_department_id UUID REFERENCES departments(id),
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- System modules within applications
CREATE TABLE IF NOT EXISTS system_modules (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    application_id UUID NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
    code VARCHAR(50) NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(application_id, code)
);

-- ============================================================================
-- 2. RFC STATUS REFERENCE - Updated Status Flow
-- ============================================================================

-- RFC Status definitions
CREATE TABLE IF NOT EXISTS rfc_status (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    code VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    sequence_order INTEGER NOT NULL,
    is_initial BOOLEAN DEFAULT FALSE,
    is_final BOOLEAN DEFAULT FALSE,
    is_failure_state BOOLEAN DEFAULT FALSE,
    required_role_codes TEXT[],
    sla_hours INTEGER,
    color_code VARCHAR(7),
    icon VARCHAR(50),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Valid status transitions
CREATE TABLE IF NOT EXISTS rfc_status_transitions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    from_status_id UUID REFERENCES rfc_status(id),
    to_status_id UUID NOT NULL REFERENCES rfc_status(id),
    required_role_codes TEXT[],
    condition_rules JSONB DEFAULT '{}',
    auto_transition BOOLEAN DEFAULT FALSE,
    notification_template VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(from_status_id, to_status_id)
);

-- Change type configurations
CREATE TABLE IF NOT EXISTS change_types (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    code VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    default_sla_hours INTEGER DEFAULT 168,
    requires_approval BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Priority levels
CREATE TABLE IF NOT EXISTS priority_levels (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    code VARCHAR(20) UNIQUE NOT NULL,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    sla_multiplier DECIMAL(3,2) DEFAULT 1.0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- ============================================================================
-- 3. RFC MANAGEMENT
-- ============================================================================

-- Main RFC requests table
CREATE TABLE IF NOT EXISTS rfc_requests (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    rfc_number VARCHAR(50) UNIQUE,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    requestor_id UUID NOT NULL REFERENCES users(id),
    department_id UUID NOT NULL REFERENCES departments(id),
    application_id UUID NOT NULL REFERENCES applications(id),
    change_type_id UUID REFERENCES change_types(id),
    priority_id UUID REFERENCES priority_levels(id),
    business_reason TEXT NOT NULL,
    impact_if_not_done TEXT NOT NULL,
    impact_level VARCHAR(20) CHECK (impact_level IN ('HIGH', 'MEDIUM', 'LOW')) DEFAULT 'MEDIUM',
    affected_modules TEXT[],
    dependencies JSONB DEFAULT '{}',
    risk_assessment JSONB DEFAULT '{}',
    testing_strategy JSONB DEFAULT '{}',
    implementation_tasks JSONB DEFAULT '{}',
    estimated_start_date DATE,
    estimated_end_date DATE,
    estimated_hours INTEGER,
    rollback_plan TEXT,
    recovery_time_hours INTEGER,
    required_developers JSONB DEFAULT '{}',
    required_qa JSONB DEFAULT '{}',
    required_devops BOOLEAN DEFAULT FALSE,
    current_status_id UUID NOT NULL REFERENCES rfc_status(id),
    assigned_to_user_id UUID REFERENCES users(id),
    submitted_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    approved_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- RFC Status History
CREATE TABLE IF NOT EXISTS rfc_status_history (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    rfc_id UUID NOT NULL REFERENCES rfc_requests(id) ON DELETE CASCADE,
    from_status_id UUID REFERENCES rfc_status(id),
    to_status_id UUID NOT NULL REFERENCES rfc_status(id),
    changed_by UUID NOT NULL REFERENCES users(id),
    change_reason VARCHAR(255),
    change_notes TEXT,
    duration_in_previous_status INTERVAL,
    sla_met BOOLEAN,
    auto_transition BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- RFC attachments
CREATE TABLE IF NOT EXISTS rfc_attachments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    rfc_id UUID NOT NULL REFERENCES rfc_requests(id) ON DELETE CASCADE,
    filename VARCHAR(255) NOT NULL,
    original_filename VARCHAR(255) NOT NULL,
    file_size BIGINT NOT NULL,
    file_type VARCHAR(100) NOT NULL,
    file_path VARCHAR(500) NOT NULL,
    uploaded_by UUID NOT NULL REFERENCES users(id),
    uploaded_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- RFC comments
CREATE TABLE IF NOT EXISTS rfc_comments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    rfc_id UUID NOT NULL REFERENCES rfc_requests(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id),
    comment_text TEXT NOT NULL,
    is_internal BOOLEAN DEFAULT FALSE,
    parent_comment_id UUID REFERENCES rfc_comments(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- ============================================================================
-- 4. DEVELOPMENT & UAT MANAGEMENT
-- ============================================================================

-- Development sprints
CREATE TABLE IF NOT EXISTS sprints (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    status VARCHAR(50) DEFAULT 'PLANNED',
    capacity_hours INTEGER,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Development tasks
CREATE TABLE IF NOT EXISTS development_tasks (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    rfc_id UUID NOT NULL REFERENCES rfc_requests(id),
    sprint_id UUID REFERENCES sprints(id),
    title VARCHAR(255) NOT NULL,
    description TEXT,
    task_type VARCHAR(50),
    assigned_to_id UUID REFERENCES users(id),
    assigned_by_id UUID REFERENCES users(id),
    assigned_at TIMESTAMP WITH TIME ZONE,
    status VARCHAR(50) DEFAULT 'TODO' CHECK (status IN ('TODO', 'IN_PROGRESS', 'REVIEW', 'DONE')),
    estimated_hours DECIMAL(5,2),
    actual_hours DECIMAL(5,2),
    progress_percentage INTEGER DEFAULT 0 CHECK (progress_percentage BETWEEN 0 AND 100),
    depends_on_task_ids UUID[],
    started_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- UAT sessions
CREATE TABLE IF NOT EXISTS uat_sessions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    rfc_id UUID NOT NULL REFERENCES rfc_requests(id),
    session_name VARCHAR(255) NOT NULL,
    description TEXT,
    scheduled_by_id UUID NOT NULL REFERENCES users(id),
    scheduled_date DATE NOT NULL,
    scheduled_time TIME,
    duration_hours DECIMAL(4,2),
    status VARCHAR(50) DEFAULT 'PLANNED' CHECK (status IN ('PLANNED', 'IN_PROGRESS', 'COMPLETED', 'CANCELLED')),
    overall_result VARCHAR(20) CHECK (overall_result IN ('PASS', 'FAIL', 'PARTIAL')),
    completion_percentage INTEGER DEFAULT 0 CHECK (completion_percentage BETWEEN 0 AND 100),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- UAT test cases
CREATE TABLE IF NOT EXISTS uat_test_cases (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    uat_session_id UUID NOT NULL REFERENCES uat_sessions(id) ON DELETE CASCADE,
    test_case_id VARCHAR(50) NOT NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    test_steps TEXT NOT NULL,
    expected_result TEXT NOT NULL,
    actual_result TEXT,
    status VARCHAR(20) DEFAULT 'NOT_EXECUTED' CHECK (status IN ('NOT_EXECUTED', 'PASS', 'FAIL', 'BLOCKED')),
    severity VARCHAR(20) DEFAULT 'MEDIUM' CHECK (severity IN ('CRITICAL', 'HIGH', 'MEDIUM', 'LOW')),
    executed_by_id UUID REFERENCES users(id),
    executed_at TIMESTAMP WITH TIME ZONE,
    defect_description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Notifications system
CREATE TABLE IF NOT EXISTS notifications (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    recipient_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    sender_id UUID REFERENCES users(id) ON DELETE SET NULL,
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    type VARCHAR(50) NOT NULL CHECK (type IN ('RFC_CREATED', 'RFC_UPDATED', 'RFC_APPROVED', 'RFC_REJECTED', 'TASK_ASSIGNED', 'TASK_COMPLETED', 'UAT_SCHEDULED', 'UAT_COMPLETED', 'SYSTEM_ALERT', 'GENERAL')),
    priority VARCHAR(20) DEFAULT 'NORMAL' CHECK (priority IN ('LOW', 'NORMAL', 'HIGH', 'URGENT')),
    entity_type VARCHAR(50),
    entity_id VARCHAR(100),
    data JSONB,
    is_read BOOLEAN DEFAULT FALSE,
    read_at TIMESTAMP WITH TIME ZONE,
    action_url TEXT,
    expires_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Notification preferences
CREATE TABLE IF NOT EXISTS notification_preferences (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    notification_type VARCHAR(50) NOT NULL,
    delivery_method VARCHAR(20) DEFAULT 'IN_APP' CHECK (delivery_method IN ('IN_APP', 'EMAIL', 'BOTH', 'NONE')),
    is_enabled BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(user_id, notification_type)
);

-- Activity log for audit trail and activity feed
CREATE TABLE IF NOT EXISTS activity_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    entity_type VARCHAR(50) NOT NULL,
    entity_id VARCHAR(100) NOT NULL,
    action VARCHAR(100) NOT NULL,
    description TEXT NOT NULL,
    old_values JSONB,
    new_values JSONB,
    metadata JSONB,
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_notifications_recipient ON notifications(recipient_id);
CREATE INDEX IF NOT EXISTS idx_notifications_type ON notifications(type);
CREATE INDEX IF NOT EXISTS idx_notifications_unread ON notifications(recipient_id, is_read) WHERE is_read = FALSE;
CREATE INDEX IF NOT EXISTS idx_notifications_created_at ON notifications(created_at DESC);

CREATE INDEX IF NOT EXISTS idx_notification_preferences_user ON notification_preferences(user_id);

CREATE INDEX IF NOT EXISTS idx_activity_logs_user ON activity_logs(user_id);
CREATE INDEX IF NOT EXISTS idx_activity_logs_entity ON activity_logs(entity_type, entity_id);
CREATE INDEX IF NOT EXISTS idx_activity_logs_created_at ON activity_logs(created_at DESC);
`

	// Execute the DDL script
	_, err := db.Exec(ddlScript)
	if err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	// Run additional migrations for schema updates
	err = db.runSchemaMigrations()
	if err != nil {
		return fmt.Errorf("failed to run schema migrations: %w", err)
	}

	log.Println("Database migrations completed successfully")
	return nil
}

// runSchemaMigrations handles incremental schema changes
func (db *DB) runSchemaMigrations() error {
	// Add description column to departments if it doesn't exist
	_, err := db.Exec(`
		ALTER TABLE departments 
		ADD COLUMN IF NOT EXISTS description TEXT;
	`)
	if err != nil {
		return fmt.Errorf("failed to add description column to departments: %w", err)
	}

	// Create workflow_definitions table if it doesn't exist
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS workflow_definitions (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			name VARCHAR(255) NOT NULL,
			description TEXT,
			category VARCHAR(100),
			version INTEGER DEFAULT 1,
			is_active BOOLEAN DEFAULT TRUE,
			default_sla_hours INTEGER,
			conditions JSONB,
			steps JSONB NOT NULL,
			sla JSONB,
			metadata JSONB,
			permissions JSONB,
			created_by UUID REFERENCES users(id),
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			UNIQUE(name, version)
		);
	`)
	if err != nil {
		return fmt.Errorf("failed to create workflow_definitions table: %w", err)
	}

	// Create approval_matrices table if it doesn't exist
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS approval_matrices (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			name VARCHAR(255) NOT NULL,
			description TEXT,
			priority INTEGER DEFAULT 100,
			conditions JSONB,
			approvers JSONB NOT NULL,
			is_active BOOLEAN DEFAULT TRUE,
			created_by UUID REFERENCES users(id),
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		);
	`)
	if err != nil {
		return fmt.Errorf("failed to create approval_matrices table: %w", err)
	}

	// Create workflow_instances table if it doesn't exist
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS workflow_instances (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			workflow_definition_id UUID NOT NULL REFERENCES workflow_definitions(id),
			entity_type VARCHAR(100) NOT NULL,
			entity_id UUID NOT NULL,
			current_step_id VARCHAR(100),
			status VARCHAR(50) DEFAULT 'ACTIVE',
			context JSONB,
			started_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			completed_at TIMESTAMP WITH TIME ZONE,
			created_by UUID REFERENCES users(id),
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		);
	`)
	if err != nil {
		return fmt.Errorf("failed to create workflow_instances table: %w", err)
	}

	// Create workflow_step_instances table if it doesn't exist
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS workflow_step_instances (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			workflow_instance_id UUID NOT NULL REFERENCES workflow_instances(id) ON DELETE CASCADE,
			step_id VARCHAR(100) NOT NULL,
			step_name VARCHAR(255) NOT NULL,
			status VARCHAR(50) DEFAULT 'PENDING',
			assigned_to UUID REFERENCES users(id),
			assigned_at TIMESTAMP WITH TIME ZONE,
			started_at TIMESTAMP WITH TIME ZONE,
			completed_at TIMESTAMP WITH TIME ZONE,
			result JSONB,
			comments TEXT,
			metadata JSONB,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		);
	`)
	if err != nil {
		return fmt.Errorf("failed to create workflow_step_instances table: %w", err)
	}

	// Create scheduled_reports table if it doesn't exist
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS scheduled_reports (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			name VARCHAR(255) NOT NULL,
			description TEXT,
			report_type VARCHAR(100) NOT NULL,
			schedule_config JSONB NOT NULL,
			parameters JSONB,
			output_format VARCHAR(50) DEFAULT 'PDF',
			recipients JSONB,
			is_active BOOLEAN DEFAULT TRUE,
			last_run TIMESTAMP WITH TIME ZONE,
			next_run TIMESTAMP WITH TIME ZONE,
			run_count INTEGER DEFAULT 0,
			created_by UUID REFERENCES users(id),
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		);
	`)
	if err != nil {
		return fmt.Errorf("failed to create scheduled_reports table: %w", err)
	}

	// Drop and recreate signable_documents table with correct schema
	_, err = db.Exec(`DROP TABLE IF EXISTS signable_documents CASCADE`)
	if err != nil {
		return fmt.Errorf("failed to drop signable_documents table: %w", err)
	}

	// Create signable_documents table with full schema
	_, err = db.Exec(`
		CREATE TABLE signable_documents (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			entity_id UUID NOT NULL,
			entity_type VARCHAR(100) NOT NULL,
			file_name VARCHAR(500) NOT NULL,
			file_size BIGINT NOT NULL CHECK (file_size > 0),
			mime_type VARCHAR(200) NOT NULL,
			document_type VARCHAR(50) NOT NULL DEFAULT 'OTHER',
			file_path TEXT NOT NULL,
			file_hash VARCHAR(128) NOT NULL,
			original_hash VARCHAR(128) NOT NULL,
			signature_status VARCHAR(50) NOT NULL DEFAULT 'DRAFT',
			required_signers JSONB DEFAULT '[]',
			completed_signers JSONB DEFAULT '[]',
			title VARCHAR(500),
			description TEXT,
			version INTEGER DEFAULT 1 CHECK (version > 0),
			metadata JSONB DEFAULT '{}',
			workflow_instance_id UUID REFERENCES workflow_instances(id),
			workflow_step_id VARCHAR(255),
			created_by UUID NOT NULL REFERENCES users(id),
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW(),
			finalized_at TIMESTAMP NULL,
			CONSTRAINT chk_document_type CHECK (document_type IN ('RFC', 'CONTRACT', 'AGREEMENT', 'CERTIFICATE', 'REPORT', 'MEMO', 'OTHER')),
			CONSTRAINT chk_signature_status CHECK (signature_status IN ('DRAFT', 'PENDING', 'PARTIAL', 'SIGNED', 'REJECTED', 'EXPIRED'))
		);
	`)
	if err != nil {
		return fmt.Errorf("failed to create signable_documents table: %w", err)
	}

	return nil
}

// SeedInitialData inserts initial required data
func (db *DB) SeedInitialData() error {
	log.Println("Seeding initial data...")

	seedScript := `
-- Insert departments
INSERT INTO departments (code, name) VALUES
('PSID', 'Pengelolaan Sistem Informasi dan Layanan Digitalisasi'),
('KEUANGAN', 'Bagian Keuangan'),
('KEPEGAWAIAN', 'Bagian Kepegawaian'),
('HUKUM', 'Bagian Hukum dan Peraturan'),
('PERENCANAAN', 'Bagian Perencanaan dan Evaluasi')
ON CONFLICT (code) DO NOTHING;

-- Insert roles
INSERT INTO roles (code, name, description, permissions) VALUES
('operator_unit_probis', 'Operator Unit Probis', 'Membuat dan mengelola RFC', '{"create_rfc": true, "edit_own_rfc": true, "view_rfc": true}'),
('koordinator_psid', 'Koordinator PSID', 'Meneruskan RFC ke tim yang tepat', '{"route_rfc": true, "assign_pic": true, "view_all_rfc": true}'),
('kapokja', 'Kapokja', 'Koordinasi dan resolusi konflik', '{"resolve_conflicts": true, "manage_assignments": true}'),
('pic', 'PIC (Person In Charge)', 'Analisis teknis dan manajemen proyek', '{"technical_analysis": true, "assign_tasks": true, "approve_implementation": true}'),
('pimpinan_unit_probis', 'Pimpinan Unit Probis', 'Menyetujui RFC', '{"approve_rfc": true, "tte_documents": true, "view_reports": true}'),
('developer', 'Developer', 'Implementasi perubahan', '{"update_task_status": true, "report_progress": true}'),
('qa', 'Quality Assurance', 'Testing dan validasi', '{"create_test_cases": true, "execute_testing": true, "report_defects": true}')
ON CONFLICT (code) DO NOTHING;

-- Insert RFC status
INSERT INTO rfc_status (code, name, description, sequence_order, is_initial, is_final, is_failure_state, required_role_codes, sla_hours, color_code, icon) VALUES
('draft', 'Draft', 'RFC sedang dibuat/diedit', 1, true, false, false, '{operator_unit_probis}', 24, '#6C757D', 'edit'),
('under_review', 'Under Review', 'RFC sedang direview oleh PIC dan tim teknis', 2, false, false, false, '{koordinator_psid,kapokja,pic}', 72, '#FFC107', 'search'),
('approved', 'Approved', 'RFC sudah disetujui dan siap untuk development', 3, false, false, false, '{pimpinan_unit_probis}', 48, '#28A745', 'check-circle'),
('on_progress', 'On Progress', 'Sedang dalam tahap development/implementasi', 4, false, false, false, '{pic,developer}', 168, '#007BFF', 'code'),
('ready_to_uat', 'Ready to UAT', 'Development selesai, siap untuk User Acceptance Testing', 5, false, false, false, '{pic,qa}', 24, '#17A2B8', 'test-tube'),
('perbaikan', 'Perbaikan', 'Memerlukan perbaikan berdasarkan hasil UAT', 6, false, false, true, '{pic,developer}', 120, '#FD7E14', 'wrench'),
('selesai', 'Selesai', 'RFC telah selesai dan berhasil diimplementasi', 7, false, true, false, '{}', 0, '#28A745', 'check-circle-fill')
ON CONFLICT (code) DO NOTHING;

-- Insert change types
INSERT INTO change_types (code, name, description, estimated_hours, approval_required) VALUES
('enhancement', 'Enhancement', 'Peningkatan fitur atau fungsionalitas', 168, true),
('bug_fix', 'Bug Fix', 'Perbaikan bug atau error', 72, false),
('new_feature', 'New Feature', 'Fitur baru', 336, true),
('config_change', 'Configuration Change', 'Perubahan konfigurasi sistem', 24, false),
('security_patch', 'Security Patch', 'Patch keamanan', 48, true)
ON CONFLICT (code) DO NOTHING;

-- Insert priority levels
INSERT INTO priority_levels (code, name, sla_days, color_code, sort_order) VALUES
('critical', 'Critical', 1, '#DC3545', 1),
('high', 'High', 3, '#FD7E14', 2),
('medium', 'Medium', 7, '#FFC107', 3),
('low', 'Low', 14, '#6C757D', 4)
ON CONFLICT (code) DO NOTHING;

-- Insert sample applications
INSERT INTO applications (code, name, description, technology_stack) VALUES
('simpeg', 'SIMPEG', 'Sistem Informasi Manajemen Pegawai', '{"framework": "PHP Laravel", "database": "MySQL"}'),
('e-office', 'E-Office', 'Sistem Elektronik Perkantoran', '{"framework": "Java Spring Boot", "database": "PostgreSQL"}'),
('siakad', 'SIAKAD', 'Sistem Informasi Akademik', '{"framework": "Node.js", "database": "MongoDB"}')
ON CONFLICT (code) DO NOTHING;
`

	_, err := db.Exec(seedScript)
	if err != nil {
		return fmt.Errorf("failed to seed initial data: %w", err)
	}

	// Create sample users with hashed passwords
	err = db.seedUsers()
	if err != nil {
		return fmt.Errorf("failed to seed users: %w", err)
	}

	log.Println("Initial data seeded successfully")
	return nil
}

// seedUsers creates sample users with hashed passwords
func (db *DB) seedUsers() error {
	// Hash the default password "password"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// Sample users to create/update
	users := []struct {
		username, email, fullName, phone, departmentCode, employeeID string
		roles                                                        []string
	}{
		{"admin", "admin@kemenpan.go.id", "Administrator", "081234567890", "PSID", "ADM001", []string{"koordinator_psid", "kapokja"}},
		{"budi.santoso", "budi.santoso@kemenpan.go.id", "Budi Santoso", "081234567891", "KEPEGAWAIAN", "EMP001", []string{"operator_unit_probis"}},
		{"siti.rahayu", "siti.rahayu@kemenpan.go.id", "Siti Rahayu", "081234567892", "PSID", "EMP002", []string{"koordinator_psid"}},
		{"ahmad.wijaya", "ahmad.wijaya@kemenpan.go.id", "Ahmad Wijaya", "081234567893", "PSID", "EMP003", []string{"pic", "developer"}},
		{"dewi.lestari", "dewi.lestari@kemenpan.go.id", "Dewi Lestari", "081234567894", "PSID", "EMP004", []string{"qa"}},
		{"wahyu.firdaus", "wahyu.firdaus@kemenpan.go.id", "Wahyu Firdaus", "081234567895", "PSID", "EMP005", []string{"pimpinan_unit_probis"}},
	}

	for _, user := range users {
		// Insert or update user with password
		var userID string
		err := db.QueryRow(`
			INSERT INTO users (username, email, full_name, phone, department_id, employee_id, password_hash, is_active, created_at, updated_at)
			VALUES ($1, $2, $3, $4, (SELECT id FROM departments WHERE code = $5), $6, $7, true, NOW(), NOW())
			ON CONFLICT (username) DO UPDATE SET
				password_hash = EXCLUDED.password_hash,
				email = EXCLUDED.email,
				full_name = EXCLUDED.full_name,
				phone = EXCLUDED.phone,
				updated_at = NOW()
			RETURNING id
		`, user.username, user.email, user.fullName, user.phone, user.departmentCode, user.employeeID, string(hashedPassword)).Scan(&userID)

		if err != nil {
			return fmt.Errorf("failed to create user %s: %w", user.username, err)
		}

		// Clear existing roles
		_, err = db.Exec("DELETE FROM user_roles WHERE user_id = $1", userID)
		if err != nil {
			return fmt.Errorf("failed to clear roles for user %s: %w", user.username, err)
		}

		// Assign roles to user
		for _, roleCode := range user.roles {
			_, err := db.Exec(`
				INSERT INTO user_roles (user_id, role_id)
				VALUES ($1, (SELECT id FROM roles WHERE code = $2))
				ON CONFLICT (user_id, role_id) DO NOTHING
			`, userID, roleCode)

			if err != nil {
				return fmt.Errorf("failed to assign role %s to user %s: %w", roleCode, user.username, err)
			}
		}

		log.Printf("Updated user: %s with roles: %v", user.username, user.roles)
	}

	return nil
}
