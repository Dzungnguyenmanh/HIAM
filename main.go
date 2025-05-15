package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	// Get port from environment, default to 5000
	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}

	// Create a simple HTTP server to satisfy the workflow
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("User Management System - Go to /api/health for system status"))
	})

	http.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok","message":"Use 'go run cmd/app/main.go' to start the actual application"}`))
	})

	// Start the server
	log.Printf("Starting simple HTTP server on port %s...", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}