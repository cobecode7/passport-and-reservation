package handlers

import (
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"

	"reservation-web-app/config"
	"reservation-web-app/models"
	"reservation-web-app/utils"
)

// Template functions for use in templates
var templateFuncs = template.FuncMap{
	"add": func(a, b int) int {
		return a + b
	},
	"sub": func(a, b int) int {
		return a - b
	},
	"mul": func(a, b int) int {
		return a * b
	},
	"loop": func(n int) []int {
		var items []int
		for i := 0; i < n; i++ {
			items = append(items, i)
		}
		return items
	},
}

// HomePage handles GET /
func HomePage(w http.ResponseWriter, r *http.Request) {
	cfg, err := config.LoadConfig()
	if err != nil {
		http.Error(w, "Configuration error", http.StatusInternalServerError)
		return
	}

	// Get user language preference
	lang := getLanguage(r)

	data := struct {
		AppName string
		Lang    utils.Language
		T       func(string) string
	}{
		AppName: cfg.AppName,
		Lang:    lang,
		T:       func(key string) string { return utils.T(lang, key) },
	}

	tmpl, err := template.New("home.html").Funcs(templateFuncs).ParseFiles("templates/home.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, data)
}

// ReservationListPage handles GET /reservations
func ReservationListPage(w http.ResponseWriter, r *http.Request) {
	cfg, err := config.LoadConfig()
	if err != nil {
		http.Error(w, "Configuration error", http.StatusInternalServerError)
		return
	}

	// Get user language preference
	lang := getLanguage(r)

	// Check if advanced search is requested
	isAdvancedSearch := r.URL.Query().Get("advanced") == "true"
	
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

	var reservations []models.Reservation
	var total int64
	
	if isAdvancedSearch {
		// Perform advanced search
		var params models.SearchParams
		params.Query = r.URL.Query().Get("q")
		params.Status = r.URL.Query().Get("status")
		params.ServiceType = r.URL.Query().Get("service_type")
		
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
		
		params.Limit = limit
		params.Offset = offset

		reservations, total, err = models.AdvancedSearchReservations(params)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		// Regular search or get all
		query := r.URL.Query().Get("q")
		if query != "" {
			// Perform simple search
			reservations, total, err = models.SearchReservations(query, limit, offset)
		} else {
			// Get all reservations
			reservations, total, err = models.GetAllReservations(limit, offset)
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	totalPages := int((total + int64(limit) - 1) / int64(limit))

	// Prepare template data
	type PageData struct {
		AppName      string
		Lang         utils.Language
		T            func(string) string
		Reservations []models.Reservation
		Page         int
		Limit        int
		Total        int64
		TotalPages   int
		// Filter values for preserving them in the UI
		Query       string
		Status      string
		ServiceType string
		FromDate    string
		ToDate      string
	}
	
	data := PageData{
		AppName:      cfg.AppName,
		Lang:         lang,
		T:            func(key string) string { return utils.T(lang, key) },
		Reservations: reservations,
		Page:         page,
		Limit:        limit,
		Total:        total,
		TotalPages:   totalPages,
		Query:        r.URL.Query().Get("q"),
		Status:       r.URL.Query().Get("status"),
		ServiceType:  r.URL.Query().Get("service_type"),
		FromDate:     r.URL.Query().Get("from_date"),
		ToDate:       r.URL.Query().Get("to_date"),
	}

	tmpl, err := template.New("reservation_list.html").Funcs(templateFuncs).ParseFiles("templates/reservation_list.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, data)
}

// NewReservationPage handles GET /reservations/new
func NewReservationPage(w http.ResponseWriter, r *http.Request) {
	cfg, err := config.LoadConfig()
	if err != nil {
		http.Error(w, "Configuration error", http.StatusInternalServerError)
		return
	}

	// Get user language preference
	lang := getLanguage(r)

	data := struct {
		AppName string
		Lang    utils.Language
		T       func(string) string
	}{
		AppName: cfg.AppName,
		Lang:    lang,
		T:       func(key string) string { return utils.T(lang, key) },
	}

	tmpl, err := template.New("new_reservation.html").Funcs(templateFuncs).ParseFiles("templates/new_reservation.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, data)
}

// ViewReservationPage handles GET /reservations/{id}
func ViewReservationPage(w http.ResponseWriter, r *http.Request) {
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

	// Get user language preference
	lang := getLanguage(r)

	data := struct {
		AppName string
		Lang    utils.Language
		T       func(string) string
	}{
		AppName: cfg.AppName,
		Lang:    lang,
		T:       func(key string) string { return utils.T(lang, key) },
	}

	tmpl, err := template.New("login.html").Funcs(templateFuncs).ParseFiles("templates/login.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, data)
}

// getLanguage extracts language preference from request
func getLanguage(r *http.Request) utils.Language {
	// Check for language in query parameter
	langParam := r.URL.Query().Get("lang")
	if langParam != "" {
		return utils.DetectLanguage(langParam)
	}

	// Check for language in cookie
	cookie, err := r.Cookie("lang")
	if err == nil && cookie.Value != "" {
		return utils.DetectLanguage(cookie.Value)
	}

	// Check for language in Accept-Language header
	acceptLang := r.Header.Get("Accept-Language")
	if acceptLang != "" {
		// Simplified: just take the first part before the comma
		parts := strings.Split(acceptLang, ",")
		if len(parts) > 0 {
			// Further simplify by taking just the language code (first 2 chars)
			if len(parts[0]) >= 2 {
				return utils.DetectLanguage(parts[0][:2])
			}
		}
	}

	// Default to English
	return utils.English
}

// SetLanguageHandler handles setting the user's language preference
func SetLanguageHandler(w http.ResponseWriter, r *http.Request) {
	lang := r.URL.Query().Get("lang")
	if lang == "" {
		http.Error(w, "Language parameter is required", http.StatusBadRequest)
		return
	}

	// Validate language
	validLang := utils.DetectLanguage(lang)

	// Set language preference in cookie
	http.SetCookie(w, &http.Cookie{
		Name:    "lang",
		Value:   string(validLang),
		Path:    "/",
		Expires: time.Now().Add(365 * 24 * time.Hour), // 1 year
	})

	// Redirect back to referer or home
	redirectURL := r.Header.Get("Referer")
	if redirectURL == "" {
		redirectURL = "/"
	}
	
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}