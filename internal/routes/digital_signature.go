// Digital Signature Routes Configuration
// Package: internal/routes/digital_signature.go

package routes

import (
	"github.com/gin-gonic/gin"
	"rfc-uat-management/internal/config"
	"rfc-uat-management/internal/handlers"
	"rfc-uat-management/internal/middleware"
)

// SetupDigitalSignatureRoutes sets up all digital signature related routes
func SetupDigitalSignatureRoutes(api *gin.RouterGroup, handler *handlers.DigitalSignatureHandler, cfg *config.Config) {
	// Digital signature routes group
	dsGroup := api.Group("/digital-signature")
	// dsGroup.Use(middleware.AuthMiddleware(cfg)) // Temporarily disabled for testing

	// Certificate Management Routes
	certificateGroup := dsGroup.Group("/certificates")
	{
		certificateGroup.POST("", handler.CreateCertificate)                    // POST /api/v1/digital-signature/certificates
		certificateGroup.GET("", handler.GetCertificates)                      // GET /api/v1/digital-signature/certificates
		certificateGroup.GET("/:id", handler.GetCertificate)                   // GET /api/v1/digital-signature/certificates/{id}
		certificateGroup.PUT("/:id/revoke", handler.RevokeCertificate)         // PUT /api/v1/digital-signature/certificates/{id}/revoke
	}

	// Document Management Routes
	documentGroup := dsGroup.Group("/documents")
	{
		documentGroup.POST("", handler.UploadDocument)                         // POST /api/v1/digital-signature/documents
		documentGroup.GET("", handler.GetDocuments)                           // GET /api/v1/digital-signature/documents
		documentGroup.GET("/:id", handler.GetDocument)                        // GET /api/v1/digital-signature/documents/{id}
		documentGroup.POST("/:id/sign", handler.SignDocument)                 // POST /api/v1/digital-signature/documents/{id}/sign
		documentGroup.GET("/:id/verify", handler.VerifyDocument)              // GET /api/v1/digital-signature/documents/{id}/verify
	}

	// Signing Request Management Routes
	requestGroup := dsGroup.Group("/signing-requests")
	{
		requestGroup.POST("", handler.CreateSigningRequest)                    // POST /api/v1/digital-signature/signing-requests
		requestGroup.GET("", handler.GetSigningRequests)                      // GET /api/v1/digital-signature/signing-requests
		requestGroup.PUT("/:id/respond", handler.RespondToSigningRequest)     // PUT /api/v1/digital-signature/signing-requests/{id}/respond
	}

	// Signature Verification Routes
	signatureGroup := dsGroup.Group("/signatures")
	{
		signatureGroup.GET("/:id/verify", handler.VerifySignature)            // GET /api/v1/digital-signature/signatures/{id}/verify
	}

	// Admin Routes (require admin role)
	adminGroup := dsGroup.Group("/admin")
	adminGroup.Use(middleware.RoleMiddleware("admin"))
	{
		// Certificate management for admins
		adminGroup.GET("/certificates", handler.GetCertificates)              // GET /api/v1/digital-signature/admin/certificates
		adminGroup.PUT("/certificates/:id/revoke", handler.RevokeCertificate) // PUT /api/v1/digital-signature/admin/certificates/{id}/revoke
		
		// Document management for admins
		adminGroup.GET("/documents", handler.GetDocuments)                    // GET /api/v1/digital-signature/admin/documents
		adminGroup.GET("/documents/:id", handler.GetDocument)                 // GET /api/v1/digital-signature/admin/documents/{id}
		
		// Signing request management for admins
		adminGroup.GET("/signing-requests", handler.GetSigningRequests)       // GET /api/v1/digital-signature/admin/signing-requests
		
		// Audit and monitoring endpoints (to be implemented)
		// adminGroup.GET("/audit-logs", handler.GetAuditLogs)                // GET /api/v1/digital-signature/admin/audit-logs
		// adminGroup.GET("/statistics", handler.GetStatistics)               // GET /api/v1/digital-signature/admin/statistics
	}
}

// SetupDigitalSignaturePublicRoutes sets up public digital signature routes (no authentication required)
func SetupDigitalSignaturePublicRoutes(api *gin.RouterGroup, handler *handlers.DigitalSignatureHandler) {
	// Public verification routes (for external verification)
	publicGroup := api.Group("/public/digital-signature")
	{
		// Public document verification (no auth required for transparency)
		publicGroup.GET("/documents/:id/verify", handler.VerifyDocument)      // GET /api/v1/public/digital-signature/documents/{id}/verify
		publicGroup.GET("/signatures/:id/verify", handler.VerifySignature)    // GET /api/v1/public/digital-signature/signatures/{id}/verify
	}
}