package handlers

import (
	"html/template"
	"net/http"
	"passport-web-app/config"
	"passport-web-app/models"
)

// HomePage handles GET /
func HomePage(w http.ResponseWriter, r *http.Request) {
	cfg, err := config.LoadConfig()
	if err != nil {
		http.Error(w, "Configuration error", http.StatusInternalServerError)
		return
	}

	data := struct {
		AppName string
	}{
		AppName: cfg.AppName,
	}

	tmpl, err := template.ParseFiles("templates/home.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, data)
}

// PassportListPage handles GET /passports
func PassportListPage(w http.ResponseWriter, r *http.Request) {
	cfg, err := config.LoadConfig()
	if err != nil {
		http.Error(w, "Configuration error", http.StatusInternalServerError)
		return
	}

	passports, err := models.GetAllPassports()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data := struct {
		AppName   string
		Passports []models.Passport
	}{
		AppName:   cfg.AppName,
		Passports: passports,
	}

	tmpl, err := template.ParseFiles("templates/passport_list.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, data)
}

// NewPassportPage handles GET /passports/new
func NewPassportPage(w http.ResponseWriter, r *http.Request) {
	cfg, err := config.LoadConfig()
	if err != nil {
		http.Error(w, "Configuration error", http.StatusInternalServerError)
		return
	}

	data := struct {
		AppName string
	}{
		AppName: cfg.AppName,
	}

	tmpl, err := template.ParseFiles("templates/new_passport.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, data)
}

// ViewPassportPage handles GET /passports/{id}
func ViewPassportPage(w http.ResponseWriter, r *http.Request) {
	// Implementation will be added later
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

// LoginPage handles GET /login
func LoginPage(w http.ResponseWriter, r *http.Request) {
	cfg, err := config.LoadConfig()
	if err != nil {
		http.Error(w, "Configuration error", http.StatusInternalServerError)
		return
	}

	data := struct {
		AppName string
	}{
		AppName: cfg.AppName,
	}

	tmpl, err := template.ParseFiles("templates/login.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, data)
}

