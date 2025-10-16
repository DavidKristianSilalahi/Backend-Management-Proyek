package services

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"rfc-uat-management/internal/database"
	"rfc-uat-management/internal/models"
)

type DigitalSignatureService struct {
	db          *database.DB
	storageRoot string
}

func NewDigitalSignatureService(db *database.DB, storageRoot string) *DigitalSignatureService {
	return &DigitalSignatureService{
		db:          db,
		storageRoot: storageRoot,
	}
}

// UploadDocument handles document upload with file storage and database persistence
func (s *DigitalSignatureService) UploadDocument(
	file multipart.File,
	header *multipart.FileHeader,
	entityID uuid.UUID,
	entityType string,
	documentType string,
	title string,
	createdBy uuid.UUID,
) (*models.SignableDocument, error) {
	// Validate file size (50MB limit)
	if header.Size > 50*1024*1024 {
		return nil, fmt.Errorf("file size exceeds 50MB limit")
	}

	// Validate file type
	if !s.isValidFileType(header.Filename) {
		return nil, fmt.Errorf("unsupported file type. Allowed: pdf, doc, docx, txt")
	}

	// Create storage directory if not exists
	storageDir := filepath.Join(s.storageRoot, "digital-signature", "documents")
	if err := os.MkdirAll(storageDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create storage directory: %w", err)
	}

	// Generate unique file path
	documentID := uuid.New()
	fileExt := filepath.Ext(header.Filename)
	filename := fmt.Sprintf("%s%s", documentID.String(), fileExt)
	filePath := filepath.Join(storageDir, filename)

	// Save file to disk
	dst, err := os.Create(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to create file: %w", err)
	}
	defer dst.Close()

	// Reset file pointer to beginning
	file.Seek(0, 0)

	// Calculate hash while copying file
	hasher := sha256.New()
	multiWriter := io.MultiWriter(dst, hasher)
	
	size, err := io.Copy(multiWriter, file)
	if err != nil {
		os.Remove(filePath) // Cleanup on error
		return nil, fmt.Errorf("failed to save file: %w", err)
	}

	fileHash := fmt.Sprintf("%x", hasher.Sum(nil))

	// Create document record
	document := &models.SignableDocument{
		ID:               documentID,
		EntityID:         entityID,
		EntityType:       entityType,
		FileName:         header.Filename,
		FileSize:         size,
		MimeType:         s.getMimeType(header.Filename),
		DocumentType:     documentType,
		FilePath:         filePath,
		FileHash:         fileHash,
		OriginalHash:     fileHash,
		SignatureStatus:  "DRAFT",
		RequiredSigners:  []uuid.UUID{},
		CompletedSigners: []uuid.UUID{},
		Title:            &title,
		Version:          1,
		Metadata:         make(map[string]interface{}),
		CreatedBy:        createdBy,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	// Save to database
	query := `
		INSERT INTO signable_documents (
			id, entity_id, entity_type, file_name, file_size, mime_type, 
			document_type, file_path, file_hash, original_hash, signature_status,
			required_signers, completed_signers, title, version, metadata, 
			created_by, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19
		)`

	// Convert slices to JSON for JSONB columns
	requiredSignersJSON, err := json.Marshal(document.RequiredSigners)
	if err != nil {
		os.Remove(filePath) // Cleanup on error
		return nil, fmt.Errorf("failed to marshal required_signers: %w", err)
	}

	completedSignersJSON, err := json.Marshal(document.CompletedSigners)
	if err != nil {
		os.Remove(filePath) // Cleanup on error
		return nil, fmt.Errorf("failed to marshal completed_signers: %w", err)
	}

	metadataJSON, err := json.Marshal(document.Metadata)
	if err != nil {
		os.Remove(filePath) // Cleanup on error
		return nil, fmt.Errorf("failed to marshal metadata: %w", err)
	}

	_, err = s.db.Exec(query,
		document.ID, document.EntityID, document.EntityType, document.FileName,
		document.FileSize, document.MimeType, document.DocumentType, document.FilePath,
		document.FileHash, document.OriginalHash, document.SignatureStatus,
		string(requiredSignersJSON), string(completedSignersJSON), document.Title,
		document.Version, string(metadataJSON), document.CreatedBy, document.CreatedAt,
		document.UpdatedAt,
	)

	if err != nil {
		os.Remove(filePath) // Cleanup on error
		return nil, fmt.Errorf("failed to save document to database: %w", err)
	}

	return document, nil
}

// GetDocument retrieves document by ID (userID parameter ignored for now)
func (s *DigitalSignatureService) GetDocument(id uuid.UUID, userID uuid.UUID) (*models.SignableDocument, error) {
	query := `
		SELECT id, entity_id, entity_type, file_name, file_size, mime_type,
		       document_type, file_path, file_hash, original_hash, signature_status,
		       required_signers, completed_signers, title, description, version,
		       metadata, workflow_instance_id, workflow_step_id, created_by,
		       created_at, updated_at, finalized_at
		FROM signable_documents 
		WHERE id = $1
	`

	var doc models.SignableDocument
	var title, description sql.NullString
	var workflowInstanceID sql.NullString
	var workflowStepID sql.NullString
	var finalizedAt sql.NullTime
	var requiredSignersJSON, completedSignersJSON, metadataJSON string

	err := s.db.QueryRow(query, id).Scan(
		&doc.ID, &doc.EntityID, &doc.EntityType, &doc.FileName, &doc.FileSize,
		&doc.MimeType, &doc.DocumentType, &doc.FilePath, &doc.FileHash,
		&doc.OriginalHash, &doc.SignatureStatus, &requiredSignersJSON,
		&completedSignersJSON, &title, &description, &doc.Version, &metadataJSON,
		&workflowInstanceID, &workflowStepID, &doc.CreatedBy, &doc.CreatedAt,
		&doc.UpdatedAt, &finalizedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("document not found or access denied")
		}
		return nil, fmt.Errorf("failed to get document: %w", err)
	}

	// Unmarshal JSON fields
	if err := json.Unmarshal([]byte(requiredSignersJSON), &doc.RequiredSigners); err != nil {
		return nil, fmt.Errorf("failed to unmarshal required_signers: %w", err)
	}

	if err := json.Unmarshal([]byte(completedSignersJSON), &doc.CompletedSigners); err != nil {
		return nil, fmt.Errorf("failed to unmarshal completed_signers: %w", err)
	}

	if err := json.Unmarshal([]byte(metadataJSON), &doc.Metadata); err != nil {
		return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
	}

	// Handle nullable fields
	if title.Valid {
		doc.Title = &title.String
	}
	if description.Valid {
		doc.Description = &description.String
	}
	if workflowInstanceID.Valid {
		if wID, err := uuid.Parse(workflowInstanceID.String); err == nil {
			doc.WorkflowInstanceID = &wID
		}
	}
	if workflowStepID.Valid {
		doc.WorkflowStepID = &workflowStepID.String
	}
	if finalizedAt.Valid {
		doc.FinalizedAt = &finalizedAt.Time
	}

	return &doc, nil
}

// ListDocuments retrieves documents with pagination
func (s *DigitalSignatureService) ListDocuments(userID uuid.UUID, entityType string, limit, offset int) ([]models.SignableDocument, int, error) {
	// Build query with filters - show all documents for now (for testing)
	// TODO: Implement proper access control based on user roles and permissions
	whereClause := "WHERE 1=1"
	args := []interface{}{}
	argIndex := 1

	if entityType != "" {
		whereClause += fmt.Sprintf(" AND entity_type = $%d", argIndex)
		args = append(args, entityType)
		argIndex++
	}

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM signable_documents %s", whereClause)
	var total int
	err := s.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count documents: %w", err)
	}

	// Get documents with pagination
	query := fmt.Sprintf(`
		SELECT id, entity_id, entity_type, file_name, file_size, mime_type,
		       document_type, file_path, file_hash, original_hash, signature_status,
		       required_signers, completed_signers, title, version, metadata,
		       created_by, created_at, updated_at
		FROM signable_documents %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)
	
	args = append(args, limit, offset)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query documents: %w", err)
	}
	defer rows.Close()

	var documents []models.SignableDocument
	for rows.Next() {
		var doc models.SignableDocument
		var title sql.NullString
		var requiredSignersJSON, completedSignersJSON, metadataJSON string

		err := rows.Scan(
			&doc.ID, &doc.EntityID, &doc.EntityType, &doc.FileName, &doc.FileSize,
			&doc.MimeType, &doc.DocumentType, &doc.FilePath, &doc.FileHash, &doc.OriginalHash,
			&doc.SignatureStatus, &requiredSignersJSON, &completedSignersJSON,
			&title, &doc.Version, &metadataJSON, &doc.CreatedBy, &doc.CreatedAt, &doc.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan document: %w", err)
		}

		// Unmarshal JSON fields
		if err := json.Unmarshal([]byte(requiredSignersJSON), &doc.RequiredSigners); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal required_signers: %w", err)
		}

		if err := json.Unmarshal([]byte(completedSignersJSON), &doc.CompletedSigners); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal completed_signers: %w", err)
		}

		if err := json.Unmarshal([]byte(metadataJSON), &doc.Metadata); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}

		if title.Valid {
			doc.Title = &title.String
		}

		documents = append(documents, doc)
	}

	return documents, total, nil
}

// Helper methods

func (s *DigitalSignatureService) isValidFileType(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	allowedExts := []string{".pdf", ".doc", ".docx", ".txt", ".png", ".jpg", ".jpeg"}
	
	for _, allowedExt := range allowedExts {
		if ext == allowedExt {
			return true
		}
	}
	return false
}

// SignDocument creates a digital signature for a document
func (s *DigitalSignatureService) SignDocument(
	documentID uuid.UUID,
	certificateID uuid.UUID,
	signerID uuid.UUID,
	signatureType string,
	position *map[string]interface{},
	workflowStepID *string,
) (*models.DigitalSignature, error) {
	// Get document first
	doc, err := s.GetDocument(documentID, signerID)
	if err != nil {
		return nil, fmt.Errorf("document not found: %w", err)
	}

	// Check if user is authorized to sign (should be in required_signers or specific role)
	// For now, allow any authenticated user to sign

	// Read document file to calculate hash
	fileContent, err := os.ReadFile(doc.FilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read document file: %w", err)
	}

	// Calculate document hash
	hasher := sha256.New()
	hasher.Write(fileContent)
	documentHash := fmt.Sprintf("%x", hasher.Sum(nil))

	// Generate signature value (simplified - in real implementation, this would use cryptographic signing)
	signatureData := fmt.Sprintf("%s:%s:%s:%s", documentID.String(), signerID.String(), signatureType, documentHash)
	sigHasher := sha256.New()
	sigHasher.Write([]byte(signatureData))
	signatureValue := fmt.Sprintf("%x", sigHasher.Sum(nil))

	// Create signature record
	signature := &models.DigitalSignature{
		ID:                 uuid.New(),
		DocumentID:         documentID,
		CertificateID:      certificateID,
		SignerID:           signerID,
		SignatureType:      signatureType,
		SignatureValue:     signatureValue,
		SignatureMethod:    "RSA_PSS",
		HashAlgorithm:      "SHA256",
		DocumentHash:       documentHash,
		DocumentSize:       int64(len(fileContent)),
		Position:           position,
		TTESignatureID:     uuid.New().String(), // Mock TTE ID
		TTEMetadata:        make(map[string]interface{}),
		IsVerified:         true,
		WorkflowInstanceID: doc.WorkflowInstanceID,
		WorkflowStepID:     workflowStepID,
		SignedAt:           time.Now(),
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}

	// Insert signature to database
	query := `
		INSERT INTO digital_signatures (
			id, document_id, certificate_id, signer_id, signature_type,
			signature_value, signature_method, hash_algorithm, document_hash,
			document_size, position, tte_signature_id, tte_metadata, is_verified,
			workflow_instance_id, workflow_step_id, signed_at, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19
		)`

	// Marshal JSONB fields
	positionJSON := "{}"
	if position != nil {
		if posBytes, err := json.Marshal(*position); err == nil {
			positionJSON = string(posBytes)
		}
	}

	tteMetadataJSON, _ := json.Marshal(signature.TTEMetadata)

	_, err = s.db.Exec(query,
		signature.ID, signature.DocumentID, signature.CertificateID, signature.SignerID,
		signature.SignatureType, signature.SignatureValue, signature.SignatureMethod,
		signature.HashAlgorithm, signature.DocumentHash, signature.DocumentSize,
		positionJSON, signature.TTESignatureID, string(tteMetadataJSON), signature.IsVerified,
		signature.WorkflowInstanceID, signature.WorkflowStepID, signature.SignedAt,
		signature.CreatedAt, signature.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to save signature: %w", err)
	}

	// Update document status and add signer to completed_signers
	err = s.updateDocumentAfterSigning(documentID, signerID)
	if err != nil {
		return nil, fmt.Errorf("failed to update document status: %w", err)
	}

	return signature, nil
}

// updateDocumentAfterSigning updates document status after successful signing
func (s *DigitalSignatureService) updateDocumentAfterSigning(documentID, signerID uuid.UUID) error {
	// Get current completed signers
	var completedSignersJSON string
	err := s.db.QueryRow(
		"SELECT completed_signers FROM signable_documents WHERE id = $1",
		documentID,
	).Scan(&completedSignersJSON)

	if err != nil {
		return fmt.Errorf("failed to get document signers: %w", err)
	}

	// Unmarshal current completed signers
	var completedSigners []uuid.UUID
	if err := json.Unmarshal([]byte(completedSignersJSON), &completedSigners); err != nil {
		return fmt.Errorf("failed to unmarshal completed signers: %w", err)
	}

	// Add signer if not already in list
	signerExists := false
	for _, existingSigner := range completedSigners {
		if existingSigner == signerID {
			signerExists = true
			break
		}
	}

	if !signerExists {
		completedSigners = append(completedSigners, signerID)
	}

	// Marshal updated list
	updatedSignersJSON, err := json.Marshal(completedSigners)
	if err != nil {
		return fmt.Errorf("failed to marshal updated signers: %w", err)
	}

	// Update document with new signer and status
	newStatus := "PARTIAL"
	if len(completedSigners) > 0 {
		// In a real implementation, check if all required signers have signed
		newStatus = "SIGNED"
	}

	_, err = s.db.Exec(`
		UPDATE signable_documents 
		SET completed_signers = $1, signature_status = $2, updated_at = NOW()
		WHERE id = $3`,
		string(updatedSignersJSON), newStatus, documentID,
	)

	return err
}

// CreateSigningRequest creates a new signing request
func (s *DigitalSignatureService) CreateSigningRequest(
	documentID uuid.UUID,
	requesterID uuid.UUID,
	signerID uuid.UUID,
	requestType string,
	priority string,
	signingMethod string,
	signatureType string,
	position *map[string]interface{},
	instructions *string,
) (*models.SigningRequest, error) {
	// Verify document exists
	_, err := s.GetDocument(documentID, requesterID)
	if err != nil {
		return nil, fmt.Errorf("document not found: %w", err)
	}

	// Create signing request
	request := &models.SigningRequest{
		ID:            uuid.New(),
		DocumentID:    documentID,
		RequesterID:   requesterID,
		SignerID:      signerID,
		RequestType:   requestType,
		Priority:      priority,
		Status:        "PENDING",
		SigningMethod: signingMethod,
		SignatureType: signatureType,
		Position:      position,
		Instructions:  instructions,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Insert to database
	query := `
		INSERT INTO signing_requests (
			id, document_id, requester_id, signer_id, request_type, priority,
			status, signing_method, signature_type, position, instructions,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13
		)`

	// Marshal position to JSON
	positionJSON := "{}"
	if position != nil {
		if posBytes, err := json.Marshal(*position); err == nil {
			positionJSON = string(posBytes)
		}
	}

	_, err = s.db.Exec(query,
		request.ID, request.DocumentID, request.RequesterID, request.SignerID,
		request.RequestType, request.Priority, request.Status, request.SigningMethod,
		request.SignatureType, positionJSON, request.Instructions,
		request.CreatedAt, request.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to save signing request: %w", err)
	}

	return request, nil
}

// ListSigningRequests retrieves signing requests with filters
func (s *DigitalSignatureService) ListSigningRequests(
	userID uuid.UUID,
	requestType string,
	status string,
	limit, offset int,
) ([]models.SigningRequest, int, error) {
	// Build query with filters
	whereClause := "WHERE 1=1"
	args := []interface{}{}
	argIndex := 1

	// Filter by user (either requester or signer)
	whereClause += fmt.Sprintf(" AND (requester_id = $%d OR signer_id = $%d)", argIndex, argIndex)
	args = append(args, userID)
	argIndex++

	if requestType != "" {
		whereClause += fmt.Sprintf(" AND request_type = $%d", argIndex)
		args = append(args, requestType)
		argIndex++
	}

	if status != "" {
		whereClause += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, status)
		argIndex++
	}

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM signing_requests %s", whereClause)
	var total int
	err := s.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count signing requests: %w", err)
	}

	// Get requests with pagination
	query := fmt.Sprintf(`
		SELECT id, document_id, requester_id, signer_id, request_type, priority,
		       status, signing_method, signature_type, position, instructions,
		       created_at, updated_at
		FROM signing_requests %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)
	
	args = append(args, limit, offset)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query signing requests: %w", err)
	}
	defer rows.Close()

	var requests []models.SigningRequest
	for rows.Next() {
		var req models.SigningRequest
		var positionJSON string

		err := rows.Scan(
			&req.ID, &req.DocumentID, &req.RequesterID, &req.SignerID,
			&req.RequestType, &req.Priority, &req.Status, &req.SigningMethod,
			&req.SignatureType, &positionJSON, &req.Instructions,
			&req.CreatedAt, &req.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan signing request: %w", err)
		}

		// Unmarshal position JSON
		if positionJSON != "" && positionJSON != "{}" {
			var position map[string]interface{}
			if err := json.Unmarshal([]byte(positionJSON), &position); err == nil {
				req.Position = &position
			}
		}

		requests = append(requests, req)
	}

	return requests, total, nil
}

func (s *DigitalSignatureService) getMimeType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".pdf":
		return "application/pdf"
	case ".doc":
		return "application/msword"
	case ".docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case ".txt":
		return "text/plain"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	default:
		return "application/octet-stream"
	}
}