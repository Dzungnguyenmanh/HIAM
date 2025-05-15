package repository

import (
	"context"

	"github.com/user-management/domain/entity"
)

// UserRepository interface for user data access
type UserRepository interface {
	// GetByID gets a user by ID
	GetByID(ctx context.Context, id uint) (*entity.User, error)
	
	// GetByEmail gets a user by email
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	
	// Create creates a new user
	Create(ctx context.Context, user *entity.User) error
	
	// Update updates an existing user
	Update(ctx context.Context, user *entity.User) error
	
	// Delete deletes a user
	Delete(ctx context.Context, id uint) error
	
	// List lists users with pagination
	List(ctx context.Context, page, limit int) ([]*entity.User, int64, error)
	
	// GetRoles gets a user's roles
	GetRoles(ctx context.Context, userID uint) ([]entity.Role, error)
	
	// AddRole adds a role to a user
	AddRole(ctx context.Context, userID uint, roleID uint) error
	
	// RemoveRole removes a role from a user
	RemoveRole(ctx context.Context, userID uint, roleID uint) error
}

// RoleRepository interface for role data access
type RoleRepository interface {
	// GetByID gets a role by ID
	GetByID(ctx context.Context, id uint) (*entity.Role, error)
	
	// GetByName gets a role by name
	GetByName(ctx context.Context, name string) (*entity.Role, error)
	
	// Create creates a new role
	Create(ctx context.Context, role *entity.Role) error
	
	// Update updates an existing role
	Update(ctx context.Context, role *entity.Role) error
	
	// Delete deletes a role
	Delete(ctx context.Context, id uint) error
	
	// List lists all roles
	List(ctx context.Context) ([]*entity.Role, error)
}

// AuditLogRepository interface for audit log data access
type AuditLogRepository interface {
	// Create creates a new audit log entry
	Create(ctx context.Context, log *entity.AuditLog) error
	
	// GetByUserID gets audit logs for a user
	GetByUserID(ctx context.Context, userID uint, page, limit int) ([]*entity.AuditLog, int64, error)
	
	// List lists all audit logs with pagination
	List(ctx context.Context, page, limit int) ([]*entity.AuditLog, int64, error)
}

// RefreshTokenRepository interface for refresh token data access
type RefreshTokenRepository interface {
	// Create creates a new refresh token
	Create(ctx context.Context, token *entity.RefreshToken) error
	
	// GetByToken gets a refresh token by token string
	GetByToken(ctx context.Context, token string) (*entity.RefreshToken, error)
	
	// Revoke revokes a refresh token
	Revoke(ctx context.Context, token string) error
	
	// DeleteByUserID deletes all refresh tokens for a user
	DeleteByUserID(ctx context.Context, userID uint) error
	
	// CleanupExpired deletes all expired tokens
	CleanupExpired(ctx context.Context) error
}

// ExternalLoginRepository interface for external login data access
type ExternalLoginRepository interface {
	// Create creates a new external login
	Create(ctx context.Context, login *entity.ExternalLogin) error
	
	// GetByProviderAndKey gets an external login by provider and key
	GetByProviderAndKey(ctx context.Context, provider, providerName, providerKey string) (*entity.ExternalLogin, error)
	
	// GetByUserID gets all external logins for a user
	GetByUserID(ctx context.Context, userID uint) ([]*entity.ExternalLogin, error)
	
	// Update updates an external login
	Update(ctx context.Context, login *entity.ExternalLogin) error
	
	// Delete deletes an external login
	Delete(ctx context.Context, id uint) error
}