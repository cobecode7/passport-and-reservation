package models

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"passport-web-app/config"
)

var DB *gorm.DB

// ConnectDatabase connects to the database
func ConnectDatabase(cfg *config.Config) error {
	database, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		return err
	}

	// Migrate the schema
	database.AutoMigrate(&Passport{}, &User{}, &PassportStatus{})

	DB = database
	return nil
}

// GetPassport retrieves a passport by ID
func GetPassport(id uint) (*Passport, error) {
	var passport Passport
	result := DB.First(&passport, id)
	return &passport, result.Error
}

// GetAllPassports retrieves all passports
func GetAllPassports() ([]Passport, error) {
	var passports []Passport
	result := DB.Find(&passports)
	return passports, result.Error
}

// CreatePassport creates a new passport
func CreatePassport(passport *Passport) error {
	result := DB.Create(passport)
	return result.Error
}

// UpdatePassport updates an existing passport
func UpdatePassport(id uint, passport *Passport) error {
	result := DB.Model(&Passport{}).Where("id = ?", id).Updates(passport)
	return result.Error
}

// DeletePassport deletes a passport by ID
func DeletePassport(id uint) error {
	result := DB.Delete(&Passport{}, id)
	return result.Error
}

// SearchPassports searches passports by various criteria
func SearchPassports(query string) ([]Passport, error) {
	var passports []Passport
	result := DB.Where("full_name LIKE ? OR passport_number LIKE ? OR nationality LIKE ?", 
		"%"+query+"%", "%"+query+"%", "%"+query+"%").Find(&passports)
	return passports, result.Error
}