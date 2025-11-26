package models

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var testDB *gorm.DB

func TestMain(m *testing.M) {
	// Initialize test database
	var err error
	testDB, err = gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	// Migrate the schema
	testDB.AutoMigrate(&Reservation{}, &User{}, &ReservationStatus{})

	// Run tests
	exitCode := m.Run()

	// Cleanup
	os.Exit(exitCode)
}

func TestCreateReservation(t *testing.T) {
	reservation := &Reservation{
		CustomerName:  "Test Customer",
		CustomerEmail: "test@example.com",
		CustomerPhone: "1234567890",
		ServiceType:   "hotel",
		ServiceName:   "Standard Room",
		Status:        "pending",
		NumberOfGuests: 2,
	}

	err := CreateReservation(reservation)
	assert.NoError(t, err)
	assert.NotZero(t, reservation.ID)
}

func TestGetReservation(t *testing.T) {
	// First create a reservation
	reservation := &Reservation{
		CustomerName:  "Test Customer",
		CustomerEmail: "test@example.com",
		ServiceName:   "Test Service",
		Status:        "pending",
	}

	err := CreateReservation(reservation)
	assert.NoError(t, err)

	// Then retrieve it
	retrieved, err := GetReservation(reservation.ID)
	assert.NoError(t, err)
	assert.Equal(t, "Test Customer", retrieved.CustomerName)
	assert.Equal(t, "test@example.com", retrieved.CustomerEmail)
}

func TestUpdateReservation(t *testing.T) {
	// First create a reservation
	reservation := &Reservation{
		CustomerName:  "Original Customer",
		CustomerEmail: "original@example.com",
		ServiceName:   "Original Service",
		Status:        "pending",
	}

	err := CreateReservation(reservation)
	assert.NoError(t, err)

	// Update the reservation
	updatedReservation := &Reservation{
		CustomerName:  "Updated Customer",
		CustomerEmail: "updated@example.com",
		ServiceName:   "Updated Service",
		Status:        "confirmed",
	}

	err = UpdateReservation(reservation.ID, updatedReservation)
	assert.NoError(t, err)

	// Verify the update
	retrieved, err := GetReservation(reservation.ID)
	assert.NoError(t, err)
	assert.Equal(t, "Updated Customer", retrieved.CustomerName)
	assert.Equal(t, "updated@example.com", retrieved.CustomerEmail)
	assert.Equal(t, "confirmed", retrieved.Status)
}

func TestDeleteReservation(t *testing.T) {
	// Create a reservation to delete
	reservation := &Reservation{
		CustomerName:  "To Delete Customer",
		CustomerEmail: "delete@example.com",
		ServiceName:   "To Delete Service",
		Status:        "pending",
	}

	err := CreateReservation(reservation)
	assert.NoError(t, err)

	// Delete the reservation
	err = DeleteReservation(reservation.ID)
	assert.NoError(t, err)

	// Verify it's deleted
	_, err = GetReservation(reservation.ID)
	assert.Error(t, err)
}

func TestGetAllReservations(t *testing.T) {
	// Get all reservations (should be empty initially)
	reservations, total, err := GetAllReservations(10, 0)
	assert.NoError(t, err)
	assert.Equal(t, int64(0), total)
	assert.Equal(t, 0, len(reservations))

	// Create a few reservations
	for i := 0; i < 3; i++ {
		reservation := &Reservation{
			CustomerName:  "Customer " + string(rune(i+'0')),
			CustomerEmail: "customer" + string(rune(i+'0')) + "@example.com",
			ServiceName:   "Service " + string(rune(i+'0')),
			Status:        "pending",
		}
		err := CreateReservation(reservation)
		assert.NoError(t, err)
	}

	// Get all reservations again
	reservations, total, err = GetAllReservations(10, 0)
	assert.NoError(t, err)
	assert.Equal(t, int64(3), total)
	assert.Equal(t, 3, len(reservations))
}

func TestSearchReservations(t *testing.T) {
	// Create some test reservations
	reservations := []Reservation{
		{CustomerName: "John Doe", CustomerEmail: "john@example.com", ServiceName: "Hotel Booking", Status: "pending"},
		{CustomerName: "Jane Smith", CustomerEmail: "jane@example.com", ServiceName: "Restaurant Reservation", Status: "confirmed"},
		{CustomerName: "Bob Johnson", CustomerEmail: "bob@example.com", ServiceName: "Event Ticket", Status: "cancelled"},
	}

	for _, r := range reservations {
		err := CreateReservation(&r)
		assert.NoError(t, err)
	}

	// Test search by customer name
	results, total, err := SearchReservations("John", 10, 0)
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, total, int64(1))
	assert.GreaterOrEqual(t, len(results), 1)

	// Test search by email
	results, total, err = SearchReservations("jane", 10, 0)
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, total, int64(1))
	assert.GreaterOrEqual(t, len(results), 1)
	assert.Equal(t, "Jane Smith", results[0].CustomerName)

	// Test search by service name
	results, total, err = SearchReservations("Hotel", 10, 0)
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, total, int64(1))
	assert.GreaterOrEqual(t, len(results), 1)
	assert.Equal(t, "John Doe", results[0].CustomerName)
}