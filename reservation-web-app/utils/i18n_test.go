package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewI18nService(t *testing.T) {
	service := NewI18nService()
	assert.NotNil(t, service)
	assert.NotNil(t, service.translations)
	assert.Equal(t, English, service.defaultLang)
}

func TestI18nServiceT(t *testing.T) {
	service := NewI18nService()

	// Test with English
	result := service.T(English, "AppName")
	assert.Equal(t, "Professional Reservation System", result)

	// Test with Arabic
	result = service.T(Arabic, "AppName")
	assert.Equal(t, "نظام الحجوزات الاحترافي", result)

	// Test with French
	result = service.T(French, "AppName")
	assert.Equal(t, "Système de Réservation Professionnel", result)

	// Test with unknown key
	result = service.T(English, "UnknownKey")
	assert.Equal(t, "UnknownKey", result)
}

func TestI18nServiceAddTranslation(t *testing.T) {
	service := NewI18nService()

	// Add a new translation
	service.AddTranslation(English, "TestKey", "Test Value")

	// Verify it was added
	result := service.T(English, "TestKey")
	assert.Equal(t, "Test Value", result)
}

func TestI18nServiceAddTranslations(t *testing.T) {
	service := NewI18nService()

	// Add multiple translations
	newTranslations := TranslationMap{
		"TestKey1": "Test Value 1",
		"TestKey2": "Test Value 2",
	}
	service.AddTranslations(English, newTranslations)

	// Verify they were added
	result1 := service.T(English, "TestKey1")
	result2 := service.T(English, "TestKey2")
	assert.Equal(t, "Test Value 1", result1)
	assert.Equal(t, "Test Value 2", result2)
}

func TestI18nServiceDetectLanguage(t *testing.T) {
	service := NewI18nService()

	// Test with supported languages
	assert.Equal(t, English, service.DetectLanguage("en"))
	assert.Equal(t, Arabic, service.DetectLanguage("ar"))
	assert.Equal(t, French, service.DetectLanguage("fr"))

	// Test with unsupported language (should return default)
	assert.Equal(t, English, service.DetectLanguage("es"))
	assert.Equal(t, English, service.DetectLanguage("xyz"))
}

func TestGlobalI18nFunctions(t *testing.T) {
	// Test global T function
	result := T(English, "Home")
	assert.Equal(t, "Home", result)

	// Test global DetectLanguage function
	lang := DetectLanguage("fr")
	assert.Equal(t, French, lang)

	// Test with unsupported language
	lang = DetectLanguage("unsupported")
	assert.Equal(t, English, lang)
}

func TestGlobalAddTranslation(t *testing.T) {
	// Add a translation using the global function
	AddTranslation(English, "GlobalTestKey", "Global Test Value")

	// Verify it was added using the global T function
	result := T(English, "GlobalTestKey")
	assert.Equal(t, "Global Test Value", result)
}

func TestGlobalAddTranslations(t *testing.T) {
	// Add multiple translations using the global function
	newTranslations := TranslationMap{
		"GlobalKey1": "Global Value 1",
		"GlobalKey2": "Global Value 2",
	}
	AddTranslations(English, newTranslations)

	// Verify they were added using the global T function
	result1 := T(English, "GlobalKey1")
	result2 := T(English, "GlobalKey2")
	assert.Equal(t, "Global Value 1", result1)
	assert.Equal(t, "Global Value 2", result2)
}