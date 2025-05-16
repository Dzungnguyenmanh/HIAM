package test

import (
	"errors"
	"testing"
	"time"

	"github.com/user-management/domain/entity"
	"github.com/user-management/domain/repository"
	"github.com/user-management/domain/usecase"
)

// Mock User Repository
type MockUserRepository struct {
	users     map[string]*entity.User
	savedUser *entity.User
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users: make(map[string]*entity.User),
	}
}

func (m *MockUserRepository) GetByUsername(username string) (*entity.User, error) {
	user, ok := m.users[username]
	if !ok {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (m *MockUserRepository) GetByEmail(email string) (*entity.User, error) {
	for _, user := range m.users {
		if user.Email == email {
			return user, nil
		}
	}
	return nil, errors.New("user not found")
}

func (m *MockUserRepository) Save(user *entity.User) error {
	m.savedUser = user
	m.users[user.Username] = user
	return nil
}

func (m *MockUserRepository) Update(user *entity.User) error {
	if _, ok := m.users[user.Username]; !ok {
		return errors.New("user not found")
	}
	m.users[user.Username] = user
	return nil
}

func (m *MockUserRepository) Delete(id string) error {
	for username, user := range m.users {
		if user.ID == id {
			delete(m.users, username)
			return nil
		}
	}
	return errors.New("user not found")
}

func (m *MockUserRepository) GetAll() ([]*entity.User, error) {
	users := make([]*entity.User, 0, len(m.users))
	for _, user := range m.users {
		users = append(users, user)
	}
	return users, nil
}

func (m *MockUserRepository) GetByID(id string) (*entity.User, error) {
	for _, user := range m.users {
		if user.ID == id {
			return user, nil
		}
	}
	return nil, errors.New("user not found")
}

// Mock Token Repository
type MockTokenRepository struct {
	tokens map[string]string // token -> userID
}

func NewMockTokenRepository() *MockTokenRepository {
	return &MockTokenRepository{
		tokens: make(map[string]string),
	}
}

func (m *MockTokenRepository) SaveToken(userID string, token string, expiry time.Time) error {
	m.tokens[token] = userID
	return nil
}

func (m *MockTokenRepository) GetUserIDByToken(token string) (string, error) {
	userID, ok := m.tokens[token]
	if !ok {
		return "", errors.New("token not found")
	}
	return userID, nil
}

func (m *MockTokenRepository) DeleteToken(token string) error {
	delete(m.tokens, token)
	return nil
}

func (m *MockTokenRepository) DeleteAllUserTokens(userID string) error {
	for token, uid := range m.tokens {
		if uid == userID {
			delete(m.tokens, token)
		}
	}
	return nil
}

// Mock Password Hasher
type MockPasswordHasher struct {
	hashedPasswords map[string]string // password -> hash
}

func NewMockPasswordHasher() *MockPasswordHasher {
	return &MockPasswordHasher{
		hashedPasswords: make(map[string]string),
	}
}

func (m *MockPasswordHasher) HashPassword(password string) (string, error) {
	hash := "hashed_" + password
	m.hashedPasswords[password] = hash
	return hash, nil
}

func (m *MockPasswordHasher) VerifyPassword(hash, password string) bool {
	expectedHash := "hashed_" + password
	return hash == expectedHash
}

// Auth UseCase Tests
func TestAuthUseCase_Login(t *testing.T) {
	// Setup
	userRepo := NewMockUserRepository()
	tokenRepo := NewMockTokenRepository()
	passwordHasher := NewMockPasswordHasher()

	// Create test user
	testUser := &entity.User{
		ID:       "1",
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password",
	}

	// Hash the password and store in the mockUserRepo
	hashedPassword, _ := passwordHasher.HashPassword(testUser.Password)
	testUser.Password = hashedPassword
	userRepo.Save(testUser)

	// Create the auth usecase
	authUseCase := usecase.NewAuthUseCaseImpl(userRepo, tokenRepo, passwordHasher)

	// Test valid login
	token, err := authUseCase.Login("testuser", "password")
	if err != nil {
		t.Errorf("Expected successful login, got error: %v", err)
	}
	if token == "" {
		t.Error("Expected non-empty token")
	}

	// Test invalid username
	_, err = authUseCase.Login("nonexistent", "password")
	if err == nil {
		t.Error("Expected error for invalid username")
	}

	// Test invalid password
	_, err = authUseCase.Login("testuser", "wrongpassword")
	if err == nil {
		t.Error("Expected error for invalid password")
	}
}

func TestAuthUseCase_Register(t *testing.T) {
	// Setup
	userRepo := NewMockUserRepository()
	tokenRepo := NewMockTokenRepository()
	passwordHasher := NewMockPasswordHasher()

	// Create the auth usecase
	authUseCase := usecase.NewAuthUseCaseImpl(userRepo, tokenRepo, passwordHasher)

	// Test valid registration
	user, err := authUseCase.Register("newuser", "test@example.com", "password")
	if err != nil {
		t.Errorf("Expected successful registration, got error: %v", err)
	}
	if user == nil {
		t.Error("Expected user to be returned")
	}
	if user.Username != "newuser" {
		t.Errorf("Expected username to be 'newuser', got %s", user.Username)
	}
	if user.Email != "test@example.com" {
		t.Errorf("Expected email to be 'test@example.com', got %s", user.Email)
	}
	if !passwordHasher.VerifyPassword(user.Password, "password") {
		t.Error("Expected password to be hashed correctly")
	}

	// Test duplicate username
	_, err = authUseCase.Register("newuser", "another@example.com", "password")
	if err == nil {
		t.Error("Expected error for duplicate username")
	}

	// Test duplicate email
	_, err = authUseCase.Register("anotheruser", "test@example.com", "password")
	if err == nil {
		t.Error("Expected error for duplicate email")
	}
}

func TestAuthUseCase_Logout(t *testing.T) {
	// Setup
	userRepo := NewMockUserRepository()
	tokenRepo := NewMockTokenRepository()
	passwordHasher := NewMockPasswordHasher()

	// Create test user
	testUser := &entity.User{
		ID:       "1",
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password",
	}

	// Hash the password and store in the mockUserRepo
	hashedPassword, _ := passwordHasher.HashPassword(testUser.Password)
	testUser.Password = hashedPassword
	userRepo.Save(testUser)

	// Create the auth usecase
	authUseCase := usecase.NewAuthUseCaseImpl(userRepo, tokenRepo, passwordHasher)

	// Login to get a token
	token, err := authUseCase.Login("testuser", "password")
	if err != nil {
		t.Fatalf("Failed to login: %v", err)
	}

	// Test logout
	err = authUseCase.Logout(token)
	if err != nil {
		t.Errorf("Expected successful logout, got error: %v", err)
	}

	// Verify token is invalidated
	_, err = tokenRepo.GetUserIDByToken(token)
	if err == nil {
		t.Error("Expected token to be invalidated")
	}
}

func TestAuthUseCase_ValidateToken(t *testing.T) {
	// Setup
	userRepo := NewMockUserRepository()
	tokenRepo := NewMockTokenRepository()
	passwordHasher := NewMockPasswordHasher()

	// Create test user
	testUser := &entity.User{
		ID:       "1",
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password",
	}

	// Hash the password and store in the mockUserRepo
	hashedPassword, _ := passwordHasher.HashPassword(testUser.Password)
	testUser.Password = hashedPassword
	userRepo.Save(testUser)

	// Create the auth usecase
	authUseCase := usecase.NewAuthUseCaseImpl(userRepo, tokenRepo, passwordHasher)

	// Login to get a token
	token, err := authUseCase.Login("testuser", "password")
	if err != nil {
		t.Fatalf("Failed to login: %v", err)
	}

	// Test valid token
	userID, err := authUseCase.ValidateToken(token)
	if err != nil {
		t.Errorf("Expected successful token validation, got error: %v", err)
	}
	if userID != "1" {
		t.Errorf("Expected userID to be '1', got %s", userID)
	}

	// Test invalid token
	_, err = authUseCase.ValidateToken("invalid_token")
	if err == nil {
		t.Error("Expected error for invalid token")
	}

	// Test after logout
	authUseCase.Logout(token)
	_, err = authUseCase.ValidateToken(token)
	if err == nil {
		t.Error("Expected error for invalidated token")
	}
}