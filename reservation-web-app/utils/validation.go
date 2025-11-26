package utils

import (
	"fmt"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// ValidationError represents a validation error
type ValidationError struct {
	Field   string
	Message string
}

// Error returns the error message
func (e ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// Validator provides validation functions
type Validator struct {
	Errors []ValidationError
}

// NewValidator creates a new validator instance
func NewValidator() *Validator {
	return &Validator{
		Errors: make([]ValidationError, 0),
	}
}

// HasErrors returns true if there are validation errors
func (v *Validator) HasErrors() bool {
	return len(v.Errors) > 0
}

// AddError adds a validation error
func (v *Validator) AddError(field, message string) {
	v.Errors = append(v.Errors, ValidationError{Field: field, Message: message})
}

// Check adds an error if the condition is false
func (v *Validator) Check(condition bool, field, message string) {
	if !condition {
		v.AddError(field, message)
	}
}

// ValidEmail validates an email address
func (v *Validator) ValidEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

// ValidPhone validates a phone number (basic validation)
func (v *Validator) ValidPhone(phone string) bool {
	re := regexp.MustCompile(`^[\+]?[1-9][\d]{0,15}$`)
	return re.MatchString(strings.ReplaceAll(phone, " ", ""))
}

// ValidURL validates a URL
func (v *Validator) ValidURL(uri string) bool {
	_, err := url.ParseRequestURI(uri)
	return err == nil
}

// MinLength checks if a string has a minimum length
func (v *Validator) MinLength(s string, n int) bool {
	return len(strings.TrimSpace(s)) >= n
}

// MaxLength checks if a string has a maximum length
func (v *Validator) MaxLength(s string, n int) bool {
	return len(strings.TrimSpace(s)) <= n
}

// Between checks if a value is between two values (inclusive)
func (v *Validator) Between(value, min, max int) bool {
	return value >= min && value <= max
}

// In checks if a value is in a list of valid values
func (v *Validator) In(value string, list ...string) bool {
	for _, item := range list {
		if value == item {
			return true
		}
	}
	return false
}

// MatchesPattern checks if a string matches a regular expression pattern
func (v *Validator) MatchesPattern(s, pattern string) bool {
	re := regexp.MustCompile(pattern)
	return re.MatchString(s)
}

// SanitizeString removes potentially dangerous characters
func (v *Validator) SanitizeString(s string) string {
	// Remove potentially dangerous characters
	re := regexp.MustCompile(`<.*?>`) // Remove HTML tags
	s = re.ReplaceAllString(s, "")
	
	// Additional sanitization can be added here
	return strings.TrimSpace(s)
}

// ValidDate validates a date string in YYYY-MM-DD format
func (v *Validator) ValidDate(dateStr string) bool {
	_, err := time.Parse("2006-01-02", dateStr)
	return err == nil
}

// ValidDateTime validates a datetime string
func (v *Validator) ValidDateTime(datetimeStr string) bool {
	_, err := time.Parse("2006-01-02 15:04:05", datetimeStr)
	if err == nil {
		return true
	}
	// Try with just time part
	_, err = time.Parse("15:04:05", datetimeStr)
	return err == nil
}

// ValidateReservation specifically validates a reservation model
func (v *Validator) ValidateReservation(r interface{}) {
	// This function will be implemented based on the reservation struct
	// For now, we'll add a placeholder
}

// ValidateReservationStruct validates a reservation struct directly
func ValidateReservationStruct(reservation interface{}) *Validator {
	v := NewValidator()
	// This will be implemented when we have more specific validation requirements
	return v
}

// GetErrors returns all validation errors as a string
func (v *Validator) GetErrors() string {
	if !v.HasErrors() {
		return ""
	}
	
	var errors []string
	for _, err := range v.Errors {
		errors = append(errors, err.Error())
	}
	return strings.Join(errors, "; ")
}