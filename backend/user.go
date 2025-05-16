package entity

import (
	"time"
)

// User represents a user entity
type User struct {
	ID             uint      `json:"id" gorm:"primaryKey"`
	Username       string    `json:"username" gorm:"uniqueIndex;not null"`
	Email          string    `json:"email" gorm:"uniqueIndex;not null"`
	PasswordHash   string    `json:"-" gorm:"not null"`
	FirstName      string    `json:"first_name"`
	LastName       string    `json:"last_name"`
	FullName       string    `json:"full_name" gorm:"-"`
	IsActive       bool      `json:"is_active" gorm:"default:true"`
	Provider       string    `json:"provider" gorm:"default:'local'"`
	ExternalID     *string   `json:"external_id,omitempty"`
	TOTPEnabled    bool      `json:"totp_enabled" gorm:"default:false"`
	TOTPSecret     string    `json:"-"`
	LastLoginAt    *time.Time `json:"last_login_at"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	DeletedAt      *time.Time `json:"-" gorm:"index"`
	Roles          []Role    `json:"roles" gorm:"many2many:user_roles;"`
}

// GetFullName returns the user's full name
func (u *User) GetFullName() string {
	if u.FullName != "" {
		return u.FullName
	}
	
	if u.FirstName != "" || u.LastName != "" {
		u.FullName = u.FirstName + " " + u.LastName
		return u.FullName
	}
	
	return u.Username
}

// CustomClaims represents custom JWT claims
type CustomClaims struct {
	UserID uint   `json:"user_id"`
	Email  string `json:"email"`
	Roles  []string `json:"roles"`
}

// RefreshToken represents a refresh token entity
type RefreshToken struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Token     string    `json:"token" gorm:"uniqueIndex;not null"`
	UserID    uint      `json:"user_id" gorm:"not null"`
	User      User      `json:"-" gorm:"foreignKey:UserID"`
	ExpiresAt time.Time `json:"expires_at" gorm:"not null"`
	Revoked   bool      `json:"revoked" gorm:"default:false"`
	CreatedAt time.Time `json:"created_at"`
}

// ExternalLogin represents external login information
type ExternalLogin struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	UserID        uint      `json:"user_id" gorm:"not null"`
	User          User      `json:"-" gorm:"foreignKey:UserID"`
	Provider      string    `json:"provider" gorm:"not null"`        // e.g., "ldap", "oauth", "saml"
	ProviderName  string    `json:"provider_name" gorm:"not null"`   // e.g., "Google", "Microsoft", "Okta"
	ProviderKey   string    `json:"provider_key" gorm:"not null"`    // e.g., user ID in provider
	ProviderData  string    `json:"provider_data,omitempty"`        // Additional data in JSON format
	LastUsedAt    time.Time `json:"last_used_at"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// AuditLog represents an audit log entry
type AuditLog struct {
	ID           uint       `json:"id" gorm:"primaryKey"`
	UserID       *uint      `json:"user_id,omitempty"`
	User         *User      `json:"-" gorm:"foreignKey:UserID"`
	Action       string     `json:"action" gorm:"not null"`    // e.g., "login", "logout", "create", "update", "delete"
	ResourceType string     `json:"resource_type,omitempty"`  // e.g., "user", "role", "permission"
	ResourceID   uint       `json:"resource_id,omitempty"`
	Details      string     `json:"details,omitempty"`
	IPAddress    string     `json:"ip_address,omitempty"`
	UserAgent    string     `json:"user_agent,omitempty"`
	Timestamp    time.Time  `json:"timestamp" gorm:"not null"`
}