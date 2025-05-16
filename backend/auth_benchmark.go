package benchmark

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/user-management/api/handler"
	"github.com/user-management/domain/entity"
	"github.com/user-management/domain/usecase"
)

// Mock Auth UseCase for benchmarking
type BenchmarkAuthUseCase struct {
	users  map[string]*entity.User
	tokens map[string]string
}

func NewBenchmarkAuthUseCase() *BenchmarkAuthUseCase {
	return &BenchmarkAuthUseCase{
		users:  make(map[string]*entity.User),
		tokens: make(map[string]string),
	}
}

func (m *BenchmarkAuthUseCase) Login(username, password string) (string, error) {
	// Simple implementation for benchmarking
	token := "token_for_" + username
	m.tokens[token] = username
	return token, nil
}

func (m *BenchmarkAuthUseCase) Register(username, email, password string) (*entity.User, error) {
	// Simple implementation for benchmarking
	user := &entity.User{
		ID:       "user_" + username,
		Username: username,
		Email:    email,
		Password: password,
	}
	m.users[username] = user
	return user, nil
}

func (m *BenchmarkAuthUseCase) Logout(token string) error {
	// Simple implementation for benchmarking
	delete(m.tokens, token)
	return nil
}

func (m *BenchmarkAuthUseCase) ValidateToken(token string) (string, error) {
	// Simple implementation for benchmarking
	username, ok := m.tokens[token]
	if !ok {
		return "", nil
	}
	user, ok := m.users[username]
	if !ok {
		return "", nil
	}
	return user.ID, nil
}

// Setup benchmark router
func setupBenchmarkRouter(authUseCase usecase.AuthUseCase) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	
	authHandler := handler.NewAuthHandler(authUseCase)
	
	auth := router.Group("/auth")
	{
		auth.POST("/login", authHandler.Login)
		auth.POST("/register", authHandler.Register)
		auth.POST("/logout", authHandler.Logout)
	}
	
	return router
}

// Benchmarks for Auth Handler
func BenchmarkAuthHandler_Login(b *testing.B) {
	// Setup
	mockAuthUseCase := NewBenchmarkAuthUseCase()
	router := setupBenchmarkRouter(mockAuthUseCase)

	// Benchmark
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req, _ := http.NewRequest("POST", "/auth/login", strings.NewReader(`{"username":"testuser","password":"password"}`))
		req.Header.Set("Content-Type", "application/json")
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)
	}
}

func BenchmarkAuthHandler_Register(b *testing.B) {
	// Setup
	mockAuthUseCase := NewBenchmarkAuthUseCase()
	router := setupBenchmarkRouter(mockAuthUseCase)

	// Benchmark
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Use different usernames and emails to avoid conflicts
		reqBody := `{"username":"testuser` + string(i) + `","email":"test` + string(i) + `@example.com","password":"password"}`
		req, _ := http.NewRequest("POST", "/auth/register", strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)
	}
}

func BenchmarkAuthHandler_Logout(b *testing.B) {
	// Setup
	mockAuthUseCase := NewBenchmarkAuthUseCase()
	router := setupBenchmarkRouter(mockAuthUseCase)

	// Benchmark
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req, _ := http.NewRequest("POST", "/auth/logout", strings.NewReader(`{"token":"valid_token"}`))
		req.Header.Set("Content-Type", "application/json")
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)
	}
}

// Token Validation Benchmark
func BenchmarkTokenValidation(b *testing.B) {
	// Setup
	mockAuthUseCase := NewBenchmarkAuthUseCase()
	mockAuthUseCase.users["testuser"] = &entity.User{
		ID:       "1",
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password",
	}
	mockAuthUseCase.tokens["valid_token"] = "testuser"

	// Benchmark
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mockAuthUseCase.ValidateToken("valid_token")
	}
}