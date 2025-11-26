package utils

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

// AuditAction represents the type of action being audited
type AuditAction string

const (
	AuditCreateReservation AuditAction = "create_reservation"
	AuditUpdateReservation AuditAction = "update_reservation"
	AuditDeleteReservation AuditAction = "delete_reservation"
	AuditSearchReservation AuditAction = "search_reservation"
	AuditLogin           AuditAction = "login"
	AuditLogout          AuditAction = "logout"
	AuditViewReservation AuditAction = "view_reservation"
)

// AuditLog represents an audit log entry
type AuditLog struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	UserID      uint      `json:"user_id"`
	Username    string    `json:"username"`
	Action      AuditAction `json:"action"`
	ResourceID  uint      `json:"resource_id"` // ID of the resource that was acted upon
	ResourceType string   `json:"resource_type"` // Type of resource (reservation, user, etc.)
	Details     string    `json:"details"` // Additional details about the action
	IP          string    `json:"ip"`
	UserAgent   string    `json:"user_agent"`
	CreatedAt   time.Time `json:"created_at"`
}

// AuditTrail provides audit logging functionality
type AuditTrail struct {
	db *gorm.DB
}

// NewAuditTrail creates a new audit trail instance
func NewAuditTrail(db *gorm.DB) *AuditTrail {
	// Auto-migrate the AuditLog table
	db.AutoMigrate(&AuditLog{})
	
	return &AuditTrail{
		db: db,
	}
}

// LogAction logs an action to the audit trail
func (at *AuditTrail) LogAction(userID uint, username, ip, userAgent string, action AuditAction, resourceID uint, resourceType, details string) error {
	auditLog := AuditLog{
		UserID:       userID,
		Username:     username,
		Action:       action,
		ResourceID:   resourceID,
		ResourceType: resourceType,
		Details:      details,
		IP:           ip,
		UserAgent:    userAgent,
		CreatedAt:    time.Now(),
	}
	
	result := at.db.Create(&auditLog)
	if result.Error != nil {
		ErrorWithFields("Failed to create audit log", map[string]interface{}{
			"error": result.Error,
			"action": string(action),
			"username": username,
		})
		return result.Error
	}
	
	InfoWithFields("Audit log created", map[string]interface{}{
		"action": string(action),
		"username": username,
		"resource_type": resourceType,
		"resource_id": resourceID,
	})
	
	return nil
}

// GetAuditLogs retrieves audit logs with optional filters
func (at *AuditTrail) GetAuditLogs(userID uint, action AuditAction, resourceType string, limit, offset int) ([]AuditLog, int64, error) {
	var logs []AuditLog
	var total int64
	
	query := at.db.Model(&AuditLog{})
	
	// Apply filters
	if userID != 0 {
		query = query.Where("user_id = ?", userID)
	}
	
	if action != "" {
		query = query.Where("action = ?", action)
	}
	
	if resourceType != "" {
		query = query.Where("resource_type = ?", resourceType)
	}
	
	// Get total count
	query.Count(&total)
	
	// Get paginated results
	result := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&logs)
	if result.Error != nil {
		return nil, 0, result.Error
	}
	
	return logs, total, nil
}

// GetAuditLogsByUser retrieves audit logs for a specific user
func (at *AuditTrail) GetAuditLogsByUser(userID uint, limit, offset int) ([]AuditLog, int64, error) {
	return at.GetAuditLogs(userID, "", "", limit, offset)
}

// GetAuditLogsByAction retrieves audit logs for a specific action
func (at *AuditTrail) GetAuditLogsByAction(action AuditAction, limit, offset int) ([]AuditLog, int64, error) {
	return at.GetAuditLogs(0, action, "", limit, offset)
}

// GetAuditLogsForResource retrieves audit logs for a specific resource
func (at *AuditTrail) GetAuditLogsForResource(resourceType string, resourceID uint, limit, offset int) ([]AuditLog, int64, error) {
	var logs []AuditLog
	var total int64
	
	query := at.db.Model(&AuditLog{}).Where("resource_type = ? AND resource_id = ?", resourceType, resourceID)
	
	// Get total count
	query.Count(&total)
	
	// Get paginated results
	result := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&logs)
	if result.Error != nil {
		return nil, 0, result.Error
	}
	
	return logs, total, nil
}

// Global audit trail instance
var globalAuditTrail *AuditTrail

// InitializeAuditTrail initializes the global audit trail
func InitializeAuditTrail(db *gorm.DB) {
	globalAuditTrail = NewAuditTrail(db)
}

// LogAuditAction logs an action using the global audit trail
func LogAuditAction(userID uint, username, ip, userAgent string, action AuditAction, resourceID uint, resourceType, details string) error {
	if globalAuditTrail == nil {
		Error("Audit trail not initialized")
		return fmt.Errorf("audit trail not initialized")
	}
	return globalAuditTrail.LogAction(userID, username, ip, userAgent, action, resourceID, resourceType, details)
}

// GetAuditLogs retrieves audit logs using the global audit trail
func GetAuditLogs(userID uint, action AuditAction, resourceType string, limit, offset int) ([]AuditLog, int64, error) {
	if globalAuditTrail == nil {
		Error("Audit trail not initialized")
		return nil, 0, fmt.Errorf("audit trail not initialized")
	}
	return globalAuditTrail.GetAuditLogs(userID, action, resourceType, limit, offset)
}

// GetAuditLogsForResource retrieves audit logs for a specific resource using the global audit trail
func GetAuditLogsForResource(resourceType string, resourceID uint, limit, offset int) ([]AuditLog, int64, error) {
	if globalAuditTrail == nil {
		Error("Audit trail not initialized")
		return nil, 0, fmt.Errorf("audit trail not initialized")
	}
	return globalAuditTrail.GetAuditLogsForResource(resourceType, resourceID, limit, offset)
}

// Add audit logging to existing functions
func LogReservationCreated(userID uint, username, ip, userAgent string, reservationID uint, customerName string) {
	details := fmt.Sprintf("Created reservation for customer: %s", customerName)
	LogAuditAction(userID, username, ip, userAgent, AuditCreateReservation, reservationID, "reservation", details)
}

func LogReservationUpdated(userID uint, username, ip, userAgent string, reservationID uint, customerName string) {
	details := fmt.Sprintf("Updated reservation for customer: %s", customerName)
	LogAuditAction(userID, username, ip, userAgent, AuditUpdateReservation, reservationID, "reservation", details)
}

func LogReservationDeleted(userID uint, username, ip, userAgent string, reservationID uint, customerName string) {
	details := fmt.Sprintf("Deleted reservation for customer: %s", customerName)
	LogAuditAction(userID, username, ip, userAgent, AuditDeleteReservation, reservationID, "reservation", details)
}

func LogReservationViewed(userID uint, username, ip, userAgent string, reservationID uint) {
	details := fmt.Sprintf("Viewed reservation ID: %d", reservationID)
	LogAuditAction(userID, username, ip, userAgent, AuditViewReservation, reservationID, "reservation", details)
}

func LogUserLogin(userID uint, username, ip, userAgent string) {
	details := fmt.Sprintf("User logged in: %s", username)
	LogAuditAction(userID, username, ip, userAgent, AuditLogin, userID, "user", details)
}

func LogUserSearch(userID uint, username, ip, userAgent string, searchTerm string) {
	details := fmt.Sprintf("Searched reservations with term: %s", searchTerm)
	LogAuditAction(userID, username, ip, userAgent, AuditSearchReservation, 0, "reservation", details)
}