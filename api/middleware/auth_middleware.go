package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/user-management/domain/usecase"
)

// AuthMiddleware handles authentication middleware
type AuthMiddleware struct {
	authUsecase usecase.AuthUsecase
}

// NewAuthMiddleware creates a new auth middleware
func NewAuthMiddleware(authUsecase usecase.AuthUsecase) *AuthMiddleware {
	return &AuthMiddleware{
		authUsecase: authUsecase,
	}
}

// Authenticate checks if the request is authenticated
func (m *AuthMiddleware) Authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			c.Abort()
			return
		}

		// Check the Authorization header format
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header must be in the format 'Bearer {token}'"})
			c.Abort()
			return
		}

		// Get the token
		token := parts[1]

		// Verify the token
		user, err := m.authUsecase.VerifyToken(c.Request.Context(), token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		// Set user ID in the context
		c.Set("user_id", user.ID)

		// Set user roles in the context
		var roleNames []string
		for _, role := range user.Roles {
			roleNames = append(roleNames, role.Name)
		}
		c.Set("roles", roleNames)

		c.Next()
	}
}

// HasRole checks if the user has a specific role
func (m *AuthMiddleware) HasRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get roles from the context
		roles, exists := c.Get("roles")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
			c.Abort()
			return
		}

		// Check if the user has the required role
		roleNames, ok := roles.([]string)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid roles"})
			c.Abort()
			return
		}

		hasRole := false
		for _, r := range roleNames {
			if r == role {
				hasRole = true
				break
			}
		}

		if !hasRole {
			c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
			c.Abort()
			return
		}

		c.Next()
	}
}

// HasAnyRole checks if the user has any of the specified roles
func (m *AuthMiddleware) HasAnyRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get roles from the context
		userRoles, exists := c.Get("roles")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
			c.Abort()
			return
		}

		// Check if the user has any of the required roles
		roleNames, ok := userRoles.([]string)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid roles"})
			c.Abort()
			return
		}

		hasRole := false
		for _, role := range roles {
			for _, r := range roleNames {
				if r == role {
					hasRole = true
					break
				}
			}
			if hasRole {
				break
			}
		}

		if !hasRole {
			c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
			c.Abort()
			return
		}

		c.Next()
	}
}

// HasAllRoles checks if the user has all of the specified roles
func (m *AuthMiddleware) HasAllRoles(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get roles from the context
		userRoles, exists := c.Get("roles")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
			c.Abort()
			return
		}

		// Check if the user has all of the required roles
		roleNames, ok := userRoles.([]string)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid roles"})
			c.Abort()
			return
		}

		for _, role := range roles {
			hasRole := false
			for _, r := range roleNames {
				if r == role {
					hasRole = true
					break
				}
			}
			if !hasRole {
				c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
				c.Abort()
				return
			}
		}

		c.Next()
	}
}