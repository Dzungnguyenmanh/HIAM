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
)

func main() {
        // Set up Gin router
        r := gin.Default()

        // Simple routes for now (we'll add full router later)
        r.GET("/", func(c *gin.Context) {
                c.JSON(200, gin.H{
                        "message": "Chào mừng đến với hệ thống Quản lý người dùng Go!",
                        "version": "1.0.0",
                })
        })

        r.GET("/health", func(c *gin.Context) {
                c.JSON(200, gin.H{
                        "status":  "ok",
                        "service": "user-management",
                        "time":    time.Now().Format(time.RFC3339),
                })
        })

        // Get port from environment or use default
        port := os.Getenv("PORT")
        if port == "" {
                port = "5000"
        }

        // Create server
        srv := &http.Server{
                Addr:    fmt.Sprintf("0.0.0.0:%s", port),
                Handler: r,
        }

        // Start server in a goroutine
        go func() {
                log.Printf("Server đang khởi chạy trên cổng %s...", port)
                if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
                        log.Fatalf("Lỗi khởi động server: %v", err)
                }
        }()

        // Wait for interrupt signal to gracefully shutdown the server
        quit := make(chan os.Signal, 1)
        signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
        <-quit
        log.Println("Đang tắt server...")

        // The context is used to inform the server it has 5 seconds to finish
        // the request it is currently handling
        ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
        defer cancel()
        if err := srv.Shutdown(ctx); err != nil {
                log.Fatal("Server bị buộc tắt:", err)
        }

        log.Println("Server đã tắt an toàn")
}