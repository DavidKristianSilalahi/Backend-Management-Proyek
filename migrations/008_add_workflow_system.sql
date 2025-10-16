-- Migration: Add advanced workflow system tables
-- Description: Create tables for workflow engine, approval matrices, and state management

-- Workflow Definitions table
CREATE TABLE IF NOT EXISTS workflow_definitions (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    category VARCHAR(100) NOT NULL DEFAULT 'GENERAL',
    version INTEGER NOT NULL DEFAULT 1,
    is_active BOOLEAN NOT NULL DEFAULT true,
    default_sla_hours INTEGER NOT NULL DEFAULT 24,
    conditions JSONB DEFAULT '[]',
    steps JSONB DEFAULT '[]',
    sla JSONB DEFAULT '{}',
    metadata JSONB DEFAULT '{}',
    permissions JSONB DEFAULT '[]',
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Workflow Instances table
CREATE TABLE IF NOT EXISTS workflow_instances (
    id UUID PRIMARY KEY,
    definition_id UUID NOT NULL REFERENCES workflow_definitions(id),
    entity_id UUID NOT NULL,
    entity_type VARCHAR(50) NOT NULL,
    current_step VARCHAR(100) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    context JSONB DEFAULT '{}',
    step_states JSONB DEFAULT '{}',
    started_at TIMESTAMP NOT NULL,
    completed_at TIMESTAMP,
    sla_breached BOOLEAN NOT NULL DEFAULT false,
    sla_breached_at TIMESTAMP,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Workflow History table
CREATE TABLE IF NOT EXISTS workflow_history (
    id UUID PRIMARY KEY,
    instance_id UUID NOT NULL REFERENCES workflow_instances(id),
    step_id VARCHAR(100) NOT NULL,
    action VARCHAR(100) NOT NULL,
    user_id UUID REFERENCES users(id),
    user_name VARCHAR(255) NOT NULL,
    comments TEXT,
    from_status VARCHAR(50),
    to_status VARCHAR(50),
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Approval Matrices table
CREATE TABLE IF NOT EXISTS approval_matrices (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    priority INTEGER NOT NULL DEFAULT 0,
    conditions JSONB DEFAULT '[]',
    approvers JSONB DEFAULT '[]',
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Workflow Permissions table (for fine-grained access control)
CREATE TABLE IF NOT EXISTS workflow_permissions (
    id UUID PRIMARY KEY,
    instance_id UUID NOT NULL REFERENCES workflow_instances(id),
    user_id UUID NOT NULL REFERENCES users(id),
    permission VARCHAR(20) NOT NULL,
    granted_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Add indexes for better performance
CREATE INDEX IF NOT EXISTS idx_workflow_definitions_active ON workflow_definitions(is_active);
CREATE INDEX IF NOT EXISTS idx_workflow_definitions_created_by ON workflow_definitions(created_by);

CREATE INDEX IF NOT EXISTS idx_workflow_instances_definition ON workflow_instances(definition_id);
CREATE INDEX IF NOT EXISTS idx_workflow_instances_entity ON workflow_instances(entity_id, entity_type);
CREATE INDEX IF NOT EXISTS idx_workflow_instances_status ON workflow_instances(status);
CREATE INDEX IF NOT EXISTS idx_workflow_instances_current_step ON workflow_instances(current_step);
CREATE INDEX IF NOT EXISTS idx_workflow_instances_sla_breach ON workflow_instances(sla_breached, sla_breached_at);
CREATE INDEX IF NOT EXISTS idx_workflow_instances_created_by ON workflow_instances(created_by);

CREATE INDEX IF NOT EXISTS idx_workflow_history_instance ON workflow_history(instance_id);
CREATE INDEX IF NOT EXISTS idx_workflow_history_step ON workflow_history(step_id);
CREATE INDEX IF NOT EXISTS idx_workflow_history_user ON workflow_history(user_id);
CREATE INDEX IF NOT EXISTS idx_workflow_history_created_at ON workflow_history(created_at);

CREATE INDEX IF NOT EXISTS idx_approval_matrices_active ON approval_matrices(is_active);
CREATE INDEX IF NOT EXISTS idx_approval_matrices_priority ON approval_matrices(priority DESC);
CREATE INDEX IF NOT EXISTS idx_approval_matrices_created_by ON approval_matrices(created_by);

CREATE INDEX IF NOT EXISTS idx_workflow_permissions_instance ON workflow_permissions(instance_id);
CREATE INDEX IF NOT EXISTS idx_workflow_permissions_user ON workflow_permissions(user_id);

-- Add triggers for updated_at timestamps
CREATE OR REPLACE FUNCTION update_workflow_definitions_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE OR REPLACE FUNCTION update_workflow_instances_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE OR REPLACE FUNCTION update_approval_matrices_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

DROP TRIGGER IF EXISTS trigger_workflow_definitions_updated_at ON workflow_definitions;
CREATE TRIGGER trigger_workflow_definitions_updated_at
    BEFORE UPDATE ON workflow_definitions
    FOR EACH ROW
    EXECUTE FUNCTION update_workflow_definitions_updated_at();

DROP TRIGGER IF EXISTS trigger_workflow_instances_updated_at ON workflow_instances;
CREATE TRIGGER trigger_workflow_instances_updated_at
    BEFORE UPDATE ON workflow_instances
    FOR EACH ROW
    EXECUTE FUNCTION update_workflow_instances_updated_at();

DROP TRIGGER IF EXISTS trigger_approval_matrices_updated_at ON approval_matrices;
CREATE TRIGGER trigger_approval_matrices_updated_at
    BEFORE UPDATE ON approval_matrices
    FOR EACH ROW
    EXECUTE FUNCTION update_approval_matrices_updated_at();

-- Add manager_id column to users table if it doesn't exist
ALTER TABLE users ADD COLUMN IF NOT EXISTS manager_id UUID REFERENCES users(id);

-- Create index for manager relationships
CREATE INDEX IF NOT EXISTS idx_users_manager ON users(manager_id);

-- Insert some sample workflow definitions
INSERT INTO workflow_definitions (id, name, description, category, version, is_active, default_sla_hours, conditions, steps, sla, metadata, permissions, created_by, created_at, updated_at)
SELECT 
    gen_random_uuid(),
    'Simple RFC Approval',
    'Basic RFC approval workflow with single step approval',
    'RFC_MANAGEMENT',
    1,
    true,
    48,
    '[]'::jsonb,
    '[
        {
            "id": "step_1",
            "name": "Manager Approval",
            "type": "APPROVAL",
            "required_roles": ["koordinator_psid"],
            "approval_count": 1,
            "is_parallel": false,
            "auto_advance": false,
            "next_steps": ["END"],
            "sla_hours": 24,
            "on_approve": [
                {
                    "type": "SEND_NOTIFICATION",
                    "parameters": {
                        "title": "RFC Approved",
                        "message": "Your RFC has been approved"
                    }
                }
            ],
            "on_reject": [
                {
                    "type": "SEND_NOTIFICATION", 
                    "parameters": {
                        "title": "RFC Rejected",
                        "message": "Your RFC has been rejected"
                    }
                }
            ]
        }
    ]'::jsonb,
    '{
        "total_hours": 24,
        "business_hours_only": true,
        "notifications": [
            {
                "percent_threshold": 75,
                "recipients": [],
                "template": "sla_warning"
            }
        ],
        "escalation_path": []
    }'::jsonb,
    '{}'::jsonb,  -- metadata
    '[]'::jsonb,  -- permissions
    u.id,
    NOW(),
    NOW()
FROM users u 
WHERE u.username = 'admin' 
AND NOT EXISTS (
    SELECT 1 FROM workflow_definitions WHERE name = 'Simple RFC Approval'
);

INSERT INTO workflow_definitions (id, name, description, version, is_active, conditions, steps, sla, category, default_sla_hours, metadata, permissions, created_by, created_at, updated_at)
SELECT 
    gen_random_uuid(),
    'Multi-Level RFC Approval',
    'Multi-level RFC approval workflow with sequential approvals',
    1,
    true,
    '[
        {
            "field": "impact_level",
            "operator": "in",
            "value": ["medium", "high"]
        }
    ]'::jsonb,
    '[
        {
            "id": "step_1",
            "name": "Coordinator Review",
            "type": "APPROVAL",
            "required_roles": ["koordinator_psid"],
            "approval_count": 1,
            "is_parallel": false,
            "auto_advance": false,
            "next_steps": ["step_2"],
            "sla_hours": 12,
            "notification_template": "coordinator_approval_required"
        },
        {
            "id": "step_2", 
            "name": "Department Head Approval",
            "type": "APPROVAL",
            "required_roles": ["kapokja"],
            "approval_count": 1,
            "is_parallel": false,
            "auto_advance": false,
            "next_steps": ["END"],
            "sla_hours": 24,
            "notification_template": "department_head_approval_required"
        }
    ]'::jsonb,
    '{
        "total_hours": 48,
        "business_hours_only": true,
        "notifications": [
            {
                "percent_threshold": 50,
                "recipients": [],
                "template": "sla_warning_50"
            },
            {
                "percent_threshold": 75,
                "recipients": [],
                "template": "sla_warning_75"
            }
        ],
        "escalation_path": [
            {
                "level": 1,
                "hours": 36,
                "recipients": [],
                "actions": [
                    {
                        "type": "SEND_EMAIL",
                        "parameters": {
                            "subject": "RFC Approval Overdue",
                            "body": "An RFC approval is overdue and requires immediate attention"
                        }
                    }
                ]
            }
        ]
    }'::jsonb,
    'rfc',
    48,
    '{
        "complexity": "high",
        "department_type": "multi",
        "estimated_duration": "48 hours",
        "business_impact": "medium"
    }'::jsonb,
    '{
        "view": ["koordinator_psid", "kapokja", "admin"],
        "edit": ["admin"],
        "execute": ["koordinator_psid", "kapokja"]
    }'::jsonb,
    u.id,
    NOW(),
    NOW()
FROM users u 
WHERE u.username = 'admin' 
AND NOT EXISTS (
    SELECT 1 FROM workflow_definitions WHERE name = 'Multi-Level RFC Approval'
);

-- Insert sample approval matrices
INSERT INTO approval_matrices (id, name, description, priority, conditions, approvers, is_active, created_by, created_at, updated_at)
SELECT 
    gen_random_uuid(),
    'Low Impact RFC Matrix',
    'Approval matrix for low impact RFCs requiring minimal approvals',
    100,
    '[
        {
            "field": "impact_level",
            "operator": "eq",
            "value": "low"
        },
        {
            "field": "estimated_cost",
            "operator": "lt",
            "value": 1000000
        }
    ]'::jsonb,
    '[
        {
            "type": "ROLE",
            "role_id": null,
            "min_count": 1,
            "is_required": true,
            "order": 1
        }
    ]'::jsonb,
    true,
    u.id,
    NOW(),
    NOW()
FROM users u 
WHERE u.username = 'admin' 
AND NOT EXISTS (
    SELECT 1 FROM approval_matrices WHERE name = 'Low Impact RFC Matrix'
);

INSERT INTO approval_matrices (id, name, description, priority, conditions, approvers, is_active, created_by, created_at, updated_at)
SELECT 
    gen_random_uuid(),
    'High Impact RFC Matrix',
    'Approval matrix for high impact RFCs requiring multiple levels of approval',
    300,
    '[
        {
            "field": "impact_level", 
            "operator": "eq",
            "value": "high"
        }
    ]'::jsonb,
    '[
        {
            "type": "ROLE",
            "role_id": null,
            "min_count": 1,
            "is_required": true,
            "order": 1
        },
        {
            "type": "ROLE",
            "role_id": null,
            "min_count": 1,
            "is_required": true,
            "order": 2
        }
    ]'::jsonb,
    true,
    u.id,
    NOW(),
    NOW()
FROM users u 
WHERE u.username = 'admin' 
AND NOT EXISTS (
    SELECT 1 FROM approval_matrices WHERE name = 'High Impact RFC Matrix'
);

-- Grant necessary permissions
-- GRANT SELECT, INSERT, UPDATE, DELETE ON workflow_definitions TO postgres;
-- GRANT SELECT, INSERT, UPDATE, DELETE ON workflow_instances TO postgres;
-- GRANT SELECT, INSERT, UPDATE, DELETE ON workflow_history TO postgres;
-- GRANT SELECT, INSERT, UPDATE, DELETE ON approval_matrices TO postgres;
-- GRANT SELECT, INSERT, UPDATE, DELETE ON workflow_permissions TO postgres;