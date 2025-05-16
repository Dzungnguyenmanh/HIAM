package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/user-management/domain/entity"
	"github.com/user-management/domain/repository"
	"golang.org/x/crypto/bcrypt"
)

// authUsecase implements AuthUsecase interface
type authUsecase struct {
	userRepo        repository.UserRepository
	refreshTokenRepo repository.RefreshTokenRepository
	jwtAuth         interface { // This would be the JWTAuth from infrastructure/auth
		GenerateTokens(user *entity.User) (map[string]string, error)
		ValidateToken(tokenString string) (*entity.CustomClaims, error)
	}
}

// NewAuthUsecase creates a new auth usecase
func NewAuthUsecase(
	userRepo repository.UserRepository,
	refreshTokenRepo repository.RefreshTokenRepository,
	jwtAuth interface{},
) AuthUsecase {
	return &authUsecase{
		userRepo:        userRepo,
		refreshTokenRepo: refreshTokenRepo,
		jwtAuth:         jwtAuth,
	}
}

// Login authenticates a user with email and password
func (u *authUsecase) Login(ctx context.Context, email, password string) (*entity.User, map[string]string, error) {
	// Get user by email
	user, err := u.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, nil, err
	}

	if user == nil {
		return nil, nil, errors.New("user not found")
	}

	// Check if the password matches
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return nil, nil, errors.New("invalid credentials")
	}

	// Generate JWT tokens
	tokens, err := u.jwtAuth.GenerateTokens(user)
	if err != nil {
		return nil, nil, err
	}

	// Store refresh token in the database
	refreshToken := &entity.RefreshToken{
		Token:     tokens["refresh_token"],
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour), // 30 days
		Revoked:   false,
	}

	err = u.refreshTokenRepo.Create(ctx, refreshToken)
	if err != nil {
		return nil, nil, err
	}

	// Update last login time
	now := time.Now()
	user.LastLoginAt = &now
	err = u.userRepo.Update(ctx, user)
	if err != nil {
		// Non-critical error, we can continue
		// But log it in a real app
	}

	return user, tokens, nil
}

// Register creates a new user
func (u *authUsecase) Register(ctx context.Context, user *entity.User, password string) error {
	// Check if user with the same email already exists
	existingUser, err := u.userRepo.GetByEmail(ctx, user.Email)
	if err != nil {
		return err
	}

	if existingUser != nil {
		return errors.New("email already exists")
	}

	// Hash the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// Set user properties
	user.PasswordHash = string(hashedPassword)
	user.Provider = "local"
	user.IsActive = true

	// Create user
	err = u.userRepo.Create(ctx, user)
	if err != nil {
		return err
	}

	return nil
}

// RefreshToken refreshes the access token using a refresh token
func (u *authUsecase) RefreshToken(ctx context.Context, refreshToken string) (map[string]string, error) {
	// Get refresh token from the database
	storedToken, err := u.refreshTokenRepo.GetByToken(ctx, refreshToken)
	if err != nil {
		return nil, err
	}

	if storedToken == nil {
		return nil, errors.New("invalid refresh token")
	}

	// Check if token is expired or revoked
	if storedToken.ExpiresAt.Before(time.Now()) || storedToken.Revoked {
		return nil, errors.New("refresh token is expired or revoked")
	}

	// Get user
	user, err := u.userRepo.GetByID(ctx, storedToken.UserID)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("user not found")
	}

	// Generate new tokens
	tokens, err := u.jwtAuth.GenerateTokens(user)
	if err != nil {
		return nil, err
	}

	// Revoke old refresh token
	err = u.refreshTokenRepo.Revoke(ctx, refreshToken)
	if err != nil {
		return nil, err
	}

	// Store new refresh token
	newRefreshToken := &entity.RefreshToken{
		Token:     tokens["refresh_token"],
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour), // 30 days
		Revoked:   false,
	}

	err = u.refreshTokenRepo.Create(ctx, newRefreshToken)
	if err != nil {
		return nil, err
	}

	return tokens, nil
}

// Logout revokes the refresh token
func (u *authUsecase) Logout(ctx context.Context, refreshToken string) error {
	// Revoke refresh token
	err := u.refreshTokenRepo.Revoke(ctx, refreshToken)
	if err != nil {
		return err
	}

	return nil
}

// VerifyToken validates the JWT token and returns the user
func (u *authUsecase) VerifyToken(ctx context.Context, token string) (*entity.User, error) {
	// Validate the token
	claims, err := u.jwtAuth.ValidateToken(token)
	if err != nil {
		return nil, err
	}

	// Get user by ID
	user, err := u.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("user not found")
	}

	return user, nil
}

// OAuthLogin handles OAuth login flow
func (u *authUsecase) OAuthLogin(ctx context.Context, provider, code string, state string) (*entity.User, map[string]string, error) {
	// This would be implemented in a real OAuth implementation
	return nil, nil, errors.New("not implemented")
}

// SAMLLogin handles SAML login flow
func (u *authUsecase) SAMLLogin(ctx context.Context, samlResponse string) (*entity.User, map[string]string, error) {
	// This would be implemented in a real SAML implementation
	return nil, nil, errors.New("not implemented")
}

// GetCurrentUser returns the current user from the JWT token
func (u *authUsecase) GetCurrentUser(ctx context.Context, userID uint) (*entity.User, error) {
	// Get user by ID
	user, err := u.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("user not found")
	}

	return user, nil
}