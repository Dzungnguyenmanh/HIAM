package session

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// RedisSessionConfig holds Redis session configuration
type RedisSessionConfig struct {
	Addr      string
	Password  string
	DB        int
	KeyPrefix string
}

// RedisSession implements session management with Redis
type RedisSession struct {
	config RedisSessionConfig
	client interface { // Redis client interface
		Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
		Get(ctx context.Context, key string) (string, error)
		Del(ctx context.Context, keys ...string) error
	}
}

// SessionData represents session data
type SessionData struct {
	UserID    uint      `json:"user_id"`
	State     string    `json:"state"`      // e.g., "mfa_pending", "totp_pending", etc.
	Data      string    `json:"data"`       // Additional JSON-encoded data
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// NewRedisSession creates a new Redis session manager
func NewRedisSession(config RedisSessionConfig, client interface{}) *RedisSession {
	return &RedisSession{
		config: config,
		client: client,
	}
}

// CreateSession creates a new session
func (s *RedisSession) CreateSession(userID uint, state string, expiration time.Duration) (string, error) {
	// Generate a random session ID
	sessionID, err := generateRandomString(32)
	if err != nil {
		return "", fmt.Errorf("failed to generate session ID: %w", err)
	}

	// Create session data
	sessionData := &SessionData{
		UserID:    userID,
		State:     state,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(expiration),
	}

	// Serialize session data
	data, err := json.Marshal(sessionData)
	if err != nil {
		return "", fmt.Errorf("failed to marshal session data: %w", err)
	}

	// Store session in Redis
	key := s.config.KeyPrefix + sessionID
	err = s.client.Set(context.Background(), key, string(data), expiration)
	if err != nil {
		return "", fmt.Errorf("failed to store session: %w", err)
	}

	return sessionID, nil
}

// GetSession gets a session by ID
func (s *RedisSession) GetSession(sessionID string) (uint, string, error) {
	// Get session from Redis
	key := s.config.KeyPrefix + sessionID
	data, err := s.client.Get(context.Background(), key)
	if err != nil {
		return 0, "", fmt.Errorf("failed to get session: %w", err)
	}

	if data == "" {
		return 0, "", errors.New("session not found")
	}

	// Deserialize session data
	var sessionData SessionData
	err = json.Unmarshal([]byte(data), &sessionData)
	if err != nil {
		return 0, "", fmt.Errorf("failed to unmarshal session data: %w", err)
	}

	// Check if session is expired
	if time.Now().After(sessionData.ExpiresAt) {
		_ = s.DeleteSession(sessionID) // Try to delete expired session
		return 0, "", errors.New("session expired")
	}

	return sessionData.UserID, sessionData.State, nil
}

// DeleteSession deletes a session by ID
func (s *RedisSession) DeleteSession(sessionID string) error {
	// Delete session from Redis
	key := s.config.KeyPrefix + sessionID
	err := s.client.Del(context.Background(), key)
	if err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}

	return nil
}

// UpdateSessionData updates additional data in a session
func (s *RedisSession) UpdateSessionData(sessionID string, data map[string]interface{}, extendExpiration bool) error {
	// Get session from Redis
	key := s.config.KeyPrefix + sessionID
	sessionDataStr, err := s.client.Get(context.Background(), key)
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	if sessionDataStr == "" {
		return errors.New("session not found")
	}

	// Deserialize session data
	var sessionData SessionData
	err = json.Unmarshal([]byte(sessionDataStr), &sessionData)
	if err != nil {
		return fmt.Errorf("failed to unmarshal session data: %w", err)
	}

	// Check if session is expired
	if time.Now().After(sessionData.ExpiresAt) {
		_ = s.DeleteSession(sessionID) // Try to delete expired session
		return errors.New("session expired")
	}

	// Update data
	if data != nil {
		// If data already exists, merge it
		var existingData map[string]interface{}
		if sessionData.Data != "" {
			err = json.Unmarshal([]byte(sessionData.Data), &existingData)
			if err != nil {
				existingData = make(map[string]interface{})
			}
		} else {
			existingData = make(map[string]interface{})
		}

		// Merge new data
		for k, v := range data {
			existingData[k] = v
		}

		// Serialize data
		dataJSON, err := json.Marshal(existingData)
		if err != nil {
			return fmt.Errorf("failed to marshal data: %w", err)
		}

		sessionData.Data = string(dataJSON)
	}

	// Extend expiration if requested
	expiration := sessionData.ExpiresAt.Sub(time.Now())
	if extendExpiration {
		// Extend expiration by the original duration
		originalDuration := sessionData.ExpiresAt.Sub(sessionData.CreatedAt)
		expiration = originalDuration
		sessionData.ExpiresAt = time.Now().Add(expiration)
	}

	// Serialize session data
	updatedData, err := json.Marshal(sessionData)
	if err != nil {
		return fmt.Errorf("failed to marshal session data: %w", err)
	}

	// Store updated session in Redis
	err = s.client.Set(context.Background(), key, string(updatedData), expiration)
	if err != nil {
		return fmt.Errorf("failed to update session: %w", err)
	}

	return nil
}

// CreateCsrfToken creates a CSRF token for the session
func (s *RedisSession) CreateCsrfToken(sessionID string) (string, error) {
	// Generate a random token
	token, err := generateRandomString(32)
	if err != nil {
		return "", fmt.Errorf("failed to generate CSRF token: %w", err)
	}

	// Store the token in the session
	err = s.UpdateSessionData(sessionID, map[string]interface{}{
		"csrf_token": token,
	}, false)
	if err != nil {
		return "", fmt.Errorf("failed to store CSRF token: %w", err)
	}

	return token, nil
}

// VerifyCsrfToken verifies a CSRF token for the session
func (s *RedisSession) VerifyCsrfToken(sessionID, token string) (bool, error) {
	// Get session from Redis
	key := s.config.KeyPrefix + sessionID
	sessionDataStr, err := s.client.Get(context.Background(), key)
	if err != nil {
		return false, fmt.Errorf("failed to get session: %w", err)
	}

	if sessionDataStr == "" {
		return false, errors.New("session not found")
	}

	// Deserialize session data
	var sessionData SessionData
	err = json.Unmarshal([]byte(sessionDataStr), &sessionData)
	if err != nil {
		return false, fmt.Errorf("failed to unmarshal session data: %w", err)
	}

	// Check if session is expired
	if time.Now().After(sessionData.ExpiresAt) {
		_ = s.DeleteSession(sessionID) // Try to delete expired session
		return false, errors.New("session expired")
	}

	// Get CSRF token from session data
	var data map[string]interface{}
	if sessionData.Data != "" {
		err = json.Unmarshal([]byte(sessionData.Data), &data)
		if err != nil {
			return false, fmt.Errorf("failed to unmarshal session data: %w", err)
		}
	} else {
		return false, errors.New("no CSRF token found")
	}

	// Verify token
	storedToken, ok := data["csrf_token"].(string)
	if !ok {
		return false, errors.New("no CSRF token found")
	}

	return storedToken == token, nil
}

// generateRandomString generates a random base64 string of the specified length
func generateRandomString(length int) (string, error) {
	b := make([]byte, length)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}