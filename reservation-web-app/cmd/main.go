package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	gorillahandlers "github.com/gorilla/handlers"
	"reservation-web-app/config"
	"reservation-web-app/handlers"
	"reservation-web-app/models"
	"reservation-web-app/utils"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	// Initialize global logger based on environment
	if cfg.Environment == "production" {
		utils.SetGlobalLogLevel(utils.INFO)
		utils.Info("Logger: Set to INFO level for production")
	} else {
		utils.SetGlobalLogLevel(utils.DEBUG)
		utils.Info("Logger: Set to DEBUG level for development")
	}

	// Initialize database
	utils.InfoWithFields("Starting application", map[string]interface{}{
		"port":        cfg.Port,
		"environment": cfg.Environment,
	})

	err = models.ConnectDatabase(cfg)
	if err != nil {
		utils.Error("Failed to connect to database: %v", err)
		log.Fatal("Failed to connect to database:", err)
	}

	// Initialize router
	router := mux.NewRouter()

	// Apply security headers middleware to all routes
	router.Use(utils.SecurityHeadersMiddleware)

	// Apply recovery middleware to all routes
	router.Use(func(next http.Handler) http.Handler {
		return utils.RecoveryMiddleware(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r)
		})
	})

	// Apply rate limiting to all routes (100 requests per minute)
	router.Use(utils.RateLimitMiddleware(100, 1)) // 100 requests per minute

	// Serve static files
	router.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("./static/"))))

	// API routes with specific rate limiting (1000 requests per minute for API)
	api := router.PathPrefix("/api").Subrouter()
	api.Use(utils.RateLimitMiddleware(1000, 10)) // Higher rate limit for API calls
	api.HandleFunc("/reservations", handlers.GetReservations).Methods("GET")
	api.HandleFunc("/reservations", handlers.CreateReservation).Methods("POST")
	api.HandleFunc("/reservations/{id}", handlers.GetReservationByID).Methods("GET")
	api.HandleFunc("/reservations/{id}", handlers.UpdateReservation).Methods("PUT")
	api.HandleFunc("/reservations/{id}", handlers.DeleteReservation).Methods("DELETE")
	api.HandleFunc("/reservations/search", handlers.SearchReservations).Methods("GET")
	api.HandleFunc("/reservations/export", handlers.ExportReservationsHandler).Methods("GET")
	api.HandleFunc("/audit/logs/export", handlers.ExportAuditLogsHandler).Methods("GET")

	// Web routes
	router.HandleFunc("/", handlers.HomePage).Methods("GET")
	router.HandleFunc("/reservations", handlers.ReservationListPage).Methods("GET")
	router.HandleFunc("/reservations/new", handlers.NewReservationPage).Methods("GET")
	router.HandleFunc("/reservations/{id}", handlers.ViewReservationPage).Methods("GET")
	router.HandleFunc("/login", handlers.LoginPage).Methods("GET")
	router.HandleFunc("/login", handlers.Login).Methods("POST")
	router.HandleFunc("/logout", handlers.Logout).Methods("POST")

	// File upload handler
	router.HandleFunc("/upload", handlers.UploadFile).Methods("POST")

	// Language switcher handler
	router.HandleFunc("/lang", handlers.SetLanguageHandler).Methods("POST")

	// Enable CORS
	headersOk := gorillahandlers.AllowedHeaders([]string{"X-Requested-With", "Content-Type", "Authorization"})
	originsOk := gorillahandlers.AllowedOrigins([]string{"*"})
	methodsOk := gorillahandlers.AllowedMethods([]string{"GET", "HEAD", "POST", "PUT", "OPTIONS"})

	// Start server
	addr := ":" + cfg.Port
	utils.InfoWithFields("Server starting", map[string]interface{}{
		"address":     addr,
		"environment": cfg.Environment,
	})

	srv := &http.Server{
		Handler: gorillahandlers.CORS(originsOk, headersOk, methodsOk)(router),
		Addr:    addr,
		WriteTimeout: 30 * time.Second, // Increased timeout for better error handling
		ReadTimeout:  30 * time.Second, // Increased timeout for better error handling
		IdleTimeout:  60 * time.Second, // Added idle timeout
	}

	// Close logger when application exits
	defer func() {
		if err := utils.CloseGlobalLogger(); err != nil {
			log.Printf("Error closing logger: %v", err)
		}
	}()

	// Handle server shutdown gracefully
	utils.Info("Server listening and ready to serve requests")
	if err := srv.ListenAndServe(); err != nil {
		utils.Error("Server stopped: %v", err)
		log.Printf("Server error: %v", err)
	}
}