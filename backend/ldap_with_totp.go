package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/user-management/domain/entity"
	"github.com/user-management/domain/repository"
	"github.com/user-management/infrastructure/auth"
	"github.com/user-management/infrastructure/auth/mfa"
)

// LDAPWithTOTPAuth combines LDAP authentication with TOTP verification
type LDAPWithTOTPAuth struct {
	ldapAuth          *auth.LDAPAuth
	totpAuth          *mfa.TOTPAuth
	userRepo          repository.UserRepository
	externalLoginRepo repository.ExternalLoginRepository
	jwtAuth           *auth.JWTAuth
	sessionManager    SessionManager
}

// SessionManager defines session management interface
type SessionManager interface {
	CreateSession(userID uint, state string, expiration time.Duration) (string, error)
	GetSession(sessionID string) (uint, string, error)
	DeleteSession(sessionID string) error
}

// NewLDAPWithTOTPAuth creates a new LDAP with TOTP authenticator
func NewLDAPWithTOTPAuth(
	ldapAuth *auth.LDAPAuth,
	totpAuth *mfa.TOTPAuth,
	userRepo repository.UserRepository,
	externalLoginRepo repository.ExternalLoginRepository,
	jwtAuth *auth.JWTAuth,
	sessionManager SessionManager,
) *LDAPWithTOTPAuth {
	return &LDAPWithTOTPAuth{
		ldapAuth:          ldapAuth,
		totpAuth:          totpAuth,
		userRepo:          userRepo,
		externalLoginRepo: externalLoginRepo,
		jwtAuth:           jwtAuth,
		sessionManager:    sessionManager,
	}
}

// AuthenticateStepOne performs the first step of authentication (LDAP)
func (a *LDAPWithTOTPAuth) AuthenticateStepOne(ctx context.Context, username, password string) (*entity.User, string, bool, error) {
	// Authenticate with LDAP
	ldapUser, err := a.ldapAuth.Authenticate(ctx, username, password)
	if err != nil {
		return nil, "", false, fmt.Errorf("LDAP authentication failed: %w", err)
	}
	
	// Check if the user exists in our system
	user, err := a.userRepo.GetByEmail(ctx, ldapUser.Email)
	if err != nil {
		return nil, "", false, fmt.Errorf("error checking user: %w", err)
	}
	
	// If user doesn't exist, create a new one
	if user == nil {
		user = ldapUser
		err = a.userRepo.Create(ctx, user)
		if err != nil {
			return nil, "", false, fmt.Errorf("error creating user: %w", err)
		}
		
		// Store external login info
		externalLogin := &entity.ExternalLogin{
			UserID:       user.ID,
			Provider:     "ldap",
			ProviderName: "LDAP",
			ProviderKey:  username,
			LastUsedAt:   time.Now(),
		}
		
		err = a.externalLoginRepo.Create(ctx, externalLogin)
		if err != nil {
			// Non-critical error, we can continue
			// But log it in a real application
		}
	} else {
		// Update user information if necessary
		user.FirstName = ldapUser.FirstName
		user.LastName = ldapUser.LastName
		user.FullName = ldapUser.FullName
		user.Provider = "ldap"
		
		err = a.userRepo.Update(ctx, user)
		if err != nil {
			// Non-critical error, we can continue
			// But log it in a real application
		}
	}
	
	// Check if user has TOTP enabled
	if user.TOTPEnabled {
		// Create a temporary session for TOTP verification
		sessionID, err := a.sessionManager.CreateSession(user.ID, "totp_pending", 5*time.Minute)
		if err != nil {
			return nil, "", false, fmt.Errorf("error creating session: %w", err)
		}
		
		return user, sessionID, true, nil
	}
	
	// User doesn't have TOTP enabled, generate tokens
	tokens, err := a.jwtAuth.GenerateTokens(user)
	if err != nil {
		return nil, "", false, fmt.Errorf("error generating tokens: %w", err)
	}
	
	// Update last login time
	now := time.Now()
	user.LastLoginAt = &now
	err = a.userRepo.Update(ctx, user)
	if err != nil {
		// Non-critical error, we can continue
		// But log it in a real application
	}
	
	return user, tokens["access_token"], false, nil
}

// AuthenticateStepTwo performs the second step of authentication (TOTP)
func (a *LDAPWithTOTPAuth) AuthenticateStepTwo(ctx context.Context, sessionID, totpCode string) (*entity.User, map[string]string, error) {
	// Get user ID from session
	userID, state, err := a.sessionManager.GetSession(sessionID)
	if err != nil {
		return nil, nil, fmt.Errorf("error getting session: %w", err)
	}
	
	if state != "totp_pending" {
		return nil, nil, errors.New("invalid session state")
	}
	
	// Get user
	user, err := a.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, nil, fmt.Errorf("error getting user: %w", err)
	}
	
	if user == nil {
		return nil, nil, errors.New("user not found")
	}
	
	// Verify TOTP code
	valid, err := a.totpAuth.Validate(totpCode, user.TOTPSecret)
	if err != nil {
		return nil, nil, fmt.Errorf("error validating TOTP: %w", err)
	}
	
	if !valid {
		return nil, nil, errors.New("invalid TOTP code")
	}
	
	// Delete the session
	a.sessionManager.DeleteSession(sessionID)
	
	// Generate tokens
	tokens, err := a.jwtAuth.GenerateTokens(user)
	if err != nil {
		return nil, nil, fmt.Errorf("error generating tokens: %w", err)
	}
	
	// Update last login time
	now := time.Now()
	user.LastLoginAt = &now
	err = a.userRepo.Update(ctx, user)
	if err != nil {
		// Non-critical error, we can continue
		// But log it in a real application
	}
	
	return user, tokens, nil
}

// EnableTOTP enables TOTP for a user
func (a *LDAPWithTOTPAuth) EnableTOTP(ctx context.Context, userID uint) (string, string, error) {
	// Get user
	user, err := a.userRepo.GetByID(ctx, userID)
	if err != nil {
		return "", "", fmt.Errorf("error getting user: %w", err)
	}
	
	if user == nil {
		return "", "", errors.New("user not found")
	}
	
	// Generate TOTP secret
	secret, qrCodeURL, err := a.totpAuth.GenerateSecret(user.Email)
	if err != nil {
		return "", "", fmt.Errorf("error generating TOTP secret: %w", err)
	}
	
	// Save the secret (but don't enable TOTP yet - it will be enabled after verification)
	user.TOTPSecret = secret
	err = a.userRepo.Update(ctx, user)
	if err != nil {
		return "", "", fmt.Errorf("error updating user: %w", err)
	}
	
	return secret, qrCodeURL, nil
}

// VerifyAndEnableTOTP verifies a TOTP code and enables TOTP for a user
func (a *LDAPWithTOTPAuth) VerifyAndEnableTOTP(ctx context.Context, userID uint, totpCode string) error {
	// Get user
	user, err := a.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("error getting user: %w", err)
	}
	
	if user == nil {
		return errors.New("user not found")
	}
	
	// Verify TOTP code
	valid, err := a.totpAuth.Validate(totpCode, user.TOTPSecret)
	if err != nil {
		return fmt.Errorf("error validating TOTP: %w", err)
	}
	
	if !valid {
		return errors.New("invalid TOTP code")
	}
	
	// Enable TOTP
	user.TOTPEnabled = true
	err = a.userRepo.Update(ctx, user)
	if err != nil {
		return fmt.Errorf("error updating user: %w", err)
	}
	
	return nil
}

// DisableTOTP disables TOTP for a user
func (a *LDAPWithTOTPAuth) DisableTOTP(ctx context.Context, userID uint, password string) error {
	// Get user
	user, err := a.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("error getting user: %w", err)
	}
	
	if user == nil {
		return errors.New("user not found")
	}
	
	// For LDAP users, verify their password with LDAP
	if user.Provider == "ldap" {
		// Get the username from external login
		var externalLogins []*entity.ExternalLogin
		externalLogins, err = a.externalLoginRepo.GetByUserID(ctx, userID)
		if err != nil {
			return fmt.Errorf("error getting external login: %w", err)
		}
		
		var username string
		for _, login := range externalLogins {
			if login.Provider == "ldap" {
				username = login.ProviderKey
				break
			}
		}
		
		if username == "" {
			return errors.New("LDAP username not found")
		}
		
		// Verify with LDAP
		_, err = a.ldapAuth.Authenticate(ctx, username, password)
		if err != nil {
			return errors.New("invalid password")
		}
	} else {
		// For local users, verify their password with bcrypt
		// This would need to be implemented based on your authentication strategy
		return errors.New("password verification not implemented for non-LDAP users")
	}
	
	// Disable TOTP
	user.TOTPEnabled = false
	user.TOTPSecret = ""
	err = a.userRepo.Update(ctx, user)
	if err != nil {
		return fmt.Errorf("error updating user: %w", err)
	}
	
	return nil
}