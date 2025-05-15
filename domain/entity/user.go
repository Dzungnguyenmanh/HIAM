package entity

import (
	"time"

	"github.com/dgrijalva/jwt-go"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// User model for authentication and profile information
type User struct {
	gorm.Model
	Email         string `gorm:"size:120;not null;unique;index"`
	FullName      string `gorm:"size:100;not null"`
	PasswordHash  string `gorm:"size:256"`
	Provider      string `gorm:"size:20;not null;default:'local'"`  // local, oauth, saml
	ProviderID    string `gorm:"size:100"`
	IsActive      bool   `gorm:"default:true"`
	LastLoginAt   *time.Time
	Roles         []Role         `gorm:"many2many:user_roles;"`
	ExternalLogins []ExternalLogin `gorm:"foreignKey:UserID"`
	AuditLogs     []AuditLog     `gorm:"foreignKey:UserID"`
}

// Role model for RBAC
type Role struct {
	gorm.Model
	Name        string `gorm:"size:50;not null;unique"`
	Description string `gorm:"size:200"`
	Users       []User `gorm:"many2many:user_roles;"`
}

// ExternalLogin stores external authentication provider details
type ExternalLogin struct {
	gorm.Model
	UserID       uint      `gorm:"not null"`
	Provider     string    `gorm:"size:20;not null"` // oauth, saml
	ProviderName string    `gorm:"size:50;not null"` // google, facebook, okta
	ProviderKey  string    `gorm:"size:200;not null"`
	Token        string    `gorm:"type:text"`
	ExpiresAt    time.Time
	User         User      `gorm:"foreignKey:UserID"`
}

// RefreshToken stores refresh tokens for JWT authentication
type RefreshToken struct {
	gorm.Model
	Token     string    `gorm:"size:1024;not null;unique"`
	UserID    uint      `gorm:"not null"`
	ExpiresAt time.Time `gorm:"not null"`
	Revoked   bool      `gorm:"default:false"`
}

// AuditLog stores audit logs for user actions
type AuditLog struct {
	gorm.Model
	UserID       *uint   `gorm:"index"`
	Action       string  `gorm:"size:50;not null"`
	ResourceType string  `gorm:"size:50"`
	ResourceID   string  `gorm:"size:50"`
	IPAddress    string  `gorm:"size:50"`
	UserAgent    string  `gorm:"size:200"`
	Details      string  `gorm:"type:text"`
	User         User    `gorm:"foreignKey:UserID"`
}

// CustomClaims for JWT tokens
type CustomClaims struct {
	UserID uint   `json:"userId"`
	Email  string `json:"email"`
	Roles  []string `json:"roles"`
	jwt.StandardClaims
}

// HashPassword hashes a password
func (u *User) HashPassword(password string) error {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.PasswordHash = string(bytes)
	return nil
}

// VerifyPassword checks if the provided password matches the stored hash
func (u *User) VerifyPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password))
	return err == nil
}

// HasRole checks if user has a specific role
func (u *User) HasRole(roleName string) bool {
	for _, role := range u.Roles {
		if role.Name == roleName {
			return true
		}
	}
	return false
}