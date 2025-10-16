package digital_signature

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// TTEService handles integration with TTE (Tanda Tangan Elektronik) providers
type TTEService struct {
	provider    *TTEProvider
	httpClient  *http.Client
	baseURL     string
	apiKey      string
	apiSecret   string
}

// NewTTEService creates a new TTE service instance
func NewTTEService(provider *TTEProvider) *TTEService {
	// Configure HTTP client with proper SSL/TLS settings
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: false,
		},
	}

	// Load provider certificate if specified
	if provider.CertificatePath != "" {
		cert, err := tls.LoadX509KeyPair(provider.CertificatePath, provider.CertificatePath)
		if err == nil {
			tr.TLSClientConfig.Certificates = []tls.Certificate{cert}
		}
	}

	client := &http.Client{
		Timeout:   30 * time.Second,
		Transport: tr,
	}

	return &TTEService{
		provider:   provider,
		httpClient: client,
		baseURL:    provider.BaseURL,
		apiKey:     provider.APIKey,
		apiSecret:  provider.APISecret,
	}
}

// Certificate Management

// CreateCertificateRequest represents a certificate creation request
type CreateCertificateRequest struct {
	UserID       uuid.UUID          `json:"user_id"`
	CertType     CertificateType    `json:"certificate_type"`
	Subject      CertificateSubject `json:"subject"`
	ValidityDays int                `json:"validity_days"`
	KeySize      int                `json:"key_size"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

// CreateCertificateResponse represents TTE provider response
type CreateCertificateResponse struct {
	Success          bool                   `json:"success"`
	CertificateID    string                 `json:"certificate_id"`
	SerialNumber     string                 `json:"serial_number"`
	CertificatePEM   string                 `json:"certificate_pem"`
	PublicKeyPEM     string                 `json:"public_key_pem"`
	PrivateKeyPEM    string                 `json:"private_key_pem"`
	ValidFrom        time.Time              `json:"valid_from"`
	ValidTo          time.Time              `json:"valid_to"`
	Issuer           CertificateIssuer      `json:"issuer"`
	TransactionID    string                 `json:"transaction_id"`
	Metadata         map[string]interface{} `json:"metadata,omitempty"`
	ErrorCode        string                 `json:"error_code,omitempty"`
	ErrorMessage     string                 `json:"error_message,omitempty"`
}

// CreateCertificate creates a new digital certificate through TTE provider
func (tte *TTEService) CreateCertificate(req *CreateCertificateRequest) (*CreateCertificateResponse, error) {
	endpoint := fmt.Sprintf("%s/api/v1/certificates", tte.baseURL)
	
	// Prepare request data
	requestData := map[string]interface{}{
		"certificate_type": req.CertType,
		"subject":          req.Subject,
		"validity_days":    req.ValidityDays,
		"key_size":         req.KeySize,
		"metadata":         req.Metadata,
	}

	response, err := tte.makeRequest("POST", endpoint, requestData)
	if err != nil {
		return nil, fmt.Errorf("failed to create certificate: %w", err)
	}

	var certResponse CreateCertificateResponse
	if err := json.Unmarshal(response, &certResponse); err != nil {
		return nil, fmt.Errorf("failed to parse certificate response: %w", err)
	}

	return &certResponse, nil
}

// GetCertificate retrieves certificate information from TTE provider
func (tte *TTEService) GetCertificate(certificateID string) (*CreateCertificateResponse, error) {
	endpoint := fmt.Sprintf("%s/api/v1/certificates/%s", tte.baseURL, certificateID)
	
	response, err := tte.makeRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get certificate: %w", err)
	}

	var certResponse CreateCertificateResponse
	if err := json.Unmarshal(response, &certResponse); err != nil {
		return nil, fmt.Errorf("failed to parse certificate response: %w", err)
	}

	return &certResponse, nil
}

// RevokeCertificateRequest represents a certificate revocation request
type RevokeCertificateRequest struct {
	CertificateID string `json:"certificate_id"`
	Reason        string `json:"reason"`
	RevokedBy     uuid.UUID `json:"revoked_by"`
}

// RevokeCertificateResponse represents revocation response
type RevokeCertificateResponse struct {
	Success       bool      `json:"success"`
	RevokedAt     time.Time `json:"revoked_at"`
	TransactionID string    `json:"transaction_id"`
	ErrorCode     string    `json:"error_code,omitempty"`
	ErrorMessage  string    `json:"error_message,omitempty"`
}

// RevokeCertificate revokes a certificate through TTE provider
func (tte *TTEService) RevokeCertificate(req *RevokeCertificateRequest) (*RevokeCertificateResponse, error) {
	endpoint := fmt.Sprintf("%s/api/v1/certificates/%s/revoke", tte.baseURL, req.CertificateID)
	
	requestData := map[string]interface{}{
		"reason":     req.Reason,
		"revoked_by": req.RevokedBy,
	}

	response, err := tte.makeRequest("POST", endpoint, requestData)
	if err != nil {
		return nil, fmt.Errorf("failed to revoke certificate: %w", err)
	}

	var revokeResponse RevokeCertificateResponse
	if err := json.Unmarshal(response, &revokeResponse); err != nil {
		return nil, fmt.Errorf("failed to parse revoke response: %w", err)
	}

	return &revokeResponse, nil
}

// Document Signing

// SignDocumentRequest represents a document signing request
type SignDocumentRequest struct {
	DocumentID      uuid.UUID          `json:"document_id"`
	CertificateID   string             `json:"certificate_id"`
	SignerID        uuid.UUID          `json:"signer_id"`
	DocumentHash    string             `json:"document_hash"`
	HashAlgorithm   HashAlgorithm      `json:"hash_algorithm"`
	SignatureMethod SignatureMethod    `json:"signature_method"`
	Position        *SignaturePosition `json:"position,omitempty"`
	VisibleSignature bool              `json:"visible_signature"`
	SignatureText    string             `json:"signature_text,omitempty"`
	Metadata        map[string]interface{} `json:"metadata,omitempty"`
}

// SignDocumentResponse represents TTE signing response
type SignDocumentResponse struct {
	Success           bool                   `json:"success"`
	SignatureID       string                 `json:"signature_id"`
	SignatureValue    string                 `json:"signature_value"`
	SignedDocumentURL string                 `json:"signed_document_url,omitempty"`
	TransactionID     string                 `json:"transaction_id"`
	Timestamp         time.Time              `json:"timestamp"`
	CertificateChain  []string               `json:"certificate_chain,omitempty"`
	Metadata          map[string]interface{} `json:"metadata,omitempty"`
	ErrorCode         string                 `json:"error_code,omitempty"`
	ErrorMessage      string                 `json:"error_message,omitempty"`
}

// SignDocument signs a document through TTE provider
func (tte *TTEService) SignDocument(req *SignDocumentRequest) (*SignDocumentResponse, error) {
	endpoint := fmt.Sprintf("%s/api/v1/signatures/sign", tte.baseURL)
	
	requestData := map[string]interface{}{
		"document_id":       req.DocumentID,
		"certificate_id":    req.CertificateID,
		"signer_id":         req.SignerID,
		"document_hash":     req.DocumentHash,
		"hash_algorithm":    req.HashAlgorithm,
		"signature_method":  req.SignatureMethod,
		"position":          req.Position,
		"visible_signature": req.VisibleSignature,
		"signature_text":    req.SignatureText,
		"metadata":          req.Metadata,
	}

	response, err := tte.makeRequest("POST", endpoint, requestData)
	if err != nil {
		return nil, fmt.Errorf("failed to sign document: %w", err)
	}

	var signResponse SignDocumentResponse
	if err := json.Unmarshal(response, &signResponse); err != nil {
		return nil, fmt.Errorf("failed to parse sign response: %w", err)
	}

	return &signResponse, nil
}

// Verification

// VerifySignatureRequest represents a signature verification request
type VerifySignatureRequest struct {
	SignatureID      string `json:"signature_id"`
	DocumentHash     string `json:"document_hash"`
	SignatureValue   string `json:"signature_value"`
	CertificateID    string `json:"certificate_id"`
	VerifyTimestamp  bool   `json:"verify_timestamp"`
	VerifyCertChain  bool   `json:"verify_certificate_chain"`
}

// VerifySignatureResponse represents verification response
type VerifySignatureResponse struct {
	Success              bool                   `json:"success"`
	IsValid              bool                   `json:"is_valid"`
	CertificateValid     bool                   `json:"certificate_valid"`
	SignatureValid       bool                   `json:"signature_valid"`
	DocumentIntact       bool                   `json:"document_intact"`
	TrustedTimeStamp     bool                   `json:"trusted_timestamp"`
	RevocationStatus     RevocationStatus       `json:"revocation_status"`
	VerificationTime     time.Time              `json:"verification_time"`
	CertificateChain     []string               `json:"certificate_chain,omitempty"`
	VerificationErrors   []string               `json:"verification_errors,omitempty"`
	TransactionID        string                 `json:"transaction_id"`
	Metadata             map[string]interface{} `json:"metadata,omitempty"`
	ErrorCode            string                 `json:"error_code,omitempty"`
	ErrorMessage         string                 `json:"error_message,omitempty"`
}

// VerifySignature verifies a digital signature through TTE provider
func (tte *TTEService) VerifySignature(req *VerifySignatureRequest) (*VerifySignatureResponse, error) {
	endpoint := fmt.Sprintf("%s/api/v1/signatures/verify", tte.baseURL)
	
	requestData := map[string]interface{}{
		"signature_id":             req.SignatureID,
		"document_hash":            req.DocumentHash,
		"signature_value":          req.SignatureValue,
		"certificate_id":           req.CertificateID,
		"verify_timestamp":         req.VerifyTimestamp,
		"verify_certificate_chain": req.VerifyCertChain,
	}

	response, err := tte.makeRequest("POST", endpoint, requestData)
	if err != nil {
		return nil, fmt.Errorf("failed to verify signature: %w", err)
	}

	var verifyResponse VerifySignatureResponse
	if err := json.Unmarshal(response, &verifyResponse); err != nil {
		return nil, fmt.Errorf("failed to parse verify response: %w", err)
	}

	return &verifyResponse, nil
}

// Certificate Status Check

// CheckCertificateStatusRequest represents certificate status check request
type CheckCertificateStatusRequest struct {
	CertificateID string `json:"certificate_id"`
}

// CheckCertificateStatusResponse represents certificate status response
type CheckCertificateStatusResponse struct {
	Success          bool                   `json:"success"`
	Status           CertificateStatus      `json:"status"`
	ValidFrom        time.Time              `json:"valid_from"`
	ValidTo          time.Time              `json:"valid_to"`
	RevocationStatus RevocationStatus       `json:"revocation_status"`
	RevokedAt        *time.Time             `json:"revoked_at,omitempty"`
	RevokedReason    string                 `json:"revoked_reason,omitempty"`
	TransactionID    string                 `json:"transaction_id"`
	Metadata         map[string]interface{} `json:"metadata,omitempty"`
	ErrorCode        string                 `json:"error_code,omitempty"`
	ErrorMessage     string                 `json:"error_message,omitempty"`
}

// CheckCertificateStatus checks certificate status through TTE provider
func (tte *TTEService) CheckCertificateStatus(req *CheckCertificateStatusRequest) (*CheckCertificateStatusResponse, error) {
	endpoint := fmt.Sprintf("%s/api/v1/certificates/%s/status", tte.baseURL, req.CertificateID)
	
	response, err := tte.makeRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to check certificate status: %w", err)
	}

	var statusResponse CheckCertificateStatusResponse
	if err := json.Unmarshal(response, &statusResponse); err != nil {
		return nil, fmt.Errorf("failed to parse status response: %w", err)
	}

	return &statusResponse, nil
}

// Bulk Operations

// BulkVerifyRequest represents bulk signature verification
type BulkVerifyRequest struct {
	Signatures []VerifySignatureRequest `json:"signatures"`
}

// BulkVerifyResponse represents bulk verification response
type BulkVerifyResponse struct {
	Success       bool                      `json:"success"`
	Results       []VerifySignatureResponse `json:"results"`
	TransactionID string                    `json:"transaction_id"`
	ErrorCode     string                    `json:"error_code,omitempty"`
	ErrorMessage  string                    `json:"error_message,omitempty"`
}

// BulkVerifySignatures verifies multiple signatures
func (tte *TTEService) BulkVerifySignatures(req *BulkVerifyRequest) (*BulkVerifyResponse, error) {
	endpoint := fmt.Sprintf("%s/api/v1/signatures/bulk-verify", tte.baseURL)
	
	response, err := tte.makeRequest("POST", endpoint, req)
	if err != nil {
		return nil, fmt.Errorf("failed to bulk verify signatures: %w", err)
	}

	var bulkResponse BulkVerifyResponse
	if err := json.Unmarshal(response, &bulkResponse); err != nil {
		return nil, fmt.Errorf("failed to parse bulk verify response: %w", err)
	}

	return &bulkResponse, nil
}

// Timestamping

// TimestampRequest represents a timestamping request
type TimestampRequest struct {
	DocumentHash  string        `json:"document_hash"`
	HashAlgorithm HashAlgorithm `json:"hash_algorithm"`
	RequestID     string        `json:"request_id"`
}

// TimestampResponse represents timestamping response
type TimestampResponse struct {
	Success       bool                   `json:"success"`
	Timestamp     time.Time              `json:"timestamp"`
	TimestampToken string                `json:"timestamp_token"`
	TSAUrl        string                 `json:"tsa_url"`
	TransactionID string                 `json:"transaction_id"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
	ErrorCode     string                 `json:"error_code,omitempty"`
	ErrorMessage  string                 `json:"error_message,omitempty"`
}

// GetTimestamp gets trusted timestamp for document
func (tte *TTEService) GetTimestamp(req *TimestampRequest) (*TimestampResponse, error) {
	endpoint := fmt.Sprintf("%s/api/v1/timestamp", tte.baseURL)
	
	response, err := tte.makeRequest("POST", endpoint, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get timestamp: %w", err)
	}

	var timestampResponse TimestampResponse
	if err := json.Unmarshal(response, &timestampResponse); err != nil {
		return nil, fmt.Errorf("failed to parse timestamp response: %w", err)
	}

	return &timestampResponse, nil
}

// HTTP Helper Methods

// makeRequest makes authenticated HTTP request to TTE provider
func (tte *TTEService) makeRequest(method, url string, data interface{}) ([]byte, error) {
	var body io.Reader
	
	if data != nil {
		jsonData, err := json.Marshal(data)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request data: %w", err)
		}
		body = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "BKN-RFC-Management/1.0")
	
	// Authentication
	req.Header.Set("X-API-Key", tte.apiKey)
	if tte.apiSecret != "" {
		req.Header.Set("X-API-Secret", tte.apiSecret)
	}

	// Make request
	resp, err := tte.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Check status code
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("TTE API error: %d - %s", resp.StatusCode, string(responseBody))
	}

	return responseBody, nil
}

// Health Check

// HealthCheckResponse represents provider health status
type HealthCheckResponse struct {
	Success      bool                   `json:"success"`
	Status       string                 `json:"status"`
	Version      string                 `json:"version"`
	Timestamp    time.Time              `json:"timestamp"`
	Services     map[string]string      `json:"services"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
	ErrorCode    string                 `json:"error_code,omitempty"`
	ErrorMessage string                 `json:"error_message,omitempty"`
}

// HealthCheck checks TTE provider service health
func (tte *TTEService) HealthCheck() (*HealthCheckResponse, error) {
	endpoint := fmt.Sprintf("%s/api/v1/health", tte.baseURL)
	
	response, err := tte.makeRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to check health: %w", err)
	}

	var healthResponse HealthCheckResponse
	if err := json.Unmarshal(response, &healthResponse); err != nil {
		return nil, fmt.Errorf("failed to parse health response: %w", err)
	}

	return &healthResponse, nil
}

// Configuration

// UpdateConfiguration updates TTE service configuration
func (tte *TTEService) UpdateConfiguration(config map[string]interface{}) error {
	tte.provider.Configuration = config
	return nil
}

// GetConfiguration returns current TTE service configuration
func (tte *TTEService) GetConfiguration() map[string]interface{} {
	return tte.provider.Configuration
}

// Error Handling

// TTEError represents TTE service errors
type TTEError struct {
	Code     string `json:"code"`
	Message  string `json:"message"`
	Details  string `json:"details,omitempty"`
	Provider string `json:"provider"`
}

func (e TTEError) Error() string {
	return fmt.Sprintf("TTE Error [%s]: %s", e.Code, e.Message)
}

// NewTTEError creates a new TTE error
func NewTTEError(code, message, details string, provider *TTEProvider) *TTEError {
	providerName := "unknown"
	if provider != nil {
		providerName = provider.Name
	}
	
	return &TTEError{
		Code:     code,
		Message:  message,
		Details:  details,
		Provider: providerName,
	}
}