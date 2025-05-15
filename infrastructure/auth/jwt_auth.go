package auth

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/user-management/domain/entity"
)

// JWTAuth handles JWT token generation and validation
type JWTAuth struct {
	accessSecret  string
	refreshSecret string
	accessExpires int
	refreshExpires int
}

// NewJWTAuth creates a new JWTAuth instance
func NewJWTAuth() *JWTAuth {
	accessSecret := os.Getenv("JWT_SECRET_KEY")
	// Fallback to SECRET_KEY if JWT_SECRET_KEY is not set
	if accessSecret == "" {
		accessSecret = os.Getenv("SECRET_KEY")
	}
	
	// Refreshes can use the same secret or a different one
	refreshSecret := accessSecret
	
	// Get token expiration times from env (in seconds)
	accessExpires, _ := strconv.Atoi(os.Getenv("JWT_ACCESS_EXPIRES"))
	if accessExpires == 0 {
		accessExpires = 3600 // 1 hour default
	}
	
	refreshExpires, _ := strconv.Atoi(os.Getenv("JWT_REFRESH_EXPIRES"))
	if refreshExpires == 0 {
		refreshExpires = 2592000 // 30 days default
	}
	
	return &JWTAuth{
		accessSecret:  accessSecret,
		refreshSecret: refreshSecret,
		accessExpires: accessExpires,
		refreshExpires: refreshExpires,
	}
}

// GenerateTokens generates access and refresh tokens for a user
func (j *JWTAuth) GenerateTokens(user *entity.User) (map[string]string, error) {
	// Create role names slice for claims
	roleNames := make([]string, len(user.Roles))
	for i, role := range user.Roles {
		roleNames[i] = role.Name
	}
	
	// Generate access token
	claims := entity.CustomClaims{
		UserID: user.ID,
		Email:  user.Email,
		Roles:  roleNames,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Add(time.Duration(j.accessExpires) * time.Second).Unix(),
			IssuedAt:  time.Now().Unix(),
		},
	}
	
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	accessToken, err := token.SignedString([]byte(j.accessSecret))
	if err != nil {
		return nil, err
	}
	
	// Generate refresh token
	refreshClaims := jwt.StandardClaims{
		ExpiresAt: time.Now().Add(time.Duration(j.refreshExpires) * time.Second).Unix(),
		IssuedAt:  time.Now().Unix(),
		Subject:   fmt.Sprintf("%d", user.ID),
	}
	
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenString, err := refreshToken.SignedString([]byte(j.refreshSecret))
	if err != nil {
		return nil, err
	}
	
	// Return both tokens
	return map[string]string{
		"access_token":  accessToken,
		"refresh_token": refreshTokenString,
		"token_type":    "Bearer",
		"expires_in":    strconv.Itoa(j.accessExpires),
	}, nil
}

// ValidateToken validates a JWT token
func (j *JWTAuth) ValidateToken(tokenString string) (*entity.CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &entity.CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Validate the signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(j.accessSecret), nil
	})
	
	if err != nil {
		return nil, err
	}
	
	if claims, ok := token.Claims.(*entity.CustomClaims); ok && token.Valid {
		return claims, nil
	}
	
	return nil, errors.New("invalid token")
}

// ValidateRefreshToken validates a refresh token
func (j *JWTAuth) ValidateRefreshToken(tokenString string) (uint, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwt.StandardClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Validate the signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(j.refreshSecret), nil
	})
	
	if err != nil {
		return 0, err
	}
	
	if claims, ok := token.Claims.(*jwt.StandardClaims); ok && token.Valid {
		// Extract user ID from subject
		userID, err := strconv.ParseUint(claims.Subject, 10, 32)
		if err != nil {
			return 0, err
		}
		return uint(userID), nil
	}
	
	return 0, errors.New("invalid refresh token")
}