package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/user-management/api/handler"
	"github.com/user-management/api/middleware"
	"github.com/user-management/api/router"
	"github.com/user-management/domain/usecase"
	"github.com/user-management/infrastructure/auth"
	"github.com/user-management/infrastructure/auth/mfa"
	"github.com/user-management/infrastructure/persistence"
	"github.com/user-management/infrastructure/session"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// Load configuration from environment variables
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	// Setup logger
	logger := log.New(os.Stdout, "[USER-MANAGEMENT] ", log.LstdFlags)

	// Connect to database
	db, err := setupDatabase(dbURL)
	if err != nil {
		logger.Fatalf("Failed to connect to database: %v", err)
	}

	// Create repositories
	userRepo := persistence.NewUserRepository(db)
	roleRepo := persistence.NewRoleRepository(db)
	permissionRepo := persistence.NewPermissionRepository(db)
	refreshTokenRepo := persistence.NewRefreshTokenRepository(db)
	externalLoginRepo := persistence.NewExternalLoginRepository(db)
	auditLogRepo := persistence.NewAuditLogRepository(db)

	// Create auth components
	jwtConfig := auth.DefaultJWTConfig()
	jwtAuth := auth.NewJWTAuth(jwtConfig)

	totpConfig := mfa.DefaultTOTPConfig()
	totpAuth := mfa.NewTOTPAuth(totpConfig)

	// Create session manager (mock for now, Redis in production)
	sessionManager := createInMemorySessionManager()

	// Create use cases
	authUseCase := usecase.NewAuthUsecase(
		userRepo,
		refreshTokenRepo,
		jwtAuth,
	)

	userUseCase := usecase.NewUserUsecase(
		userRepo,
		roleRepo,
		auditLogRepo,
	)

	roleUseCase := usecase.NewRoleUsecase(
		roleRepo,
		auditLogRepo,
	)

	// Create handlers
	authHandler := handler.NewAuthHandler(authUseCase, userUseCase)
	userHandler := handler.NewUserHandler(userUseCase)
	roleHandler := handler.NewRoleHandler(roleUseCase, userUseCase)

	// Create middleware
	authMiddleware := middleware.NewAuthMiddleware(authUseCase)

	// Setup router
	r := router.SetupRouter(
		authHandler,
		userHandler,
		roleHandler,
		authMiddleware,
	)

	// Create and configure the server
	server := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	// Start the server in a separate goroutine
	go func() {
		logger.Println("Starting server on port 8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shut down the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Println("Shutting down server...")

	// Create a deadline for server shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Fatalf("Server forced to shutdown: %v", err)
	}

	logger.Println("Server exiting")
}

// setupDatabase sets up the database connection
func setupDatabase(dbURL string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{})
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

// createInMemorySessionManager creates a simple in-memory session manager for development
func createInMemorySessionManager() *InMemorySessionManager {
	return &InMemorySessionManager{
		sessions: make(map[string]sessionInfo),
	}
}

// InMemorySessionManager implements the session.Manager interface for development
type InMemorySessionManager struct {
	sessions map[string]sessionInfo
}

type sessionInfo struct {
	userID    uint
	state     string
	expiresAt time.Time
}

// CreateSession creates a new session
func (m *InMemorySessionManager) CreateSession(userID uint, state string, expiration time.Duration) (string, error) {
	sessionID := generateSessionID()
	m.sessions[sessionID] = sessionInfo{
		userID:    userID,
		state:     state,
		expiresAt: time.Now().Add(expiration),
	}
	return sessionID, nil
}

// GetSession gets a session by ID
func (m *InMemorySessionManager) GetSession(sessionID string) (uint, string, error) {
	info, ok := m.sessions[sessionID]
	if !ok {
		return 0, "", errors.New("session not found")
	}
	if time.Now().After(info.expiresAt) {
		delete(m.sessions, sessionID)
		return 0, "", errors.New("session expired")
	}
	return info.userID, info.state, nil
}

// DeleteSession deletes a session by ID
func (m *InMemorySessionManager) DeleteSession(sessionID string) error {
	delete(m.sessions, sessionID)
	return nil
}

// generateSessionID generates a random session ID
func generateSessionID() string {
	return "session-" + time.Now().Format(time.RFC3339Nano)
}

// Package errors needed for InMemorySessionManager
var errors = struct {
	New func(string) error
}{
	New: func(text string) error {
		return &errorString{text}
	},
}

type errorString struct {
	s string
}

func (e *errorString) Error() string {
	return e.s
}