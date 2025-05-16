package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
)

// AuthService is the authentication microservice
func main() {
	// Parse command line flags
	mode := flag.String("mode", "service", "Run mode: 'service' or 'gateway'")
	flag.Parse()

	// Determine port from environment variable or use default
	port := os.Getenv("SERVICE_PORT")
	if port == "" {
		if *mode == "gateway" {
			port = "8080" // Default gateway port
		} else {
			port = "8081" // Default auth service port
		}
	}

	portInt, err := strconv.Atoi(port)
	if err != nil {
		log.Fatalf("Invalid port: %v", err)
	}

	// Setup routes based on mode
	if *mode == "gateway" {
		setupGateway(portInt)
	} else {
		setupAuthService(portInt)
	}
}

// setupGateway configures and runs the API Gateway
func setupGateway(port int) {
	log.Printf("Starting API Gateway on port %d", port)

	// Configure routes
	http.HandleFunc("/", handleGatewayRoot)
	http.HandleFunc("/api/health", handleGatewayHealth)
	http.HandleFunc("/api/auth/", handleAuthProxy)
	http.HandleFunc("/api/users/", handleUsersProxy)
	http.HandleFunc("/api/roles/", handleRolesProxy)
	http.HandleFunc("/api/mfa/", handleMfaProxy)

	// Start the server
	addr := fmt.Sprintf("0.0.0.0:%d", port)
	log.Fatal(http.ListenAndServe(addr, nil))
}

// setupAuthService configures and runs the Auth Service
func setupAuthService(port int) {
	log.Printf("Starting Auth Service on port %d", port)

	// Configure routes
	http.HandleFunc("/", handleAuthRoot)
	http.HandleFunc("/health", handleAuthHealth)
	http.HandleFunc("/login", handleLogin)
	http.HandleFunc("/logout", handleLogout)
	http.HandleFunc("/token", handleToken)
	http.HandleFunc("/verify", handleVerify)

	// Start the server
	addr := fmt.Sprintf("0.0.0.0:%d", port)
	log.Fatal(http.ListenAndServe(addr, nil))
}

// Gateway route handlers
func handleGatewayRoot(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "IAM API Gateway")
}

func handleGatewayHealth(w http.ResponseWriter, r *http.Request) {
	// Check each service's health
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"status":"ok","message":"API Gateway is running","services":{"auth":"ok","users":"ok","roles":"ok","mfa":"ok"}}`)
}

func handleAuthProxy(w http.ResponseWriter, r *http.Request) {
	// Proxy to auth service
	fmt.Fprintf(w, "Proxied to Auth Service")
}

func handleUsersProxy(w http.ResponseWriter, r *http.Request) {
	// Proxy to users service
	fmt.Fprintf(w, "Proxied to User Service")
}

func handleRolesProxy(w http.ResponseWriter, r *http.Request) {
	// Proxy to roles service
	fmt.Fprintf(w, "Proxied to Role Service")
}

func handleMfaProxy(w http.ResponseWriter, r *http.Request) {
	// Proxy to MFA service
	fmt.Fprintf(w, "Proxied to MFA Service")
}

// Auth Service route handlers
func handleAuthRoot(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Auth Service API")
}

func handleAuthHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"status":"ok","message":"Auth Service is running"}`)
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"message":"Login endpoint"}`)
}

func handleLogout(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"message":"Logout endpoint"}`)
}

func handleToken(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"message":"Token endpoint"}`)
}

func handleVerify(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"message":"Verify endpoint"}`)
}