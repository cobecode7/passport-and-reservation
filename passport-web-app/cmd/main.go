package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	gorillahandlers "github.com/gorilla/handlers"
	"passport-web-app/config"
	"passport-web-app/handlers"
	"passport-web-app/models"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	// Initialize database
	err = models.ConnectDatabase(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Initialize router
	router := mux.NewRouter()

	// Serve static files
	router.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("./static/"))))

	// API routes
	api := router.PathPrefix("/api").Subrouter()
	api.HandleFunc("/passports", handlers.GetPassports).Methods("GET")
	api.HandleFunc("/passports", handlers.CreatePassport).Methods("POST")
	api.HandleFunc("/passports/{id}", handlers.GetPassportByID).Methods("GET")
	api.HandleFunc("/passports/{id}", handlers.UpdatePassport).Methods("PUT")
	api.HandleFunc("/passports/{id}", handlers.DeletePassport).Methods("DELETE")
	api.HandleFunc("/passports/search", handlers.SearchPassports).Methods("GET")

	// Web routes
	router.HandleFunc("/", handlers.HomePage).Methods("GET")
	router.HandleFunc("/passports", handlers.PassportListPage).Methods("GET")
	router.HandleFunc("/passports/new", handlers.NewPassportPage).Methods("GET")
	router.HandleFunc("/passports/{id}", handlers.ViewPassportPage).Methods("GET")
	router.HandleFunc("/login", handlers.LoginPage).Methods("GET")
	router.HandleFunc("/login", handlers.Login).Methods("POST")
	router.HandleFunc("/logout", handlers.Logout).Methods("POST")

	// File upload handler
	router.HandleFunc("/upload", handlers.UploadFile).Methods("POST")

	// Enable CORS
	headersOk := gorillahandlers.AllowedHeaders([]string{"X-Requested-With", "Content-Type", "Authorization"})
	originsOk := gorillahandlers.AllowedOrigins([]string{"*"})
	methodsOk := gorillahandlers.AllowedMethods([]string{"GET", "HEAD", "POST", "PUT", "OPTIONS"})

	// Start server
	addr := ":" + cfg.Port
	log.Printf("Server starting on port %s", cfg.Port)
	log.Printf("Environment: %s", cfg.Environment)

	srv := &http.Server{
		Handler: gorillahandlers.CORS(originsOk, headersOk, methodsOk)(router),
		Addr:    addr,
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
	}

	log.Fatal(srv.ListenAndServe())
}