package mfa

import (
	"errors"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

// TOTPConfig holds TOTP configuration
type TOTPConfig struct {
	Issuer      string
	SecretSize  uint
	Digits      otp.Digits
	Algorithm   otp.Algorithm
	Period      uint
	Skew        uint
	WindowPast  uint
	WindowFuture uint
}

// DefaultTOTPConfig returns a default TOTP configuration
func DefaultTOTPConfig() TOTPConfig {
	return TOTPConfig{
		Issuer:      "User Management System",
		SecretSize:  20,
		Digits:      otp.DigitsSix,
		Algorithm:   otp.AlgorithmSHA1,
		Period:      30,
		Skew:        1,
		WindowPast:  1,
		WindowFuture: 1,
	}
}

// TOTPAuth implements TOTP authentication
type TOTPAuth struct {
	config TOTPConfig
}

// NewTOTPAuth creates a new TOTP authenticator
func NewTOTPAuth(config TOTPConfig) *TOTPAuth {
	return &TOTPAuth{
		config: config,
	}
}

// GenerateSecret generates a new TOTP secret for a user
func (a *TOTPAuth) GenerateSecret(accountName string) (string, string, error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      a.config.Issuer,
		AccountName: accountName,
		SecretSize:  a.config.SecretSize,
		Digits:      a.config.Digits,
		Algorithm:   a.config.Algorithm,
		Period:      a.config.Period,
	})
	if err != nil {
		return "", "", err
	}
	
	return key.Secret(), key.URL(), nil
}

// Validate validates a TOTP code
func (a *TOTPAuth) Validate(code, secret string) (bool, error) {
	if code == "" || secret == "" {
		return false, errors.New("code and secret are required")
	}
	
	// Use the configured validator options
	opts := totp.ValidateOpts{
		Period:    a.config.Period,
		Skew:      a.config.Skew,
		Digits:    a.config.Digits,
		Algorithm: a.config.Algorithm,
	}
	
	return totp.ValidateCustom(code, secret, time.Now(), opts)
}

// GenerateCode generates a TOTP code for testing
func (a *TOTPAuth) GenerateCode(secret string) (string, error) {
	if secret == "" {
		return "", errors.New("secret is required")
	}
	
	opts := totp.GenerateOpts{
		Secret:    secret,
		Digits:    a.config.Digits,
		Algorithm: a.config.Algorithm,
		Period:    a.config.Period,
	}
	
	code, err := totp.GenerateCodeCustom(secret, time.Now(), opts)
	if err != nil {
		return "", err
	}
	
	return code, nil
}