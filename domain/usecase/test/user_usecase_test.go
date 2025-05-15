package test

import (
	"errors"
	"testing"

	"github.com/user-management/domain/entity"
	"github.com/user-management/domain/usecase"
)

// Mock User Repository for User UseCase testing
type MockUserRepository struct {
	users map[string]*entity.User // id -> user
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users: make(map[string]*entity.User),
	}
}

func (m *MockUserRepository) GetByID(id string) (*entity.User, error) {
	user, ok := m.users[id]
	if !ok {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (m *MockUserRepository) GetByUsername(username string) (*entity.User, error) {
	for _, user := range m.users {
		if user.Username == username {
			return user, nil
		}
	}
	return nil, errors.New("user not found")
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
	if user.ID == "" {
		user.ID = "user_" + user.Username // Generate a simple ID
	}
	m.users[user.ID] = user
	return nil
}

func (m *MockUserRepository) Update(user *entity.User) error {
	if _, ok := m.users[user.ID]; !ok {
		return errors.New("user not found")
	}
	m.users[user.ID] = user
	return nil
}

func (m *MockUserRepository) Delete(id string) error {
	if _, ok := m.users[id]; !ok {
		return errors.New("user not found")
	}
	delete(m.users, id)
	return nil
}

func (m *MockUserRepository) GetAll() ([]*entity.User, error) {
	users := make([]*entity.User, 0, len(m.users))
	for _, user := range m.users {
		users = append(users, user)
	}
	return users, nil
}

// Mock Role Repository for User UseCase testing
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

// User UseCase Tests
func TestUserUseCase_GetUser(t *testing.T) {
	// Setup
	userRepo := NewMockUserRepository()
	roleRepo := NewMockRoleRepository()
	userUseCase := usecase.NewUserUseCaseImpl(userRepo, roleRepo)

	// Create a test user
	testUser := &entity.User{
		ID:       "1",
		Username: "testuser",
		Email:    "test@example.com",
		Password: "hashedpassword",
	}
	userRepo.Save(testUser)

	// Test get user by ID
	user, err := userUseCase.GetUser("1")
	if err != nil {
		t.Errorf("Expected successful user retrieval, got error: %v", err)
	}
	if user == nil {
		t.Error("Expected user to be returned")
	}
	if user.ID != "1" {
		t.Errorf("Expected user ID to be '1', got %s", user.ID)
	}

	// Test get non-existent user
	_, err = userUseCase.GetUser("nonexistent")
	if err == nil {
		t.Error("Expected error for non-existent user")
	}
}

func TestUserUseCase_GetUserByUsername(t *testing.T) {
	// Setup
	userRepo := NewMockUserRepository()
	roleRepo := NewMockRoleRepository()
	userUseCase := usecase.NewUserUseCaseImpl(userRepo, roleRepo)

	// Create a test user
	testUser := &entity.User{
		ID:       "1",
		Username: "testuser",
		Email:    "test@example.com",
		Password: "hashedpassword",
	}
	userRepo.Save(testUser)

	// Test get user by username
	user, err := userUseCase.GetUserByUsername("testuser")
	if err != nil {
		t.Errorf("Expected successful user retrieval, got error: %v", err)
	}
	if user == nil {
		t.Error("Expected user to be returned")
	}
	if user.Username != "testuser" {
		t.Errorf("Expected username to be 'testuser', got %s", user.Username)
	}

	// Test get non-existent user
	_, err = userUseCase.GetUserByUsername("nonexistent")
	if err == nil {
		t.Error("Expected error for non-existent user")
	}
}

func TestUserUseCase_CreateUser(t *testing.T) {
	// Setup
	userRepo := NewMockUserRepository()
	roleRepo := NewMockRoleRepository()
	userUseCase := usecase.NewUserUseCaseImpl(userRepo, roleRepo)

	// Test valid user creation
	user, err := userUseCase.CreateUser("newuser", "new@example.com", "hashedpassword")
	if err != nil {
		t.Errorf("Expected successful user creation, got error: %v", err)
	}
	if user == nil {
		t.Error("Expected user to be returned")
	}
	if user.Username != "newuser" {
		t.Errorf("Expected username to be 'newuser', got %s", user.Username)
	}
	if user.Email != "new@example.com" {
		t.Errorf("Expected email to be 'new@example.com', got %s", user.Email)
	}

	// Test duplicate username
	_, err = userUseCase.CreateUser("newuser", "another@example.com", "password")
	if err == nil {
		t.Error("Expected error for duplicate username")
	}

	// Test duplicate email
	_, err = userUseCase.CreateUser("anotheruser", "new@example.com", "password")
	if err == nil {
		t.Error("Expected error for duplicate email")
	}
}

func TestUserUseCase_UpdateUser(t *testing.T) {
	// Setup
	userRepo := NewMockUserRepository()
	roleRepo := NewMockRoleRepository()
	userUseCase := usecase.NewUserUseCaseImpl(userRepo, roleRepo)

	// Create a test user
	testUser := &entity.User{
		ID:       "1",
		Username: "testuser",
		Email:    "test@example.com",
		Password: "hashedpassword",
	}
	userRepo.Save(testUser)

	// Create another user for conflict testing
	anotherUser := &entity.User{
		ID:       "2",
		Username: "anotheruser",
		Email:    "another@example.com",
		Password: "hashedpassword",
	}
	userRepo.Save(anotherUser)

	// Test valid user update
	updatedUser, err := userUseCase.UpdateUser("1", "newusername", "newemail@example.com", "newpassword")
	if err != nil {
		t.Errorf("Expected successful user update, got error: %v", err)
	}
	if updatedUser == nil {
		t.Error("Expected user to be returned")
	}
	if updatedUser.Username != "newusername" {
		t.Errorf("Expected username to be updated to 'newusername', got %s", updatedUser.Username)
	}
	if updatedUser.Email != "newemail@example.com" {
		t.Errorf("Expected email to be updated to 'newemail@example.com', got %s", updatedUser.Email)
	}

	// Test username conflict
	_, err = userUseCase.UpdateUser("1", "anotheruser", "newemail@example.com", "newpassword")
	if err == nil {
		t.Error("Expected error for username conflict")
	}

	// Test email conflict
	_, err = userUseCase.UpdateUser("1", "newusername", "another@example.com", "newpassword")
	if err == nil {
		t.Error("Expected error for email conflict")
	}

	// Test update non-existent user
	_, err = userUseCase.UpdateUser("nonexistent", "newusername", "newemail@example.com", "newpassword")
	if err == nil {
		t.Error("Expected error for non-existent user")
	}
}

func TestUserUseCase_DeleteUser(t *testing.T) {
	// Setup
	userRepo := NewMockUserRepository()
	roleRepo := NewMockRoleRepository()
	userUseCase := usecase.NewUserUseCaseImpl(userRepo, roleRepo)

	// Create a test user
	testUser := &entity.User{
		ID:       "1",
		Username: "testuser",
		Email:    "test@example.com",
		Password: "hashedpassword",
	}
	userRepo.Save(testUser)

	// Test delete user
	err := userUseCase.DeleteUser("1")
	if err != nil {
		t.Errorf("Expected successful user deletion, got error: %v", err)
	}

	// Verify user is deleted
	_, err = userRepo.GetByID("1")
	if err == nil {
		t.Error("Expected user to be deleted")
	}

	// Test delete non-existent user
	err = userUseCase.DeleteUser("nonexistent")
	if err == nil {
		t.Error("Expected error for non-existent user")
	}
}

func TestUserUseCase_GetAllUsers(t *testing.T) {
	// Setup
	userRepo := NewMockUserRepository()
	roleRepo := NewMockRoleRepository()
	userUseCase := usecase.NewUserUseCaseImpl(userRepo, roleRepo)

	// Create test users
	users := []*entity.User{
		{
			ID:       "1",
			Username: "user1",
			Email:    "user1@example.com",
			Password: "hashedpassword",
		},
		{
			ID:       "2",
			Username: "user2",
			Email:    "user2@example.com",
			Password: "hashedpassword",
		},
		{
			ID:       "3",
			Username: "user3",
			Email:    "user3@example.com",
			Password: "hashedpassword",
		},
	}

	for _, user := range users {
		userRepo.Save(user)
	}

	// Test get all users
	allUsers, err := userUseCase.GetAllUsers()
	if err != nil {
		t.Errorf("Expected successful users retrieval, got error: %v", err)
	}
	if len(allUsers) != 3 {
		t.Errorf("Expected 3 users, got %d", len(allUsers))
	}

	// Verify empty repository
	userRepo = NewMockUserRepository()
	userUseCase = usecase.NewUserUseCaseImpl(userRepo, roleRepo)
	
	emptyUsers, err := userUseCase.GetAllUsers()
	if err != nil {
		t.Errorf("Expected successful empty users retrieval, got error: %v", err)
	}
	if len(emptyUsers) != 0 {
		t.Errorf("Expected 0 users, got %d", len(emptyUsers))
	}
}

func TestUserUseCase_AssignRoleToUser(t *testing.T) {
	// Setup
	userRepo := NewMockUserRepository()
	roleRepo := NewMockRoleRepository()
	userUseCase := usecase.NewUserUseCaseImpl(userRepo, roleRepo)

	// Create a test user
	testUser := &entity.User{
		ID:       "1",
		Username: "testuser",
		Email:    "test@example.com",
		Password: "hashedpassword",
		Roles:    []string{},
	}
	userRepo.Save(testUser)

	// Create a test role
	testRole := &entity.Role{
		ID:          "role1",
		Name:        "admin",
		Description: "Administrator role",
		Permissions: []string{"read", "write", "delete"},
	}
	roleRepo.Save(testRole)

	// Test assign role to user
	err := userUseCase.AssignRoleToUser("1", "role1")
	if err != nil {
		t.Errorf("Expected successful role assignment, got error: %v", err)
	}

	// Verify role is assigned
	user, _ := userRepo.GetByID("1")
	if len(user.Roles) != 1 {
		t.Errorf("Expected 1 role, got %d", len(user.Roles))
	}
	if user.Roles[0] != "role1" {
		t.Errorf("Expected role 'role1', got %s", user.Roles[0])
	}

	// Test assign non-existent role
	err = userUseCase.AssignRoleToUser("1", "nonexistent")
	if err == nil {
		t.Error("Expected error for non-existent role")
	}

	// Test assign role to non-existent user
	err = userUseCase.AssignRoleToUser("nonexistent", "role1")
	if err == nil {
		t.Error("Expected error for non-existent user")
	}

	// Test assign already assigned role
	err = userUseCase.AssignRoleToUser("1", "role1")
	if err == nil {
		t.Error("Expected error for already assigned role")
	}
}

func TestUserUseCase_RemoveRoleFromUser(t *testing.T) {
	// Setup
	userRepo := NewMockUserRepository()
	roleRepo := NewMockRoleRepository()
	userUseCase := usecase.NewUserUseCaseImpl(userRepo, roleRepo)

	// Create a test user with a role
	testUser := &entity.User{
		ID:       "1",
		Username: "testuser",
		Email:    "test@example.com",
		Password: "hashedpassword",
		Roles:    []string{"role1", "role2"},
	}
	userRepo.Save(testUser)

	// Create test roles
	roleRepo.Save(&entity.Role{
		ID:          "role1",
		Name:        "admin",
		Description: "Administrator role",
		Permissions: []string{"read", "write", "delete"},
	})
	roleRepo.Save(&entity.Role{
		ID:          "role2",
		Name:        "user",
		Description: "Regular user role",
		Permissions: []string{"read"},
	})

	// Test remove role from user
	err := userUseCase.RemoveRoleFromUser("1", "role1")
	if err != nil {
		t.Errorf("Expected successful role removal, got error: %v", err)
	}

	// Verify role is removed
	user, _ := userRepo.GetByID("1")
	if len(user.Roles) != 1 {
		t.Errorf("Expected 1 role, got %d", len(user.Roles))
	}
	if user.Roles[0] != "role2" {
		t.Errorf("Expected role 'role2', got %s", user.Roles[0])
	}

	// Test remove non-existent role
	err = userUseCase.RemoveRoleFromUser("1", "nonexistent")
	if err == nil {
		t.Error("Expected error for non-existent role")
	}

	// Test remove role from non-existent user
	err = userUseCase.RemoveRoleFromUser("nonexistent", "role2")
	if err == nil {
		t.Error("Expected error for non-existent user")
	}

	// Test remove role that user doesn't have
	err = userUseCase.RemoveRoleFromUser("1", "role1") // Already removed
	if err == nil {
		t.Error("Expected error for removing role user doesn't have")
	}
}