// Helper utilities for digital signature handlers
// Package: internal/handlers/digital_signature_helpers.go

package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Response utilities for consistency with existing codebase

// ErrorResponse represents an error response
type ErrorResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Error   string `json:"error,omitempty"`
}

// SuccessResponse represents a success response
type SuccessResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Message string      `json:"message,omitempty"`
}

// sendError sends an error response
func sendError(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, ErrorResponse{
		Success: false,
		Message: message,
	})
}

// sendSuccess sends a success response
func sendSuccess(c *gin.Context, data interface{}) {
	c.JSON(200, SuccessResponse{
		Success: true,
		Data:    data,
	})
}

// Auth utilities - simplified versions

// getUserIDFromContext gets user ID from context (simplified)
func getUserIDFromContext(c *gin.Context) uuid.UUID {
	// This should extract user ID from JWT token or session
	// For testing purposes, return admin user ID
	if userIDStr, exists := c.Get("user_id"); exists {
		if userID, ok := userIDStr.(uuid.UUID); ok {
			return userID
		}
	}
	// Temporary: Return admin user ID for testing
	adminID, _ := uuid.Parse("fcd6b00f-9da5-4976-8b7e-d043d40e8bc8")
	return adminID
}

// hasRole checks if user has a specific role (simplified)
func hasRole(c *gin.Context, role string) bool {
	// This should check user roles from context
	// For now, return false - this needs proper implementation
	if roles, exists := c.Get("user_roles"); exists {
		if roleList, ok := roles.([]string); ok {
			for _, r := range roleList {
				if r == role {
					return true
				}
			}
		}
	}
	return false
}

// getUserFromContext gets user from context (simplified)
func getUserFromContext(c *gin.Context) interface{} {
	// This should return user object from context
	// For now, return nil - this needs proper implementation
	if user, exists := c.Get("user"); exists {
		return user
	}
	return nil
}

// Validation utilities

// formatValidationError formats validation error messages
func formatValidationError(err error) string {
	// This should format validation errors properly
	// For now, just return the error message
	return err.Error()
}