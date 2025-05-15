package router

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/user-management/api/handler"
	"github.com/user-management/api/middleware"
	"github.com/user-management/domain/usecase"
	"github.com/user-management/infrastructure/auth"
)

// SetupRouter sets up the router with all routes
func SetupRouter(
	authUsecase usecase.AuthUsecase,
	userUsecase usecase.UserUsecase,
	roleUsecase usecase.RoleUsecase,
	jwtAuth *auth.JWTAuth,
	oauthAuth *auth.OAuthAuth,
	samlAuth *auth.SAMLAuth,
) *gin.Engine {
	r := gin.Default()

	// CORS configuration
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	corsConfig.AllowCredentials = true
	corsConfig.AllowHeaders = append(corsConfig.AllowHeaders, "Authorization")
	r.Use(cors.New(corsConfig))

	// Create handlers
	authHandler := handler.NewAuthHandler(authUsecase, jwtAuth)

	// Public routes
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"service": "user-management",
		})
	})

	// Auth routes
	auth := r.Group("/api/auth")
	{
		auth.POST("/login", authHandler.Login)
		auth.POST("/register", authHandler.Register)
		auth.POST("/refresh", authHandler.RefreshToken)
		auth.POST("/logout", authHandler.Logout)

		// Protected routes
		authProtected := auth.Group("")
		authProtected.Use(middleware.AuthMiddleware(jwtAuth))
		{
			authProtected.GET("/me", authHandler.GetCurrentUser)
		}

		// OAuth routes
		// These will be implemented later
		// auth.GET("/oauth/:provider", oauthHandler.InitiateOAuth)
		// auth.GET("/oauth/:provider/callback", oauthHandler.OAuthCallback)

		// SAML routes
		// These will be implemented later
		// auth.GET("/saml", samlHandler.InitiateSAML)
		// auth.POST("/saml/callback", samlHandler.SAMLCallback)
	}

	// Admin routes
	admin := r.Group("/api/admin")
	admin.Use(middleware.AuthMiddleware(jwtAuth))
	admin.Use(middleware.RoleMiddleware("admin"))
	{
		// These will be implemented later
		// Admin user management routes
		// admin.GET("/users", userHandler.ListUsers)
		// admin.GET("/users/:id", userHandler.GetUser)
		// admin.POST("/users", userHandler.CreateUser)
		// admin.PUT("/users/:id", userHandler.UpdateUser)
		// admin.DELETE("/users/:id", userHandler.DeleteUser)

		// Admin role management routes
		// admin.GET("/roles", roleHandler.ListRoles)
		// admin.GET("/roles/:id", roleHandler.GetRole)
		// admin.POST("/roles", roleHandler.CreateRole)
		// admin.PUT("/roles/:id", roleHandler.UpdateRole)
		// admin.DELETE("/roles/:id", roleHandler.DeleteRole)
	}

	// User profile routes
	profile := r.Group("/api/profile")
	profile.Use(middleware.AuthMiddleware(jwtAuth))
	{
		// These will be implemented later
		// profile.GET("", profileHandler.GetProfile)
		// profile.PUT("", profileHandler.UpdateProfile)
		// profile.PUT("/password", profileHandler.ChangePassword)
	}

	return r
}