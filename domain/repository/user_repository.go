package repository

import (
	"context"

	"github.com/user-management/domain/entity"
)

// UserRepository interface for user data access
type UserRepository interface {
	GetByID(ctx context.Context, id uint) (*entity.User, error)
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	Create(ctx context.Context, user *entity.User) error
	Update(ctx context.Context, user *entity.User) error
	Delete(ctx context.Context, id uint) error
	List(ctx context.Context, page, limit int) ([]*entity.User, int64, error)
	GetRoles(ctx context.Context, userID uint) ([]entity.Role, error)
	AddRole(ctx context.Context, userID uint, roleID uint) error
	RemoveRole(ctx context.Context, userID uint, roleID uint) error
}

// RoleRepository interface for role data access
type RoleRepository interface {
	GetByID(ctx context.Context, id uint) (*entity.Role, error)
	GetByName(ctx context.Context, name string) (*entity.Role, error)
	Create(ctx context.Context, role *entity.Role) error
	Update(ctx context.Context, role *entity.Role) error
	Delete(ctx context.Context, id uint) error
	List(ctx context.Context) ([]*entity.Role, error)
}

// ExternalLoginRepository interface for external login data access
type ExternalLoginRepository interface {
	GetByProviderKey(ctx context.Context, provider, providerName, providerKey string) (*entity.ExternalLogin, error)
	Create(ctx context.Context, login *entity.ExternalLogin) error
	Update(ctx context.Context, login *entity.ExternalLogin) error
	Delete(ctx context.Context, id uint) error
	ListByUserID(ctx context.Context, userID uint) ([]*entity.ExternalLogin, error)
}

// RefreshTokenRepository interface for refresh token data access
type RefreshTokenRepository interface {
	GetByToken(ctx context.Context, token string) (*entity.RefreshToken, error)
	Create(ctx context.Context, token *entity.RefreshToken) error
	Revoke(ctx context.Context, token string) error
	RevokeAllForUser(ctx context.Context, userID uint) error
	DeleteExpired(ctx context.Context) error
}

// AuditLogRepository interface for audit log data access
type AuditLogRepository interface {
	Create(ctx context.Context, log *entity.AuditLog) error
	List(ctx context.Context, userID *uint, page, limit int) ([]*entity.AuditLog, int64, error)
	DeleteOlderThan(ctx context.Context, days int) error
}