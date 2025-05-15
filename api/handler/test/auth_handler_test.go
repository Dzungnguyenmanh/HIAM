package test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/user-management/api/handler"
	"github.com/user-management/domain/entity"
	"github.com/user-management/domain/usecase"
)

// Mock Auth UseCase
type MockAuthUseCase struct {
	users             map[string]*entity.User // username -> user
	tokens            map[string]string       // token -> username
	registeredUser    *entity.User
	loginError        error
	registerError     error
	logoutError       error
	validateTokenError error
}

func NewMockAuthUseCase() *MockAuthUseCase {
	return &MockAuthUseCase{
		users:  make(map[string]*entity.User),
		tokens: make(map[string]string),
	}
}

func (m *MockAuthUseCase) Login(username, password string) (string, error) {
	if m.loginError != nil {
		return "", m.loginError
	}
	user, ok := m.users[username]
	if !ok {
		return "", errors.New("user not found")
	}
	if user.Password != password {
		return "", errors.New("invalid password")
	}
	token := "token_" + username
	m.tokens[token] = username
	return token, nil
}

func (m *MockAuthUseCase) Register(username, email, password string) (*entity.User, error) {
	if m.registerError != nil {
		return nil, m.registerError
	}
	if _, ok := m.users[username]; ok {
		return nil, errors.New("username already exists")
	}
	for _, user := range m.users {
		if user.Email == email {
			return nil, errors.New("email already exists")
		}
	}
	user := &entity.User{
		ID:       "user_" + username,
		Username: username,
		Email:    email,
		Password: password,
	}
	m.users[username] = user
	m.registeredUser = user
	return user, nil
}

func (m *MockAuthUseCase) Logout(token string) error {
	if m.logoutError != nil {
		return m.logoutError
	}
	if _, ok := m.tokens[token]; !ok {
		return errors.New("token not found")
	}
	delete(m.tokens, token)
	return nil
}

func (m *MockAuthUseCase) ValidateToken(token string) (string, error) {
	if m.validateTokenError != nil {
		return "", m.validateTokenError
	}
	username, ok := m.tokens[token]
	if !ok {
		return "", errors.New("token not found")
	}
	user, ok := m.users[username]
	if !ok {
		return "", errors.New("user not found")
	}
	return user.ID, nil
}

// Setup test router
func setupTestRouter(authUseCase usecase.AuthUseCase) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.Default()
	
	authHandler := handler.NewAuthHandler(authUseCase)
	
	auth := router.Group("/auth")
	{
		auth.POST("/login", authHandler.Login)
		auth.POST("/register", authHandler.Register)
		auth.POST("/logout", authHandler.Logout)
	}
	
	return router
}

// Auth Handler Tests
func TestAuthHandler_Login(t *testing.T) {
	// Setup
	mockAuthUseCase := NewMockAuthUseCase()
	mockAuthUseCase.users["testuser"] = &entity.User{
		ID:       "1",
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password",
	}
	router := setupTestRouter(mockAuthUseCase)

	// Test successful login
	loginBody := map[string]string{
		"username": "testuser",
		"password": "password",
	}
	body, _ := json.Marshal(loginBody)
	req, _ := http.NewRequest("POST", "/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	// Check response
	if resp.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.Code)
	}

	var response map[string]string
	json.Unmarshal(resp.Body.Bytes(), &response)
	if response["token"] == "" {
		t.Error("Expected token in response")
	}

	// Test invalid credentials
	loginBody = map[string]string{
		"username": "testuser",
		"password": "wrongpassword",
	}
	body, _ = json.Marshal(loginBody)
	req, _ = http.NewRequest("POST", "/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp = httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	// Check response
	if resp.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", resp.Code)
	}

	// Test error from auth service
	mockAuthUseCase.loginError = errors.New("service error")
	loginBody = map[string]string{
		"username": "testuser",
		"password": "password",
	}
	body, _ = json.Marshal(loginBody)
	req, _ = http.NewRequest("POST", "/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp = httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	// Check response
	if resp.Code != http.StatusInternalServerError {
		t.Errorf("Expected status 500, got %d", resp.Code)
	}
}

func TestAuthHandler_Register(t *testing.T) {
	// Setup
	mockAuthUseCase := NewMockAuthUseCase()
	router := setupTestRouter(mockAuthUseCase)

	// Test successful registration
	registerBody := map[string]string{
		"username": "newuser",
		"email":    "new@example.com",
		"password": "password",
	}
	body, _ := json.Marshal(registerBody)
	req, _ := http.NewRequest("POST", "/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	// Check response
	if resp.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", resp.Code)
	}

	// Test duplicate username
	mockAuthUseCase.registerError = errors.New("username already exists")
	registerBody = map[string]string{
		"username": "newuser",
		"email":    "another@example.com",
		"password": "password",
	}
	body, _ = json.Marshal(registerBody)
	req, _ = http.NewRequest("POST", "/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp = httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	// Check response
	if resp.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", resp.Code)
	}

	// Reset error
	mockAuthUseCase.registerError = nil

	// Test missing fields
	registerBody = map[string]string{
		"username": "newuser",
		// Missing email
		"password": "password",
	}
	body, _ = json.Marshal(registerBody)
	req, _ = http.NewRequest("POST", "/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp = httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	// Check response
	if resp.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", resp.Code)
	}
}

func TestAuthHandler_Logout(t *testing.T) {
	// Setup
	mockAuthUseCase := NewMockAuthUseCase()
	mockAuthUseCase.users["testuser"] = &entity.User{
		ID:       "1",
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password",
	}
	mockAuthUseCase.tokens["valid_token"] = "testuser"
	router := setupTestRouter(mockAuthUseCase)

	// Test successful logout
	logoutBody := map[string]string{
		"token": "valid_token",
	}
	body, _ := json.Marshal(logoutBody)
	req, _ := http.NewRequest("POST", "/auth/logout", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	// Check response
	if resp.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.Code)
	}

	// Test invalid token
	logoutBody = map[string]string{
		"token": "invalid_token",
	}
	body, _ = json.Marshal(logoutBody)
	req, _ = http.NewRequest("POST", "/auth/logout", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp = httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	// Check response
	if resp.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", resp.Code)
	}

	// Test error from auth service
	mockAuthUseCase.logoutError = errors.New("service error")
	logoutBody = map[string]string{
		"token": "valid_token",
	}
	body, _ = json.Marshal(logoutBody)
	req, _ = http.NewRequest("POST", "/auth/logout", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp = httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	// Check response
	if resp.Code != http.StatusInternalServerError {
		t.Errorf("Expected status 500, got %d", resp.Code)
	}
}