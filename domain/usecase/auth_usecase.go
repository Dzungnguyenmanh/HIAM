package usecase

import (
	"context"

	"github.com/user-management/domain/entity"
)

// AuthUsecase interface for authentication related operations
type AuthUsecase interface {
	// Login authenticates a user with email and password
	Login(ctx context.Context, email, password string) (*entity.User, map[string]string, error)
	
	// Register creates a new user
	Register(ctx context.Context, user *entity.User, password string) error
	
	// RefreshToken refreshes the access token using a refresh token
	RefreshToken(ctx context.Context, refreshToken string) (map[string]string, error)
	
	// Logout revokes the refresh token
	Logout(ctx context.Context, refreshToken string) error
	
	// VerifyToken validates the JWT token and returns the user
	VerifyToken(ctx context.Context, token string) (*entity.User, error)
	
	// OAuthLogin handles OAuth login flow
	OAuthLogin(ctx context.Context, provider, code string, state string) (*entity.User, map[string]string, error)
	
	// SAMLLogin handles SAML login flow
	SAMLLogin(ctx context.Context, samlResponse string) (*entity.User, map[string]string, error)
	
	// GetCurrentUser returns the current user from the JWT token
	GetCurrentUser(ctx context.Context, token string) (*entity.User, error)
}