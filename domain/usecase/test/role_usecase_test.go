package test

import (
	"errors"
	"testing"

	"github.com/user-management/domain/entity"
	"github.com/user-management/domain/usecase"
)

// Mock Role Repository
type MockRoleRepository struct {
	roles map[string]*entity.Role // id -> role
}

func NewMockRoleRepository() *MockRoleRepository {
	return &MockRoleRepository{
		roles: make(map[string]*entity.Role),
	}
}

func (m *MockRoleRepository) GetByID(id string) (*entity.Role, error) {
	role, ok := m.roles[id]
	if !ok {
		return nil, errors.New("role not found")
	}
	return role, nil
}

func (m *MockRoleRepository) GetByName(name string) (*entity.Role, error) {
	for _, role := range m.roles {
		if role.Name == name {
			return role, nil
		}
	}
	return nil, errors.New("role not found")
}

func (m *MockRoleRepository) Save(role *entity.Role) error {
	if role.ID == "" {
		role.ID = "role_" + role.Name // Generate a simple ID
	}
	m.roles[role.ID] = role
	return nil
}

func (m *MockRoleRepository) Update(role *entity.Role) error {
	if _, ok := m.roles[role.ID]; !ok {
		return errors.New("role not found")
	}
	m.roles[role.ID] = role
	return nil
}

func (m *MockRoleRepository) Delete(id string) error {
	if _, ok := m.roles[id]; !ok {
		return errors.New("role not found")
	}
	delete(m.roles, id)
	return nil
}

func (m *MockRoleRepository) GetAll() ([]*entity.Role, error) {
	roles := make([]*entity.Role, 0, len(m.roles))
	for _, role := range m.roles {
		roles = append(roles, role)
	}
	return roles, nil
}

// Role UseCase Tests
func TestRoleUseCase_CreateRole(t *testing.T) {
	// Setup
	roleRepo := NewMockRoleRepository()
	roleUseCase := usecase.NewRoleUseCaseImpl(roleRepo)

	// Test valid role creation
	role, err := roleUseCase.CreateRole("admin", "Administrator role with full access", []string{"read", "write", "delete"})
	if err != nil {
		t.Errorf("Expected successful role creation, got error: %v", err)
	}
	if role == nil {
		t.Error("Expected role to be returned")
	}
	if role.Name != "admin" {
		t.Errorf("Expected role name to be 'admin', got %s", role.Name)
	}
	if role.Description != "Administrator role with full access" {
		t.Errorf("Expected role description to match, got %s", role.Description)
	}
	if len(role.Permissions) != 3 {
		t.Errorf("Expected 3 permissions, got %d", len(role.Permissions))
	}

	// Test duplicate role name
	_, err = roleUseCase.CreateRole("admin", "Another admin role", []string{"read"})
	if err == nil {
		t.Error("Expected error for duplicate role name")
	}
}

func TestRoleUseCase_GetRole(t *testing.T) {
	// Setup
	roleRepo := NewMockRoleRepository()
	roleUseCase := usecase.NewRoleUseCaseImpl(roleRepo)

	// Create a test role
	testRole := &entity.Role{
		ID:          "1",
		Name:        "admin",
		Description: "Administrator role",
		Permissions: []string{"read", "write", "delete"},
	}
	roleRepo.Save(testRole)

	// Test get role by ID
	role, err := roleUseCase.GetRole("1")
	if err != nil {
		t.Errorf("Expected successful role retrieval, got error: %v", err)
	}
	if role == nil {
		t.Error("Expected role to be returned")
	}
	if role.ID != "1" {
		t.Errorf("Expected role ID to be '1', got %s", role.ID)
	}

	// Test get non-existent role
	_, err = roleUseCase.GetRole("nonexistent")
	if err == nil {
		t.Error("Expected error for non-existent role")
	}
}

func TestRoleUseCase_UpdateRole(t *testing.T) {
	// Setup
	roleRepo := NewMockRoleRepository()
	roleUseCase := usecase.NewRoleUseCaseImpl(roleRepo)

	// Create a test role
	testRole := &entity.Role{
		ID:          "1",
		Name:        "admin",
		Description: "Administrator role",
		Permissions: []string{"read", "write", "delete"},
	}
	roleRepo.Save(testRole)

	// Create another role for name conflict testing
	anotherRole := &entity.Role{
		ID:          "2",
		Name:        "user",
		Description: "Regular user role",
		Permissions: []string{"read"},
	}
	roleRepo.Save(anotherRole)

	// Test valid role update
	updatedRole, err := roleUseCase.UpdateRole("1", "super-admin", "Super administrator role", []string{"read", "write", "delete", "admin"})
	if err != nil {
		t.Errorf("Expected successful role update, got error: %v", err)
	}
	if updatedRole == nil {
		t.Error("Expected role to be returned")
	}
	if updatedRole.Name != "super-admin" {
		t.Errorf("Expected role name to be updated to 'super-admin', got %s", updatedRole.Name)
	}
	if updatedRole.Description != "Super administrator role" {
		t.Errorf("Expected role description to be updated, got %s", updatedRole.Description)
	}
	if len(updatedRole.Permissions) != 4 {
		t.Errorf("Expected 4 permissions, got %d", len(updatedRole.Permissions))
	}

	// Test name conflict
	_, err = roleUseCase.UpdateRole("1", "user", "Conflict role", []string{"read"})
	if err == nil {
		t.Error("Expected error for name conflict")
	}

	// Test update non-existent role
	_, err = roleUseCase.UpdateRole("nonexistent", "invalid", "Invalid role", []string{})
	if err == nil {
		t.Error("Expected error for non-existent role")
	}
}

func TestRoleUseCase_DeleteRole(t *testing.T) {
	// Setup
	roleRepo := NewMockRoleRepository()
	roleUseCase := usecase.NewRoleUseCaseImpl(roleRepo)

	// Create a test role
	testRole := &entity.Role{
		ID:          "1",
		Name:        "admin",
		Description: "Administrator role",
		Permissions: []string{"read", "write", "delete"},
	}
	roleRepo.Save(testRole)

	// Test delete role
	err := roleUseCase.DeleteRole("1")
	if err != nil {
		t.Errorf("Expected successful role deletion, got error: %v", err)
	}

	// Verify role is deleted
	_, err = roleRepo.GetByID("1")
	if err == nil {
		t.Error("Expected role to be deleted")
	}

	// Test delete non-existent role
	err = roleUseCase.DeleteRole("nonexistent")
	if err == nil {
		t.Error("Expected error for non-existent role")
	}
}

func TestRoleUseCase_GetAllRoles(t *testing.T) {
	// Setup
	roleRepo := NewMockRoleRepository()
	roleUseCase := usecase.NewRoleUseCaseImpl(roleRepo)

	// Create test roles
	roles := []*entity.Role{
		{
			ID:          "1",
			Name:        "admin",
			Description: "Administrator role",
			Permissions: []string{"read", "write", "delete"},
		},
		{
			ID:          "2",
			Name:        "user",
			Description: "Regular user role",
			Permissions: []string{"read"},
		},
		{
			ID:          "3",
			Name:        "moderator",
			Description: "Moderator role",
			Permissions: []string{"read", "write"},
		},
	}

	for _, role := range roles {
		roleRepo.Save(role)
	}

	// Test get all roles
	allRoles, err := roleUseCase.GetAllRoles()
	if err != nil {
		t.Errorf("Expected successful roles retrieval, got error: %v", err)
	}
	if len(allRoles) != 3 {
		t.Errorf("Expected 3 roles, got %d", len(allRoles))
	}

	// Verify empty repository
	roleRepo = NewMockRoleRepository()
	roleUseCase = usecase.NewRoleUseCaseImpl(roleRepo)
	
	emptyRoles, err := roleUseCase.GetAllRoles()
	if err != nil {
		t.Errorf("Expected successful empty roles retrieval, got error: %v", err)
	}
	if len(emptyRoles) != 0 {
		t.Errorf("Expected 0 roles, got %d", len(emptyRoles))
	}
}