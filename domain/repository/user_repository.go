package repository

import (
	"context"

	"github.com/user-management/domain/entity"
)

// UserRepository defines the user repository interface
type UserRepository interface {
	GetByID(ctx context.Context, id uint) (*entity.User, error)
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	GetByUsername(ctx context.Context, username string) (*entity.User, error)
	Create(ctx context.Context, user *entity.User) error
	Update(ctx context.Context, user *entity.User) error
	Delete(ctx context.Context, id uint) error
	List(ctx context.Context, page, limit int) ([]*entity.User, int64, error)
	GetRoles(ctx context.Context, userID uint) ([]entity.Role, error)
	AddRole(ctx context.Context, userID, roleID uint) error
	RemoveRole(ctx context.Context, userID, roleID uint) error
}

// RoleRepository defines the role repository interface
type RoleRepository interface {
	GetByID(ctx context.Context, id uint) (*entity.Role, error)
	GetByName(ctx context.Context, name string) (*entity.Role, error)
	Create(ctx context.Context, role *entity.Role) error
	Update(ctx context.Context, role *entity.Role) error
	Delete(ctx context.Context, id uint) error
	List(ctx context.Context) ([]*entity.Role, error)
	GetPermissions(ctx context.Context, roleID uint) ([]entity.Permission, error)
	AddPermission(ctx context.Context, roleID, permissionID uint) error
	RemovePermission(ctx context.Context, roleID, permissionID uint) error
}

// PermissionRepository defines the permission repository interface
type PermissionRepository interface {
	GetByID(ctx context.Context, id uint) (*entity.Permission, error)
	GetByName(ctx context.Context, name string) (*entity.Permission, error)
	Create(ctx context.Context, permission *entity.Permission) error
	Update(ctx context.Context, permission *entity.Permission) error
	Delete(ctx context.Context, id uint) error
	List(ctx context.Context) ([]*entity.Permission, error)
}

// RefreshTokenRepository defines the refresh token repository interface
type RefreshTokenRepository interface {
	Create(ctx context.Context, token *entity.RefreshToken) error
	GetByToken(ctx context.Context, token string) (*entity.RefreshToken, error)
	GetByUserID(ctx context.Context, userID uint) ([]*entity.RefreshToken, error)
	Revoke(ctx context.Context, token string) error
	RevokeAllForUser(ctx context.Context, userID uint) error
	DeleteExpired(ctx context.Context) error
}

// ExternalLoginRepository defines the external login repository interface
type ExternalLoginRepository interface {
	Create(ctx context.Context, login *entity.ExternalLogin) error
	GetByProviderAndKey(ctx context.Context, provider, providerName, providerKey string) (*entity.ExternalLogin, error)
	GetByUserID(ctx context.Context, userID uint) ([]*entity.ExternalLogin, error)
	Update(ctx context.Context, login *entity.ExternalLogin) error
	Delete(ctx context.Context, id uint) error
}

// AuditLogRepository defines the audit log repository interface
type AuditLogRepository interface {
	Create(ctx context.Context, log *entity.AuditLog) error
	GetByID(ctx context.Context, id uint) (*entity.AuditLog, error)
	GetByUserID(ctx context.Context, userID uint, page, limit int) ([]*entity.AuditLog, int64, error)
	List(ctx context.Context, page, limit int) ([]*entity.AuditLog, int64, error)
}