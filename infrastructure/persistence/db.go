package persistence

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/user-management/domain/entity"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// NewDB creates a new database connection
func NewDB() (*gorm.DB, error) {
	// Get database connection details from environment variables
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		// Build connection string from individual environment variables
		host := os.Getenv("DB_HOST")
		port := os.Getenv("DB_PORT")
		user := os.Getenv("DB_USER")
		password := os.Getenv("DB_PASSWORD")
		dbname := os.Getenv("DB_NAME")

		if host != "" && port != "" && user != "" && dbname != "" {
			dbURL = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
				host, port, user, password, dbname)
		} else {
			return nil, fmt.Errorf("database connection information is missing")
		}
	}

	// Configure logger
	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold: time.Second,
			LogLevel:      logger.Info,
			Colorful:      true,
		},
	)

	// Open database connection
	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{
		Logger: newLogger,
	})
	if err != nil {
		return nil, err
	}

	// Configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	return db, nil
}

// AutoMigrate migrates database schema
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&entity.User{},
		&entity.Role{},
		&entity.ExternalLogin{},
		&entity.RefreshToken{},
		&entity.AuditLog{},
	)
}

// SeedDefaultRoles creates default roles if they don't exist
func SeedDefaultRoles(db *gorm.DB) error {
	// Create default user role
	var userRole entity.Role
	result := db.Where("name = ?", "user").First(&userRole)
	if result.RowsAffected == 0 {
		userRole = entity.Role{
			Name:        "user",
			Description: "Regular user",
		}
		if err := db.Create(&userRole).Error; err != nil {
			return err
		}
	}

	// Create admin role
	var adminRole entity.Role
	result = db.Where("name = ?", "admin").First(&adminRole)
	if result.RowsAffected == 0 {
		adminRole = entity.Role{
			Name:        "admin",
			Description: "Administrator",
		}
		if err := db.Create(&adminRole).Error; err != nil {
			return err
		}
	}

	return nil
}