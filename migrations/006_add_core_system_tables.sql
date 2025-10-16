-- Core System Tables Migration
-- Migration: 006_add_core_system_tables.sql
-- Description: Create core tables for RFCs, tasks, UAT sessions, and users that are referenced by dashboard and other handlers

-- Users table (if not exists)
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username VARCHAR(100) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(50) DEFAULT 'user',
    department VARCHAR(100),
    position VARCHAR(100),
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    last_login_at TIMESTAMP NULL
);

-- RFC Status lookup table (create first for foreign key reference)
CREATE TABLE IF NOT EXISTS rfc_status_lookup (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(50) UNIQUE NOT NULL,
    display_name VARCHAR(100) NOT NULL,
    color_code VARCHAR(20) DEFAULT '#6B7280',
    sequence_order INTEGER NOT NULL DEFAULT 0,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Insert standard RFC status values
INSERT INTO rfc_status_lookup (id, name, display_name, color_code, sequence_order) VALUES
('s123e456-e89b-12d3-a456-426614174000', 'DRAFT', 'Draft', '#9CA3AF', 1),
('s123e456-e89b-12d3-a456-426614174001', 'SUBMITTED', 'Submitted', '#3B82F6', 2),
('s123e456-e89b-12d3-a456-426614174002', 'UNDER_REVIEW', 'Under Review', '#F59E0B', 3),
('s123e456-e89b-12d3-a456-426614174003', 'APPROVED', 'Approved', '#10B981', 4),
('s123e456-e89b-12d3-a456-426614174004', 'REJECTED', 'Rejected', '#EF4444', 5),
('s123e456-e89b-12d3-a456-426614174005', 'IMPLEMENTED', 'Implemented', '#8B5CF6', 6),
('s123e456-e89b-12d3-a456-426614174006', 'CANCELLED', 'Cancelled', '#6B7280', 7)
ON CONFLICT (name) DO NOTHING;

-- RFC Requests table
CREATE TABLE IF NOT EXISTS rfc_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rfc_number VARCHAR(50) UNIQUE NOT NULL,
    title VARCHAR(500) NOT NULL,
    description TEXT,
    requester_id UUID NOT NULL REFERENCES users(id),
    priority VARCHAR(20) DEFAULT 'MEDIUM',
    status VARCHAR(50) DEFAULT 'DRAFT',
    current_status_id UUID REFERENCES rfc_status_lookup(id),
    category VARCHAR(100),
    business_justification TEXT,
    technical_impact TEXT,
    risk_assessment TEXT,
    rollback_plan TEXT,
    implementation_date TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    approved_at TIMESTAMP NULL,
    approved_by UUID REFERENCES users(id),
    
    CONSTRAINT chk_rfc_priority CHECK (priority IN ('LOW', 'MEDIUM', 'HIGH', 'CRITICAL')),
    CONSTRAINT chk_rfc_status CHECK (status IN ('DRAFT', 'SUBMITTED', 'UNDER_REVIEW', 'APPROVED', 'REJECTED', 'IMPLEMENTED', 'CANCELLED'))
);

-- RFC Status table for status tracking
CREATE TABLE IF NOT EXISTS rfc_status (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rfc_id UUID NOT NULL REFERENCES rfc_requests(id) ON DELETE CASCADE,
    status VARCHAR(50) NOT NULL,
    previous_status VARCHAR(50),
    changed_by UUID NOT NULL REFERENCES users(id),
    comments TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    
    CONSTRAINT chk_status_values CHECK (status IN ('DRAFT', 'SUBMITTED', 'UNDER_REVIEW', 'APPROVED', 'REJECTED', 'IMPLEMENTED', 'CANCELLED'))
);

-- Development Tasks table
CREATE TABLE IF NOT EXISTS development_tasks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rfc_id UUID REFERENCES rfc_requests(id) ON DELETE CASCADE,
    title VARCHAR(500) NOT NULL,
    description TEXT,
    assigned_to_id UUID REFERENCES users(id),
    created_by_id UUID NOT NULL REFERENCES users(id),
    priority VARCHAR(20) DEFAULT 'MEDIUM',
    status VARCHAR(50) DEFAULT 'TODO',
    category VARCHAR(100),
    estimated_hours DECIMAL(10,2),
    actual_hours DECIMAL(10,2),
    progress_percentage INTEGER DEFAULT 0 CHECK (progress_percentage >= 0 AND progress_percentage <= 100),
    start_date TIMESTAMP NULL,
    due_date TIMESTAMP NULL,
    completed_date TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    
    CONSTRAINT chk_task_priority CHECK (priority IN ('LOW', 'MEDIUM', 'HIGH', 'CRITICAL')),
    CONSTRAINT chk_task_status CHECK (status IN ('TODO', 'IN_PROGRESS', 'REVIEW', 'TESTING', 'DONE', 'CANCELLED'))
);

-- UAT Sessions table
CREATE TABLE IF NOT EXISTS uat_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rfc_id UUID REFERENCES rfc_requests(id) ON DELETE CASCADE,
    session_name VARCHAR(255) NOT NULL,
    description TEXT,
    tester_id UUID REFERENCES users(id),
    status VARCHAR(50) DEFAULT 'PLANNED',
    environment VARCHAR(100),
    test_data TEXT,
    start_date TIMESTAMP NULL,
    end_date TIMESTAMP NULL,
    created_by_id UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    
    CONSTRAINT chk_uat_status CHECK (status IN ('PLANNED', 'IN_PROGRESS', 'COMPLETED', 'FAILED', 'CANCELLED'))
);

-- UAT Test Cases table
CREATE TABLE IF NOT EXISTS uat_test_cases (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    uat_session_id UUID NOT NULL REFERENCES uat_sessions(id) ON DELETE CASCADE,
    test_case_name VARCHAR(255) NOT NULL,
    description TEXT,
    steps TEXT,
    expected_result TEXT,
    actual_result TEXT,
    status VARCHAR(50) DEFAULT 'NOT_TESTED',
    priority VARCHAR(20) DEFAULT 'MEDIUM',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    
    CONSTRAINT chk_testcase_priority CHECK (priority IN ('LOW', 'MEDIUM', 'HIGH', 'CRITICAL')),
    CONSTRAINT chk_testcase_status CHECK (status IN ('NOT_TESTED', 'PASSED', 'FAILED', 'BLOCKED', 'SKIPPED'))
);

-- RFC Comments table
CREATE TABLE IF NOT EXISTS rfc_comments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rfc_id UUID NOT NULL REFERENCES rfc_requests(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id),
    comment TEXT NOT NULL,
    comment_type VARCHAR(50) DEFAULT 'GENERAL',
    is_internal BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    
    CONSTRAINT chk_comment_type CHECK (comment_type IN ('GENERAL', 'REVIEW', 'APPROVAL', 'REJECTION', 'CLARIFICATION'))
);

-- RFC Attachments table
CREATE TABLE IF NOT EXISTS rfc_attachments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rfc_id UUID NOT NULL REFERENCES rfc_requests(id) ON DELETE CASCADE,
    file_name VARCHAR(500) NOT NULL,
    file_path TEXT NOT NULL,
    file_size BIGINT,
    file_type VARCHAR(100),
    uploaded_by_id UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMP DEFAULT NOW(),
    
    CONSTRAINT chk_file_size CHECK (file_size > 0)
);

-- Departments table
CREATE TABLE IF NOT EXISTS departments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL UNIQUE,
    code VARCHAR(50) UNIQUE,
    description TEXT,
    manager_id UUID REFERENCES users(id),
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Applications table  
CREATE TABLE IF NOT EXISTS applications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL UNIQUE,
    code VARCHAR(50) UNIQUE,
    description TEXT,
    owner_id UUID REFERENCES users(id),
    department_id UUID REFERENCES departments(id),
    status VARCHAR(50) DEFAULT 'ACTIVE',
    version VARCHAR(50),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    
    CONSTRAINT chk_app_status CHECK (status IN ('ACTIVE', 'INACTIVE', 'MAINTENANCE', 'DEPRECATED'))
);

-- User Roles table
CREATE TABLE IF NOT EXISTS user_roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_name VARCHAR(100) NOT NULL,
    assigned_by UUID REFERENCES users(id),
    assigned_at TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP NULL,
    is_active BOOLEAN DEFAULT TRUE,
    
    UNIQUE(user_id, role_name)
);

-- Notifications table
CREATE TABLE IF NOT EXISTS notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    recipient_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(500) NOT NULL,
    message TEXT NOT NULL,
    type VARCHAR(100) NOT NULL,
    entity_type VARCHAR(100),
    entity_id UUID,
    metadata JSONB DEFAULT '{}',
    is_read BOOLEAN DEFAULT FALSE,
    read_at TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP NULL
);

-- Email Preferences table
CREATE TABLE IF NOT EXISTS email_preferences (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE UNIQUE,
    notification_types JSONB DEFAULT '{}',
    frequency VARCHAR(50) DEFAULT 'IMMEDIATE',
    format VARCHAR(20) DEFAULT 'HTML',
    is_enabled BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    
    CONSTRAINT chk_email_frequency CHECK (frequency IN ('IMMEDIATE', 'HOURLY', 'DAILY', 'WEEKLY')),
    CONSTRAINT chk_email_format CHECK (format IN ('HTML', 'TEXT'))
);

-- Indexes for Performance
CREATE INDEX IF NOT EXISTS idx_rfc_requests_status ON rfc_requests(status);
CREATE INDEX IF NOT EXISTS idx_rfc_requests_requester ON rfc_requests(requester_id);
CREATE INDEX IF NOT EXISTS idx_rfc_requests_created_at ON rfc_requests(created_at);
CREATE INDEX IF NOT EXISTS idx_rfc_status_rfc_id ON rfc_status(rfc_id);
CREATE INDEX IF NOT EXISTS idx_rfc_status_status ON rfc_status(status);

CREATE INDEX IF NOT EXISTS idx_development_tasks_assigned ON development_tasks(assigned_to_id);
CREATE INDEX IF NOT EXISTS idx_development_tasks_status ON development_tasks(status);
CREATE INDEX IF NOT EXISTS idx_development_tasks_rfc ON development_tasks(rfc_id);
CREATE INDEX IF NOT EXISTS idx_development_tasks_due_date ON development_tasks(due_date);

CREATE INDEX IF NOT EXISTS idx_uat_sessions_rfc ON uat_sessions(rfc_id);
CREATE INDEX IF NOT EXISTS idx_uat_sessions_status ON uat_sessions(status);
CREATE INDEX IF NOT EXISTS idx_uat_sessions_tester ON uat_sessions(tester_id);

CREATE INDEX IF NOT EXISTS idx_notifications_recipient ON notifications(recipient_id);
CREATE INDEX IF NOT EXISTS idx_notifications_unread ON notifications(recipient_id, is_read) WHERE is_read = FALSE;
CREATE INDEX IF NOT EXISTS idx_notifications_created_at ON notifications(created_at);

CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_active ON users(is_active);

-- Triggers for updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_users_updated_at BEFORE UPDATE ON users FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER trigger_rfc_requests_updated_at BEFORE UPDATE ON rfc_requests FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER trigger_development_tasks_updated_at BEFORE UPDATE ON development_tasks FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER trigger_uat_sessions_updated_at BEFORE UPDATE ON uat_sessions FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER trigger_uat_test_cases_updated_at BEFORE UPDATE ON uat_test_cases FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER trigger_rfc_comments_updated_at BEFORE UPDATE ON rfc_comments FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER trigger_departments_updated_at BEFORE UPDATE ON departments FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER trigger_applications_updated_at BEFORE UPDATE ON applications FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER trigger_email_preferences_updated_at BEFORE UPDATE ON email_preferences FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Sample Data for Testing

-- Insert sample users
INSERT INTO users (id, username, email, name, password_hash, role, department, position) VALUES
('123e4567-e89b-12d3-a456-426614174000', 'admin', 'admin@bkn.go.id', 'System Administrator', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'admin', 'IT', 'System Administrator'),
('123e4567-e89b-12d3-a456-426614174001', 'koordinator_psid', 'koordinator@bkn.go.id', 'Koordinator PSID', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'koordinator_psid', 'PSID', 'Koordinator'),
('123e4567-e89b-12d3-a456-426614174002', 'developer', 'developer@bkn.go.id', 'Developer', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'developer', 'IT', 'Software Developer'),
('123e4567-e89b-12d3-a456-426614174003', 'tester', 'tester@bkn.go.id', 'QA Tester', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'tester', 'QA', 'Quality Assurance')
ON CONFLICT (username) DO NOTHING;

-- Insert sample departments
INSERT INTO departments (id, name, code, description) VALUES
('d123e456-e89b-12d3-a456-426614174000', 'Information Technology', 'IT', 'IT Department'),
('d123e456-e89b-12d3-a456-426614174001', 'PSID', 'PSID', 'Pusat Sistem Informasi dan Data'),
('d123e456-e89b-12d3-a456-426614174002', 'Quality Assurance', 'QA', 'Quality Assurance Department')
ON CONFLICT (name) DO NOTHING;

-- Insert sample applications
INSERT INTO applications (id, name, code, description, department_id) VALUES
('a123e456-e89b-12d3-a456-426614174000', 'Management Proyek BKN', 'MP-BKN', 'Project Management System for BKN', 'd123e456-e89b-12d3-a456-426614174001'),
('a123e456-e89b-12d3-a456-426614174001', 'HR System', 'HRS', 'Human Resource Management System', 'd123e456-e89b-12d3-a456-426614174001')
ON CONFLICT (name) DO NOTHING;

-- Insert sample RFCs
INSERT INTO rfc_requests (id, rfc_number, title, description, requester_id, priority, status, current_status_id) VALUES
('r123e456-e89b-12d3-a456-426614174000', 'RFC-2024-001', 'Digital Signature Integration', 'Implement digital signature system for document approval', '123e4567-e89b-12d3-a456-426614174001', 'HIGH', 'APPROVED', 's123e456-e89b-12d3-a456-426614174003'),
('r123e456-e89b-12d3-a456-426614174001', 'RFC-2024-002', 'Workflow Automation', 'Automate approval workflow for RFC requests', '123e4567-e89b-12d3-a456-426614174001', 'MEDIUM', 'UNDER_REVIEW', 's123e456-e89b-12d3-a456-426614174002'),
('r123e456-e89b-12d3-a456-426614174002', 'RFC-2024-003', 'Reporting Dashboard', 'Create automated reporting dashboard', '123e4567-e89b-12d3-a456-426614174002', 'MEDIUM', 'SUBMITTED', 's123e456-e89b-12d3-a456-426614174001')
ON CONFLICT (rfc_number) DO NOTHING;

-- Insert sample RFC status
INSERT INTO rfc_status (rfc_id, status, changed_by, comments) VALUES
('r123e456-e89b-12d3-a456-426614174000', 'APPROVED', '123e4567-e89b-12d3-a456-426614174000', 'Approved for implementation'),
('r123e456-e89b-12d3-a456-426614174001', 'UNDER_REVIEW', '123e4567-e89b-12d3-a456-426614174000', 'Under technical review'),
('r123e456-e89b-12d3-a456-426614174002', 'SUBMITTED', '123e4567-e89b-12d3-a456-426614174002', 'Initial submission')
ON CONFLICT DO NOTHING;

-- Insert sample development tasks
INSERT INTO development_tasks (id, rfc_id, title, description, assigned_to_id, created_by_id, priority, status, progress_percentage) VALUES
('t123e456-e89b-12d3-a456-426614174000', 'r123e456-e89b-12d3-a456-426614174000', 'API Development for Digital Signature', 'Develop REST API for digital signature functionality', '123e4567-e89b-12d3-a456-426614174002', '123e4567-e89b-12d3-a456-426614174001', 'HIGH', 'IN_PROGRESS', 75),
('t123e456-e89b-12d3-a456-426614174001', 'r123e456-e89b-12d3-a456-426614174000', 'Database Schema Design', 'Design database schema for signature system', '123e4567-e89b-12d3-a456-426614174002', '123e4567-e89b-12d3-a456-426614174001', 'HIGH', 'DONE', 100),
('t123e456-e89b-12d3-a456-426614174002', 'r123e456-e89b-12d3-a456-426614174001', 'Workflow Engine Implementation', 'Implement workflow automation engine', '123e4567-e89b-12d3-a456-426614174002', '123e4567-e89b-12d3-a456-426614174001', 'MEDIUM', 'TODO', 0)
ON CONFLICT DO NOTHING;

-- Insert sample UAT sessions
INSERT INTO uat_sessions (id, rfc_id, session_name, description, tester_id, status, created_by_id) VALUES
('u123e456-e89b-12d3-a456-426614174000', 'r123e456-e89b-12d3-a456-426614174000', 'Digital Signature UAT', 'User acceptance testing for digital signature feature', '123e4567-e89b-12d3-a456-426614174003', 'PLANNED', '123e4567-e89b-12d3-a456-426614174001'),
('u123e456-e89b-12d3-a456-426614174001', 'r123e456-e89b-12d3-a456-426614174001', 'Workflow Automation UAT', 'User acceptance testing for workflow automation', '123e4567-e89b-12d3-a456-426614174003', 'PLANNED', '123e4567-e89b-12d3-a456-426614174001')
ON CONFLICT DO NOTHING;

-- Insert sample notifications
INSERT INTO notifications (recipient_id, title, message, type, entity_type, entity_id) VALUES
('123e4567-e89b-12d3-a456-426614174001', 'New RFC Submitted', 'RFC-2024-003 has been submitted for review', 'RFC_SUBMITTED', 'RFC', 'r123e456-e89b-12d3-a456-426614174002'),
('123e4567-e89b-12d3-a456-426614174002', 'Task Assigned', 'New development task has been assigned to you', 'TASK_ASSIGNED', 'TASK', 't123e456-e89b-12d3-a456-426614174002'),
('123e4567-e89b-12d3-a456-426614174003', 'UAT Session Planned', 'UAT session for digital signature is ready', 'UAT_PLANNED', 'UAT', 'u123e456-e89b-12d3-a456-426614174000')
ON CONFLICT DO NOTHING;

COMMIT;

-- Success message
DO $$
BEGIN
    RAISE NOTICE 'Core system tables created successfully!';
    RAISE NOTICE 'Tables created: users, rfc_requests, rfc_status, development_tasks, uat_sessions, uat_test_cases, rfc_comments, rfc_attachments, departments, applications, user_roles, notifications, email_preferences';
    RAISE NOTICE 'Sample data inserted for testing purposes';
END $$;