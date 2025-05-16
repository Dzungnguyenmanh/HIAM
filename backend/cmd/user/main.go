package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
)

// UserService is the user management microservice
func main() {
	// Determine port from environment variable or use default
	port := os.Getenv("SERVICE_PORT")
	if port == "" {
		port = "8082" // Default user service port
	}

	portInt, err := strconv.Atoi(port)
	if err != nil {
		log.Fatalf("Invalid port: %v", err)
	}

	// Setup routes
	setupUserService(portInt)
}

// setupUserService configures and runs the User Service
func setupUserService(port int) {
	log.Printf("Starting User Service on port %d", port)

	// Configure routes
	http.HandleFunc("/", handleRoot)
	http.HandleFunc("/health", handleHealth)
	http.HandleFunc("/users", handleUsers)
	http.HandleFunc("/users/", handleUserDetail)
	http.HandleFunc("/users/search", handleUserSearch)
	http.HandleFunc("/users/import", handleUserImport)
	http.HandleFunc("/users/export", handleUserExport)

	// Start the server
	addr := fmt.Sprintf("0.0.0.0:%d", port)
	log.Fatal(http.ListenAndServe(addr, nil))
}

// Route handlers
func handleRoot(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "User Management Service API")
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"status":"ok","message":"User Service is running"}`)
}

func handleUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	if r.Method == http.MethodGet {
		// List users
		fmt.Fprintf(w, `{"users":[{"id":1,"username":"admin","email":"admin@example.com"},{"id":2,"username":"user1","email":"user1@example.com"}]}`)
	} else if r.Method == http.MethodPost {
		// Create user
		fmt.Fprintf(w, `{"id":3,"username":"new_user","email":"new@example.com"}`)
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleUserDetail(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	if r.Method == http.MethodGet {
		// Get user details
		fmt.Fprintf(w, `{"id":1,"username":"admin","email":"admin@example.com","roles":["admin"],"last_login":"2025-05-16T12:00:00Z"}`)
	} else if r.Method == http.MethodPut {
		// Update user
		fmt.Fprintf(w, `{"id":1,"username":"admin","email":"admin.updated@example.com"}`)
	} else if r.Method == http.MethodDelete {
		// Delete user
		w.WriteHeader(http.StatusNoContent)
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleUserSearch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"users":[{"id":1,"username":"admin","email":"admin@example.com"}]}`)
}

func handleUserImport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"success":true,"imported":10,"errors":0}`)
}

func handleUserExport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"success":true,"export_url":"/exports/users_2025-05-16.csv"}`)
}