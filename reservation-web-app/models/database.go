package models

import (
	"fmt"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"reservation-web-app/config"
	"reservation-web-app/utils"
)

var DB *gorm.DB

// ConnectDatabase connects to the database with optimization settings
func ConnectDatabase(cfg *config.Config) error {
	// Configure GORM logger based on environment
	var gormLogger logger.Interface
	if cfg.Environment == "development" {
		gormLogger = logger.Default.LogMode(logger.Info)
		utils.Info("Database: GORM logging enabled for development")
	} else {
		gormLogger = logger.Default.LogMode(logger.Silent)
		utils.Info("Database: GORM logging set to silent for production")
	}

	database, err := gorm.Open(sqlite.Open("reservations.db"), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		utils.Error("Database: Failed to connect to database: %v", err)
		return err
	}

	// Get the underlying sql.DB instance for further configuration
	sqlDB, err := database.DB()
	if err != nil {
		utils.Error("Database: Failed to get database instance: %v", err)
		return err
	}

	// Configure connection pool
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(0) // No limit on connection lifetime

	utils.Info("Database: Connection pool configured (max idle: 10, max open: 100)")

	// Migrate the schema with indexes
	err = database.AutoMigrate(&Reservation{}, &User{}, &ReservationStatus{})
	if err != nil {
		utils.Error("Database: Failed to migrate schema: %v", err)
		return err
	}
	utils.Info("Database: Schema migration completed")

	// Create indexes after migration for better performance
	database.Exec("CREATE INDEX IF NOT EXISTS idx_reservations_customer_name ON reservations(customer_name)")
	database.Exec("CREATE INDEX IF NOT EXISTS idx_reservations_customer_email ON reservations(customer_email)")
	database.Exec("CREATE INDEX IF NOT EXISTS idx_reservations_service_name ON reservations(service_name)")
	database.Exec("CREATE INDEX IF NOT EXISTS idx_reservations_reservation_date ON reservations(reservation_date)")
	database.Exec("CREATE INDEX IF NOT EXISTS idx_reservations_status ON reservations(status)")
	database.Exec("CREATE INDEX IF NOT EXISTS idx_reservations_created_at ON reservations(created_at)")

	utils.Info("Database: Indexes created/verified")

	// Initialize audit trail
	utils.InitializeAuditTrail(database)
	utils.Info("Audit trail initialized")

	DB = database
	return nil
}

// GetReservation retrieves a reservation by ID with caching
func GetReservation(id uint) (*Reservation, error) {
	cacheKey := fmt.Sprintf("reservation_%d", id)
	if cachedRes, found := utils.GetCache().Get(cacheKey); found {
		utils.InfoWithFields("Cache hit for reservation", map[string]interface{}{
			"reservation_id": id,
		})
		if res, ok := cachedRes.(*Reservation); ok {
			return res, nil
		}
	}

	utils.InfoWithFields("Cache miss for reservation, querying database", map[string]interface{}{
		"reservation_id": id,
	})

	var reservation Reservation
	result := DB.First(&reservation, id)
	if result.Error != nil {
		utils.ErrorWithFields("Database: Failed to fetch reservation", map[string]interface{}{
			"reservation_id": id,
			"error": result.Error,
		})
		return nil, result.Error
	}

	// Cache the reservation for 10 minutes
	utils.GetCache().Set(cacheKey, &reservation, 10*time.Minute)
	utils.InfoWithFields("Reservation cached successfully", map[string]interface{}{
		"reservation_id": id,
	})

	return &reservation, nil
}

// GetAllReservations retrieves all reservations with pagination and caching
func GetAllReservations(limit, offset int) ([]Reservation, int64, error) {
	cacheKey := fmt.Sprintf("reservations_%d_%d", limit, offset)
	if cachedResult, found := utils.GetCache().Get(cacheKey); found {
		utils.InfoWithFields("Cache hit for reservations list", map[string]interface{}{
			"limit":  limit,
			"offset": offset,
		})
		if result, ok := cachedResult.([]Reservation); ok {
			// Get total count separately since it's not cached with the list
			var total int64
			DB.Model(&Reservation{}).Count(&total)
			return result, total, nil
		}
	}

	utils.InfoWithFields("Cache miss for reservations list, querying database", map[string]interface{}{
		"limit":  limit,
		"offset": offset,
	})

	var reservations []Reservation
	var total int64

	// Get total count
	DB.Model(&Reservation{}).Count(&total)

	// Get paginated results
	result := DB.Limit(limit).Offset(offset).Find(&reservations)
	if result.Error != nil {
		utils.ErrorWithFields("Database: Failed to fetch reservations", map[string]interface{}{
			"limit":  limit,
			"offset": offset,
			"error":  result.Error,
		})
		return nil, 0, result.Error
	}

	// Cache the page for 5 minutes
	utils.GetCache().Set(cacheKey, reservations, 5*time.Minute)
	utils.InfoWithFields("Reservations list cached successfully", map[string]interface{}{
		"limit":  limit,
		"offset": offset,
		"count":  len(reservations),
	})

	return reservations, total, nil
}

// CreateReservation creates a new reservation and invalidates related caches
func CreateReservation(reservation *Reservation) error {
	result := DB.Create(reservation)
	if result.Error == nil {
		utils.InfoWithFields("Reservation created successfully", map[string]interface{}{
			"reservation_id": reservation.ID,
			"customer_name":  reservation.CustomerName,
			"service_name":   reservation.ServiceName,
		})
		// Invalidate cache for reservations lists
		utils.GetCache().Delete(fmt.Sprintf("reservations_%d_%d", 10, 0)) // Default first page
		utils.Info("Cache invalidated for reservations list after creation")

		// Send confirmation notification
		go func() {
			// In a real implementation, use actual scheduler
			// scheduler := NewReservationScheduler(nil)
			// scheduler.ScheduleConfirmation(reservation.ID, reservation.CustomerEmail, reservation.CustomerName, reservation.ServiceName, reservation.ReservationDate)
		}()

		// Log audit action (assuming user ID 0 for now - in a real system you'd get the actual user)
		go func() {
			utils.LogReservationCreated(0, "system", "unknown", "unknown", reservation.ID, reservation.CustomerName)
		}()
	}
	return result.Error
}

// UpdateReservation updates an existing reservation and invalidates cache
func UpdateReservation(id uint, reservation *Reservation) error {
	// Get the original reservation to compare status
	var originalReservation Reservation
	DB.First(&originalReservation, id)

	result := DB.Model(&Reservation{}).Where("id = ?", id).Updates(reservation)
	if result.Error == nil {
		utils.InfoWithFields("Reservation updated successfully", map[string]interface{}{
			"reservation_id": id,
			"customer_name":  reservation.CustomerName,
			"service_name":   reservation.ServiceName,
			"status":         reservation.Status,
		})
		// Invalidate cache for this reservation
		cacheKey := fmt.Sprintf("reservation_%d", id)
		utils.GetCache().Delete(cacheKey)

		// Invalidate cache for reservations lists
		// In a real app, we'd need a more sophisticated cache invalidation strategy
		utils.GetCache().Delete(fmt.Sprintf("reservations_%d_%d", 10, 0)) // Default first page
		utils.InfoWithFields("Cache invalidated for reservation and list", map[string]interface{}{
			"reservation_id": id,
		})

		// Handle notifications based on status changes
		go func() {
			// In a real implementation, use actual scheduler
			/*
			scheduler := NewReservationScheduler(nil) // In a real implementation, pass actual scheduler
			if originalReservation.Status != reservation.Status {
				if reservation.Status == "confirmed" {
					scheduler.ScheduleConfirmation(id, reservation.CustomerEmail, reservation.CustomerName, reservation.ServiceName, reservation.ReservationDate)
					// Schedule a reminder 24 hours before
					scheduler.ScheduleReminder(id, reservation.CustomerEmail, reservation.CustomerName, reservation.ServiceName, reservation.ReservationDate)
				} else if reservation.Status == "cancelled" {
					scheduler.ScheduleCancellation(id, reservation.CustomerEmail, reservation.CustomerName, reservation.ServiceName, reservation.ReservationDate)
				}
			}
			*/
		}()

		// Log audit action (assuming user ID 0 for now - in a real system you'd get the actual user)
		go func() {
			utils.LogReservationUpdated(0, "system", "unknown", "unknown", id, reservation.CustomerName)
		}()
	}
	return result.Error
}

// DeleteReservation deletes a reservation by ID and invalidates cache
func DeleteReservation(id uint) error {
	// First get the reservation to log information about it
	var reservation Reservation
	DB.First(&reservation, id)

	result := DB.Delete(&Reservation{}, id)
	if result.Error == nil {
		utils.InfoWithFields("Reservation deleted successfully", map[string]interface{}{
			"reservation_id": id,
			"customer_name":  reservation.CustomerName,
			"service_name":   reservation.ServiceName,
		})
		// Invalidate cache for this reservation
		cacheKey := fmt.Sprintf("reservation_%d", id)
		utils.GetCache().Delete(cacheKey)

		// Invalidate cache for reservations lists
		utils.GetCache().Delete(fmt.Sprintf("reservations_%d_%d", 10, 0)) // Default first page
		utils.InfoWithFields("Cache invalidated for reservation and list after deletion", map[string]interface{}{
			"reservation_id": id,
		})

		// Send cancellation notification
		go func() {
			// In a real implementation, use actual scheduler
			// scheduler := NewReservationScheduler(nil)
			// scheduler.ScheduleCancellation(id, reservation.CustomerEmail, reservation.CustomerName, reservation.ServiceName, reservation.ReservationDate)
		}()

		// Log audit action (assuming user ID 0 for now - in a real system you'd get the actual user)
		go func() {
			utils.LogReservationDeleted(0, "system", "unknown", "unknown", id, reservation.CustomerName)
		}()
	}
	return result.Error
}

// New function to get reservations that need notifications
func GetReservationsForNotifications() ([]Reservation, error) {
	var reservations []Reservation

	// Find reservations in the next 24 hours that haven't been notified
	next24Hours := time.Now().Add(24 * time.Hour)

	result := DB.Where("reservation_date BETWEEN ? AND ? AND notified = ?", time.Now(), next24Hours, false).Find(&reservations)
	return reservations, result.Error
}

// SearchReservations searches reservations by various criteria with pagination and caching
func SearchReservations(query string, limit, offset int) ([]Reservation, int64, error) {
	cacheKey := fmt.Sprintf("search_reservations_%s_%d_%d", query, limit, offset)
	if cachedResult, found := utils.GetCache().Get(cacheKey); found {
		utils.InfoWithFields("Cache hit for search results", map[string]interface{}{
			"query":  query,
			"limit":  limit,
			"offset": offset,
		})
		if result, ok := cachedResult.([]Reservation); ok {
			// Get total count separately since it's not cached with the list
			var total int64
			DB.Model(&Reservation{}).Where("customer_name LIKE ? OR customer_email LIKE ? OR service_name LIKE ?",
				"%"+query+"%", "%"+query+"%", "%"+query+"%").Count(&total)
			return result, total, nil
		}
	}

	utils.InfoWithFields("Cache miss for search results, querying database", map[string]interface{}{
		"query":  query,
		"limit":  limit,
		"offset": offset,
	})

	var reservations []Reservation
	var total int64

	// Get total count for pagination
	DB.Model(&Reservation{}).Where("customer_name LIKE ? OR customer_email LIKE ? OR service_name LIKE ?",
		"%"+query+"%", "%"+query+"%", "%"+query+"%").Count(&total)

	// Get paginated results
	result := DB.Where("customer_name LIKE ? OR customer_email LIKE ? OR service_name LIKE ?",
		"%"+query+"%", "%"+query+"%", "%"+query+"%").Limit(limit).Offset(offset).Find(&reservations)
	if result.Error != nil {
		utils.ErrorWithFields("Database: Failed to search reservations", map[string]interface{}{
			"query":  query,
			"limit":  limit,
			"offset": offset,
			"error":  result.Error,
		})
		return nil, 0, result.Error
	}

	// Cache the search results for 5 minutes
	utils.GetCache().Set(cacheKey, reservations, 5*time.Minute)
	utils.InfoWithFields("Search results cached successfully", map[string]interface{}{
		"query":  query,
		"limit":  limit,
		"offset": offset,
		"count":  len(reservations),
	})

	return reservations, total, nil
}

// AdvancedSearchReservations performs advanced search with multiple parameters
func AdvancedSearchReservations(params SearchParams) ([]Reservation, int64, error) {
	cacheKey := fmt.Sprintf("advanced_search_%v", params) // This should use a proper serialization method
	if cachedResult, found := utils.GetCache().Get(cacheKey); found {
		if result, ok := cachedResult.([]Reservation); ok {
			var total int64
			buildAdvancedSearchQuery(&total, params)
			return result, total, nil
		}
	}

	var reservations []Reservation
	var total int64

	// Build the query with advanced parameters
	dbQuery := buildAdvancedSearchQuery(&total, params)

	result := dbQuery.Limit(params.Limit).Offset(params.Offset).Find(&reservations)
	if result.Error != nil {
		utils.ErrorWithFields("Database: Failed to advanced search reservations", map[string]interface{}{
			"params": params,
			"error":  result.Error,
		})
		return nil, 0, result.Error
	}

	// Cache the search results for 5 minutes
	utils.GetCache().Set(cacheKey, reservations, 5*time.Minute)
	utils.InfoWithFields("Advanced search results cached successfully", map[string]interface{}{
		"params": params,
		"count":  len(reservations),
	})

	return reservations, total, nil
}

// SearchParams holds parameters for advanced search
type SearchParams struct {
	Query         string    `json:"query"`
	Status        string    `json:"status"`
	ServiceType   string    `json:"service_type"`
	FromDate      time.Time `json:"from_date"`
	ToDate        time.Time `json:"to_date"`
	CustomerName  string    `json:"customer_name"`
	CustomerEmail string    `json:"customer_email"`
	ServiceName   string    `json:"service_name"`
	MinAmount     float64   `json:"min_amount"`
	MaxAmount     float64   `json:"max_amount"`
	Limit         int       `json:"limit"`
	Offset        int       `json:"offset"`
}

// buildAdvancedSearchQuery builds a GORM query for advanced search
func buildAdvancedSearchQuery(total *int64, params SearchParams) *gorm.DB {
	dbQuery := DB.Model(&Reservation{})

	// Apply text search if query is provided
	if params.Query != "" {
		dbQuery = dbQuery.Where("customer_name LIKE ? OR customer_email LIKE ? OR service_name LIKE ?",
			"%"+params.Query+"%", "%"+params.Query+"%", "%"+params.Query+"%")
	}

	// Apply status filter
	if params.Status != "" {
		dbQuery = dbQuery.Where("status = ?", params.Status)
	}

	// Apply service type filter
	if params.ServiceType != "" {
		dbQuery = dbQuery.Where("service_type = ?", params.ServiceType)
	}

	// Apply date range filter
	if !params.FromDate.IsZero() {
		dbQuery = dbQuery.Where("reservation_date >= ?", params.FromDate)
	}
	if !params.ToDate.IsZero() {
		dbQuery = dbQuery.Where("reservation_date <= ?", params.ToDate)
	}

	// Apply customer name filter
	if params.CustomerName != "" {
		dbQuery = dbQuery.Where("customer_name LIKE ?", "%"+params.CustomerName+"%")
	}

	// Apply customer email filter
	if params.CustomerEmail != "" {
		dbQuery = dbQuery.Where("customer_email LIKE ?", "%"+params.CustomerEmail+"%")
	}

	// Apply service name filter
	if params.ServiceName != "" {
		dbQuery = dbQuery.Where("service_name LIKE ?", "%"+params.ServiceName+"%")
	}

	// Apply amount range filter
	if params.MinAmount > 0 {
		dbQuery = dbQuery.Where("total_amount >= ?", params.MinAmount)
	}
	if params.MaxAmount > 0 && params.MaxAmount >= params.MinAmount {
		dbQuery = dbQuery.Where("total_amount <= ?", params.MaxAmount)
	}

	// Get total count
	dbQuery.Count(total)

	return dbQuery
}

// GetGormLogger returns appropriate logger based on environment
func GetGormLogger(cfg *config.Config) logger.Interface {
	if cfg.Environment == "development" {
		return logger.Default.LogMode(logger.Info)
	}
	return logger.Default.LogMode(logger.Silent)
}