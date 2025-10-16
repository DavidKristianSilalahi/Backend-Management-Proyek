-- Digital Signature System Database Schema
-- Migration: 009_add_digital_signature_system.sql

-- Digital Certificates Table
CREATE TABLE IF NOT EXISTS digital_certificates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    certificate_type VARCHAR(50) NOT NULL DEFAULT 'PERSONAL',
    status VARCHAR(50) NOT NULL DEFAULT 'ACTIVE',
    
    -- Certificate Details
    serial_number VARCHAR(255) NOT NULL UNIQUE,
    subject JSONB NOT NULL,
    issuer JSONB NOT NULL,
    
    -- Certificate Data (PEM format)
    certificate_pem TEXT NOT NULL,
    public_key_pem TEXT NOT NULL,
    private_key_pem TEXT, -- Encrypted, optional for external certificates
    
    -- Validity Period
    valid_from TIMESTAMP NOT NULL,
    valid_to TIMESTAMP NOT NULL,
    
    -- TTE Integration
    tte_certificate_id VARCHAR(255) UNIQUE,
    tte_provider_id VARCHAR(100),
    tte_metadata JSONB DEFAULT '{}',
    
    -- Audit Trail
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    revoked_at TIMESTAMP NULL,
    revoked_by UUID REFERENCES users(id),
    revoked_reason TEXT,
    
    CONSTRAINT chk_certificate_type CHECK (certificate_type IN ('PERSONAL', 'ORGANIZATION', 'GOVERNMENT', 'TEST')),
    CONSTRAINT chk_certificate_status CHECK (status IN ('ACTIVE', 'EXPIRED', 'REVOKED', 'SUSPENDED', 'PENDING')),
    CONSTRAINT chk_valid_period CHECK (valid_to > valid_from)
);

-- Signable Documents Table
CREATE TABLE IF NOT EXISTS signable_documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    entity_id UUID NOT NULL,
    entity_type VARCHAR(100) NOT NULL,
    
    -- Document Details
    file_name VARCHAR(500) NOT NULL,
    file_size BIGINT NOT NULL CHECK (file_size > 0),
    mime_type VARCHAR(200) NOT NULL,
    document_type VARCHAR(50) NOT NULL DEFAULT 'OTHER',
    
    -- File Storage
    file_path TEXT NOT NULL,
    file_hash VARCHAR(128) NOT NULL,
    original_hash VARCHAR(128) NOT NULL,
    
    -- Signature Status
    signature_status VARCHAR(50) NOT NULL DEFAULT 'DRAFT',
    required_signers JSONB DEFAULT '[]',
    completed_signers JSONB DEFAULT '[]',
    
    -- Document Metadata
    title VARCHAR(500),
    description TEXT,
    version INTEGER DEFAULT 1 CHECK (version > 0),
    metadata JSONB DEFAULT '{}',
    
    -- Workflow Integration
    workflow_instance_id UUID REFERENCES workflow_instances(id),
    workflow_step_id VARCHAR(255),
    
    -- Audit Trail
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    finalized_at TIMESTAMP NULL,
    
    CONSTRAINT chk_document_type CHECK (document_type IN ('RFC', 'CONTRACT', 'AGREEMENT', 'CERTIFICATE', 'REPORT', 'MEMO', 'OTHER')),
    CONSTRAINT chk_signature_status CHECK (signature_status IN ('DRAFT', 'PENDING', 'PARTIAL', 'SIGNED', 'REJECTED', 'EXPIRED'))
);

-- Digital Signatures Table
CREATE TABLE IF NOT EXISTS digital_signatures (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    document_id UUID NOT NULL REFERENCES signable_documents(id) ON DELETE CASCADE,
    certificate_id UUID NOT NULL REFERENCES digital_certificates(id),
    signer_id UUID NOT NULL REFERENCES users(id),
    
    -- Signature Details
    signature_type VARCHAR(50) NOT NULL DEFAULT 'APPROVAL',
    signature_value TEXT NOT NULL,
    signature_method VARCHAR(50) NOT NULL DEFAULT 'RSA_PSS',
    hash_algorithm VARCHAR(50) NOT NULL DEFAULT 'SHA256',
    
    -- Document Hash at Signing Time
    document_hash VARCHAR(128) NOT NULL,
    document_size BIGINT NOT NULL,
    
    -- Signature Position (for visible signatures)
    position JSONB NULL,
    
    -- TTE Integration
    tte_signature_id VARCHAR(255) UNIQUE,
    tte_transaction_id VARCHAR(255),
    tte_timestamp TIMESTAMP NULL,
    tte_metadata JSONB DEFAULT '{}',
    
    -- Verification Status
    is_verified BOOLEAN DEFAULT FALSE,
    verification_data JSONB NULL,
    
    -- Workflow Integration
    workflow_instance_id UUID REFERENCES workflow_instances(id),
    workflow_step_id VARCHAR(255),
    
    -- Audit Trail
    signed_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    
    CONSTRAINT chk_signature_type CHECK (signature_type IN ('APPROVAL', 'AUTHENTICATION', 'TIMESTAMP', 'WITNESS')),
    CONSTRAINT chk_signature_method CHECK (signature_method IN ('RSA_PSS', 'RSA_PKCS1', 'ECDSA', 'DSA')),
    CONSTRAINT chk_hash_algorithm CHECK (hash_algorithm IN ('SHA256', 'SHA384', 'SHA512', 'SHA3_256')),
    CONSTRAINT chk_document_size CHECK (document_size > 0)
);

-- Signing Requests Table
CREATE TABLE IF NOT EXISTS signing_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    document_id UUID NOT NULL REFERENCES signable_documents(id) ON DELETE CASCADE,
    requester_id UUID NOT NULL REFERENCES users(id),
    signer_id UUID NOT NULL REFERENCES users(id),
    
    -- Request Details
    request_type VARCHAR(50) NOT NULL DEFAULT 'MANUAL',
    priority VARCHAR(50) NOT NULL DEFAULT 'NORMAL',
    status VARCHAR(50) NOT NULL DEFAULT 'PENDING',
    
    -- Signing Instructions
    signing_method VARCHAR(50) NOT NULL DEFAULT 'RSA_PSS',
    signature_type VARCHAR(50) NOT NULL DEFAULT 'APPROVAL',
    position JSONB NULL,
    instructions TEXT,
    
    -- Deadline
    due_date TIMESTAMP NULL,
    
    -- Response
    signature_id UUID REFERENCES digital_signatures(id),
    response_message TEXT,
    responded_at TIMESTAMP NULL,
    
    -- Workflow Integration
    workflow_instance_id UUID REFERENCES workflow_instances(id),
    workflow_step_id VARCHAR(255),
    
    -- Audit Trail
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    completed_at TIMESTAMP NULL,
    
    CONSTRAINT chk_request_type CHECK (request_type IN ('MANUAL', 'WORKFLOW', 'AUTOMATIC', 'SCHEDULED')),
    CONSTRAINT chk_signing_priority CHECK (priority IN ('LOW', 'NORMAL', 'HIGH', 'URGENT')),
    CONSTRAINT chk_request_status CHECK (status IN ('PENDING', 'SENT', 'VIEWED', 'SIGNED', 'REJECTED', 'EXPIRED', 'CANCELED')),
    CONSTRAINT chk_signing_method CHECK (signing_method IN ('RSA_PSS', 'RSA_PKCS1', 'ECDSA', 'DSA')),
    CONSTRAINT chk_request_signature_type CHECK (signature_type IN ('APPROVAL', 'AUTHENTICATION', 'TIMESTAMP', 'WITNESS'))
);

-- Signature Audit Log Table
CREATE TABLE IF NOT EXISTS signature_audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    entity_type VARCHAR(100) NOT NULL,
    entity_id UUID NOT NULL,
    
    -- Operation Details
    operation VARCHAR(100) NOT NULL,
    operation_details TEXT,
    
    -- User Context
    user_id UUID NOT NULL REFERENCES users(id),
    user_name VARCHAR(255) NOT NULL,
    user_role VARCHAR(100),
    
    -- System Context
    ip_address INET,
    user_agent TEXT,
    request_id VARCHAR(100),
    
    -- Data Changes
    old_data JSONB DEFAULT '{}',
    new_data JSONB DEFAULT '{}',
    
    -- Result
    success BOOLEAN NOT NULL DEFAULT TRUE,
    error_message TEXT,
    
    -- Timestamp
    created_at TIMESTAMP DEFAULT NOW(),
    
    CONSTRAINT chk_audit_operation CHECK (operation IN (
        'CERTIFICATE_CREATE', 'CERTIFICATE_REVOKE', 'DOCUMENT_UPLOAD', 
        'DOCUMENT_SIGN', 'SIGNATURE_VERIFY', 'SIGNING_REQUEST_SEND', 
        'SIGNING_REQUEST_RESPOND'
    ))
);

-- TTE Providers Table
CREATE TABLE IF NOT EXISTS tte_providers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL UNIQUE,
    provider_code VARCHAR(100) NOT NULL UNIQUE,
    
    -- API Configuration
    base_url TEXT NOT NULL,
    api_key TEXT NOT NULL,
    api_secret TEXT,
    certificate_path TEXT,
    
    -- Provider Details
    is_active BOOLEAN DEFAULT TRUE,
    supported_methods JSONB DEFAULT '[]',
    max_file_size BIGINT DEFAULT 52428800, -- 50MB default
    supported_types JSONB DEFAULT '[]',
    
    -- Configuration
    configuration JSONB DEFAULT '{}',
    
    -- Audit Trail
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Indexes for Performance

-- Digital Certificates Indexes
CREATE INDEX IF NOT EXISTS idx_digital_certificates_user_id ON digital_certificates(user_id);
CREATE INDEX IF NOT EXISTS idx_digital_certificates_status ON digital_certificates(status);
CREATE INDEX IF NOT EXISTS idx_digital_certificates_valid_period ON digital_certificates(valid_from, valid_to);
CREATE INDEX IF NOT EXISTS idx_digital_certificates_tte_id ON digital_certificates(tte_certificate_id);
CREATE INDEX IF NOT EXISTS idx_digital_certificates_serial ON digital_certificates(serial_number);

-- Signable Documents Indexes
CREATE INDEX IF NOT EXISTS idx_signable_documents_entity ON signable_documents(entity_type, entity_id);
CREATE INDEX IF NOT EXISTS idx_signable_documents_status ON signable_documents(signature_status);
CREATE INDEX IF NOT EXISTS idx_signable_documents_created_by ON signable_documents(created_by);
CREATE INDEX IF NOT EXISTS idx_signable_documents_workflow ON signable_documents(workflow_instance_id);
CREATE INDEX IF NOT EXISTS idx_signable_documents_hash ON signable_documents(file_hash);

-- Digital Signatures Indexes
CREATE INDEX IF NOT EXISTS idx_digital_signatures_document ON digital_signatures(document_id);
CREATE INDEX IF NOT EXISTS idx_digital_signatures_certificate ON digital_signatures(certificate_id);
CREATE INDEX IF NOT EXISTS idx_digital_signatures_signer ON digital_signatures(signer_id);
CREATE INDEX IF NOT EXISTS idx_digital_signatures_tte_id ON digital_signatures(tte_signature_id);
CREATE INDEX IF NOT EXISTS idx_digital_signatures_workflow ON digital_signatures(workflow_instance_id);
CREATE INDEX IF NOT EXISTS idx_digital_signatures_signed_at ON digital_signatures(signed_at);

-- Signing Requests Indexes
CREATE INDEX IF NOT EXISTS idx_signing_requests_document ON signing_requests(document_id);
CREATE INDEX IF NOT EXISTS idx_signing_requests_signer ON signing_requests(signer_id);
CREATE INDEX IF NOT EXISTS idx_signing_requests_status ON signing_requests(status);
CREATE INDEX IF NOT EXISTS idx_signing_requests_due_date ON signing_requests(due_date);
CREATE INDEX IF NOT EXISTS idx_signing_requests_workflow ON signing_requests(workflow_instance_id);

-- Audit Log Indexes
CREATE INDEX IF NOT EXISTS idx_signature_audit_logs_entity ON signature_audit_logs(entity_type, entity_id);
CREATE INDEX IF NOT EXISTS idx_signature_audit_logs_user ON signature_audit_logs(user_id);
CREATE INDEX IF NOT EXISTS idx_signature_audit_logs_operation ON signature_audit_logs(operation);
CREATE INDEX IF NOT EXISTS idx_signature_audit_logs_created_at ON signature_audit_logs(created_at);

-- Composite Indexes
CREATE INDEX IF NOT EXISTS idx_signing_requests_signer_status ON signing_requests(signer_id, status) WHERE status IN ('PENDING', 'SENT', 'VIEWED');
CREATE INDEX IF NOT EXISTS idx_digital_signatures_doc_signer ON digital_signatures(document_id, signer_id);

-- Triggers for Updated At

-- Digital Certificates Updated At Trigger
CREATE OR REPLACE FUNCTION update_digital_certificates_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_digital_certificates_updated_at
    BEFORE UPDATE ON digital_certificates
    FOR EACH ROW EXECUTE FUNCTION update_digital_certificates_updated_at();

-- Signable Documents Updated At Trigger
CREATE OR REPLACE FUNCTION update_signable_documents_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_signable_documents_updated_at
    BEFORE UPDATE ON signable_documents
    FOR EACH ROW EXECUTE FUNCTION update_signable_documents_updated_at();

-- Digital Signatures Updated At Trigger
CREATE OR REPLACE FUNCTION update_digital_signatures_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_digital_signatures_updated_at
    BEFORE UPDATE ON digital_signatures
    FOR EACH ROW EXECUTE FUNCTION update_digital_signatures_updated_at();

-- Signing Requests Updated At Trigger
CREATE OR REPLACE FUNCTION update_signing_requests_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_signing_requests_updated_at
    BEFORE UPDATE ON signing_requests
    FOR EACH ROW EXECUTE FUNCTION update_signing_requests_updated_at();

-- TTE Providers Updated At Trigger
CREATE OR REPLACE FUNCTION update_tte_providers_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_tte_providers_updated_at
    BEFORE UPDATE ON tte_providers
    FOR EACH ROW EXECUTE FUNCTION update_tte_providers_updated_at();

-- Certificate Expiry Notification Function
CREATE OR REPLACE FUNCTION notify_certificate_expiry()
RETURNS TRIGGER AS $$
BEGIN
    -- Trigger notification when certificate is about to expire (30 days)
    IF NEW.valid_to <= NOW() + INTERVAL '30 days' AND NEW.status = 'ACTIVE' THEN
        -- Insert notification or call external service
        -- This would be implemented based on your notification system
        NULL;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_certificate_expiry_notification
    AFTER UPDATE OF valid_to ON digital_certificates
    FOR EACH ROW EXECUTE FUNCTION notify_certificate_expiry();

-- Sample Data for TTE Providers

INSERT INTO tte_providers (id, name, provider_code, base_url, api_key, supported_methods, supported_types, configuration) 
VALUES 
(
    gen_random_uuid(),
    'BSrE (Balai Sertifikasi Elektronik)',
    'BSRE',
    'https://api.bsre.bssn.go.id',
    'demo_api_key_bsre',
    '["RSA_PSS", "RSA_PKCS1", "ECDSA"]',
    '["RFC", "CONTRACT", "AGREEMENT", "CERTIFICATE", "REPORT"]',
    '{
        "timeout": 30,
        "retry_count": 3,
        "environment": "sandbox",
        "certificate_validity_days": 365
    }'
),
(
    gen_random_uuid(),
    'PERURI Digital Certificate',
    'PERURI',
    'https://api.peruri.co.id/signature',
    'demo_api_key_peruri',
    '["RSA_PSS", "RSA_PKCS1"]',
    '["RFC", "CONTRACT", "AGREEMENT", "REPORT", "MEMO"]',
    '{
        "timeout": 45,
        "retry_count": 2,
        "environment": "sandbox",
        "certificate_validity_days": 365
    }'
),
(
    gen_random_uuid(),
    'Privy Digital Identity',
    'PRIVY',
    'https://api.privy.id/v1',
    'demo_api_key_privy',
    '["RSA_PSS", "ECDSA"]',
    '["RFC", "CONTRACT", "AGREEMENT", "CERTIFICATE", "REPORT", "MEMO", "OTHER"]',
    '{
        "timeout": 30,
        "retry_count": 3,
        "environment": "sandbox",
        "certificate_validity_days": 730,
        "supports_bulk_signing": true
    }'
)
ON CONFLICT (provider_code) DO NOTHING;

-- Views for Common Queries

-- Active Certificates View
CREATE OR REPLACE VIEW active_certificates AS
SELECT 
    dc.*,
    u.name as user_name,
    u.email as user_email,
    EXTRACT(DAYS FROM (dc.valid_to - NOW())) as days_until_expiry
FROM digital_certificates dc
JOIN users u ON dc.user_id = u.id
WHERE dc.status = 'ACTIVE'
    AND dc.valid_to > NOW()
ORDER BY dc.valid_to ASC;

-- Document Signing Status View
CREATE OR REPLACE VIEW document_signing_status AS
SELECT 
    sd.id,
    sd.title,
    sd.entity_type,
    sd.entity_id,
    sd.signature_status,
    sd.created_by,
    u.name as creator_name,
    jsonb_array_length(sd.required_signers) as total_required,
    jsonb_array_length(sd.completed_signers) as total_completed,
    CASE 
        WHEN jsonb_array_length(sd.required_signers) = jsonb_array_length(sd.completed_signers) 
        THEN 'COMPLETE'
        WHEN jsonb_array_length(sd.completed_signers) > 0 
        THEN 'PARTIAL'
        ELSE 'PENDING'
    END as completion_status,
    sd.created_at,
    sd.updated_at
FROM signable_documents sd
JOIN users u ON sd.created_by = u.id
ORDER BY sd.created_at DESC;

-- Pending Signing Requests View
CREATE OR REPLACE VIEW pending_signing_requests AS
SELECT 
    sr.id,
    sr.document_id,
    sd.title as document_title,
    sr.requester_id,
    req.name as requester_name,
    sr.signer_id,
    signer.name as signer_name,
    sr.priority,
    sr.due_date,
    sr.instructions,
    sr.created_at,
    CASE 
        WHEN sr.due_date < NOW() THEN 'OVERDUE'
        WHEN sr.due_date < NOW() + INTERVAL '24 hours' THEN 'DUE_SOON'
        ELSE 'ON_TIME'
    END as urgency_status
FROM signing_requests sr
JOIN signable_documents sd ON sr.document_id = sd.id
JOIN users req ON sr.requester_id = req.id
JOIN users signer ON sr.signer_id = signer.id
WHERE sr.status IN ('PENDING', 'SENT', 'VIEWED')
ORDER BY 
    CASE sr.priority
        WHEN 'URGENT' THEN 1
        WHEN 'HIGH' THEN 2
        WHEN 'NORMAL' THEN 3
        WHEN 'LOW' THEN 4
    END,
    sr.due_date ASC NULLS LAST;

COMMIT;

-- Success message
DO $$
BEGIN
    RAISE NOTICE 'Digital Signature System schema created successfully!';
    RAISE NOTICE 'Tables created: digital_certificates, signable_documents, digital_signatures, signing_requests, signature_audit_logs, tte_providers';
    RAISE NOTICE 'Views created: active_certificates, document_signing_status, pending_signing_requests';
    RAISE NOTICE 'Sample TTE providers inserted: BSrE, PERURI, Privy';
END $$;