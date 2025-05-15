package router

import (
        "github.com/gin-gonic/gin"
        "github.com/user-management/api/handler"
        "github.com/user-management/api/middleware"
)

// SetupRouter sets up the router
func SetupRouter(
        authHandler *handler.AuthHandler,
        userHandler *handler.UserHandler,
        roleHandler *handler.RoleHandler,
        authMiddleware *middleware.AuthMiddleware,
) *gin.Engine {
        r := gin.Default()
        
        // Health check routes
        healthHandler := handler.NewHealthHandler()
        r.GET("/api/health", healthHandler.HealthCheck)
        r.GET("/api/health/readiness", healthHandler.ReadinessCheck)
        r.GET("/api/health/liveness", healthHandler.LivenessCheck)

        // Public routes
        auth := r.Group("/api/auth")
        {
                auth.POST("/login", authHandler.Login)
                auth.POST("/register", authHandler.Register)
                auth.POST("/refresh", authHandler.RefreshToken)
                auth.POST("/logout", authHandler.Logout)

                // LDAP auth
                auth.POST("/ldap/login", authHandler.LDAPLogin)

                // TOTP
                auth.POST("/totp/verify", authHandler.TOTPVerify)

                // OAuth
                auth.GET("/oauth/:provider", authHandler.OAuthLogin)
                auth.GET("/oauth/callback/:provider", authHandler.OAuthCallback)

                // SAML
                auth.GET("/saml/login", authHandler.SAMLLogin)
                auth.POST("/saml/acs", authHandler.SAMLCallback)
        }

        // Protected routes
        api := r.Group("/api")
        api.Use(authMiddleware.Authenticate())
        {
                // User routes
                user := api.Group("/users")
                {
                        user.GET("/me", authHandler.GetCurrentUser)
                        user.POST("/totp/enable", authHandler.EnableTOTP)
                        user.POST("/totp/verify", authHandler.VerifyAndEnableTOTP)
                        user.POST("/totp/disable", authHandler.DisableTOTP)

                        // Admin only routes
                        admin := user.Group("/")
                        admin.Use(authMiddleware.HasRole("admin"))
                        {
                                // More user management endpoints for admins
                                // (implement these in user_handler.go)
                                admin.GET("/", userHandler.ListUsers)
                                admin.GET("/:id", userHandler.GetUser)
                                admin.POST("/", userHandler.CreateUser)
                                admin.PUT("/:id", userHandler.UpdateUser)
                                admin.DELETE("/:id", userHandler.DeleteUser)
                        }
                }

                // Role routes (admin only)
                role := api.Group("/roles")
                role.Use(authMiddleware.HasRole("admin"))
                {
                        role.GET("/", roleHandler.ListRoles)
                        role.GET("/:id", roleHandler.GetRole)
                        role.POST("/", roleHandler.CreateRole)
                        role.PUT("/:id", roleHandler.UpdateRole)
                        role.DELETE("/:id", roleHandler.DeleteRole)
                        
                        // User-role management
                        role.POST("/:roleId/users/:userId", roleHandler.AssignRoleToUser)
                        role.DELETE("/:roleId/users/:userId", roleHandler.RemoveRoleFromUser)
                }
        }

        return r
}