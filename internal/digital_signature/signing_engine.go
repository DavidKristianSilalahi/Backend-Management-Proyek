package digital_signature

import (
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

// DocumentSigningEngine handles document signing operations
type DocumentSigningEngine struct {
	tteService     *TTEService
	storageService *DocumentStorageService
	pdfProcessor   *PDFProcessor
}

// NewDocumentSigningEngine creates a new document signing engine
func NewDocumentSigningEngine(tteService *TTEService, storageService *DocumentStorageService, pdfProcessor *PDFProcessor) *DocumentSigningEngine {
	return &DocumentSigningEngine{
		tteService:     tteService,
		storageService: storageService,
		pdfProcessor:   pdfProcessor,
	}
}

// Document Processing

// ProcessDocumentForSigning prepares a document for digital signing
func (dse *DocumentSigningEngine) ProcessDocumentForSigning(filePath string, entityID uuid.UUID, entityType string, metadata map[string]interface{}) (*SignableDocument, error) {
	// Validate file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("file not found: %s", filePath)
	}

	// Get file info
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to get file info: %w", err)
	}

	// Generate document hash
	fileHash, err := dse.calculateFileHash(filePath, HashAlgorithmSHA256)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate file hash: %w", err)
	}

	// Determine document type based on content/metadata
	docType := dse.determineDocumentType(filePath, metadata)

	// Create signable document
	document := &SignableDocument{
		ID:              uuid.New(),
		EntityID:        entityID,
		EntityType:      entityType,
		FileName:        filepath.Base(filePath),
		FileSize:        fileInfo.Size(),
		MimeType:        dse.getMimeType(filePath),
		DocumentType:    docType,
		FilePath:        filePath,
		FileHash:        fileHash,
		OriginalHash:    fileHash,
		SignatureStatus: DocumentStatusDraft,
		RequiredSigners: []uuid.UUID{},
		CompletedSigners: []uuid.UUID{},
		Title:           dse.extractTitle(filePath, metadata),
		Description:     dse.extractDescription(metadata),
		Version:         1,
		Metadata:        metadata,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	return document, nil
}

// Signing Operations

// SignDocumentRequest represents a complete document signing request
type DocumentSigningRequest struct {
	DocumentID      uuid.UUID          `json:"document_id"`
	SignerID        uuid.UUID          `json:"signer_id"`
	CertificateID   uuid.UUID          `json:"certificate_id"`
	SignatureType   SignatureType      `json:"signature_type"`
	SignatureMethod SignatureMethod    `json:"signature_method"`
	HashAlgorithm   HashAlgorithm      `json:"hash_algorithm"`
	Position        *SignaturePosition `json:"position,omitempty"`
	VisibleSignature bool              `json:"visible_signature"`
	SignatureText    string             `json:"signature_text,omitempty"`
	Instructions     string             `json:"instructions,omitempty"`
	Metadata         map[string]interface{} `json:"metadata,omitempty"`
	WorkflowInstanceID *uuid.UUID       `json:"workflow_instance_id,omitempty"`
	WorkflowStepID     string           `json:"workflow_step_id,omitempty"`
}

// SignDocumentResult represents the result of a document signing operation
type SignDocumentResult struct {
	Success         bool               `json:"success"`
	Signature       *DigitalSignature  `json:"signature,omitempty"`
	Document        *SignableDocument  `json:"document"`
	SignedFilePath  string             `json:"signed_file_path,omitempty"`
	VerificationData *VerificationData `json:"verification_data,omitempty"`
	ErrorMessage    string             `json:"error_message,omitempty"`
}

// SignDocument signs a document using digital certificate
func (dse *DocumentSigningEngine) SignDocument(req *DocumentSigningRequest, document *SignableDocument, certificate *DigitalCertificate) (*SignDocumentResult, error) {
	// Validate inputs
	if err := dse.validateSigningRequest(req, document, certificate); err != nil {
		return &SignDocumentResult{
			Success:      false,
			Document:     document,
			ErrorMessage: err.Error(),
		}, err
	}

	// Calculate document hash
	documentHash, err := dse.calculateFileHash(document.FilePath, req.HashAlgorithm)
	if err != nil {
		return &SignDocumentResult{
			Success:      false,
			Document:     document,
			ErrorMessage: fmt.Sprintf("Failed to calculate document hash: %v", err),
		}, err
	}

	// Prepare TTE signing request
	tteSignReq := &SignDocumentRequest{
		DocumentID:      req.DocumentID,
		CertificateID:   certificate.TTECertificateID,
		SignerID:        req.SignerID,
		DocumentHash:    documentHash,
		HashAlgorithm:   req.HashAlgorithm,
		SignatureMethod: req.SignatureMethod,
		Position:        req.Position,
		VisibleSignature: req.VisibleSignature,
		SignatureText:    req.SignatureText,
		Metadata:        req.Metadata,
	}

	// Sign document through TTE service
	tteResponse, err := dse.tteService.SignDocument(tteSignReq)
	if err != nil {
		return &SignDocumentResult{
			Success:      false,
			Document:     document,
			ErrorMessage: fmt.Sprintf("TTE signing failed: %v", err),
		}, err
	}

	if !tteResponse.Success {
		return &SignDocumentResult{
			Success:      false,
			Document:     document,
			ErrorMessage: tteResponse.ErrorMessage,
		}, fmt.Errorf("TTE signing failed: %s", tteResponse.ErrorMessage)
	}

	// Create digital signature record
	signature := &DigitalSignature{
		ID:               uuid.New(),
		DocumentID:       req.DocumentID,
		CertificateID:    certificate.ID,
		SignerID:         req.SignerID,
		SignatureType:    req.SignatureType,
		SignatureValue:   tteResponse.SignatureValue,
		SignatureMethod:  req.SignatureMethod,
		HashAlgorithm:    req.HashAlgorithm,
		DocumentHash:     documentHash,
		DocumentSize:     document.FileSize,
		Position:         req.Position,
		TTESignatureID:   tteResponse.SignatureID,
		TTETransactionID: tteResponse.TransactionID,
		TTETimestamp:     &tteResponse.Timestamp,
		TTEMetadata:      tteResponse.Metadata,
		IsVerified:       false, // Will be verified separately
		WorkflowInstanceID: req.WorkflowInstanceID,
		WorkflowStepID:   req.WorkflowStepID,
		SignedAt:         tteResponse.Timestamp,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	// Process signed document if PDF with visible signature
	var signedFilePath string
	if req.VisibleSignature && document.MimeType == "application/pdf" {
		signedFilePath, err = dse.embedVisibleSignature(document, signature, tteResponse)
		if err != nil {
			// Log error but don't fail the signing process
			signedFilePath = document.FilePath
		}
	} else {
		signedFilePath = document.FilePath
	}

	// Update document status
	document.AddSigner(req.SignerID)
	document.UpdatedAt = time.Now()

	// Verify signature immediately after signing
	verificationData, err := dse.verifySignatureInternal(signature, document)
	if err == nil {
		signature.IsVerified = verificationData.IsValid
		signature.VerificationData = verificationData
	}

	return &SignDocumentResult{
		Success:         true,
		Signature:       signature,
		Document:        document,
		SignedFilePath:  signedFilePath,
		VerificationData: verificationData,
	}, nil
}

// Verification Operations

// VerifyDocumentSignatures verifies all signatures on a document
func (dse *DocumentSigningEngine) VerifyDocumentSignatures(document *SignableDocument, signatures []*DigitalSignature) (*DocumentVerificationResult, error) {
	result := &DocumentVerificationResult{
		DocumentID:        document.ID,
		DocumentHash:      document.FileHash,
		TotalSignatures:   len(signatures),
		ValidSignatures:   0,
		InvalidSignatures: 0,
		VerificationTime:  time.Now(),
		Signatures:        make([]*SignatureVerificationResult, 0, len(signatures)),
	}

	// Verify current document hash matches original
	currentHash, err := dse.calculateFileHash(document.FilePath, HashAlgorithmSHA256)
	if err != nil {
		result.DocumentIntact = false
		result.Errors = append(result.Errors, fmt.Sprintf("Failed to calculate current document hash: %v", err))
	} else {
		result.DocumentIntact = (currentHash == document.OriginalHash)
		if !result.DocumentIntact {
			result.Errors = append(result.Errors, "Document has been modified since original creation")
		}
	}

	// Verify each signature
	for _, signature := range signatures {
		sigResult, err := dse.verifySignature(signature, document)
		if err != nil {
			sigResult = &SignatureVerificationResult{
				SignatureID: signature.ID,
				IsValid:     false,
				Errors:      []string{err.Error()},
			}
		}

		result.Signatures = append(result.Signatures, sigResult)

		if sigResult.IsValid {
			result.ValidSignatures++
		} else {
			result.InvalidSignatures++
		}
	}

	// Overall validation
	result.AllSignaturesValid = (result.InvalidSignatures == 0) && (result.TotalSignatures > 0)
	result.IsValid = result.AllSignaturesValid && result.DocumentIntact

	return result, nil
}

// DocumentVerificationResult represents document verification results
type DocumentVerificationResult struct {
	DocumentID          uuid.UUID                      `json:"document_id"`
	DocumentHash        string                         `json:"document_hash"`
	DocumentIntact      bool                           `json:"document_intact"`
	TotalSignatures     int                            `json:"total_signatures"`
	ValidSignatures     int                            `json:"valid_signatures"`
	InvalidSignatures   int                            `json:"invalid_signatures"`
	AllSignaturesValid  bool                           `json:"all_signatures_valid"`
	IsValid             bool                           `json:"is_valid"`
	VerificationTime    time.Time                      `json:"verification_time"`
	Signatures          []*SignatureVerificationResult `json:"signatures"`
	Errors              []string                       `json:"errors,omitempty"`
}

// SignatureVerificationResult represents individual signature verification
type SignatureVerificationResult struct {
	SignatureID          uuid.UUID         `json:"signature_id"`
	SignerID             uuid.UUID         `json:"signer_id"`
	IsValid              bool              `json:"is_valid"`
	CertificateValid     bool              `json:"certificate_valid"`
	SignatureValid       bool              `json:"signature_valid"`
	TrustedTimeStamp     bool              `json:"trusted_timestamp"`
	RevocationStatus     RevocationStatus  `json:"revocation_status"`
	VerificationTime     time.Time         `json:"verification_time"`
	CertificateExpiry    time.Time         `json:"certificate_expiry"`
	Errors               []string          `json:"errors,omitempty"`
}

// verifySignature verifies a single digital signature
func (dse *DocumentSigningEngine) verifySignature(signature *DigitalSignature, document *SignableDocument) (*SignatureVerificationResult, error) {
	result := &SignatureVerificationResult{
		SignatureID:      signature.ID,
		SignerID:         signature.SignerID,
		VerificationTime: time.Now(),
	}

	// Prepare TTE verification request
	verifyReq := &VerifySignatureRequest{
		SignatureID:      signature.TTESignatureID,
		DocumentHash:     signature.DocumentHash,
		SignatureValue:   signature.SignatureValue,
		CertificateID:    signature.CertificateID.String(),
		VerifyTimestamp:  true,
		VerifyCertChain:  true,
	}

	// Verify through TTE service
	tteResponse, err := dse.tteService.VerifySignature(verifyReq)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("TTE verification failed: %v", err))
		return result, nil
	}

	// Map TTE response to result
	result.IsValid = tteResponse.IsValid
	result.CertificateValid = tteResponse.CertificateValid
	result.SignatureValid = tteResponse.SignatureValid
	result.TrustedTimeStamp = tteResponse.TrustedTimeStamp
	result.RevocationStatus = tteResponse.RevocationStatus

	if len(tteResponse.VerificationErrors) > 0 {
		result.Errors = append(result.Errors, tteResponse.VerificationErrors...)
	}

	// Update signature verification data
	signature.VerificationData = &VerificationData{
		IsValid:              tteResponse.IsValid,
		CertificateValid:     tteResponse.CertificateValid,
		SignatureValid:       tteResponse.SignatureValid,
		DocumentIntact:       tteResponse.DocumentIntact,
		TrustedTimeStamp:     tteResponse.TrustedTimeStamp,
		VerificationTime:     result.VerificationTime,
		VerificationErrors:   tteResponse.VerificationErrors,
		CertificateChain:     tteResponse.CertificateChain,
		RevocationStatus:     tteResponse.RevocationStatus,
		TTEVerificationData:  tteResponse.Metadata,
	}
	signature.IsVerified = true
	signature.UpdatedAt = time.Now()

	return result, nil
}

// verifySignatureInternal is used internally for immediate post-signing verification
func (dse *DocumentSigningEngine) verifySignatureInternal(signature *DigitalSignature, document *SignableDocument) (*VerificationData, error) {
	_, err := dse.verifySignature(signature, document)
	if err != nil {
		return nil, err
	}

	return signature.VerificationData, nil
}

// Helper Methods

// validateSigningRequest validates signing request parameters
func (dse *DocumentSigningEngine) validateSigningRequest(req *DocumentSigningRequest, document *SignableDocument, certificate *DigitalCertificate) error {
	if document == nil {
		return fmt.Errorf("document is required")
	}

	if certificate == nil {
		return fmt.Errorf("certificate is required")
	}

	if !certificate.IsValid() {
		return fmt.Errorf("certificate is not valid or has expired")
	}

	if certificate.UserID != req.SignerID {
		return fmt.Errorf("certificate does not belong to the specified signer")
	}

	// Check if already signed by this user
	for _, signerID := range document.CompletedSigners {
		if signerID == req.SignerID {
			return fmt.Errorf("document already signed by this user")
		}
	}

	// Validate signature position for visible signatures
	if req.VisibleSignature && req.Position != nil {
		if err := dse.validateSignaturePosition(req.Position, document); err != nil {
			return fmt.Errorf("invalid signature position: %w", err)
		}
	}

	return nil
}

// validateSignaturePosition validates signature position for visible signatures
func (dse *DocumentSigningEngine) validateSignaturePosition(position *SignaturePosition, document *SignableDocument) error {
	if position.Page < 1 {
		return fmt.Errorf("page number must be greater than 0")
	}

	if position.X < 0 || position.Y < 0 {
		return fmt.Errorf("position coordinates must be non-negative")
	}

	if position.Width <= 0 || position.Height <= 0 {
		return fmt.Errorf("signature dimensions must be positive")
	}

	// Additional PDF-specific validations could be added here
	return nil
}

// calculateFileHash calculates hash for a file
func (dse *DocumentSigningEngine) calculateFileHash(filePath string, algorithm HashAlgorithm) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	var hasher hash.Hash
	switch algorithm {
	case HashAlgorithmSHA256:
		hasher = sha256.New()
	case HashAlgorithmSHA384:
		hasher = sha512.New384()
	case HashAlgorithmSHA512:
		hasher = sha512.New()
	default:
		hasher = sha256.New()
	}

	if _, err := io.Copy(hasher, file); err != nil {
		return "", fmt.Errorf("failed to calculate hash: %w", err)
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}

// getMimeType determines MIME type from file extension
func (dse *DocumentSigningEngine) getMimeType(filePath string) string {
	ext := strings.ToLower(filepath.Ext(filePath))
	
	mimeTypes := map[string]string{
		".pdf":  "application/pdf",
		".doc":  "application/msword",
		".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		".txt":  "text/plain",
		".xml":  "application/xml",
		".json": "application/json",
	}

	if mimeType, exists := mimeTypes[ext]; exists {
		return mimeType
	}

	return "application/octet-stream"
}

// determineDocumentType determines document type from file and metadata
func (dse *DocumentSigningEngine) determineDocumentType(filePath string, metadata map[string]interface{}) DocumentType {
	// Check metadata first
	if docType, exists := metadata["document_type"]; exists {
		if typeStr, ok := docType.(string); ok {
			switch strings.ToUpper(typeStr) {
			case "RFC":
				return DocumentTypeRFC
			case "CONTRACT":
				return DocumentTypeContract
			case "AGREEMENT":
				return DocumentTypeAgreement
			case "CERTIFICATE":
				return DocumentTypeCertificate
			case "REPORT":
				return DocumentTypeReport
			case "MEMO":
				return DocumentTypeMemo
			}
		}
	}

	// Determine from filename
	filename := strings.ToUpper(filepath.Base(filePath))
	if strings.Contains(filename, "RFC") {
		return DocumentTypeRFC
	}
	if strings.Contains(filename, "CONTRACT") || strings.Contains(filename, "KONTRAK") {
		return DocumentTypeContract
	}
	if strings.Contains(filename, "AGREEMENT") || strings.Contains(filename, "PERJANJIAN") {
		return DocumentTypeAgreement
	}
	if strings.Contains(filename, "REPORT") || strings.Contains(filename, "LAPORAN") {
		return DocumentTypeReport
	}

	return DocumentTypeOther
}

// extractTitle extracts document title from file or metadata
func (dse *DocumentSigningEngine) extractTitle(filePath string, metadata map[string]interface{}) string {
	// Check metadata first
	if title, exists := metadata["title"]; exists {
		if titleStr, ok := title.(string); ok && titleStr != "" {
			return titleStr
		}
	}

	// Use filename without extension
	filename := filepath.Base(filePath)
	ext := filepath.Ext(filename)
	return strings.TrimSuffix(filename, ext)
}

// extractDescription extracts description from metadata
func (dse *DocumentSigningEngine) extractDescription(metadata map[string]interface{}) string {
	if description, exists := metadata["description"]; exists {
		if descStr, ok := description.(string); ok {
			return descStr
		}
	}
	return ""
}

// embedVisibleSignature embeds visible signature in PDF document
func (dse *DocumentSigningEngine) embedVisibleSignature(document *SignableDocument, signature *DigitalSignature, tteResponse *SignDocumentResponse) (string, error) {
	if dse.pdfProcessor == nil {
		return document.FilePath, fmt.Errorf("PDF processor not available")
	}

	// Generate signed document path
	dir := filepath.Dir(document.FilePath)
	ext := filepath.Ext(document.FilePath)
	basename := strings.TrimSuffix(filepath.Base(document.FilePath), ext)
	signedPath := filepath.Join(dir, fmt.Sprintf("%s_signed_%s%s", basename, signature.ID.String()[:8], ext))

	// Use PDF processor to embed signature
	err := dse.pdfProcessor.EmbedSignature(document.FilePath, signedPath, signature, tteResponse)
	if err != nil {
		return document.FilePath, fmt.Errorf("failed to embed visible signature: %w", err)
	}

	return signedPath, nil
}

// Bulk Operations

// BulkSigningRequest represents bulk document signing
type BulkSigningRequest struct {
	Documents []DocumentSigningRequest `json:"documents"`
	SignerID  uuid.UUID                `json:"signer_id"`
	CertificateID uuid.UUID             `json:"certificate_id"`
}

// BulkSigningResult represents bulk signing results
type BulkSigningResult struct {
	Success     bool                   `json:"success"`
	Total       int                    `json:"total"`
	Successful  int                    `json:"successful"`
	Failed      int                    `json:"failed"`
	Results     []SignDocumentResult   `json:"results"`
}

// BulkSignDocuments signs multiple documents
func (dse *DocumentSigningEngine) BulkSignDocuments(req *BulkSigningRequest, documents []*SignableDocument, certificate *DigitalCertificate) (*BulkSigningResult, error) {
	result := &BulkSigningResult{
		Total:   len(req.Documents),
		Results: make([]SignDocumentResult, 0, len(req.Documents)),
	}

	for i, docReq := range req.Documents {
		if i >= len(documents) {
			break
		}

		signResult, err := dse.SignDocument(&docReq, documents[i], certificate)
		if err != nil || !signResult.Success {
			result.Failed++
		} else {
			result.Successful++
		}

		result.Results = append(result.Results, *signResult)
	}

	result.Success = result.Failed == 0
	return result, nil
}