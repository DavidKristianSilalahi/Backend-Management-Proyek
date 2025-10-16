package digital_signature

import (
	"time"
	"encoding/json"
	
	"github.com/google/uuid"
)

// DigitalCertificate represents a digital certificate for signing
type DigitalCertificate struct {
	ID              uuid.UUID              `json:"id" db:"id"`
	UserID          uuid.UUID              `json:"user_id" db:"user_id"`
	CertificateType CertificateType        `json:"certificate_type" db:"certificate_type"`
	Status          CertificateStatus      `json:"status" db:"status"`
	
	// Certificate Details
	SerialNumber    string                 `json:"serial_number" db:"serial_number"`
	Subject         CertificateSubject     `json:"subject" db:"subject"`
	Issuer          CertificateIssuer      `json:"issuer" db:"issuer"`
	
	// Certificate Data
	CertificatePEM  string                 `json:"certificate_pem" db:"certificate_pem"`
	PublicKeyPEM    string                 `json:"public_key_pem" db:"public_key_pem"`
	PrivateKeyPEM   string                 `json:"private_key_pem,omitempty" db:"private_key_pem"` // Encrypted
	
	// Validity
	ValidFrom       time.Time              `json:"valid_from" db:"valid_from"`
	ValidTo         time.Time              `json:"valid_to" db:"valid_to"`
	
	// TTE Integration
	TTECertificateID string                `json:"tte_certificate_id" db:"tte_certificate_id"`
	TTEProviderID    string                `json:"tte_provider_id" db:"tte_provider_id"`
	TTEMetadata      map[string]interface{} `json:"tte_metadata" db:"tte_metadata"`
	
	// Audit
	CreatedAt       time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at" db:"updated_at"`
	RevokedAt       *time.Time             `json:"revoked_at" db:"revoked_at"`
	RevokedBy       *uuid.UUID             `json:"revoked_by" db:"revoked_by"`
	RevokedReason   string                 `json:"revoked_reason" db:"revoked_reason"`
}

// CertificateType defines types of digital certificates
type CertificateType string

const (
	CertificateTypePersonal      CertificateType = "PERSONAL"
	CertificateTypeOrganization  CertificateType = "ORGANIZATION"
	CertificateTypeGovernment    CertificateType = "GOVERNMENT"
	CertificateTypeTest          CertificateType = "TEST"
)

// CertificateStatus defines certificate status
type CertificateStatus string

const (
	CertificateStatusActive      CertificateStatus = "ACTIVE"
	CertificateStatusExpired     CertificateStatus = "EXPIRED"
	CertificateStatusRevoked     CertificateStatus = "REVOKED"
	CertificateStatusSuspended   CertificateStatus = "SUSPENDED"
	CertificateStatusPending     CertificateStatus = "PENDING"
)

// CertificateSubject represents certificate subject information
type CertificateSubject struct {
	CommonName         string `json:"common_name"`
	OrganizationName   string `json:"organization_name,omitempty"`
	OrganizationalUnit string `json:"organizational_unit,omitempty"`
	Country            string `json:"country"`
	State              string `json:"state,omitempty"`
	Locality           string `json:"locality,omitempty"`
	EmailAddress       string `json:"email_address"`
	NIK                string `json:"nik,omitempty"` // Nomor Induk Kependudukan
	NPWP               string `json:"npwp,omitempty"` // Nomor Pokok Wajib Pajak
}

// CertificateIssuer represents certificate issuer information
type CertificateIssuer struct {
	CommonName         string `json:"common_name"`
	OrganizationName   string `json:"organization_name"`
	OrganizationalUnit string `json:"organizational_unit,omitempty"`
	Country            string `json:"country"`
	State              string `json:"state,omitempty"`
	Locality           string `json:"locality,omitempty"`
}

// DigitalSignature represents a digital signature on a document
type DigitalSignature struct {
	ID               uuid.UUID              `json:"id" db:"id"`
	DocumentID       uuid.UUID              `json:"document_id" db:"document_id"`
	CertificateID    uuid.UUID              `json:"certificate_id" db:"certificate_id"`
	SignerID         uuid.UUID              `json:"signer_id" db:"signer_id"`
	
	// Signature Details
	SignatureType    SignatureType          `json:"signature_type" db:"signature_type"`
	SignatureValue   string                 `json:"signature_value" db:"signature_value"`
	SignatureMethod  SignatureMethod        `json:"signature_method" db:"signature_method"`
	HashAlgorithm    HashAlgorithm          `json:"hash_algorithm" db:"hash_algorithm"`
	
	// Document Hash
	DocumentHash     string                 `json:"document_hash" db:"document_hash"`
	DocumentSize     int64                  `json:"document_size" db:"document_size"`
	
	// Signature Position (for visible signatures)
	Position         *SignaturePosition     `json:"position" db:"position"`
	
	// TTE Integration
	TTESignatureID   string                 `json:"tte_signature_id" db:"tte_signature_id"`
	TTETransactionID string                 `json:"tte_transaction_id" db:"tte_transaction_id"`
	TTETimestamp     *time.Time             `json:"tte_timestamp" db:"tte_timestamp"`
	TTEMetadata      map[string]interface{} `json:"tte_metadata" db:"tte_metadata"`
	
	// Verification
	IsVerified       bool                   `json:"is_verified" db:"is_verified"`
	VerificationData *VerificationData      `json:"verification_data" db:"verification_data"`
	
	// Workflow Integration
	WorkflowInstanceID *uuid.UUID           `json:"workflow_instance_id" db:"workflow_instance_id"`
	WorkflowStepID     string               `json:"workflow_step_id" db:"workflow_step_id"`
	
	// Audit
	SignedAt         time.Time              `json:"signed_at" db:"signed_at"`
	CreatedAt        time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time              `json:"updated_at" db:"updated_at"`
}

// SignatureType defines types of digital signatures
type SignatureType string

const (
	SignatureTypeApproval     SignatureType = "APPROVAL"
	SignatureTypeAuthentication SignatureType = "AUTHENTICATION"
	SignatureTypeTimestamp    SignatureType = "TIMESTAMP"
	SignatureTypeWitness      SignatureType = "WITNESS"
)

// SignatureMethod defines signature methods
type SignatureMethod string

const (
	SignatureMethodRSA_PSS    SignatureMethod = "RSA_PSS"
	SignatureMethodRSA_PKCS1  SignatureMethod = "RSA_PKCS1"
	SignatureMethodECDSA      SignatureMethod = "ECDSA"
	SignatureMethodDSA        SignatureMethod = "DSA"
)

// HashAlgorithm defines hash algorithms
type HashAlgorithm string

const (
	HashAlgorithmSHA256  HashAlgorithm = "SHA256"
	HashAlgorithmSHA384  HashAlgorithm = "SHA384"
	HashAlgorithmSHA512  HashAlgorithm = "SHA512"
	HashAlgorithmSHA3_256 HashAlgorithm = "SHA3_256"
)

// SignaturePosition defines position for visible signatures
type SignaturePosition struct {
	Page     int     `json:"page"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Width    float64 `json:"width"`
	Height   float64 `json:"height"`
	Rotation int     `json:"rotation,omitempty"`
}

// VerificationData contains signature verification results
type VerificationData struct {
	IsValid              bool                   `json:"is_valid"`
	CertificateValid     bool                   `json:"certificate_valid"`
	SignatureValid       bool                   `json:"signature_valid"`
	DocumentIntact       bool                   `json:"document_intact"`
	TrustedTimeStamp     bool                   `json:"trusted_timestamp"`
	VerificationTime     time.Time              `json:"verification_time"`
	VerificationErrors   []string               `json:"verification_errors,omitempty"`
	CertificateChain     []string               `json:"certificate_chain,omitempty"`
	RevocationStatus     RevocationStatus       `json:"revocation_status"`
	TTEVerificationData  map[string]interface{} `json:"tte_verification_data,omitempty"`
}

// RevocationStatus represents certificate revocation status
type RevocationStatus string

const (
	RevocationStatusGood     RevocationStatus = "GOOD"
	RevocationStatusRevoked  RevocationStatus = "REVOKED"
	RevocationStatusUnknown  RevocationStatus = "UNKNOWN"
)

// SignableDocument represents a document that can be digitally signed
type SignableDocument struct {
	ID               uuid.UUID              `json:"id" db:"id"`
	EntityID         uuid.UUID              `json:"entity_id" db:"entity_id"`
	EntityType       string                 `json:"entity_type" db:"entity_type"`
	
	// Document Details
	FileName         string                 `json:"file_name" db:"file_name"`
	FileSize         int64                  `json:"file_size" db:"file_size"`
	MimeType         string                 `json:"mime_type" db:"mime_type"`
	DocumentType     DocumentType           `json:"document_type" db:"document_type"`
	
	// File Storage
	FilePath         string                 `json:"file_path" db:"file_path"`
	FileHash         string                 `json:"file_hash" db:"file_hash"`
	OriginalHash     string                 `json:"original_hash" db:"original_hash"`
	
	// Signature Status
	SignatureStatus  DocumentSignatureStatus `json:"signature_status" db:"signature_status"`
	RequiredSigners  []uuid.UUID            `json:"required_signers" db:"required_signers"`
	CompletedSigners []uuid.UUID            `json:"completed_signers" db:"completed_signers"`
	
	// Document Metadata
	Title            string                 `json:"title" db:"title"`
	Description      string                 `json:"description" db:"description"`
	Version          int                    `json:"version" db:"version"`
	Metadata         map[string]interface{} `json:"metadata" db:"metadata"`
	
	// Workflow Integration
	WorkflowInstanceID *uuid.UUID           `json:"workflow_instance_id" db:"workflow_instance_id"`
	WorkflowStepID     string               `json:"workflow_step_id" db:"workflow_step_id"`
	
	// Audit
	CreatedBy        uuid.UUID              `json:"created_by" db:"created_by"`
	CreatedAt        time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time              `json:"updated_at" db:"updated_at"`
	FinalizedAt      *time.Time             `json:"finalized_at" db:"finalized_at"`
}

// DocumentType defines types of signable documents
type DocumentType string

const (
	DocumentTypeRFC          DocumentType = "RFC"
	DocumentTypeContract     DocumentType = "CONTRACT"
	DocumentTypeAgreement    DocumentType = "AGREEMENT"
	DocumentTypeCertificate  DocumentType = "CERTIFICATE"
	DocumentTypeReport       DocumentType = "REPORT"
	DocumentTypeMemo         DocumentType = "MEMO"
	DocumentTypeOther        DocumentType = "OTHER"
)

// DocumentSignatureStatus represents document signing status
type DocumentSignatureStatus string

const (
	DocumentStatusDraft       DocumentSignatureStatus = "DRAFT"
	DocumentStatusPending     DocumentSignatureStatus = "PENDING"
	DocumentStatusPartial     DocumentSignatureStatus = "PARTIAL"
	DocumentStatusSigned      DocumentSignatureStatus = "SIGNED"
	DocumentStatusRejected    DocumentSignatureStatus = "REJECTED"
	DocumentStatusExpired     DocumentSignatureStatus = "EXPIRED"
)

// SigningRequest represents a request to sign a document
type SigningRequest struct {
	ID               uuid.UUID              `json:"id" db:"id"`
	DocumentID       uuid.UUID              `json:"document_id" db:"document_id"`
	RequesterID      uuid.UUID              `json:"requester_id" db:"requester_id"`
	SignerID         uuid.UUID              `json:"signer_id" db:"signer_id"`
	
	// Request Details
	RequestType      SigningRequestType     `json:"request_type" db:"request_type"`
	Priority         SigningPriority        `json:"priority" db:"priority"`
	Status           SigningRequestStatus   `json:"status" db:"status"`
	
	// Signing Instructions
	SigningMethod    SignatureMethod        `json:"signing_method" db:"signing_method"`
	SignatureType    SignatureType          `json:"signature_type" db:"signature_type"`
	Position         *SignaturePosition     `json:"position" db:"position"`
	Instructions     string                 `json:"instructions" db:"instructions"`
	
	// Deadline
	DueDate          *time.Time             `json:"due_date" db:"due_date"`
	
	// Response
	SignatureID      *uuid.UUID             `json:"signature_id" db:"signature_id"`
	ResponseMessage  string                 `json:"response_message" db:"response_message"`
	RespondedAt      *time.Time             `json:"responded_at" db:"responded_at"`
	
	// Workflow Integration
	WorkflowInstanceID *uuid.UUID           `json:"workflow_instance_id" db:"workflow_instance_id"`
	WorkflowStepID     string               `json:"workflow_step_id" db:"workflow_step_id"`
	
	// Audit
	CreatedAt        time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time              `json:"updated_at" db:"updated_at"`
	CompletedAt      *time.Time             `json:"completed_at" db:"completed_at"`
}

// SigningRequestType defines types of signing requests
type SigningRequestType string

const (
	SigningRequestTypeManual     SigningRequestType = "MANUAL"
	SigningRequestTypeWorkflow   SigningRequestType = "WORKFLOW"
	SigningRequestTypeAutomatic  SigningRequestType = "AUTOMATIC"
	SigningRequestTypeScheduled  SigningRequestType = "SCHEDULED"
)

// SigningPriority defines priority levels for signing requests
type SigningPriority string

const (
	SigningPriorityLow      SigningPriority = "LOW"
	SigningPriorityNormal   SigningPriority = "NORMAL"
	SigningPriorityHigh     SigningPriority = "HIGH"
	SigningPriorityUrgent   SigningPriority = "URGENT"
)

// SigningRequestStatus defines status of signing requests
type SigningRequestStatus string

const (
	SigningRequestStatusPending   SigningRequestStatus = "PENDING"
	SigningRequestStatusSent      SigningRequestStatus = "SENT"
	SigningRequestStatusViewed    SigningRequestStatus = "VIEWED"
	SigningRequestStatusSigned    SigningRequestStatus = "SIGNED"
	SigningRequestStatusRejected  SigningRequestStatus = "REJECTED"
	SigningRequestStatusExpired   SigningRequestStatus = "EXPIRED"
	SigningRequestStatusCanceled  SigningRequestStatus = "CANCELED"
)

// SignatureAuditLog represents audit trail for signature operations
type SignatureAuditLog struct {
	ID               uuid.UUID              `json:"id" db:"id"`
	EntityType       string                 `json:"entity_type" db:"entity_type"`
	EntityID         uuid.UUID              `json:"entity_id" db:"entity_id"`
	
	// Operation Details
	Operation        AuditOperation         `json:"operation" db:"operation"`
	OperationDetails string                 `json:"operation_details" db:"operation_details"`
	
	// User Context
	UserID           uuid.UUID              `json:"user_id" db:"user_id"`
	UserName         string                 `json:"user_name" db:"user_name"`
	UserRole         string                 `json:"user_role" db:"user_role"`
	
	// System Context
	IPAddress        string                 `json:"ip_address" db:"ip_address"`
	UserAgent        string                 `json:"user_agent" db:"user_agent"`
	RequestID        string                 `json:"request_id" db:"request_id"`
	
	// Data
	OldData          map[string]interface{} `json:"old_data" db:"old_data"`
	NewData          map[string]interface{} `json:"new_data" db:"new_data"`
	
	// Result
	Success          bool                   `json:"success" db:"success"`
	ErrorMessage     string                 `json:"error_message" db:"error_message"`
	
	// Audit
	CreatedAt        time.Time              `json:"created_at" db:"created_at"`
}

// AuditOperation defines types of operations for audit logging
type AuditOperation string

const (
	AuditOperationCertificateCreate   AuditOperation = "CERTIFICATE_CREATE"
	AuditOperationCertificateRevoke   AuditOperation = "CERTIFICATE_REVOKE"
	AuditOperationDocumentUpload      AuditOperation = "DOCUMENT_UPLOAD"
	AuditOperationDocumentSign        AuditOperation = "DOCUMENT_SIGN"
	AuditOperationSignatureVerify     AuditOperation = "SIGNATURE_VERIFY"
	AuditOperationSigningRequestSend  AuditOperation = "SIGNING_REQUEST_SEND"
	AuditOperationSigningRequestRespond AuditOperation = "SIGNING_REQUEST_RESPOND"
)

// TTEProvider represents TTE service provider configuration
type TTEProvider struct {
	ID               uuid.UUID              `json:"id" db:"id"`
	Name             string                 `json:"name" db:"name"`
	ProviderCode     string                 `json:"provider_code" db:"provider_code"`
	
	// API Configuration
	BaseURL          string                 `json:"base_url" db:"base_url"`
	APIKey           string                 `json:"api_key" db:"api_key"`
	APISecret        string                 `json:"api_secret" db:"api_secret"`
	CertificatePath  string                 `json:"certificate_path" db:"certificate_path"`
	
	// Provider Details
	IsActive         bool                   `json:"is_active" db:"is_active"`
	SupportedMethods []SignatureMethod      `json:"supported_methods" db:"supported_methods"`
	MaxFileSize      int64                  `json:"max_file_size" db:"max_file_size"`
	SupportedTypes   []DocumentType         `json:"supported_types" db:"supported_types"`
	
	// Configuration
	Configuration    map[string]interface{} `json:"configuration" db:"configuration"`
	
	// Audit
	CreatedAt        time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time              `json:"updated_at" db:"updated_at"`
}

// Validation methods

// IsValid checks if certificate is currently valid
func (c *DigitalCertificate) IsValid() bool {
	now := time.Now()
	return c.Status == CertificateStatusActive && 
		   now.After(c.ValidFrom) && 
		   now.Before(c.ValidTo)
}

// IsExpired checks if certificate is expired
func (c *DigitalCertificate) IsExpired() bool {
	return time.Now().After(c.ValidTo)
}

// DaysUntilExpiry returns days until certificate expires
func (c *DigitalCertificate) DaysUntilExpiry() int {
	if c.IsExpired() {
		return 0
	}
	duration := c.ValidTo.Sub(time.Now())
	return int(duration.Hours() / 24)
}

// IsComplete checks if document has all required signatures
func (d *SignableDocument) IsComplete() bool {
	if len(d.RequiredSigners) == 0 {
		return false
	}
	
	for _, required := range d.RequiredSigners {
		found := false
		for _, completed := range d.CompletedSigners {
			if required == completed {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// GetPendingSigners returns list of signers who haven't signed yet
func (d *SignableDocument) GetPendingSigners() []uuid.UUID {
	var pending []uuid.UUID
	
	for _, required := range d.RequiredSigners {
		found := false
		for _, completed := range d.CompletedSigners {
			if required == completed {
				found = true
				break
			}
		}
		if !found {
			pending = append(pending, required)
		}
	}
	return pending
}

// AddSigner adds a completed signer to the document
func (d *SignableDocument) AddSigner(signerID uuid.UUID) {
	// Check if already completed
	for _, completed := range d.CompletedSigners {
		if completed == signerID {
			return
		}
	}
	
	d.CompletedSigners = append(d.CompletedSigners, signerID)
	
	// Update status
	if d.IsComplete() {
		d.SignatureStatus = DocumentStatusSigned
		now := time.Now()
		d.FinalizedAt = &now
	} else if len(d.CompletedSigners) > 0 {
		d.SignatureStatus = DocumentStatusPartial
	}
	
	d.UpdatedAt = time.Now()
}

// IsOverdue checks if signing request is overdue
func (sr *SigningRequest) IsOverdue() bool {
	if sr.DueDate == nil {
		return false
	}
	return time.Now().After(*sr.DueDate)
}

// JSON marshaling for database storage

// MarshalJSON for VerificationData
func (vd VerificationData) MarshalJSON() ([]byte, error) {
	type Alias VerificationData
	return json.Marshal(&struct {
		*Alias
	}{
		Alias: (*Alias)(&vd),
	})
}

// MarshalJSON for SignaturePosition
func (sp SignaturePosition) MarshalJSON() ([]byte, error) {
	type Alias SignaturePosition
	return json.Marshal(&struct {
		*Alias
	}{
		Alias: (*Alias)(&sp),
	})
}