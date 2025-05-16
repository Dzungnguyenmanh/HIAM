package usecase

import (
	"context"

	"github.com/user-management/domain/entity"
)

// UserUsecase interface for user management operations
type UserUsecase interface {
	// GetUser gets a user by ID
	GetUser(ctx context.Context, id uint) (*entity.User, error)
	
	// GetUserByEmail gets a user by email
	GetUserByEmail(ctx context.Context, email string) (*entity.User, error)
	
	// CreateUser creates a new user
	CreateUser(ctx context.Context, user *entity.User, password string) error
	
	// UpdateUser updates an existing user
	UpdateUser(ctx context.Context, user *entity.User) error
	
	// DeleteUser deletes a user
	DeleteUser(ctx context.Context, id uint) error
	
	// ListUsers lists users with pagination
	ListUsers(ctx context.Context, page, limit int) ([]*entity.User, int64, error)
	
	// ChangePassword changes a user's password
	ChangePassword(ctx context.Context, userID uint, currentPassword, newPassword string) error
	
	// GetUserRoles gets a user's roles
	GetUserRoles(ctx context.Context, userID uint) ([]entity.Role, error)
	
	// AssignRole assigns a role to a user
	AssignRole(ctx context.Context, userID uint, roleID uint) error
	
	// RemoveRole removes a role from a user
	RemoveRole(ctx context.Context, userID uint, roleID uint) error
	
	// CreateAuditLog creates an audit log entry
	CreateAuditLog(ctx context.Context, log *entity.AuditLog) error
	
	// GetAuditLogs gets audit logs for a user
	GetAuditLogs(ctx context.Context, userID *uint, page, limit int) ([]*entity.AuditLog, int64, error)
}