package models

import (
	"time"
)

// Passport represents a passport record
type Passport struct {
	ID             uint      `json:"id" gorm:"primaryKey"`
	FullName       string    `json:"full_name" gorm:"not null"`
	DateOfBirth    time.Time `json:"date_of_birth"`
	Nationality    string    `json:"nationality"`
	PassportNumber string    `json:"passport_number" gorm:"uniqueIndex;not null"`
	IssueDate      time.Time `json:"issue_date"`
	ExpiryDate     time.Time `json:"expiry_date"`
	Status         string    `json:"status" gorm:"default:'pending'"`
	IssuingCountry string    `json:"issuing_country"`
	PlaceOfBirth   string    `json:"place_of_birth"`
	Gender         string    `json:"gender"`
	PhotoPath      string    `json:"photo_path"`
	DocumentPath   string    `json:"document_path"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	// Custom fields that can be extended for different use cases
	CustomField1 string `json:"custom_field_1,omitempty"`
	CustomField2 string `json:"custom_field_2,omitempty"`
	CustomField3 string `json:"custom_field_3,omitempty"`
}

// User represents a system user
type User struct {
	ID        uint   `json:"id" gorm:"primaryKey"`
	Username  string `json:"username" gorm:"uniqueIndex;not null"`
	Email     string `json:"email" gorm:"uniqueIndex"`
	Password  string `json:"password" gorm:"not null"`
	Role      string `json:"role" gorm:"default:'user'"` // admin, staff, user
	IsActive  bool   `json:"is_active" gorm:"default:true"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PassportStatus represents the status of a passport application
type PassportStatus struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name"`        // pending, approved, rejected, etc.
	Description string    `json:"description"` // optional description
	CreatedAt   time.Time `json:"created_at"`
}