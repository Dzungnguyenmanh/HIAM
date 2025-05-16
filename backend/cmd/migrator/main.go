package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq"
)

// Simple database migrator for the IAM system
func main() {
	log.Println("Starting database migration...")

	// Get database connection string from environment
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL environment variable is not set")
	}

	// Connect to database
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Test the connection
	err = db.Ping()
	if err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	// Wait for database to be ready
	waitForDatabase(db)

	// Run migrations
	log.Println("Running migrations...")
	err = runMigrations(db)
	if err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	log.Println("Migration completed successfully")
}

// Wait for database to be fully ready
func waitForDatabase(db *sql.DB) {
	log.Println("Waiting for database to be ready...")
	maxAttempts := 10
	for i := 0; i < maxAttempts; i++ {
		err := db.Ping()
		if err == nil {
			log.Println("Database is ready")
			return
		}
		log.Printf("Database not ready yet, waiting... (attempt %d/%d)", i+1, maxAttempts)
		time.Sleep(2 * time.Second)
	}
	log.Fatal("Database not available after maximum attempts")
}

// Run migrations
func runMigrations(db *sql.DB) error {
	log.Println("Creating schema_migrations table if it doesn't exist...")
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INT PRIMARY KEY,
			applied_at TIMESTAMP NOT NULL DEFAULT NOW()
		)
	`)
	if err != nil {
		return fmt.Errorf("failed to create schema_migrations table: %w", err)
	}

	// Get the current schema version
	var currentVersion int
	err = db.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_migrations").Scan(&currentVersion)
	if err != nil {
		return fmt.Errorf("failed to get current schema version: %w", err)
	}

	log.Printf("Current schema version: %d", currentVersion)

	// Define migrations
	migrations := []struct {
		version int
		up      string
	}{
		{
			version: 1,
			up: `
				CREATE TABLE IF NOT EXISTS users (
					id SERIAL PRIMARY KEY,
					username VARCHAR(64) NOT NULL UNIQUE,
					email VARCHAR(255) NOT NULL UNIQUE,
					password_hash VARCHAR(255) NOT NULL,
					first_name VARCHAR(64),
					last_name VARCHAR(64),
					is_active BOOLEAN NOT NULL DEFAULT true,
					is_verified BOOLEAN NOT NULL DEFAULT false,
					created_at TIMESTAMP NOT NULL DEFAULT NOW(),
					updated_at TIMESTAMP NOT NULL DEFAULT NOW()
				)
			`,
		},
		{
			version: 2,
			up: `
				CREATE TABLE IF NOT EXISTS roles (
					id SERIAL PRIMARY KEY,
					name VARCHAR(64) NOT NULL UNIQUE,
					description TEXT,
					created_at TIMESTAMP NOT NULL DEFAULT NOW(),
					updated_at TIMESTAMP NOT NULL DEFAULT NOW()
				)
			`,
		},
		{
			version: 3,
			up: `
				CREATE TABLE IF NOT EXISTS user_roles (
					user_id INT REFERENCES users(id) ON DELETE CASCADE,
					role_id INT REFERENCES roles(id) ON DELETE CASCADE,
					created_at TIMESTAMP NOT NULL DEFAULT NOW(),
					PRIMARY KEY (user_id, role_id)
				)
			`,
		},
		{
			version: 4,
			up: `
				CREATE TABLE IF NOT EXISTS permissions (
					id VARCHAR(64) PRIMARY KEY,
					description TEXT,
					created_at TIMESTAMP NOT NULL DEFAULT NOW()
				)
			`,
		},
		{
			version: 5,
			up: `
				CREATE TABLE IF NOT EXISTS role_permissions (
					role_id INT REFERENCES roles(id) ON DELETE CASCADE,
					permission_id VARCHAR(64) REFERENCES permissions(id) ON DELETE CASCADE,
					created_at TIMESTAMP NOT NULL DEFAULT NOW(),
					PRIMARY KEY (role_id, permission_id)
				)
			`,
		},
		{
			version: 6,
			up: `
				CREATE TABLE IF NOT EXISTS user_mfa (
					user_id INT REFERENCES users(id) ON DELETE CASCADE,
					method VARCHAR(20) NOT NULL,
					is_enabled BOOLEAN NOT NULL DEFAULT false,
					secret TEXT,
					backup_codes TEXT[],
					last_used TIMESTAMP,
					created_at TIMESTAMP NOT NULL DEFAULT NOW(),
					updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
					PRIMARY KEY (user_id, method)
				)
			`,
		},
		{
			version: 7,
			up: `
				CREATE TABLE IF NOT EXISTS sessions (
					id VARCHAR(64) PRIMARY KEY,
					user_id INT REFERENCES users(id) ON DELETE CASCADE,
					ip_address VARCHAR(45),
					user_agent TEXT,
					is_mfa_verified BOOLEAN NOT NULL DEFAULT false,
					created_at TIMESTAMP NOT NULL DEFAULT NOW(),
					expires_at TIMESTAMP NOT NULL
				)
			`,
		},
		{
			version: 8,
			up: `
				INSERT INTO roles (name, description)
				VALUES 
				  ('admin', 'Administrator with full system access'),
				  ('user', 'Regular user with limited access'),
				  ('manager', 'Manager with department-level access')
				ON CONFLICT (name) DO NOTHING
			`,
		},
		{
			version: 9,
			up: `
				INSERT INTO permissions (id, description)
				VALUES 
				  ('user:create', 'Create users'),
				  ('user:read', 'Read user information'),
				  ('user:update', 'Update user information'),
				  ('user:delete', 'Delete users'),
				  ('role:create', 'Create roles'),
				  ('role:read', 'Read role information'),
				  ('role:update', 'Update role information'),
				  ('role:delete', 'Delete roles'),
				  ('mfa:manage', 'Manage MFA settings')
				ON CONFLICT (id) DO NOTHING
			`,
		},
		{
			version: 10,
			up: `
				-- Assign all permissions to admin role
				INSERT INTO role_permissions (role_id, permission_id)
				SELECT 
				  (SELECT id FROM roles WHERE name = 'admin'),
				  id
				FROM permissions
				ON CONFLICT (role_id, permission_id) DO NOTHING
			`,
		},
	}

	// Apply migrations
	for _, migration := range migrations {
		if migration.version > currentVersion {
			log.Printf("Applying migration %d...", migration.version)
			
			// Start a transaction
			tx, err := db.Begin()
			if err != nil {
				return fmt.Errorf("failed to start transaction for migration %d: %w", migration.version, err)
			}

			// Apply the migration
			_, err = tx.Exec(migration.up)
			if err != nil {
				tx.Rollback()
				return fmt.Errorf("failed to apply migration %d: %w", migration.version, err)
			}

			// Record the migration
			_, err = tx.Exec("INSERT INTO schema_migrations (version) VALUES ($1)", migration.version)
			if err != nil {
				tx.Rollback()
				return fmt.Errorf("failed to record migration %d: %w", migration.version, err)
			}

			// Commit the transaction
			err = tx.Commit()
			if err != nil {
				return fmt.Errorf("failed to commit transaction for migration %d: %w", migration.version, err)
			}

			log.Printf("Migration %d applied successfully", migration.version)
		}
	}

	return nil
}