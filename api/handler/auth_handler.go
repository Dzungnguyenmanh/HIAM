package handler

import (
        "net/http"
        "time"

        "github.com/gin-gonic/gin"
        "github.com/user-management/domain/entity"
        "github.com/user-management/domain/usecase"
        "github.com/user-management/infrastructure/auth"
        "golang.org/x/crypto/bcrypt"
)

// AuthHandler handles authentication related requests
type AuthHandler struct {
        authUsecase usecase.AuthUsecase
        jwtAuth     *auth.JWTAuth
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authUsecase usecase.AuthUsecase, jwtAuth *auth.JWTAuth) *AuthHandler {
        return &AuthHandler{
                authUsecase: authUsecase,
                jwtAuth:     jwtAuth,
        }
}

// LoginRequest represents login request body
type LoginRequest struct {
        Email    string `json:"email" binding:"required,email"`
        Password string `json:"password" binding:"required"`
}

// RegisterRequest represents registration request body
type RegisterRequest struct {
        Email    string `json:"email" binding:"required,email"`
        FullName string `json:"full_name" binding:"required"`
        Password string `json:"password" binding:"required,min=8"`
}

// RefreshTokenRequest represents refresh token request body
type RefreshTokenRequest struct {
        RefreshToken string `json:"refresh_token" binding:"required"`
}

// Login handles user login
func (h *AuthHandler) Login(c *gin.Context) {
        var req LoginRequest
        if err := c.ShouldBindJSON(&req); err != nil {
                c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
                return
        }

        // Authenticate user
        user, tokens, err := h.authUsecase.Login(c.Request.Context(), req.Email, req.Password)
        if err != nil {
                c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
                return
        }

        c.JSON(http.StatusOK, gin.H{
                "message": "Login successful",
                "user": gin.H{
                        "id":       user.ID,
                        "email":    user.Email,
                        "fullName": user.FullName,
                },
                "tokens": tokens,
        })
}

// Register handles user registration
func (h *AuthHandler) Register(c *gin.Context) {
        var req RegisterRequest
        if err := c.ShouldBindJSON(&req); err != nil {
                c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
                return
        }

        // Create user with hashed password
        hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
        if err != nil {
                c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
                return
        }

        err = h.authUsecase.Register(c.Request.Context(), &entity.User{
                Email:    req.Email,
                FullName: req.FullName,
        }, string(hashedPassword))

        if err != nil {
                c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
                return
        }

        c.JSON(http.StatusCreated, gin.H{"message": "User registered successfully"})
}

// RefreshToken handles token refresh
func (h *AuthHandler) RefreshToken(c *gin.Context) {
        var req RefreshTokenRequest
        if err := c.ShouldBindJSON(&req); err != nil {
                c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
                return
        }

        tokens, err := h.authUsecase.RefreshToken(c.Request.Context(), req.RefreshToken)
        if err != nil {
                c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired refresh token"})
                return
        }

        c.JSON(http.StatusOK, gin.H{
                "message": "Token refreshed successfully",
                "tokens":  tokens,
        })
}

// Logout handles user logout
func (h *AuthHandler) Logout(c *gin.Context) {
        var req RefreshTokenRequest
        if err := c.ShouldBindJSON(&req); err != nil {
                c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
                return
        }

        err := h.authUsecase.Logout(c.Request.Context(), req.RefreshToken)
        if err != nil {
                c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
                return
        }

        c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
}

// GetCurrentUser returns the current authenticated user
func (h *AuthHandler) GetCurrentUser(c *gin.Context) {
        userID, exists := c.Get("userID")
        if !exists {
                c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
                return
        }

        id, ok := userID.(uint)
        if !ok {
                c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user ID format"})
                return
        }

        user, err := h.authUsecase.GetCurrentUser(c.Request.Context(), id)
        if err != nil {
                c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user"})
                return
        }

        c.JSON(http.StatusOK, gin.H{
                "id":         user.ID,
                "email":      user.Email,
                "fullName":   user.FullName,
                "provider":   user.Provider,
                "created_at": user.CreatedAt,
                "roles":      user.Roles,
        })
}