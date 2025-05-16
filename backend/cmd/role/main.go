package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
)

// RoleService is the role management microservice
func main() {
	// Determine port from environment variable or use default
	port := os.Getenv("SERVICE_PORT")
	if port == "" {
		port = "8083" // Default role service port
	}

	portInt, err := strconv.Atoi(port)
	if err != nil {
		log.Fatalf("Invalid port: %v", err)
	}

	// Setup routes
	setupRoleService(portInt)
}

// setupRoleService configures and runs the Role Service
func setupRoleService(port int) {
	log.Printf("Starting Role Service on port %d", port)

	// Configure routes
	http.HandleFunc("/", handleRoot)
	http.HandleFunc("/health", handleHealth)
	http.HandleFunc("/roles", handleRoles)
	http.HandleFunc("/roles/", handleRoleDetail)
	http.HandleFunc("/permissions", handlePermissions)
	http.HandleFunc("/roles/assign", handleRoleAssignment)

	// Start the server
	addr := fmt.Sprintf("0.0.0.0:%d", port)
	log.Fatal(http.ListenAndServe(addr, nil))
}

// Route handlers
func handleRoot(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Role Management Service API")
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"status":"ok","message":"Role Service is running"}`)
}

func handleRoles(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	if r.Method == http.MethodGet {
		// List roles
		fmt.Fprintf(w, `{"roles":[
			{"id":1,"name":"admin","description":"Administrator with full access"},
			{"id":2,"name":"user","description":"Regular user"},
			{"id":3,"name":"manager","description":"Department manager"}
		]}`)
	} else if r.Method == http.MethodPost {
		// Create role
		fmt.Fprintf(w, `{"id":4,"name":"auditor","description":"System auditor"}`)
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleRoleDetail(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	if r.Method == http.MethodGet {
		// Get role details
		fmt.Fprintf(w, `{
			"id":1,
			"name":"admin",
			"description":"Administrator with full access",
			"permissions":["user:create", "user:read", "user:update", "user:delete", "role:create", "role:read", "role:update", "role:delete"],
			"created_at":"2025-01-01T00:00:00Z",
			"updated_at":"2025-05-16T12:00:00Z"
		}`)
	} else if r.Method == http.MethodPut {
		// Update role
		fmt.Fprintf(w, `{"id":1,"name":"admin","description":"System Administrator with full access"}`)
	} else if r.Method == http.MethodDelete {
		// Delete role
		w.WriteHeader(http.StatusNoContent)
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func handlePermissions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"permissions":[
		{"id":"user:create","description":"Create users"},
		{"id":"user:read","description":"Read user information"},
		{"id":"user:update","description":"Update user information"},
		{"id":"user:delete","description":"Delete users"},
		{"id":"role:create","description":"Create roles"},
		{"id":"role:read","description":"Read role information"},
		{"id":"role:update","description":"Update role information"},
		{"id":"role:delete","description":"Delete roles"}
	]}`)
}

func handleRoleAssignment(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	if r.Method == http.MethodPost {
		// Assign role to user
		fmt.Fprintf(w, `{"success":true,"user_id":2,"role_id":3}`)
	} else if r.Method == http.MethodDelete {
		// Remove role from user
		fmt.Fprintf(w, `{"success":true}`)
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}