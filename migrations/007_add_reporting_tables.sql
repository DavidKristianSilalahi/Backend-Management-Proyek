-- Migration: Add reporting tables
-- Description: Create tables for automated reporting system

-- Reports table
CREATE TABLE IF NOT EXISTS reports (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    type VARCHAR(50) NOT NULL,
    format VARCHAR(20) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    parameters JSONB DEFAULT '{}',
    filters JSONB DEFAULT '{}',
    generated_by UUID NOT NULL REFERENCES users(id),
    file_path TEXT,
    file_size BIGINT,
    download_url TEXT,
    expires_at TIMESTAMP,
    generated_at TIMESTAMP,
    error_message TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Report templates table
CREATE TABLE IF NOT EXISTS report_templates (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    type VARCHAR(50) NOT NULL,
    default_format VARCHAR(20) NOT NULL,
    parameters JSONB DEFAULT '{}',
    filters JSONB DEFAULT '{}',
    is_active BOOLEAN NOT NULL DEFAULT true,
    is_public BOOLEAN NOT NULL DEFAULT false,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Scheduled reports table
CREATE TABLE IF NOT EXISTS scheduled_reports (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    template_id UUID NOT NULL REFERENCES report_templates(id),
    frequency VARCHAR(20) NOT NULL,
    cron_expression TEXT,
    parameters JSONB DEFAULT '{}',
    recipients JSONB DEFAULT '[]',
    is_active BOOLEAN NOT NULL DEFAULT true,
    next_run TIMESTAMP,
    last_run TIMESTAMP,
    last_status VARCHAR(20),
    run_count INTEGER NOT NULL DEFAULT 0,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Indexes for better performance
CREATE INDEX IF NOT EXISTS idx_reports_generated_by ON reports(generated_by);
CREATE INDEX IF NOT EXISTS idx_reports_type ON reports(type);
CREATE INDEX IF NOT EXISTS idx_reports_status ON reports(status);
CREATE INDEX IF NOT EXISTS idx_reports_created_at ON reports(created_at);

CREATE INDEX IF NOT EXISTS idx_report_templates_type ON report_templates(type);
CREATE INDEX IF NOT EXISTS idx_report_templates_is_public ON report_templates(is_public);
CREATE INDEX IF NOT EXISTS idx_report_templates_is_active ON report_templates(is_active);
CREATE INDEX IF NOT EXISTS idx_report_templates_created_by ON report_templates(created_by);

CREATE INDEX IF NOT EXISTS idx_scheduled_reports_template_id ON scheduled_reports(template_id);
CREATE INDEX IF NOT EXISTS idx_scheduled_reports_is_active ON scheduled_reports(is_active);
CREATE INDEX IF NOT EXISTS idx_scheduled_reports_next_run ON scheduled_reports(next_run);
CREATE INDEX IF NOT EXISTS idx_scheduled_reports_created_by ON scheduled_reports(created_by);

-- Insert some default report templates
INSERT INTO report_templates (id, name, description, type, default_format, is_public, created_by, created_at, updated_at)
SELECT 
    gen_random_uuid(),
    'RFC Summary Report',
    'Comprehensive summary of RFC requests and their current status',
    'RFC_SUMMARY',
    'PDF',
    true,
    u.id,
    NOW(),
    NOW()
FROM users u 
WHERE u.username = 'admin' 
AND NOT EXISTS (
    SELECT 1 FROM report_templates WHERE name = 'RFC Summary Report'
);

INSERT INTO report_templates (id, name, description, type, default_format, is_public, created_by, created_at, updated_at)
SELECT 
    gen_random_uuid(),
    'System Analytics Report',
    'System usage statistics and analytics overview',
    'SYSTEM_ANALYTICS',
    'EXCEL',
    true,
    u.id,
    NOW(),
    NOW()
FROM users u 
WHERE u.username = 'admin' 
AND NOT EXISTS (
    SELECT 1 FROM report_templates WHERE name = 'System Analytics Report'
);

INSERT INTO report_templates (id, name, description, type, default_format, is_public, created_by, created_at, updated_at)
SELECT 
    gen_random_uuid(),
    'User Activity Report',
    'User activity and engagement metrics',
    'USER_ACTIVITY',
    'PDF',
    true,
    u.id,
    NOW(),
    NOW()
FROM users u 
WHERE u.username = 'admin' 
AND NOT EXISTS (
    SELECT 1 FROM report_templates WHERE name = 'User Activity Report'
);

INSERT INTO report_templates (id, name, description, type, default_format, is_public, created_by, created_at, updated_at)
SELECT 
    gen_random_uuid(),
    'Departmental Summary',
    'Department-wise activity and performance summary',
    'DEPARTMENTAL',
    'EXCEL',
    true,
    u.id,
    NOW(),
    NOW()
FROM users u 
WHERE u.username = 'admin' 
AND NOT EXISTS (
    SELECT 1 FROM report_templates WHERE name = 'Departmental Summary'
);

-- Add triggers for updated_at timestamps
CREATE OR REPLACE FUNCTION update_reports_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE OR REPLACE FUNCTION update_report_templates_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE OR REPLACE FUNCTION update_scheduled_reports_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

DROP TRIGGER IF EXISTS trigger_reports_updated_at ON reports;
CREATE TRIGGER trigger_reports_updated_at
    BEFORE UPDATE ON reports
    FOR EACH ROW
    EXECUTE FUNCTION update_reports_updated_at();

DROP TRIGGER IF EXISTS trigger_report_templates_updated_at ON report_templates;
CREATE TRIGGER trigger_report_templates_updated_at
    BEFORE UPDATE ON report_templates
    FOR EACH ROW
    EXECUTE FUNCTION update_report_templates_updated_at();

DROP TRIGGER IF EXISTS trigger_scheduled_reports_updated_at ON scheduled_reports;
CREATE TRIGGER trigger_scheduled_reports_updated_at
    BEFORE UPDATE ON scheduled_reports
    FOR EACH ROW
    EXECUTE FUNCTION update_scheduled_reports_updated_at();

-- Grant necessary permissions (adjust user as needed)
-- GRANT SELECT, INSERT, UPDATE, DELETE ON reports TO postgres;
-- GRANT SELECT, INSERT, UPDATE, DELETE ON report_templates TO postgres;
-- GRANT SELECT, INSERT, UPDATE, DELETE ON scheduled_reports TO postgres;