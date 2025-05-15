package main

import (
        "context"
        "fmt"
        "log"
        "net/http"
        "os"
        "os/signal"
        "syscall"
        "time"

        "github.com/gin-gonic/gin"
        "github.com/user-management/infrastructure/persistence"
)

func main() {
        // Set up context for graceful shutdown
        ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
        defer stop()

        // Initialize database connection
        db, err := persistence.NewDB()
        if err != nil {
                log.Fatalf("Failed to connect to database: %v", err)
        }

        // Automatically migrate database schema
        if err := persistence.AutoMigrate(db); err != nil {
                log.Fatalf("Failed to migrate database: %v", err)
        }

        // Seed default roles
        if err := persistence.SeedDefaultRoles(db); err != nil {
                log.Fatalf("Failed to seed default roles: %v", err)
        }

        // Initialize repositories
        userRepo := persistence.NewUserRepository(db)
        roleRepo := persistence.NewRoleRepository(db)
        auditRepo := persistence.NewAuditLogRepository(db)
        tokenRepo := persistence.NewRefreshTokenRepository(db)

        // Set up Gin router
        r := gin.Default()

        // Define API routes
        r.GET("/health", func(c *gin.Context) {
                c.JSON(200, gin.H{
                        "status": "ok",
                        "time":   time.Now().Format(time.RFC3339),
                })
        })

        // Get port from environment or use default
        port := os.Getenv("PORT")
        if port == "" {
                port = "8080"
        }

        // Start the server in a goroutine
        srv := &http.Server{
                Addr:    fmt.Sprintf("0.0.0.0:%s", port),
                Handler: r,
        }

        go func() {
                if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
                        log.Fatalf("Failed to start server: %v", err)
                }
        }()

        log.Printf("Server started on port %s", port)

        // Wait for interrupt signal to gracefully shut down the server
        <-ctx.Done()
        log.Println("Shutting down server...")

        // Create a timeout context for shutdown
        shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
        defer cancel()

        if err := srv.Shutdown(shutdownCtx); err != nil {
                log.Fatalf("Server forced to shutdown: %v", err)
        }

        log.Println("Server exited properly")
}