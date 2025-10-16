// Digital Signature Models
// Package: internal/models/digital_signature.go

package models

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// DigitalCertificate represents a digital certificate for signing
type DigitalCertificate struct {
	ID                 uuid.UUID              `json:"id" db:"id"`
	UserID             uuid.UUID              `json:"user_id" db:"user_id"`
	CertificateType    string                 `json:"certificate_type" db:"certificate_type"`
	Status             string                 `json:"status" db:"status"`
	SerialNumber       string                 `json:"serial_number" db:"serial_number"`
	Subject            map[string]interface{} `json:"subject" db:"subject"`
	Issuer             map[string]interface{} `json:"issuer" db:"issuer"`
	CertificatePEM     string                 `json:"certificate_pem" db:"certificate_pem"`
	PublicKeyPEM       string                 `json:"public_key_pem" db:"public_key_pem"`
	PrivateKeyPEM      *string                `json:"private_key_pem,omitempty" db:"private_key_pem"`
	ValidFrom          time.Time              `json:"valid_from" db:"valid_from"`
	ValidTo            time.Time              `json:"valid_to" db:"valid_to"`
	TTECertificateID   string                 `json:"tte_certificate_id" db:"tte_certificate_id"`
	TTEProviderID      *string                `json:"tte_provider_id" db:"tte_provider_id"`
	TTEMetadata        map[string]interface{} `json:"tte_metadata" db:"tte_metadata"`
	CreatedAt          time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time              `json:"updated_at" db:"updated_at"`
	RevokedAt          *time.Time             `json:"revoked_at,omitempty" db:"revoked_at"`
	RevokedBy          *uuid.UUID             `json:"revoked_by,omitempty" db:"revoked_by"`
	RevokedReason      *string                `json:"revoked_reason,omitempty" db:"revoked_reason"`
}

// SignableDocument represents a document that can be digitally signed
type SignableDocument struct {
	ID                 uuid.UUID   `json:"id" db:"id"`
	EntityID           uuid.UUID   `json:"entity_id" db:"entity_id"`
	EntityType         string      `json:"entity_type" db:"entity_type"`
	FileName           string      `json:"file_name" db:"file_name"`
	FileSize           int64       `json:"file_size" db:"file_size"`
	MimeType           string      `json:"mime_type" db:"mime_type"`
	DocumentType       string      `json:"document_type" db:"document_type"`
	FilePath           string      `json:"file_path" db:"file_path"`
	FileHash           string      `json:"file_hash" db:"file_hash"`
	OriginalHash       string      `json:"original_hash" db:"original_hash"`
	SignatureStatus    string      `json:"signature_status" db:"signature_status"`
	RequiredSigners    []uuid.UUID `json:"required_signers" db:"required_signers"`
	CompletedSigners   []uuid.UUID `json:"completed_signers" db:"completed_signers"`
	Title              *string     `json:"title,omitempty" db:"title"`
	Description        *string     `json:"description,omitempty" db:"description"`
	Version            int         `json:"version" db:"version"`
	Metadata           map[string]interface{} `json:"metadata" db:"metadata"`
	WorkflowInstanceID *uuid.UUID  `json:"workflow_instance_id,omitempty" db:"workflow_instance_id"`
	WorkflowStepID     *string     `json:"workflow_step_id,omitempty" db:"workflow_step_id"`
	CreatedBy          uuid.UUID   `json:"created_by" db:"created_by"`
	CreatedAt          time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time   `json:"updated_at" db:"updated_at"`
	FinalizedAt        *time.Time  `json:"finalized_at,omitempty" db:"finalized_at"`
}

// DigitalSignature represents a digital signature on a document
type DigitalSignature struct {
	ID                 uuid.UUID              `json:"id" db:"id"`
	DocumentID         uuid.UUID              `json:"document_id" db:"document_id"`
	CertificateID      uuid.UUID              `json:"certificate_id" db:"certificate_id"`
	SignerID           uuid.UUID              `json:"signer_id" db:"signer_id"`
	SignatureType      string                 `json:"signature_type" db:"signature_type"`
	SignatureValue     string                 `json:"signature_value" db:"signature_value"`
	SignatureMethod    string                 `json:"signature_method" db:"signature_method"`
	HashAlgorithm      string                 `json:"hash_algorithm" db:"hash_algorithm"`
	DocumentHash       string                 `json:"document_hash" db:"document_hash"`
	DocumentSize       int64                  `json:"document_size" db:"document_size"`
	Position           *map[string]interface{} `json:"position,omitempty" db:"position"`
	TTESignatureID     string                 `json:"tte_signature_id" db:"tte_signature_id"`
	TTETransactionID   *string                `json:"tte_transaction_id,omitempty" db:"tte_transaction_id"`
	TTETimestamp       *time.Time             `json:"tte_timestamp,omitempty" db:"tte_timestamp"`
	TTEMetadata        map[string]interface{} `json:"tte_metadata" db:"tte_metadata"`
	IsVerified         bool                   `json:"is_verified" db:"is_verified"`
	VerificationData   *map[string]interface{} `json:"verification_data,omitempty" db:"verification_data"`
	WorkflowInstanceID *uuid.UUID             `json:"workflow_instance_id,omitempty" db:"workflow_instance_id"`
	WorkflowStepID     *string                `json:"workflow_step_id,omitempty" db:"workflow_step_id"`
	SignedAt           time.Time              `json:"signed_at" db:"signed_at"`
	CreatedAt          time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time              `json:"updated_at" db:"updated_at"`
}

// SigningRequest represents a request to sign a document
type SigningRequest struct {
	ID              uuid.UUID               `json:"id" db:"id"`
	DocumentID      uuid.UUID               `json:"document_id" db:"document_id"`
	RequesterID     uuid.UUID               `json:"requester_id" db:"requester_id"`
	SignerID        uuid.UUID               `json:"signer_id" db:"signer_id"`
	RequestType     string                  `json:"request_type" db:"request_type"`
	Priority        string                  `json:"priority" db:"priority"`
	Status          string                  `json:"status" db:"status"`
	SigningMethod   string                  `json:"signing_method" db:"signing_method"`
	SignatureType   string                  `json:"signature_type" db:"signature_type"`
	Position        *map[string]interface{} `json:"position,omitempty" db:"position"`
	Instructions    *string                 `json:"instructions,omitempty" db:"instructions"`
	DueDate         *time.Time              `json:"due_date,omitempty" db:"due_date"`
	SignatureID     *uuid.UUID              `json:"signature_id,omitempty" db:"signature_id"`
	ResponseMessage *string                 `json:"response_message,omitempty" db:"response_message"`
	RespondedAt     *time.Time              `json:"responded_at,omitempty" db:"responded_at"`
	WorkflowInstanceID *uuid.UUID           `json:"workflow_instance_id,omitempty" db:"workflow_instance_id"`
	WorkflowStepID  *string                 `json:"workflow_step_id,omitempty" db:"workflow_step_id"`
	CreatedAt       time.Time               `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time               `json:"updated_at" db:"updated_at"`
	CompletedAt     *time.Time              `json:"completed_at,omitempty" db:"completed_at"`
}

// SignatureAuditLog represents an audit log entry for signature operations
type SignatureAuditLog struct {
	ID               uuid.UUID              `json:"id" db:"id"`
	EntityType       string                 `json:"entity_type" db:"entity_type"`
	EntityID         uuid.UUID              `json:"entity_id" db:"entity_id"`
	Operation        string                 `json:"operation" db:"operation"`
	OperationDetails *string                `json:"operation_details,omitempty" db:"operation_details"`
	UserID           uuid.UUID              `json:"user_id" db:"user_id"`
	UserName         string                 `json:"user_name" db:"user_name"`
	UserRole         *string                `json:"user_role,omitempty" db:"user_role"`
	IPAddress        string                 `json:"ip_address" db:"ip_address"`
	UserAgent        *string                `json:"user_agent,omitempty" db:"user_agent"`
	RequestID        *string                `json:"request_id,omitempty" db:"request_id"`
	OldData          map[string]interface{} `json:"old_data" db:"old_data"`
	NewData          map[string]interface{} `json:"new_data" db:"new_data"`
	Success          bool                   `json:"success" db:"success"`
	ErrorMessage     *string                `json:"error_message,omitempty" db:"error_message"`
	CreatedAt        time.Time              `json:"created_at" db:"created_at"`
}

// TTEProvider represents a TTE (Tanda Tangan Elektronik) service provider
type TTEProvider struct {
	ID              uuid.UUID              `json:"id" db:"id"`
	Name            string                 `json:"name" db:"name"`
	ProviderCode    string                 `json:"provider_code" db:"provider_code"`
	BaseURL         string                 `json:"base_url" db:"base_url"`
	APIKey          string                 `json:"api_key" db:"api_key"`
	APISecret       *string                `json:"api_secret,omitempty" db:"api_secret"`
	CertificatePath *string                `json:"certificate_path,omitempty" db:"certificate_path"`
	IsActive        bool                   `json:"is_active" db:"is_active"`
	SupportedMethods []string              `json:"supported_methods" db:"supported_methods"`
	MaxFileSize     int64                  `json:"max_file_size" db:"max_file_size"`
	SupportedTypes  []string              `json:"supported_types" db:"supported_types"`
	Configuration   map[string]interface{} `json:"configuration" db:"configuration"`
	CreatedAt       time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at" db:"updated_at"`
}

// Repository interfaces

// DigitalCertificateRepository defines methods for digital certificate data access
type DigitalCertificateRepository interface {
	Create(ctx context.Context, cert *DigitalCertificate) error
	GetByID(ctx context.Context, id uuid.UUID) (*DigitalCertificate, error)
	GetByUserID(ctx context.Context, userID uuid.UUID, status string) ([]*DigitalCertificate, error)
	GetBySerialNumber(ctx context.Context, serialNumber string) (*DigitalCertificate, error)
	GetByTTECertificateID(ctx context.Context, tteCertID string) (*DigitalCertificate, error)
	Update(ctx context.Context, cert *DigitalCertificate) error
	Delete(ctx context.Context, id uuid.UUID) error
	ListExpiring(ctx context.Context, days int) ([]*DigitalCertificate, error)
}

// SignableDocumentRepository defines methods for signable document data access
type SignableDocumentRepository interface {
	Create(ctx context.Context, doc *SignableDocument) error
	GetByID(ctx context.Context, id uuid.UUID) (*SignableDocument, error)
	GetByEntityID(ctx context.Context, entityType string, entityID uuid.UUID) ([]*SignableDocument, error)
	Update(ctx context.Context, doc *SignableDocument) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, filter DocumentListFilter) ([]*SignableDocument, int64, error)
}

// DigitalSignatureRepository defines methods for digital signature data access
type DigitalSignatureRepository interface {
	Create(ctx context.Context, sig *DigitalSignature) error
	GetByID(ctx context.Context, id uuid.UUID) (*DigitalSignature, error)
	GetByDocumentID(ctx context.Context, documentID uuid.UUID) ([]*DigitalSignature, error)
	GetBySignerID(ctx context.Context, signerID uuid.UUID) ([]*DigitalSignature, error)
	Update(ctx context.Context, sig *DigitalSignature) error
	Delete(ctx context.Context, id uuid.UUID) error
	VerifyIntegrity(ctx context.Context, signatureID uuid.UUID) (bool, error)
}

// SigningRequestRepository defines methods for signing request data access
type SigningRequestRepository interface {
	Create(ctx context.Context, req *SigningRequest) error
	GetByID(ctx context.Context, id uuid.UUID) (*SigningRequest, error)
	GetByDocumentID(ctx context.Context, documentID uuid.UUID) ([]*SigningRequest, error)
	GetBySignerID(ctx context.Context, signerID uuid.UUID, status string) ([]*SigningRequest, error)
	Update(ctx context.Context, req *SigningRequest) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, filter SigningRequestFilter) ([]*SigningRequest, int64, error)
}

// SignatureAuditLogRepository defines methods for audit log data access
type SignatureAuditLogRepository interface {
	Create(ctx context.Context, log *SignatureAuditLog) error
	GetByEntityID(ctx context.Context, entityType string, entityID uuid.UUID) ([]*SignatureAuditLog, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]*SignatureAuditLog, error)
	List(ctx context.Context, filter AuditLogFilter) ([]*SignatureAuditLog, int64, error)
	GetStatistics(ctx context.Context, fromDate, toDate time.Time) (map[string]interface{}, error)
}

// TTEProviderRepository defines methods for TTE provider data access
type TTEProviderRepository interface {
	Create(ctx context.Context, provider *TTEProvider) error
	GetByID(ctx context.Context, id uuid.UUID) (*TTEProvider, error)
	GetByCode(ctx context.Context, code string) (*TTEProvider, error)
	GetActive(ctx context.Context) ([]*TTEProvider, error)
	Update(ctx context.Context, provider *TTEProvider) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context) ([]*TTEProvider, error)
}

// Filter structs for repository queries

type DocumentListFilter struct {
	EntityType string
	EntityID   *uuid.UUID
	Status     string
	CreatedBy  *uuid.UUID
	Limit      int
	Offset     int
}

type SigningRequestFilter struct {
	RequesterID *uuid.UUID
	SignerID    *uuid.UUID
	Status      string
	Priority    string
	Limit       int
	Offset      int
}

type AuditLogFilter struct {
	EntityType string
	EntityID   *uuid.UUID
	UserID     *uuid.UUID
	Operation  string
	Success    *bool
	FromDate   *time.Time
	ToDate     *time.Time
	Limit      int
	Offset     int
}