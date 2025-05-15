package test

import (
	"testing"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"github.com/user-management/infrastructure/auth/mfa"
)

func TestTOTPAuth_GenerateSecret(t *testing.T) {
	// Setup
	config := mfa.DefaultTOTPConfig()
	totpAuth := mfa.NewTOTPAuth(config)
	accountName := "test@example.com"

	// Test
	secret, url, err := totpAuth.GenerateSecret(accountName)

	// Verify
	if err != nil {
		t.Fatalf("GenerateSecret returned error: %v", err)
	}
	if secret == "" {
		t.Error("Expected secret to be non-empty")
	}
	if url == "" {
		t.Error("Expected URL to be non-empty")
	}

	// Verify the URL contains the account name and issuer
	if !contains(url, accountName) {
		t.Errorf("URL does not contain account name: %s", url)
	}
	if !contains(url, config.Issuer) {
		t.Errorf("URL does not contain issuer: %s", url)
	}
}

func TestTOTPAuth_Validate(t *testing.T) {
	// Setup
	config := mfa.DefaultTOTPConfig()
	totpAuth := mfa.NewTOTPAuth(config)
	accountName := "test@example.com"
	secret, _, err := totpAuth.GenerateSecret(accountName)
	if err != nil {
		t.Fatalf("GenerateSecret returned error: %v", err)
	}

	// Generate a valid code
	validCode, err := generateTOTPCode(secret, config)
	if err != nil {
		t.Fatalf("Failed to generate TOTP code: %v", err)
	}

	// Test with valid code
	valid, err := totpAuth.Validate(validCode, secret)
	if err != nil {
		t.Fatalf("Validate returned error: %v", err)
	}
	if !valid {
		t.Error("Expected valid code to validate")
	}

	// Test with invalid code
	invalidCode := "123456" // This code is almost certainly invalid
	valid, err = totpAuth.Validate(invalidCode, secret)
	if err != nil {
		t.Fatalf("Validate returned error: %v", err)
	}
	if valid {
		t.Error("Expected invalid code to fail validation")
	}

	// Test with empty code
	valid, err = totpAuth.Validate("", secret)
	if err == nil {
		t.Error("Expected error for empty code")
	}
	if valid {
		t.Error("Expected empty code to fail validation")
	}

	// Test with empty secret
	valid, err = totpAuth.Validate(validCode, "")
	if err == nil {
		t.Error("Expected error for empty secret")
	}
	if valid {
		t.Error("Expected empty secret to fail validation")
	}
}

func TestTOTPAuth_GenerateCode(t *testing.T) {
	// Setup
	config := mfa.DefaultTOTPConfig()
	totpAuth := mfa.NewTOTPAuth(config)
	accountName := "test@example.com"
	secret, _, err := totpAuth.GenerateSecret(accountName)
	if err != nil {
		t.Fatalf("GenerateSecret returned error: %v", err)
	}

	// Test
	code, err := totpAuth.GenerateCode(secret)

	// Verify
	if err != nil {
		t.Fatalf("GenerateCode returned error: %v", err)
	}
	if code == "" {
		t.Error("Expected code to be non-empty")
	}

	// Verify that the generated code is valid
	valid, err := totpAuth.Validate(code, secret)
	if err != nil {
		t.Fatalf("Validate returned error: %v", err)
	}
	if !valid {
		t.Error("Expected generated code to be valid")
	}
}

// Helper function to generate a TOTP code for testing
func generateTOTPCode(secret string, config mfa.TOTPConfig) (string, error) {
	opts := totp.ValidateOpts{
		Period:    config.Period,
		Skew:      config.Skew,
		Digits:    config.Digits,
		Algorithm: config.Algorithm,
	}
	return totp.GenerateCodeCustom(secret, time.Now(), opts)
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && s[:len(substr)] == substr
}