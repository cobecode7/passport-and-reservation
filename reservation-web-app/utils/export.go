package utils

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// Reservation represents the reservation structure - we define it locally to avoid circular imports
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

// ExportFormat represents the format for export
type ExportFormat string

const (
	ExportCSV   ExportFormat = "csv"
	ExportJSON  ExportFormat = "json"
	ExportPDF   ExportFormat = "pdf" // We'll simulate this
)

// ExportService handles data export functionality
type ExportService struct{}

// NewExportService creates a new export service
func NewExportService() *ExportService {
	return &ExportService{}
}

// ExportReservations exports reservations to the specified format
func (es *ExportService) ExportReservations(reservations []Reservation, format ExportFormat, w http.ResponseWriter) error {
	filename := fmt.Sprintf("reservations_%s", time.Now().Format("20060102_150405"))

	switch format {
	case ExportCSV:
		return es.exportReservationsToCSV(reservations, filename, w)
	case ExportJSON:
		return es.exportReservationsToJSON(reservations, filename, w)
	case ExportPDF:
		// For now, we'll just return a simplified version as we don't have a PDF library
		return es.exportReservationsToJSON(reservations, filename, w)
	default:
		return fmt.Errorf("unsupported export format: %s", format)
	}
}

// exportReservationsToCSV exports reservations to CSV format
func (es *ExportService) exportReservationsToCSV(reservations []Reservation, filename string, w http.ResponseWriter) error {
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s.csv", filename))

	writer := csv.NewWriter(w)
	defer writer.Flush()

	// Write header
	header := []string{
		"ID", "Customer Name", "Customer Email", "Customer Phone",
		"Service Type", "Service Name", "Reservation Date", "Start Time", "End Time",
		"Status", "Number of Guests", "Special Requests", "Total Amount", "Payment Status",
		"Created At", "Updated At",
	}

	if err := writer.Write(header); err != nil {
		return err
	}

	// Write data rows
	for _, reservation := range reservations {
		row := []string{
			strconv.Itoa(int(reservation.ID)),
			reservation.CustomerName,
			reservation.CustomerEmail,
			reservation.CustomerPhone,
			reservation.ServiceType,
			reservation.ServiceName,
			reservation.ReservationDate.Format("2006-01-02"),
			reservation.StartTime.Format("15:04:05"),
			reservation.EndTime.Format("15:04:05"),
			reservation.Status,
			strconv.Itoa(reservation.NumberOfGuests),
			reservation.SpecialRequests,
			fmt.Sprintf("%.2f", reservation.TotalAmount),
			reservation.PaymentStatus,
			reservation.CreatedAt.Format("2006-01-02 15:04:05"),
			reservation.UpdatedAt.Format("2006-01-02 15:04:05"),
		}

		if err := writer.Write(row); err != nil {
			return err
		}
	}

	return nil
}

// exportReservationsToJSON exports reservations to JSON format
func (es *ExportService) exportReservationsToJSON(reservations []Reservation, filename string, w http.ResponseWriter) error {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s.json", filename))

	// Create a wrapper object for better structure
	exportData := struct {
		ExportedAt  time.Time      `json:"exported_at"`
		Count       int            `json:"count"`
		Reservations []Reservation `json:"reservations"`
	}{
		ExportedAt:  time.Now(),
		Count:       len(reservations),
		Reservations: reservations,
	}

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(exportData)
}

// ExportAuditLogs exports audit logs to the specified format
func (es *ExportService) ExportAuditLogs(logs []AuditLog, format ExportFormat, w http.ResponseWriter) error {
	filename := fmt.Sprintf("audit_logs_%s", time.Now().Format("20060102_150405"))

	switch format {
	case ExportCSV:
		return es.exportAuditLogsToCSV(logs, filename, w)
	case ExportJSON:
		return es.exportAuditLogsToJSON(logs, filename, w)
	default:
		return fmt.Errorf("unsupported export format: %s", format)
	}
}

// exportAuditLogsToCSV exports audit logs to CSV format
func (es *ExportService) exportAuditLogsToCSV(logs []AuditLog, filename string, w http.ResponseWriter) error {
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s.csv", filename))

	writer := csv.NewWriter(w)
	defer writer.Flush()

	// Write header
	header := []string{
		"ID", "User ID", "Username", "Action", "Resource ID", "Resource Type",
		"Details", "IP", "User Agent", "Created At",
	}

	if err := writer.Write(header); err != nil {
		return err
	}

	// Write data rows
	for _, log := range logs {
		row := []string{
			strconv.Itoa(int(log.ID)),
			strconv.Itoa(int(log.UserID)),
			log.Username,
			string(log.Action),
			strconv.Itoa(int(log.ResourceID)),
			log.ResourceType,
			log.Details,
			log.IP,
			log.UserAgent,
			log.CreatedAt.Format("2006-01-02 15:04:05"),
		}

		if err := writer.Write(row); err != nil {
			return err
		}
	}

	return nil
}

// exportAuditLogsToJSON exports audit logs to JSON format
func (es *ExportService) exportAuditLogsToJSON(logs []AuditLog, filename string, w http.ResponseWriter) error {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s.json", filename))

	// Create a wrapper object for better structure
	exportData := struct {
		ExportedAt time.Time `json:"exported_at"`
		Count      int       `json:"count"`
		AuditLogs  []AuditLog `json:"audit_logs"`
	}{
		ExportedAt: time.Now(),
		Count:      len(logs),
		AuditLogs:  logs,
	}

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(exportData)
}

// Global export service instance
var globalExportService = NewExportService()

// ExportReservations exports reservations using the global service
func ExportReservations(reservations []Reservation, format ExportFormat, w http.ResponseWriter) error {
	return globalExportService.ExportReservations(reservations, format, w)
}

// ExportAuditLogs exports audit logs using the global service
func ExportAuditLogs(logs []AuditLog, format ExportFormat, w http.ResponseWriter) error {
	return globalExportService.ExportAuditLogs(logs, format, w)
}