package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"passport-web-app/models"

	"github.com/gorilla/mux"
)

// GetPassports handles GET /api/passports
func GetPassports(w http.ResponseWriter, r *http.Request) {
	passports, err := models.GetAllPassports()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(passports)
}

// GetPassportByID handles GET /api/passports/{id}
func GetPassportByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	passport, err := models.GetPassport(uint(id))
	if err != nil {
		http.Error(w, "Passport not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(passport)
}

// CreatePassport handles POST /api/passports
func CreatePassport(w http.ResponseWriter, r *http.Request) {
	var passport models.Passport
	if err := json.NewDecoder(r.Body).Decode(&passport); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if err := models.CreatePassport(&passport); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(passport)
}

// UpdatePassport handles PUT /api/passports/{id}
func UpdatePassport(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var passport models.Passport
	if err := json.NewDecoder(r.Body).Decode(&passport); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if err := models.UpdatePassport(uint(id), &passport); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(passport)
}

// DeletePassport handles DELETE /api/passports/{id}
func DeletePassport(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	if err := models.DeletePassport(uint(id)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// SearchPassports handles GET /api/passports/search
func SearchPassports(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		http.Error(w, "Query parameter 'q' is required", http.StatusBadRequest)
		return
	}

	passports, err := models.SearchPassports(query)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(passports)
}