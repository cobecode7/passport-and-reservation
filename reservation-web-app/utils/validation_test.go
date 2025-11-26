package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewValidator(t *testing.T) {
	validator := NewValidator()
	assert.NotNil(t, validator)
	assert.Equal(t, 0, len(validator.Errors))
}

func TestValidatorCheck(t *testing.T) {
	validator := NewValidator()
	
	// Test when condition is true (no error should be added)
	validator.Check(true, "field", "This is an error message")
	assert.Equal(t, 0, len(validator.Errors))

	// Test when condition is false (error should be added)
	validator.Check(false, "field", "This is an error message")
	assert.Equal(t, 1, len(validator.Errors))
	assert.Equal(t, "field", validator.Errors[0].Field)
	assert.Equal(t, "This is an error message", validator.Errors[0].Message)
}

func TestValidatorHasErrors(t *testing.T) {
	validator := NewValidator()
	
	// Initially no errors
	assert.False(t, validator.HasErrors())

	// Add an error
	validator.AddError("field", "error message")
	assert.True(t, validator.HasErrors())
}

func TestValidatorMinLength(t *testing.T) {
	validator := NewValidator()

	// Test with valid length
	result := validator.MinLength("hello", 3)
	assert.True(t, result)

	// Test with invalid length
	result = validator.MinLength("hi", 3)
	assert.False(t, result)
}

func TestValidatorMaxLength(t *testing.T) {
	validator := NewValidator()

	// Test with valid length
	result := validator.MaxLength("hello", 10)
	assert.True(t, result)

	// Test with invalid length
	result = validator.MaxLength("this string is too long", 5)
	assert.False(t, result)
}

func TestValidatorBetween(t *testing.T) {
	validator := NewValidator()

	// Test within range
	result := validator.Between(5, 1, 10)
	assert.True(t, result)

	// Test below range
	result = validator.Between(0, 1, 10)
	assert.False(t, result)

	// Test above range
	result = validator.Between(15, 1, 10)
	assert.False(t, result)
}

func TestValidatorIn(t *testing.T) {
	validator := NewValidator()

	// Test value in list
	result := validator.In("pending", "pending", "confirmed", "cancelled")
	assert.True(t, result)

	// Test value not in list
	result = validator.In("unknown", "pending", "confirmed", "cancelled")
	assert.False(t, result)
}

func TestValidatorSanitizeString(t *testing.T) {
	validator := NewValidator()

	// Test basic sanitization
	input := "<script>alert('xss')</script>Hello World"
	result := validator.SanitizeString(input)
	// HTML tags should be removed
	assert.Contains(t, result, "Hello World")
	assert.Contains(t, result, "alert('xss')") // The content inside script tags remains
	// Just make sure the HTML tags are removed
	assert.NotContains(t, result, "<script>")
	assert.NotContains(t, result, "</script>")
}

func TestValidatorValidEmail(t *testing.T) {
	validator := NewValidator()

	// Test valid email
	result := validator.ValidEmail("test@example.com")
	assert.True(t, result)

	// Test invalid email
	result = validator.ValidEmail("invalid-email")
	assert.False(t, result)
}

func TestValidatorValidPhone(t *testing.T) {
	validator := NewValidator()

	// Test valid phone numbers (according to our regex ^[\+]?[1-9][\d]{0,15}$)
	assert.True(t, validator.ValidPhone("1234567890"))
	assert.True(t, validator.ValidPhone("+1234567890"))
	assert.False(t, validator.ValidPhone("123-456-7890"))  // Contains dashes
	assert.False(t, validator.ValidPhone("(123) 456-7890")) // Contains parentheses and dashes
	assert.False(t, validator.ValidPhone("123.456.7890")) // Contains dots

	// Test invalid phone numbers
	assert.False(t, validator.ValidPhone(""))
	assert.False(t, validator.ValidPhone("0"))  // Starts with 0
	assert.False(t, validator.ValidPhone("abc-def-ghij"))
}

func TestValidatorValidURL(t *testing.T) {
	validator := NewValidator()

	// Test valid URL
	result := validator.ValidURL("https://www.example.com")
	assert.True(t, result)

	// Test invalid URL
	result = validator.ValidURL("not-a-url")
	assert.False(t, result)
}

func TestValidationError(t *testing.T) {
	err := ValidationError{
		Field:   "test_field",
		Message: "test_message",
	}

	expected := "test_field: test_message"
	actual := err.Error()
	assert.Equal(t, expected, actual)
}