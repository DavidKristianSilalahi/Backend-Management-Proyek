package digital_signature

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

// DocumentStorageService handles document file storage operations
type DocumentStorageService struct {
	basePath    string
	maxFileSize int64
}

// NewDocumentStorageService creates a new document storage service
func NewDocumentStorageService(basePath string, maxFileSize int64) *DocumentStorageService {
	// Create base directory if it doesn't exist
	if err := os.MkdirAll(basePath, 0755); err != nil {
		// Log error but continue
	}

	return &DocumentStorageService{
		basePath:    basePath,
		maxFileSize: maxFileSize,
	}
}

// StoreDocument stores a document file and returns the stored path
func (dss *DocumentStorageService) StoreDocument(sourceFile io.Reader, filename string, entityType string, entityID uuid.UUID) (string, error) {
	// Create directory structure: basePath/entityType/year/month/
	now := time.Now()
	subDir := filepath.Join(entityType, fmt.Sprintf("%d", now.Year()), fmt.Sprintf("%02d", now.Month()))
	fullDir := filepath.Join(dss.basePath, subDir)
	
	if err := os.MkdirAll(fullDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	// Generate unique filename
	ext := filepath.Ext(filename)
	baseName := filename[:len(filename)-len(ext)]
	uniqueFilename := fmt.Sprintf("%s_%s_%d%s", baseName, entityID.String()[:8], now.Unix(), ext)
	
	fullPath := filepath.Join(fullDir, uniqueFilename)

	// Create and write file
	destFile, err := os.Create(fullPath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer destFile.Close()

	// Copy with size limit
	written, err := io.CopyN(destFile, sourceFile, dss.maxFileSize)
	if err != nil && err != io.EOF {
		os.Remove(fullPath) // Cleanup on error
		return "", fmt.Errorf("failed to write file: %w", err)
	}

	if written == dss.maxFileSize {
		os.Remove(fullPath) // Cleanup on error
		return "", fmt.Errorf("file size exceeds maximum allowed size of %d bytes", dss.maxFileSize)
	}

	return fullPath, nil
}

// GetDocument retrieves a document file
func (dss *DocumentStorageService) GetDocument(filePath string) (io.ReadCloser, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open document: %w", err)
	}
	return file, nil
}

// DeleteDocument deletes a document file
func (dss *DocumentStorageService) DeleteDocument(filePath string) error {
	return os.Remove(filePath)
}

// PDFProcessor handles PDF-specific operations for digital signatures
type PDFProcessor struct {
	tempDir string
}

// NewPDFProcessor creates a new PDF processor
func NewPDFProcessor(tempDir string) *PDFProcessor {
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		// Log error but continue
	}

	return &PDFProcessor{
		tempDir: tempDir,
	}
}

// EmbedSignature embeds a visible signature into a PDF document
func (pp *PDFProcessor) EmbedSignature(inputPath, outputPath string, signature *DigitalSignature, tteResponse *SignDocumentResponse) error {
	// For now, this is a placeholder implementation
	// In a real implementation, you would use a PDF library like:
	// - github.com/unidoc/unipdf
	// - github.com/jung-kurt/gofpdf
	// - Call external tools like pdftk, qpdf, etc.

	// Simple copy for now (visible signature would be embedded by TTE service)
	return pp.copyFile(inputPath, outputPath)
}

// ExtractText extracts text content from PDF for indexing/searching
func (pp *PDFProcessor) ExtractText(filePath string) (string, error) {
	// Placeholder implementation
	// Would use PDF libraries to extract text
	return "", fmt.Errorf("PDF text extraction not implemented")
}

// GetPageCount returns the number of pages in PDF
func (pp *PDFProcessor) GetPageCount(filePath string) (int, error) {
	// Placeholder implementation
	// Would use PDF libraries to get page count
	return 1, nil
}

// ValidateSignaturePosition validates if signature position is within page bounds
func (pp *PDFProcessor) ValidateSignaturePosition(filePath string, position *SignaturePosition) error {
	pageCount, err := pp.GetPageCount(filePath)
	if err != nil {
		return fmt.Errorf("failed to get page count: %w", err)
	}

	if position.Page > pageCount {
		return fmt.Errorf("page %d does not exist (document has %d pages)", position.Page, pageCount)
	}

	// Additional validations would be added here based on actual page dimensions
	return nil
}

// copyFile copies a file from source to destination
func (pp *PDFProcessor) copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	if err != nil {
		return fmt.Errorf("failed to copy file: %w", err)
	}

	return destFile.Sync()
}