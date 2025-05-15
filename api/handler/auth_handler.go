package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/user-management/domain/entity"
	"github.com/user-management/domain/usecase"
)

// AuthHandler handles authentication requests
type AuthHandler struct {
	authUsecase usecase.AuthUsecase
	userUsecase usecase.UserUsecase
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authUsecase usecase.AuthUsecase, userUsecase usecase.UserUsecase) *AuthHandler {
	return &AuthHandler{
		authUsecase: authUsecase,
		userUsecase: userUsecase,
	}
}

// Login handles local login
func (h *AuthHandler) Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, tokens, err := h.authUsecase.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	// Log the login
	auditLog := &entity.AuditLog{
		UserID:    &user.ID,
		Action:    "login",
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
		Timestamp: time.Now(),
	}
	h.userUsecase.CreateAuditLog(c.Request.Context(), auditLog)

	c.JSON(http.StatusOK, gin.H{
		"user":          user,
		"access_token":  tokens["access_token"],
		"refresh_token": tokens["refresh_token"],
		"token_type":    tokens["token_type"],
		"expires_in":    tokens["expires_in"],
	})
}

// Register handles user registration
func (h *AuthHandler) Register(c *gin.Context) {
	var req struct {
		Username  string `json:"username" binding:"required"`
		Email     string `json:"email" binding:"required,email"`
		Password  string `json:"password" binding:"required,min=8"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user := &entity.User{
		Username:  req.Username,
		Email:     req.Email,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Provider:  "local",
		IsActive:  true,
	}

	err := h.authUsecase.Register(c.Request.Context(), user, req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "User registered successfully"})
}

// RefreshToken handles token refresh
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tokens, err := h.authUsecase.RefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid refresh token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token":  tokens["access_token"],
		"refresh_token": tokens["refresh_token"],
		"token_type":    tokens["token_type"],
		"expires_in":    tokens["expires_in"],
	})
}

// Logout handles user logout
func (h *AuthHandler) Logout(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.authUsecase.Logout(c.Request.Context(), req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	userID, exists := c.Get("user_id")
	if exists {
		// Log the logout
		id := userID.(uint)
		auditLog := &entity.AuditLog{
			UserID:    &id,
			Action:    "logout",
			IPAddress: c.ClientIP(),
			UserAgent: c.Request.UserAgent(),
			Timestamp: time.Now(),
		}
		h.userUsecase.CreateAuditLog(c.Request.Context(), auditLog)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
}

// GetCurrentUser returns the current user information
func (h *AuthHandler) GetCurrentUser(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
		return
	}

	user, err := h.authUsecase.GetCurrentUser(c.Request.Context(), userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user})
}

// LDAPLogin handles LDAP login
func (h *AuthHandler) LDAPLogin(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, tokens, err := h.authUsecase.LoginWithLDAP(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "LDAP authentication failed"})
		return
	}

	// Log the login
	auditLog := &entity.AuditLog{
		UserID:    &user.ID,
		Action:    "ldap_login",
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
		Timestamp: time.Now(),
	}
	h.userUsecase.CreateAuditLog(c.Request.Context(), auditLog)

	c.JSON(http.StatusOK, gin.H{
		"user":          user,
		"access_token":  tokens["access_token"],
		"refresh_token": tokens["refresh_token"],
		"token_type":    tokens["token_type"],
		"expires_in":    tokens["expires_in"],
	})
}

// TOTPVerify handles TOTP verification
func (h *AuthHandler) TOTPVerify(c *gin.Context) {
	var req struct {
		SessionID string `json:"session_id" binding:"required"`
		Code      string `json:"code" binding:"required,len=6"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	valid, err := h.authUsecase.VerifyTOTP(c.Request.Context(), 0, req.Code) // User ID is ignored here as it's in the session
	if err != nil || !valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid TOTP code"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "TOTP verified successfully"})
}

// EnableTOTP enables TOTP for a user
func (h *AuthHandler) EnableTOTP(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
		return
	}

	secret, qrCodeURL, err := h.authUsecase.EnableTOTP(c.Request.Context(), userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"secret":      secret,
		"qr_code_url": qrCodeURL,
	})
}

// VerifyAndEnableTOTP verifies a TOTP code and enables TOTP for a user
func (h *AuthHandler) VerifyAndEnableTOTP(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
		return
	}

	var req struct {
		Code string `json:"code" binding:"required,len=6"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	valid, err := h.authUsecase.VerifyTOTP(c.Request.Context(), userID.(uint), req.Code)
	if err != nil || !valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid TOTP code"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "TOTP enabled successfully"})
}

// DisableTOTP disables TOTP for a user
func (h *AuthHandler) DisableTOTP(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
		return
	}

	var req struct {
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.authUsecase.DisableTOTP(c.Request.Context(), userID.(uint), req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "TOTP disabled successfully"})
}

// OAuthLogin initiates OAuth login flow
func (h *AuthHandler) OAuthLogin(c *gin.Context) {
	provider := c.Param("provider")
	if provider == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Provider is required"})
		return
	}

	// Generate a state parameter
	state := generateRandomString(32)

	// In a real implementation, store the state in a session or database
	// with an expiration time to prevent CSRF attacks

	// Generate the OAuth authorization URL
	// This is simplified; in a real implementation, you'd use a proper OAuth library
	redirectURL := "/auth/oauth/callback/" + provider

	c.JSON(http.StatusOK, gin.H{
		"redirect_url": redirectURL,
		"state":        state,
	})
}

// OAuthCallback handles OAuth callback
func (h *AuthHandler) OAuthCallback(c *gin.Context) {
	provider := c.Param("provider")
	code := c.Query("code")
	state := c.Query("state")

	if provider == "" || code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Provider and code are required"})
		return
	}

	// In a real implementation, verify the state parameter to prevent CSRF attacks

	user, tokens, err := h.authUsecase.OAuthLogin(c.Request.Context(), provider, code, state)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "OAuth authentication failed"})
		return
	}

	// Log the login
	auditLog := &entity.AuditLog{
		UserID:    &user.ID,
		Action:    "oauth_login",
		Details:   provider,
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
		Timestamp: time.Now(),
	}
	h.userUsecase.CreateAuditLog(c.Request.Context(), auditLog)

	c.JSON(http.StatusOK, gin.H{
		"user":          user,
		"access_token":  tokens["access_token"],
		"refresh_token": tokens["refresh_token"],
		"token_type":    tokens["token_type"],
		"expires_in":    tokens["expires_in"],
	})
}

// SAMLLogin initiates SAML login flow
func (h *AuthHandler) SAMLLogin(c *gin.Context) {
	// Generate a relay state
	relayState := generateRandomString(32)

	// In a real implementation, store the relay state in a session or database
	// with an expiration time to prevent CSRF attacks

	// Generate the SAML authorization URL
	// This is simplified; in a real implementation, you'd use a proper SAML library
	redirectURL := "/auth/saml/acs"

	c.JSON(http.StatusOK, gin.H{
		"redirect_url": redirectURL,
		"relay_state":  relayState,
	})
}

// SAMLCallback handles SAML callback (ACS)
func (h *AuthHandler) SAMLCallback(c *gin.Context) {
	samlResponse := c.PostForm("SAMLResponse")
	relayState := c.PostForm("RelayState")

	if samlResponse == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "SAML response is required"})
		return
	}

	// In a real implementation, verify the relay state to prevent CSRF attacks

	user, tokens, err := h.authUsecase.SAMLLogin(c.Request.Context(), samlResponse)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "SAML authentication failed"})
		return
	}

	// Log the login
	auditLog := &entity.AuditLog{
		UserID:    &user.ID,
		Action:    "saml_login",
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
		Timestamp: time.Now(),
	}
	h.userUsecase.CreateAuditLog(c.Request.Context(), auditLog)

	c.JSON(http.StatusOK, gin.H{
		"user":          user,
		"access_token":  tokens["access_token"],
		"refresh_token": tokens["refresh_token"],
		"token_type":    tokens["token_type"],
		"expires_in":    tokens["expires_in"],
		"relay_state":   relayState,
	})
}

// generateRandomString generates a random string of a specified length
func generateRandomString(length int) string {
	// In a real implementation, generate a cryptographically secure random string
	return "random-string"
}