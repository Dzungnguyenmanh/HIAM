package main

import (
	"log"
	"os"

	"github.com/user-management/domain/entity"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// Get database URL from environment variable
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	// Connect to database
	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Perform migrations
	log.Println("Running database migrations...")
	err = migrateDatabase(db)
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// Create default roles if they don't exist
	log.Println("Setting up default roles...")
	err = setupDefaultRoles(db)
	if err != nil {
		log.Fatalf("Failed to setup default roles: %v", err)
	}

	// Create default admin user if it doesn't exist
	log.Println("Setting up default admin user...")
	err = setupDefaultAdminUser(db)
	if err != nil {
		log.Fatalf("Failed to setup default admin user: %v", err)
	}

	log.Println("Migration completed successfully")
}

// migrateDatabase performs database migrations
func migrateDatabase(db *gorm.DB) error {
	// AutoMigrate creates/updates tables based on entity definitions
	err := db.AutoMigrate(
		&entity.User{},
		&entity.Role{},
		&entity.Permission{},
		&entity.UserRole{},
		&entity.RolePermission{},
		&entity.RefreshToken{},
		&entity.ExternalLogin{},
		&entity.AuditLog{},
	)
	if err != nil {
		return err
	}

	return nil
}

// setupDefaultRoles creates default roles if they don't exist
func setupDefaultRoles(db *gorm.DB) error {
	// Define default roles
	defaultRoles := []entity.Role{
		{
			Name:        "admin",
			Description: "Administrator role with full access",
		},
		{
			Name:        "user",
			Description: "Regular user with limited access",
		},
		{
			Name:        "guest",
			Description: "Guest user with minimal access",
		},
	}

	// Create each role if it doesn't exist
	for _, role := range defaultRoles {
		var existingRole entity.Role
		result := db.Where("name = ?", role.Name).First(&existingRole)
		if result.Error != nil {
			if result.Error == gorm.ErrRecordNotFound {
				// Role doesn't exist, create it
				if err := db.Create(&role).Error; err != nil {
					return err
				}
				log.Printf("Created role: %s", role.Name)
			} else {
				return result.Error
			}
		} else {
			log.Printf("Role already exists: %s", role.Name)
		}
	}

	return nil
}

// setupDefaultAdminUser creates a default admin user if no users exist
func setupDefaultAdminUser(db *gorm.DB) error {
	// Check if any users exist
	var count int64
	if err := db.Model(&entity.User{}).Count(&count).Error; err != nil {
		return err
	}

	// If users already exist, no need to create a default admin
	if count > 0 {
		log.Println("Users already exist, skipping default admin creation")
		return nil
	}

	// Create default admin password (in production, this should be generated and provided securely)
	defaultPassword := os.Getenv("DEFAULT_ADMIN_PASSWORD")
	if defaultPassword == "" {
		defaultPassword = "Admin@123" // Default password if not provided
		log.Println("Warning: Using default admin password. Please change it immediately in production.")
	}

	// Hash the password
	hashedPassword, err := hashPassword(defaultPassword)
	if err != nil {
		return err
	}

	// Create admin user
	adminUser := entity.User{
		Username:     "admin",
		Email:        "admin@example.com",
		PasswordHash: hashedPassword,
		FirstName:    "System",
		LastName:     "Administrator",
		Provider:     "local",
		IsActive:     true,
	}

	// Save admin user
	if err := db.Create(&adminUser).Error; err != nil {
		return err
	}

	log.Printf("Created admin user: %s", adminUser.Username)

	// Get admin role
	var adminRole entity.Role
	if err := db.Where("name = ?", "admin").First(&adminRole).Error; err != nil {
		return err
	}

	// Assign admin role to admin user
	userRole := entity.UserRole{
		UserID: adminUser.ID,
		RoleID: adminRole.ID,
	}

	if err := db.Create(&userRole).Error; err != nil {
		return err
	}

	log.Printf("Assigned admin role to user: %s", adminUser.Username)

	return nil
}

// hashPassword hashes a password using bcrypt
func hashPassword(password string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedBytes), nil
}