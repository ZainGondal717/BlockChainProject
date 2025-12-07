package models

import (
	"fmt"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB
var IsDBConnected bool = false

// InitDB initializes the database connection
func InitDB() error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		DB = nil
		IsDBConnected = false
		return fmt.Errorf("DATABASE_URL environment variable not set")
	}

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		DB = nil
		IsDBConnected = false
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	IsDBConnected = true
	return nil
}

// AutoMigrate runs database migrations
func AutoMigrate() error {
	return DB.AutoMigrate(
		&User{},
		&Block{},
		&Transaction{},
		&UTXO{},
		&Beneficiary{},
		&SystemLog{},
		&ZakatRecord{},
	)
}

// GetDB returns the database instance
func GetDB() *gorm.DB {
	return DB
}
