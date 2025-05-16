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

// Mock User UseCase for benchmarking
type BenchmarkUserUseCase struct {
	users map[string]*entity.User
}

func NewBenchmarkUserUseCase() *BenchmarkUserUseCase {
	return &BenchmarkUserUseCase{
		users: make(map[string]*entity.User),
	}
}

func (m *BenchmarkUserUseCase) GetUser(id string) (*entity.User, error) {
	user, ok := m.users[id]
	if !ok {
		return &entity.User{
			ID:       id,
			Username: "benchmark_user",
			Email:    "benchmark@example.com",
			Password: "hashedpassword",
		}, nil
	}
	return user, nil
}

func (m *BenchmarkUserUseCase) GetUserByUsername(username string) (*entity.User, error) {
	for _, user := range m.users {
		if user.Username == username {
			return user, nil
		}
	}
	return &entity.User{
		ID:       "benchmark_id",
		Username: username,
		Email:    username + "@example.com",
		Password: "hashedpassword",
	}, nil
}

func (m *BenchmarkUserUseCase) CreateUser(username, email, password string) (*entity.User, error) {
	user := &entity.User{
		ID:       "user_" + username,
		Username: username,
		Email:    email,
		Password: password,
	}
	m.users[user.ID] = user
	return user, nil
}

func (m *BenchmarkUserUseCase) UpdateUser(id, username, email, password string) (*entity.User, error) {
	user := &entity.User{
		ID:       id,
		Username: username,
		Email:    email,
		Password: password,
	}
	m.users[id] = user
	return user, nil
}

func (m *BenchmarkUserUseCase) DeleteUser(id string) error {
	delete(m.users, id)
	return nil
}

func (m *BenchmarkUserUseCase) GetAllUsers() ([]*entity.User, error) {
	users := make([]*entity.User, 0, len(m.users))
	for _, user := range m.users {
		users = append(users, user)
	}
	return users, nil
}

func (m *BenchmarkUserUseCase) AssignRoleToUser(userID, roleID string) error {
	user, ok := m.users[userID]
	if !ok {
		user = &entity.User{
			ID:       userID,
			Username: "benchmark_user",
			Email:    "benchmark@example.com",
			Password: "hashedpassword",
			Roles:    []string{},
		}
		m.users[userID] = user
	}
	// Add role if it doesn't already exist
	for _, role := range user.Roles {
		if role == roleID {
			return nil
		}
	}
	user.Roles = append(user.Roles, roleID)
	return nil
}

func (m *BenchmarkUserUseCase) RemoveRoleFromUser(userID, roleID string) error {
	user, ok := m.users[userID]
	if !ok {
		return nil
	}
	// Find and remove the role
	for i, role := range user.Roles {
		if role == roleID {
			user.Roles = append(user.Roles[:i], user.Roles[i+1:]...)
			break
		}
	}
	return nil
}

// Setup benchmark router for users
func setupUserBenchmarkRouter(userUseCase usecase.UserUseCase) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	
	userHandler := handler.NewUserHandler(userUseCase)
	
	users := router.Group("/users")
	{
		users.GET("", userHandler.GetAllUsers)
		users.GET("/:id", userHandler.GetUser)
		users.POST("", userHandler.CreateUser)
		users.PUT("/:id", userHandler.UpdateUser)
		users.DELETE("/:id", userHandler.DeleteUser)
		users.POST("/:id/roles/:roleId", userHandler.AssignRoleToUser)
		users.DELETE("/:id/roles/:roleId", userHandler.RemoveRoleFromUser)
	}
	
	return router
}

// Benchmarks for User Handler
func BenchmarkUserHandler_CreateUser(b *testing.B) {
	// Setup
	mockUserUseCase := NewBenchmarkUserUseCase()
	router := setupUserBenchmarkRouter(mockUserUseCase)

	// Benchmark
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		reqBody := `{"username":"user` + string(i) + `","email":"user` + string(i) + `@example.com","password":"password"}`
		req, _ := http.NewRequest("POST", "/users", strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)
	}
}

func BenchmarkUserHandler_GetUser(b *testing.B) {
	// Setup
	mockUserUseCase := NewBenchmarkUserUseCase()
	router := setupUserBenchmarkRouter(mockUserUseCase)

	// Add some test users
	for i := 0; i < 10; i++ {
		mockUserUseCase.CreateUser("user"+string(i), "user"+string(i)+"@example.com", "password")
	}

	// Benchmark
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req, _ := http.NewRequest("GET", "/users/user_user1", nil)
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)
	}
}

func BenchmarkUserHandler_UpdateUser(b *testing.B) {
	// Setup
	mockUserUseCase := NewBenchmarkUserUseCase()
	router := setupUserBenchmarkRouter(mockUserUseCase)

	// Add a test user
	user, _ := mockUserUseCase.CreateUser("benchmark_user", "benchmark@example.com", "password")

	// Benchmark
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		reqBody := `{"username":"updated_user","email":"updated@example.com","password":"newpassword"}`
		req, _ := http.NewRequest("PUT", "/users/"+user.ID, strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)
	}
}

func BenchmarkUserHandler_DeleteUser(b *testing.B) {
	// Setup
	mockUserUseCase := NewBenchmarkUserUseCase()
	router := setupUserBenchmarkRouter(mockUserUseCase)

	// Benchmark
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Create a user to delete for each iteration
		user, _ := mockUserUseCase.CreateUser("user_to_delete"+string(i), "delete"+string(i)+"@example.com", "password")
		
		req, _ := http.NewRequest("DELETE", "/users/"+user.ID, nil)
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)
	}
}

func BenchmarkUserHandler_GetAllUsers(b *testing.B) {
	// Setup
	mockUserUseCase := NewBenchmarkUserUseCase()
	router := setupUserBenchmarkRouter(mockUserUseCase)

	// Add some test users (with increasing numbers for larger datasets)
	for i := 0; i < 100; i++ {
		mockUserUseCase.CreateUser("user"+string(i), "user"+string(i)+"@example.com", "password")
	}

	// Benchmark
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req, _ := http.NewRequest("GET", "/users", nil)
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)
	}
}

func BenchmarkUserHandler_AssignRoleToUser(b *testing.B) {
	// Setup
	mockUserUseCase := NewBenchmarkUserUseCase()
	router := setupUserBenchmarkRouter(mockUserUseCase)

	// Add a test user
	user, _ := mockUserUseCase.CreateUser("benchmark_user", "benchmark@example.com", "password")

	// Benchmark
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		roleID := "role" + string(i)
		req, _ := http.NewRequest("POST", "/users/"+user.ID+"/roles/"+roleID, nil)
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)
	}
}

func BenchmarkUserHandler_RemoveRoleFromUser(b *testing.B) {
	// Setup
	mockUserUseCase := NewBenchmarkUserUseCase()
	router := setupUserBenchmarkRouter(mockUserUseCase)

	// Add a test user with multiple roles
	user, _ := mockUserUseCase.CreateUser("benchmark_user", "benchmark@example.com", "password")
	
	// Add roles
	for i := 0; i < 10; i++ {
		roleID := "role" + string(i)
		mockUserUseCase.AssignRoleToUser(user.ID, roleID)
	}

	// Benchmark
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		roleID := "role" + string(i%10) // Use modulo to stay within range of assigned roles
		req, _ := http.NewRequest("DELETE", "/users/"+user.ID+"/roles/"+roleID, nil)
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)
	}
}