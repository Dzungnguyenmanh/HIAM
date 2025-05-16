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

// Mock Role UseCase for benchmarking
type BenchmarkRoleUseCase struct {
	roles map[string]*entity.Role
}

func NewBenchmarkRoleUseCase() *BenchmarkRoleUseCase {
	return &BenchmarkRoleUseCase{
		roles: make(map[string]*entity.Role),
	}
}

func (m *BenchmarkRoleUseCase) CreateRole(name, description string, permissions []string) (*entity.Role, error) {
	role := &entity.Role{
		ID:          "role_" + name,
		Name:        name,
		Description: description,
		Permissions: permissions,
	}
	m.roles[role.ID] = role
	return role, nil
}

func (m *BenchmarkRoleUseCase) GetRole(id string) (*entity.Role, error) {
	role, ok := m.roles[id]
	if !ok {
		return &entity.Role{
			ID:          id,
			Name:        "benchmark_role",
			Description: "Description for benchmark",
			Permissions: []string{"read", "write"},
		}, nil
	}
	return role, nil
}

func (m *BenchmarkRoleUseCase) UpdateRole(id, name, description string, permissions []string) (*entity.Role, error) {
	role := &entity.Role{
		ID:          id,
		Name:        name,
		Description: description,
		Permissions: permissions,
	}
	m.roles[id] = role
	return role, nil
}

func (m *BenchmarkRoleUseCase) DeleteRole(id string) error {
	delete(m.roles, id)
	return nil
}

func (m *BenchmarkRoleUseCase) GetAllRoles() ([]*entity.Role, error) {
	roles := make([]*entity.Role, 0, len(m.roles))
	for _, role := range m.roles {
		roles = append(roles, role)
	}
	return roles, nil
}

// Setup benchmark router for roles
func setupRoleBenchmarkRouter(roleUseCase usecase.RoleUseCase) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	
	roleHandler := handler.NewRoleHandler(roleUseCase)
	
	roles := router.Group("/roles")
	{
		roles.GET("", roleHandler.GetAllRoles)
		roles.GET("/:id", roleHandler.GetRole)
		roles.POST("", roleHandler.CreateRole)
		roles.PUT("/:id", roleHandler.UpdateRole)
		roles.DELETE("/:id", roleHandler.DeleteRole)
	}
	
	return router
}

// Benchmarks for Role Handler
func BenchmarkRoleHandler_CreateRole(b *testing.B) {
	// Setup
	mockRoleUseCase := NewBenchmarkRoleUseCase()
	router := setupRoleBenchmarkRouter(mockRoleUseCase)

	// Benchmark
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		reqBody := `{"name":"role` + string(i) + `","description":"benchmark role","permissions":["read","write"]}`
		req, _ := http.NewRequest("POST", "/roles", strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)
	}
}

func BenchmarkRoleHandler_GetRole(b *testing.B) {
	// Setup
	mockRoleUseCase := NewBenchmarkRoleUseCase()
	router := setupRoleBenchmarkRouter(mockRoleUseCase)

	// Add some test roles
	for i := 0; i < 10; i++ {
		mockRoleUseCase.CreateRole("role"+string(i), "description"+string(i), []string{"read", "write"})
	}

	// Benchmark
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req, _ := http.NewRequest("GET", "/roles/role_role1", nil)
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)
	}
}

func BenchmarkRoleHandler_UpdateRole(b *testing.B) {
	// Setup
	mockRoleUseCase := NewBenchmarkRoleUseCase()
	router := setupRoleBenchmarkRouter(mockRoleUseCase)

	// Add a test role
	role, _ := mockRoleUseCase.CreateRole("benchmark_role", "benchmark description", []string{"read"})

	// Benchmark
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		reqBody := `{"name":"updated_role","description":"updated description","permissions":["read","write","delete"]}`
		req, _ := http.NewRequest("PUT", "/roles/"+role.ID, strings.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)
	}
}

func BenchmarkRoleHandler_DeleteRole(b *testing.B) {
	// Setup
	mockRoleUseCase := NewBenchmarkRoleUseCase()
	router := setupRoleBenchmarkRouter(mockRoleUseCase)

	// Benchmark
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Create a role to delete for each iteration
		role, _ := mockRoleUseCase.CreateRole("role_to_delete"+string(i), "description", []string{"read"})
		
		req, _ := http.NewRequest("DELETE", "/roles/"+role.ID, nil)
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)
	}
}

func BenchmarkRoleHandler_GetAllRoles(b *testing.B) {
	// Setup
	mockRoleUseCase := NewBenchmarkRoleUseCase()
	router := setupRoleBenchmarkRouter(mockRoleUseCase)

	// Add some test roles
	for i := 0; i < 100; i++ {
		mockRoleUseCase.CreateRole("role"+string(i), "description"+string(i), []string{"read", "write"})
	}

	// Benchmark
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req, _ := http.NewRequest("GET", "/roles", nil)
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)
	}
}