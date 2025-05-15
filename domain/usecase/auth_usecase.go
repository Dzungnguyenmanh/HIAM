package usecase

import (
	"context"

	"github.com/user-management/domain/entity"
)

// AuthUsecase defines the authentication use cases
type AuthUsecase interface {
	// Login with username and password (local auth)
	Login(ctx context.Context, email, password string) (*entity.User, map[string]string, error)
	
	// Register a new user
	Register(ctx context.Context, user *entity.User, password string) error
	
	// RefreshToken refreshes the access token
	RefreshToken(ctx context.Context, refreshToken string) (map[string]string, error)
	
	// Logout revokes the refresh token
	Logout(ctx context.Context, refreshToken string) error
	
	// VerifyToken validates the JWT token and returns the user
	VerifyToken(ctx context.Context, token string) (*entity.User, error)
	
	// LDAP Authentication
	LoginWithLDAP(ctx context.Context, username, password string) (*entity.User, map[string]string, error)
	
	// SAML Authentication
	SAMLLogin(ctx context.Context, samlResponse string) (*entity.User, map[string]string, error)
	
	// OAuth Authentication
	OAuthLogin(ctx context.Context, provider, code string, state string) (*entity.User, map[string]string, error)
	
	// Enable TOTP for a user
	EnableTOTP(ctx context.Context, userID uint) (string, string, error) // Returns secret and QR code URL
	
	// Verify TOTP code
	VerifyTOTP(ctx context.Context, userID uint, code string) (bool, error)
	
	// Disable TOTP for a user
	DisableTOTP(ctx context.Context, userID uint, password string) error
	
	// Get current user from token
	GetCurrentUser(ctx context.Context, userID uint) (*entity.User, error)
}

// UserUsecase defines the user management use cases
type UserUsecase interface {
	GetUser(ctx context.Context, id uint) (*entity.User, error)
	GetUserByEmail(ctx context.Context, email string) (*entity.User, error)
	CreateUser(ctx context.Context, user *entity.User, password string) error
	UpdateUser(ctx context.Context, user *entity.User) error
	DeleteUser(ctx context.Context, id uint) error
	ListUsers(ctx context.Context, page, limit int) ([]*entity.User, int64, error)
	ChangePassword(ctx context.Context, userID uint, currentPassword, newPassword string) error
	GetUserRoles(ctx context.Context, userID uint) ([]entity.Role, error)
	AssignRole(ctx context.Context, userID uint, roleID uint) error
	RemoveRole(ctx context.Context, userID uint, roleID uint) error
	CreateAuditLog(ctx context.Context, log *entity.AuditLog) error
	GetAuditLogs(ctx context.Context, userID *uint, page, limit int) ([]*entity.AuditLog, int64, error)
}

// RoleUsecase defines the role management use cases
type RoleUsecase interface {
	GetRole(ctx context.Context, id uint) (*entity.Role, error)
	GetRoleByName(ctx context.Context, name string) (*entity.Role, error)
	CreateRole(ctx context.Context, role *entity.Role) error
	UpdateRole(ctx context.Context, role *entity.Role) error
	DeleteRole(ctx context.Context, id uint) error
	ListRoles(ctx context.Context) ([]*entity.Role, error)
	GetDefaultRole(ctx context.Context) (*entity.Role, error)
	GetAdminRole(ctx context.Context) (*entity.Role, error)
}