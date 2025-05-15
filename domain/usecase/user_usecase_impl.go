package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/user-management/domain/entity"
	"github.com/user-management/domain/repository"
	"golang.org/x/crypto/bcrypt"
)

// userUsecase implements UserUsecase interface
type userUsecase struct {
	userRepo      repository.UserRepository
	roleRepo      repository.RoleRepository
	auditLogRepo  repository.AuditLogRepository
}

// NewUserUsecase creates a new user usecase
func NewUserUsecase(
	userRepo repository.UserRepository,
	roleRepo repository.RoleRepository,
	auditLogRepo repository.AuditLogRepository,
) UserUsecase {
	return &userUsecase{
		userRepo:      userRepo,
		roleRepo:      roleRepo,
		auditLogRepo:  auditLogRepo,
	}
}

// GetUser gets a user by ID
func (u *userUsecase) GetUser(ctx context.Context, id uint) (*entity.User, error) {
	return u.userRepo.GetByID(ctx, id)
}

// GetUserByEmail gets a user by email
func (u *userUsecase) GetUserByEmail(ctx context.Context, email string) (*entity.User, error) {
	return u.userRepo.GetByEmail(ctx, email)
}

// CreateUser creates a new user
func (u *userUsecase) CreateUser(ctx context.Context, user *entity.User, password string) error {
	// Check if user with the same email already exists
	existingUser, err := u.userRepo.GetByEmail(ctx, user.Email)
	if err != nil {
		return err
	}

	if existingUser != nil {
		return errors.New("email already exists")
	}

	// Hash the password if provided
	if password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		user.PasswordHash = string(hashedPassword)
	}

	// Ensure provider is set
	if user.Provider == "" {
		user.Provider = "local"
	}

	// Create user
	err = u.userRepo.Create(ctx, user)
	if err != nil {
		return err
	}

	// Create audit log for user creation
	auditLog := &entity.AuditLog{
		UserID:       &user.ID,
		Action:       "user_created",
		ResourceType: "user",
		ResourceID:   user.ID,
		Timestamp:    time.Now(),
	}

	err = u.auditLogRepo.Create(ctx, auditLog)
	if err != nil {
		// Non-critical error, we can continue
		// But log it in a real app
	}

	return nil
}

// UpdateUser updates an existing user
func (u *userUsecase) UpdateUser(ctx context.Context, user *entity.User) error {
	// Get existing user to validate it exists
	existingUser, err := u.userRepo.GetByID(ctx, user.ID)
	if err != nil {
		return err
	}

	if existingUser == nil {
		return errors.New("user not found")
	}

	// Update user
	err = u.userRepo.Update(ctx, user)
	if err != nil {
		return err
	}

	// Create audit log for user update
	auditLog := &entity.AuditLog{
		UserID:       &user.ID,
		Action:       "user_updated",
		ResourceType: "user",
		ResourceID:   user.ID,
		Timestamp:    time.Now(),
	}

	err = u.auditLogRepo.Create(ctx, auditLog)
	if err != nil {
		// Non-critical error, we can continue
		// But log it in a real app
	}

	return nil
}

// DeleteUser deletes a user
func (u *userUsecase) DeleteUser(ctx context.Context, id uint) error {
	// Get existing user to validate it exists
	existingUser, err := u.userRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if existingUser == nil {
		return errors.New("user not found")
	}

	// Delete user
	err = u.userRepo.Delete(ctx, id)
	if err != nil {
		return err
	}

	// Create audit log for user deletion
	auditLog := &entity.AuditLog{
		Action:       "user_deleted",
		ResourceType: "user",
		ResourceID:   id,
		Timestamp:    time.Now(),
	}

	err = u.auditLogRepo.Create(ctx, auditLog)
	if err != nil {
		// Non-critical error, we can continue
		// But log it in a real app
	}

	return nil
}

// ListUsers lists users with pagination
func (u *userUsecase) ListUsers(ctx context.Context, page, limit int) ([]*entity.User, int64, error) {
	return u.userRepo.List(ctx, page, limit)
}

// ChangePassword changes a user's password
func (u *userUsecase) ChangePassword(ctx context.Context, userID uint, currentPassword, newPassword string) error {
	// Get user
	user, err := u.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	if user == nil {
		return errors.New("user not found")
	}

	// Verify current password
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(currentPassword))
	if err != nil {
		return errors.New("current password is incorrect")
	}

	// Hash the new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// Update password
	user.PasswordHash = string(hashedPassword)
	err = u.userRepo.Update(ctx, user)
	if err != nil {
		return err
	}

	// Create audit log for password change
	auditLog := &entity.AuditLog{
		UserID:       &userID,
		Action:       "password_changed",
		ResourceType: "user",
		ResourceID:   userID,
		Timestamp:    time.Now(),
	}

	err = u.auditLogRepo.Create(ctx, auditLog)
	if err != nil {
		// Non-critical error, we can continue
		// But log it in a real app
	}

	return nil
}

// GetUserRoles gets a user's roles
func (u *userUsecase) GetUserRoles(ctx context.Context, userID uint) ([]entity.Role, error) {
	return u.userRepo.GetRoles(ctx, userID)
}

// AssignRole assigns a role to a user
func (u *userUsecase) AssignRole(ctx context.Context, userID uint, roleID uint) error {
	// Check if user exists
	user, err := u.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	if user == nil {
		return errors.New("user not found")
	}

	// Check if role exists
	role, err := u.roleRepo.GetByID(ctx, roleID)
	if err != nil {
		return err
	}

	if role == nil {
		return errors.New("role not found")
	}

	// Assign role to user
	err = u.userRepo.AddRole(ctx, userID, roleID)
	if err != nil {
		return err
	}

	// Create audit log for role assignment
	auditLog := &entity.AuditLog{
		UserID:       &userID,
		Action:       "role_assigned",
		ResourceType: "user",
		ResourceID:   userID,
		Details:      role.Name,
		Timestamp:    time.Now(),
	}

	err = u.auditLogRepo.Create(ctx, auditLog)
	if err != nil {
		// Non-critical error, we can continue
		// But log it in a real app
	}

	return nil
}

// RemoveRole removes a role from a user
func (u *userUsecase) RemoveRole(ctx context.Context, userID uint, roleID uint) error {
	// Check if user exists
	user, err := u.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	if user == nil {
		return errors.New("user not found")
	}

	// Check if role exists
	role, err := u.roleRepo.GetByID(ctx, roleID)
	if err != nil {
		return err
	}

	if role == nil {
		return errors.New("role not found")
	}

	// Remove role from user
	err = u.userRepo.RemoveRole(ctx, userID, roleID)
	if err != nil {
		return err
	}

	// Create audit log for role removal
	auditLog := &entity.AuditLog{
		UserID:       &userID,
		Action:       "role_removed",
		ResourceType: "user",
		ResourceID:   userID,
		Details:      role.Name,
		Timestamp:    time.Now(),
	}

	err = u.auditLogRepo.Create(ctx, auditLog)
	if err != nil {
		// Non-critical error, we can continue
		// But log it in a real app
	}

	return nil
}

// CreateAuditLog creates an audit log entry
func (u *userUsecase) CreateAuditLog(ctx context.Context, log *entity.AuditLog) error {
	return u.auditLogRepo.Create(ctx, log)
}

// GetAuditLogs gets audit logs for a user
func (u *userUsecase) GetAuditLogs(ctx context.Context, userID *uint, page, limit int) ([]*entity.AuditLog, int64, error) {
	if userID != nil {
		return u.auditLogRepo.GetByUserID(ctx, *userID, page, limit)
	}
	
	return u.auditLogRepo.List(ctx, page, limit)
}