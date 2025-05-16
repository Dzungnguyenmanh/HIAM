package api

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

// Server represents the API server
type Server struct {
	router *mux.Router
}

// NewServer creates a new API server
func NewServer() *Server {
	return &Server{
		router: mux.NewRouter(),
	}
}

// Start initializes routes and starts the server
func (s *Server) Start() error {
	// Initialize all routes
	s.setupRoutes()

	// Configure CORS
	handler := corsMiddleware(s.router)

	// Start the server
	log.Println("Starting server on :8080")
	return http.ListenAndServe(":8080", handler)
}

// setupRoutes initializes all API routes
func (s *Server) setupRoutes() {
	// API version prefix
	api := s.router.PathPrefix("/api/v1").Subrouter()

	// Health check endpoint
	api.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","message":"IAM System API is running"}`))
	}).Methods("GET")

	// Auth routes
	authRouter := api.PathPrefix("/auth").Subrouter()
	s.setupAuthRoutes(authRouter)

	// User routes
	userRouter := api.PathPrefix("/users").Subrouter()
	s.setupUserRoutes(userRouter)

	// Role routes
	roleRouter := api.PathPrefix("/roles").Subrouter()
	s.setupRoleRoutes(roleRouter)
}

// setupAuthRoutes initializes authentication routes
func (s *Server) setupAuthRoutes(router *mux.Router) {
	router.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message":"Login endpoint"}`))
	}).Methods("POST")

	router.HandleFunc("/logout", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message":"Logout endpoint"}`))
	}).Methods("POST")

	router.HandleFunc("/refresh", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message":"Token refresh endpoint"}`))
	}).Methods("POST")
}

// setupUserRoutes initializes user management routes
func (s *Server) setupUserRoutes(router *mux.Router) {
	router.HandleFunc("", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message":"List users endpoint"}`))
	}).Methods("GET")

	router.HandleFunc("/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message":"Get user endpoint"}`))
	}).Methods("GET")

	router.HandleFunc("", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"message":"Create user endpoint"}`))
	}).Methods("POST")

	router.HandleFunc("/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message":"Update user endpoint"}`))
	}).Methods("PUT")

	router.HandleFunc("/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message":"Delete user endpoint"}`))
	}).Methods("DELETE")
}

// setupRoleRoutes initializes role management routes
func (s *Server) setupRoleRoutes(router *mux.Router) {
	router.HandleFunc("", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message":"List roles endpoint"}`))
	}).Methods("GET")

	router.HandleFunc("/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message":"Get role endpoint"}`))
	}).Methods("GET")

	router.HandleFunc("", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"message":"Create role endpoint"}`))
	}).Methods("POST")

	router.HandleFunc("/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message":"Update role endpoint"}`))
	}).Methods("PUT")

	router.HandleFunc("/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message":"Delete role endpoint"}`))
	}).Methods("DELETE")
}

// corsMiddleware adds CORS headers to all responses
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		
		next.ServeHTTP(w, r)
	})
}