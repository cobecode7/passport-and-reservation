package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
	
	"reservation-web-app/models"
	"reservation-web-app/utils"

	"github.com/gorilla/mux"
)

// Response structure for paginated results
type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Page       int         `json:"page"`
	Limit      int         `json:"limit"`
	Total      int64       `json:"total"`
	TotalPages int64       `json:"totalPages"`
}

// GetReservations handles GET /api/reservations with pagination
func GetReservations(w http.ResponseWriter, r *http.Request) {
	// Get pagination parameters
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 {
		page = 1
	}
	
	limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || limit < 1 || limit > 100 {
		limit = 10
	}
	
	offset := (page - 1) * limit

	reservations, total, err := models.GetAllReservations(limit, offset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	totalPages := (total + int64(limit) - 1) / int64(limit)

	response := PaginatedResponse{
		Data:       reservations,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetReservationByID handles GET /api/reservations/{id}
func GetReservationByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	// Validate ID is within reasonable range
	if id == 0 || id > 999999999 {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	reservation, err := models.GetReservation(uint(id))
	if err != nil {
		http.Error(w, "Reservation not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(reservation)
}

// CreateReservation handles POST /api/reservations
func CreateReservation(w http.ResponseWriter, r *http.Request) {
	var reservation models.Reservation
	if err := json.NewDecoder(r.Body).Decode(&reservation); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Validate the reservation data
	validator := utils.NewValidator()
	
	// Sanitize input
	reservation.CustomerName = validator.SanitizeString(reservation.CustomerName)
	reservation.ServiceName = validator.SanitizeString(reservation.ServiceName)
	reservation.CustomerEmail = validator.SanitizeString(strings.ToLower(reservation.CustomerEmail))
	reservation.CustomerPhone = validator.SanitizeString(reservation.CustomerPhone)
	reservation.SpecialRequests = validator.SanitizeString(reservation.SpecialRequests)
	
	// Validate required fields
	validator.Check(validator.MinLength(reservation.CustomerName, 1), "customerName", "Customer name is required")
	validator.Check(validator.MinLength(reservation.ServiceName, 1), "serviceName", "Service name is required")
	
	// Validate email if provided
	if reservation.CustomerEmail != "" {
		validator.Check(validator.ValidEmail(reservation.CustomerEmail), "customerEmail", "Invalid email format")
	}
	
	// Validate phone if provided
	if reservation.CustomerPhone != "" {
		validator.Check(validator.ValidPhone(reservation.CustomerPhone), "customerPhone", "Invalid phone format")
	}
	
	// Validate dates - check if the date is not zero time
	if reservation.ReservationDate.IsZero() {
		validator.AddError("reservationDate", "Reservation date is required")
	}
	
	// Validate number of guests
	validator.Check(validator.Between(reservation.NumberOfGuests, 1, 100), "numberOfGuests", "Number of guests must be between 1 and 100")
	
	// Validate status
	validator.Check(validator.In(reservation.Status, "pending", "confirmed", "cancelled", "completed"), "status", "Invalid status value")
	validator.Check(validator.In(reservation.PaymentStatus, "pending", "paid", "refunded"), "paymentStatus", "Invalid payment status value")
	
	// Validate non-negative amount
	validator.Check(reservation.TotalAmount >= 0, "totalAmount", "Amount cannot be negative")
	
	// Check if there are validation errors
	if validator.HasErrors() {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": "Validation failed",
			"details": validator.Errors,
		})
		return
	}

	if err := models.CreateReservation(&reservation); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(reservation)
}

// UpdateReservation handles PUT /api/reservations/{id}
func UpdateReservation(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	// Validate ID is within reasonable range
	if id == 0 || id > 999999999 {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var reservation models.Reservation
	if err := json.NewDecoder(r.Body).Decode(&reservation); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Validate the reservation data
	validator := utils.NewValidator()
	
	// Sanitize input
	reservation.CustomerName = validator.SanitizeString(reservation.CustomerName)
	reservation.ServiceName = validator.SanitizeString(reservation.ServiceName)
	reservation.CustomerEmail = validator.SanitizeString(strings.ToLower(reservation.CustomerEmail))
	reservation.CustomerPhone = validator.SanitizeString(reservation.CustomerPhone)
	reservation.SpecialRequests = validator.SanitizeString(reservation.SpecialRequests)
	
	// Validate required fields
	validator.Check(validator.MinLength(reservation.CustomerName, 1), "customerName", "Customer name is required")
	validator.Check(validator.MinLength(reservation.ServiceName, 1), "serviceName", "Service name is required")
	
	// Validate email if provided
	if reservation.CustomerEmail != "" {
		validator.Check(validator.ValidEmail(reservation.CustomerEmail), "customerEmail", "Invalid email format")
	}
	
	// Validate phone if provided
	if reservation.CustomerPhone != "" {
		validator.Check(validator.ValidPhone(reservation.CustomerPhone), "customerPhone", "Invalid phone format")
	}
	
	// Validate dates - check if the date is not zero time (if not updating to zero time)
	if reservation.ReservationDate.IsZero() {
		validator.AddError("reservationDate", "Reservation date is required")
	}
	
	// Validate number of guests
	validator.Check(validator.Between(reservation.NumberOfGuests, 1, 100), "numberOfGuests", "Number of guests must be between 1 and 100")
	
	// Validate status
	validator.Check(validator.In(reservation.Status, "pending", "confirmed", "cancelled", "completed"), "status", "Invalid status value")
	validator.Check(validator.In(reservation.PaymentStatus, "pending", "paid", "refunded"), "paymentStatus", "Invalid payment status value")
	
	// Validate non-negative amount
	validator.Check(reservation.TotalAmount >= 0, "totalAmount", "Amount cannot be negative")
	
	// Check if there are validation errors
	if validator.HasErrors() {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": "Validation failed",
			"details": validator.Errors,
		})
		return
	}

	if err := models.UpdateReservation(uint(id), &reservation); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(reservation)
}

// DeleteReservation handles DELETE /api/reservations/{id}
func DeleteReservation(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	// Validate ID is within reasonable range
	if id == 0 || id > 999999999 {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	if err := models.DeleteReservation(uint(id)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// SearchReservations handles GET /api/reservations/search with pagination
func SearchReservations(w http.ResponseWriter, r *http.Request) {
	// Check if we should perform advanced search
	if r.URL.Query().Get("advanced") == "true" {
		advancedSearchReservations(w, r)
		return
	}

	query := r.URL.Query().Get("q")
	if query == "" {
		http.Error(w, "Query parameter 'q' is required", http.StatusBadRequest)
		return
	}

	// Sanitize the search query
	validator := utils.NewValidator()
	query = validator.SanitizeString(query)

	// Get pagination parameters
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 {
		page = 1
	}
	
	limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || limit < 1 || limit > 100 {
		limit = 10
	}
	
	offset := (page - 1) * limit

	reservations, total, err := models.SearchReservations(query, limit, offset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	totalPages := (total + int64(limit) - 1) / int64(limit)

	response := PaginatedResponse{
		Data:       reservations,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// Advanced search function
func advancedSearchReservations(w http.ResponseWriter, r *http.Request) {
	var params models.SearchParams

	// Parse parameters from query string
	params.Query = r.URL.Query().Get("q")
	params.Status = r.URL.Query().Get("status")
	params.ServiceType = r.URL.Query().Get("service_type")
	params.CustomerName = r.URL.Query().Get("customer_name")
	params.CustomerEmail = r.URL.Query().Get("customer_email")
	params.ServiceName = r.URL.Query().Get("service_name")

	// Parse date range
	if fromDateStr := r.URL.Query().Get("from_date"); fromDateStr != "" {
		if fromDate, err := time.Parse("2006-01-02", fromDateStr); err == nil {
			params.FromDate = fromDate
		}
	}

	if toDateStr := r.URL.Query().Get("to_date"); toDateStr != "" {
		if toDate, err := time.Parse("2006-01-02", toDateStr); err == nil {
			params.ToDate = toDate
		}
	}

	// Parse amount range
	if minAmountStr := r.URL.Query().Get("min_amount"); minAmountStr != "" {
		if minAmount, err := strconv.ParseFloat(minAmountStr, 64); err == nil {
			params.MinAmount = minAmount
		}
	}

	if maxAmountStr := r.URL.Query().Get("max_amount"); maxAmountStr != "" {
		if maxAmount, err := strconv.ParseFloat(maxAmountStr, 64); err == nil {
			params.MaxAmount = maxAmount
		}
	}

	// Get pagination parameters
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || limit < 1 || limit > 100 {
		limit = 10
	}

	params.Limit = limit
	params.Offset = (page - 1) * limit

	// Perform advanced search
	reservations, total, err := models.AdvancedSearchReservations(params)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	totalPages := (total + int64(limit) - 1) / int64(limit)

	response := PaginatedResponse{
		Data:       reservations,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// ExportReservationsHandler handles exporting reservations
func ExportReservationsHandler(w http.ResponseWriter, r *http.Request) {
	// Get format parameter
	formatStr := r.URL.Query().Get("format")
	if formatStr == "" {
		formatStr = "csv"
	}

	var format utils.ExportFormat
	switch formatStr {
	case "json":
		format = utils.ExportJSON
	case "pdf":
		format = utils.ExportPDF
	default:
		format = utils.ExportCSV
	}

	// Get all reservations (with an appropriate limit for export)
	// In a real application, you might want to add pagination parameters or filters
	reservations, _, err := models.GetAllReservations(1000, 0) // Max 1000 for export
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Convert models.Reservation to utils.Reservation for export
	utilsReservations := make([]utils.Reservation, len(reservations))
	for i, r := range reservations {
		utilsReservations[i] = utils.Reservation{
			ID:              r.ID,
			CustomerName:    r.CustomerName,
			CustomerEmail:   r.CustomerEmail,
			CustomerPhone:   r.CustomerPhone,
			ServiceType:     r.ServiceType,
			ServiceName:     r.ServiceName,
			ReservationDate: r.ReservationDate,
			StartTime:       r.StartTime,
			EndTime:          r.EndTime,
			Status:          r.Status,
			NumberOfGuests:  r.NumberOfGuests,
			SpecialRequests: r.SpecialRequests,
			TotalAmount:     r.TotalAmount,
			PaymentStatus:   r.PaymentStatus,
			Notified:       r.Notified,
			CreatedAt:       r.CreatedAt,
			UpdatedAt:       r.UpdatedAt,
			CustomField1:    r.CustomField1,
			CustomField2:    r.CustomField2,
			CustomField3:    r.CustomField3,
		}
	}

	// Export the data
	err = utils.ExportReservations(utilsReservations, format, w)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// ExportAuditLogsHandler handles exporting audit logs
func ExportAuditLogsHandler(w http.ResponseWriter, r *http.Request) {
	// Get format parameter
	formatStr := r.URL.Query().Get("format")
	if formatStr == "" {
		formatStr = "csv"
	}

	var format utils.ExportFormat
	switch formatStr {
	case "json":
		format = utils.ExportJSON
	default:
		format = utils.ExportCSV
	}

	// For now, get all audit logs (in a real app, you'd query the audit logs with filters)
	// Since we don't have a direct method to get audit logs from the handler, we'll return an empty export
	// In a real implementation, you would have a method like GetAuditLogs(query params)

	var auditLogs []utils.AuditLog

	// Export the data
	err := utils.ExportAuditLogs(auditLogs, format, w)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}