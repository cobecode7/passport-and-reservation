package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"
)

// AppError represents an application error
type AppError struct {
	Code    int
	Message string
	Err     error
}

// Error returns the error message
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// StatusCode returns the HTTP status code
func (e *AppError) StatusCode() int {
	return e.Code
}

// NewAppError creates a new application error
func NewAppError(code int, message string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// ErrorType represents different types of errors
type ErrorType string

const (
	// Error types
	ErrValidation ErrorType = "validation_error"
	ErrDatabase   ErrorType = "database_error"
	ErrAuth       ErrorType = "auth_error"
	ErrNotFound   ErrorType = "not_found_error"
	ErrInternal   ErrorType = "internal_error"
	ErrForbidden  ErrorType = "forbidden_error"
)

// ErrorHandler handles errors with additional context
type ErrorHandler struct{}

// NewErrorHandler creates a new error handler
func NewErrorHandler() *ErrorHandler {
	return &ErrorHandler{}
}

// HandleError logs and formats errors appropriately
func (h *ErrorHandler) HandleError(w http.ResponseWriter, r *http.Request, err error) {
	// Log the error with context
	ErrorWithFields("Request error", map[string]interface{}{
		"method": r.Method,
		"url":    r.URL.Path,
		"error":  err.Error(),
		"remote_addr": r.RemoteAddr,
	})
	
	// Format error response
	w.Header().Set("Content-Type", "application/json")
	
	var appErr *AppError
	if aerr, ok := err.(*AppError); ok {
		appErr = aerr
	} else {
		// If it's not an AppError, treat as internal error
		appErr = &AppError{
			Code:    http.StatusInternalServerError,
			Message: "An internal error occurred",
			Err:     err,
		}
	}
	
	w.WriteHeader(appErr.StatusCode())
	
	// In production, don't expose internal error details
	response := map[string]interface{}{
		"error": appErr.Message,
	}
	
	// Only include full error in development
	if !isProduction() {
		if appErr.Err != nil {
			response["details"] = appErr.Err.Error()
		}
	}
	
	// Add request ID for tracking
	requestID := r.Header.Get("X-Request-ID")
	if requestID != "" {
		response["request_id"] = requestID
	}
	
	// Log error with stack trace in development
	if !isProduction() {
		stackTrace := getStackTrace()
		response["stack_trace"] = stackTrace
	}
	
	json.NewEncoder(w).Encode(response)
}

// isProduction checks if running in production environment
func isProduction() bool {
	// This would typically check environment variables
	// For now, we'll return false to allow debugging
	return false
}

// getStackTrace returns the current stack trace
func getStackTrace() string {
	buf := make([]byte, 1024)
	for {
		n := runtime.Stack(buf, false)
		if n < len(buf) {
			buf = buf[:n]
			break
		}
		buf = make([]byte, 2*len(buf))
	}
	return string(buf)
}

// RecoveryMiddleware provides panic recovery
func RecoveryMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				// Log the panic
				ErrorWithFields("Panic recovered", map[string]interface{}{
					"method":      r.Method,
					"url":         r.URL.Path,
					"error":       err,
					"stack_trace": getStackTrace(),
					"remote_addr": r.RemoteAddr,
				})
				
				// Return a 500 error
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(map[string]interface{}{
					"error": "Internal server error",
				})
			}
		}()
		
		next(w, r)
	}
}

// ValidationErrorResponse creates a standard validation error response
func ValidationErrorResponse(w http.ResponseWriter, errors []ValidationError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnprocessableEntity)
	
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error": "Validation failed",
		"details": errors,
	})
}

// NotFoundErrorResponse creates a standard not found error response
func NotFoundErrorResponse(w http.ResponseWriter, resource string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error": fmt.Sprintf("%s not found", resource),
	})
}

// ForbiddenErrorResponse creates a standard forbidden error response
func ForbiddenErrorResponse(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusForbidden)
	
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error": "Access forbidden",
	})
}

// InternalServerErrorResponse creates a standard internal error response
func InternalServerErrorResponse(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error": "Internal server error",
	})
}