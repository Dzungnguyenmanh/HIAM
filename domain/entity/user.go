package entity

import (
	"time"

	"github.com/dgrijalva/jwt-go"
	"gorm.io/gorm"
)

// User represents a user in the system
type User struct {
	gorm.Model
	Email         string `gorm:"size:120;not null;unique;index"`
	FullName      string `gorm:"size:100;not null"`
	PasswordHash  string `gorm:"size:256"`
	Provider      string `gorm:"size:20;not null;default:'local'"`
	ProviderUserID string `gorm:"size:100"`
	IsActive      bool   `gorm:"default:true"`
	LastLoginAt   *time.Time
	
	// Relationships
	Roles          []Role          `gorm:"many2many:user_roles;"`
	ExternalLogins []ExternalLogin `gorm:"foreignKey:UserID"`
	AuditLogs      []AuditLog      `gorm:"foreignKey:UserID"`
}

// Role represents a role in the system for RBAC
type Role struct {
	gorm.Model
	Name        string `gorm:"size:50;not null;unique"`
	Description string `gorm:"size:200"`
	
	// Relationships
	Users []User `gorm:"many2many:user_roles;"`
}

// ExternalLogin represents an external authentication provider for a user
type ExternalLogin struct {
	gorm.Model
	UserID      uint   `gorm:"not null"`
	Provider    string `gorm:"size:20;not null"` // oauth, saml
	ProviderName string `gorm:"size:50;not null"` // google, facebook, okta
	ProviderKey string `gorm:"size:200;not null"` // External ID
	Token       string `gorm:"type:text"`
	ExpiresAt   *time.Time
	
	// Relationships
	User User `gorm:"foreignKey:UserID"`
}

// RefreshToken represents a JWT refresh token
type RefreshToken struct {
	gorm.Model
	Token     string    `gorm:"size:256;not null;unique"`
	UserID    uint      `gorm:"not null"`
	ExpiresAt time.Time `gorm:"not null"`
	Revoked   bool      `gorm:"default:false"`
}

// AuditLog represents an audit log entry
type AuditLog struct {
	gorm.Model
	UserID       *uint      `gorm:"index"`
	Action       string     `gorm:"size:50;not null"`
	ResourceType string     `gorm:"size:50"`
	ResourceID   string     `gorm:"size:50"`
	IPAddress    string     `gorm:"size:50"`
	UserAgent    string     `gorm:"size:200"`
	Details      string     `gorm:"type:text"`
	
	// Relationships
	User *User `gorm:"foreignKey:UserID"`
}

// CustomClaims represents JWT claims for the user
type CustomClaims struct {
	UserID uint     `json:"uid"`
	Email  string   `json:"email"`
	Roles  []string `json:"roles"`
	jwt.StandardClaims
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