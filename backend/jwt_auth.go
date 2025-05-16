package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/user-management/domain/entity"
)

// JWTConfig holds JWT configuration
type JWTConfig struct {
	SecretKey              string
	AccessTokenExpiration  time.Duration
	RefreshTokenExpiration time.Duration
	Issuer                 string
	Audience               string
}

// DefaultJWTConfig returns a default JWT configuration
func DefaultJWTConfig() JWTConfig {
	return JWTConfig{
		SecretKey:              "your-super-secret-key-change-in-production",
		AccessTokenExpiration:  15 * time.Minute,
		RefreshTokenExpiration: 24 * time.Hour * 7,
		Issuer:                 "user-management-system",
		Audience:               "user-management-api",
	}
}

// JWTAuth implements JWT authentication
type JWTAuth struct {
	config JWTConfig
}

// NewJWTAuth creates a new JWT authenticator
func NewJWTAuth(config JWTConfig) *JWTAuth {
	return &JWTAuth{
		config: config,
	}
}

// GenerateTokens generates access and refresh tokens for a user
func (a *JWTAuth) GenerateTokens(user *entity.User) (map[string]string, error) {
	// Create custom claims for user
	roleNames := make([]string, 0, len(user.Roles))
	for _, role := range user.Roles {
		roleNames = append(roleNames, role.Name)
	}
	
	// Create custom claims for the access token
	accessClaims := jwt.MapClaims{
		"iss":       a.config.Issuer,
		"aud":       a.config.Audience,
		"sub":       fmt.Sprintf("%d", user.ID),
		"user_id":   user.ID,
		"email":     user.Email,
		"roles":     roleNames,
		"exp":       time.Now().Add(a.config.AccessTokenExpiration).Unix(),
		"iat":       time.Now().Unix(),
		"token_type": "access",
	}
	
	// Create the access token
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenString, err := accessToken.SignedString([]byte(a.config.SecretKey))
	if err != nil {
		return nil, err
	}
	
	// Create custom claims for the refresh token
	refreshClaims := jwt.MapClaims{
		"iss":        a.config.Issuer,
		"aud":        a.config.Audience,
		"sub":        fmt.Sprintf("%d", user.ID),
		"user_id":    user.ID,
		"exp":        time.Now().Add(a.config.RefreshTokenExpiration).Unix(),
		"iat":        time.Now().Unix(),
		"token_type": "refresh",
	}
	
	// Create the refresh token
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenString, err := refreshToken.SignedString([]byte(a.config.SecretKey))
	if err != nil {
		return nil, err
	}
	
	// Return both tokens
	return map[string]string{
		"access_token":  accessTokenString,
		"refresh_token": refreshTokenString,
		"token_type":    "Bearer",
		"expires_in":    fmt.Sprintf("%d", int(a.config.AccessTokenExpiration.Seconds())),
	}, nil
}

// ValidateToken validates a JWT token and returns the claims
func (a *JWTAuth) ValidateToken(tokenString string) (*entity.CustomClaims, error) {
	// Parse the token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Validate the signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		
		return []byte(a.config.SecretKey), nil
	})
	
	if err != nil {
		return nil, err
	}
	
	// Validate the token
	if !token.Valid {
		return nil, errors.New("invalid token")
	}
	
	// Extract claims
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid token claims")
	}
	
	// Check token type
	tokenType, ok := claims["token_type"].(string)
	if !ok || tokenType != "access" {
		return nil, errors.New("invalid token type")
	}
	
	// Extract user ID
	userID, ok := claims["user_id"].(float64)
	if !ok {
		return nil, errors.New("invalid user ID")
	}
	
	// Extract email
	email, ok := claims["email"].(string)
	if !ok {
		return nil, errors.New("invalid email")
	}
	
	// Extract roles
	var roles []string
	if rolesInterface, ok := claims["roles"].([]interface{}); ok {
		roles = make([]string, len(rolesInterface))
		for i, role := range rolesInterface {
			if roleStr, ok := role.(string); ok {
				roles[i] = roleStr
			}
		}
	}
	
	// Create custom claims
	customClaims := &entity.CustomClaims{
		UserID: uint(userID),
		Email:  email,
		Roles:  roles,
	}
	
	return customClaims, nil
}

// ValidateRefreshToken validates a refresh token
func (a *JWTAuth) ValidateRefreshToken(tokenString string) (uint, error) {
	// Parse the token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Validate the signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		
		return []byte(a.config.SecretKey), nil
	})
	
	if err != nil {
		return 0, err
	}
	
	// Validate the token
	if !token.Valid {
		return 0, errors.New("invalid token")
	}
	
	// Extract claims
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, errors.New("invalid token claims")
	}
	
	// Check token type
	tokenType, ok := claims["token_type"].(string)
	if !ok || tokenType != "refresh" {
		return 0, errors.New("invalid token type")
	}
	
	// Extract user ID
	userID, ok := claims["user_id"].(float64)
	if !ok {
		return 0, errors.New("invalid user ID")
	}
	
	return uint(userID), nil
}