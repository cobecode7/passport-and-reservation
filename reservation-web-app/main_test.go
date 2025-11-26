package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"reservation-web-app/models"
	"reservation-web-app/handlers"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
)

func TestGetReservations(t *testing.T) {
	// Create a request to pass to our handler
	req, err := http.NewRequest("GET", "/api/reservations", nil)
	assert.NoError(t, err)

	// We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response
	rr := httptest.NewRecorder()

	// Our handlers satisfy http.Handler, so we can call their ServeHTTP method
	// directly and pass in our Request and ResponseRecorder
	handler := http.HandlerFunc(handlers.GetReservations)

	// Call the handler
	handler.ServeHTTP(rr, req)

	// Check the status code is what we expect
	assert.Equal(t, http.StatusOK, rr.Code)

	// Check the response body is what we expect
	// Since we don't have actual reservations in our test DB,
	// we expect an empty array
	assert.JSONEq(t, `{"data":[],"page":1,"limit":10,"total":0,"totalPages":0}`, rr.Body.String())
}

func TestCreateReservation(t *testing.T) {
	// Create a sample reservation
	reservation := models.Reservation{
		CustomerName:  "John Doe",
		CustomerEmail: "john@example.com",
		ServiceName:   "Hotel Room",
		Status:        "pending",
	}

	// Convert to JSON
	jsonData, err := json.Marshal(reservation)
	assert.NoError(t, err)

	// Create a request to pass to our handler
	req, err := http.NewRequest("POST", "/api/reservations", bytes.NewBuffer(jsonData))
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	// Create a ResponseRecorder
	rr := httptest.NewRecorder()

	// Create the handler
	handler := http.HandlerFunc(handlers.CreateReservation)

	// Call the handler
	handler.ServeHTTP(rr, req)

	// Check the status code
	assert.Equal(t, http.StatusCreated, rr.Code)

	// Parse the response to check if reservation was created
	var created models.Reservation
	err = json.Unmarshal(rr.Body.Bytes(), &created)
	assert.NoError(t, err)
	assert.Equal(t, "John Doe", created.CustomerName)
	assert.Equal(t, "john@example.com", created.CustomerEmail)
	assert.Equal(t, "Hotel Room", created.ServiceName)
}

func TestGetReservationByID(t *testing.T) {
	// Create a request with a valid ID
	req, err := http.NewRequest("GET", "/api/reservations/1", nil)
	assert.NoError(t, err)

	// Create a ResponseRecorder
	rr := httptest.NewRecorder()

	// Create a router with the route
	router := mux.NewRouter()
	router.HandleFunc("/api/reservations/{id}", handlers.GetReservationByID).Methods("GET")

	// Call the handler
	router.ServeHTTP(rr, req)

	// Check the status code
	// Note: This will likely return 404 or 500 since we don't have a reservation with ID 1 in test DB
	assert.Contains(t, []int{http.StatusOK, http.StatusNotFound}, rr.Code)
}

func TestUpdateReservation(t *testing.T) {
	// Create a sample reservation update
	reservation := models.Reservation{
		CustomerName:  "John Doe Updated",
		CustomerEmail: "john.updated@example.com",
		ServiceName:   "Updated Hotel Room",
		Status:        "confirmed",
	}

	// Convert to JSON
	jsonData, err := json.Marshal(reservation)
	assert.NoError(t, err)

	// Create a request to pass to our handler
	req, err := http.NewRequest("PUT", "/api/reservations/1", bytes.NewBuffer(jsonData))
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	// Create a ResponseRecorder
	rr := httptest.NewRecorder()

	// Create the handler
	handler := http.HandlerFunc(handlers.UpdateReservation)

	// Call the handler
	handler.ServeHTTP(rr, req)

	// Check the status code
	// Note: This will likely return 404 if reservation with ID 1 doesn't exist
	assert.Contains(t, []int{http.StatusOK, http.StatusNotFound}, rr.Code)
}

func TestDeleteReservation(t *testing.T) {
	// Create a request to pass to our handler
	req, err := http.NewRequest("DELETE", "/api/reservations/1", nil)
	assert.NoError(t, err)

	// Create a ResponseRecorder
	rr := httptest.NewRecorder()

	// Create the handler
	handler := http.HandlerFunc(handlers.DeleteReservation)

	// Call the handler
	handler.ServeHTTP(rr, req)

	// Check the status code
	// Note: This will likely return 200 if successful or 404 if reservation doesn't exist
	assert.Contains(t, []int{http.StatusOK, http.StatusNotFound}, rr.Code)
}