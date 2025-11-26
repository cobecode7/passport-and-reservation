package models

import (
	"time"
)

// Reservation represents a reservation record
type Reservation struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	CustomerName    string    `json:"customer_name" gorm:"not null"`
	CustomerEmail   string    `json:"customer_email"`
	CustomerPhone   string    `json:"customer_phone"`
	ServiceType     string    `json:"service_type"` // hotel, restaurant, appointment, etc.
	ServiceName     string    `json:"service_name"` // specific room, table, service, etc.
	ReservationDate time.Time `json:"reservation_date"`
	StartTime       time.Time `json:"start_time"`
	EndTime         time.Time `json:"end_time"`
	Status          string    `json:"status" gorm:"default:'pending'"` // pending, confirmed, cancelled, completed
	NumberOfGuests  int       `json:"number_of_guests" gorm:"default:1"`
	SpecialRequests string    `json:"special_requests"`
	TotalAmount     float64   `json:"total_amount"`
	PaymentStatus   string    `json:"payment_status" gorm:"default:'pending'"` // pending, paid, refunded
	Notified        bool      `json:"notified" gorm:"default:false"` // for notification tracking
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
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

// ReservationStatus represents the status of a reservation
type ReservationStatus struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name"`        // pending, confirmed, cancelled, etc.
	Description string    `json:"description"` // optional description
	CreatedAt   time.Time `json:"created_at"`
}