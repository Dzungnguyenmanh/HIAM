package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/user-management/domain/entity"
	"github.com/user-management/domain/usecase"
)

// RoleHandler handles role management requests
type RoleHandler struct {
	roleUsecase usecase.RoleUsecase
	userUsecase usecase.UserUsecase
}

// NewRoleHandler creates a new role handler
func NewRoleHandler(roleUsecase usecase.RoleUsecase, userUsecase usecase.UserUsecase) *RoleHandler {
	return &RoleHandler{
		roleUsecase: roleUsecase,
		userUsecase: userUsecase,
	}
}

// ListRoles handles listing roles
func (h *RoleHandler) ListRoles(c *gin.Context) {
	// Get roles
	roles, err := h.roleUsecase.ListRoles(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"roles": roles})
}

// GetRole handles getting a role
func (h *RoleHandler) GetRole(c *gin.Context) {
	// Parse role ID
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid role ID"})
		return
	}

	// Get role
	role, err := h.roleUsecase.GetRole(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if role == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Role not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"role": role})
}

// CreateRole handles creating a role
func (h *RoleHandler) CreateRole(c *gin.Context) {
	var req struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Create role entity
	role := &entity.Role{
		Name:        req.Name,
		Description: req.Description,
	}

	// Create role
	err := h.roleUsecase.CreateRole(c.Request.Context(), role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Create audit log
	userID, exists := c.Get("user_id")
	if exists {
		auditLog := &entity.AuditLog{
			UserID:       &userID.(uint),
			Action:       "role_created",
			ResourceType: "role",
			ResourceID:   role.ID,
			Details:      role.Name,
			IPAddress:    c.ClientIP(),
			UserAgent:    c.Request.UserAgent(),
			Timestamp:    time.Now(),
		}
		h.userUsecase.CreateAuditLog(c.Request.Context(), auditLog)
	}

	c.JSON(http.StatusCreated, gin.H{"role": role})
}

// UpdateRole handles updating a role
func (h *RoleHandler) UpdateRole(c *gin.Context) {
	// Parse role ID
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid role ID"})
		return
	}

	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get existing role
	role, err := h.roleUsecase.GetRole(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if role == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Role not found"})
		return
	}

	// Update role fields if provided
	if req.Name != "" {
		role.Name = req.Name
	}
	if req.Description != "" {
		role.Description = req.Description
	}

	// Update role
	err = h.roleUsecase.UpdateRole(c.Request.Context(), role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Create audit log
	userID, exists := c.Get("user_id")
	if exists {
		auditLog := &entity.AuditLog{
			UserID:       &userID.(uint),
			Action:       "role_updated",
			ResourceType: "role",
			ResourceID:   role.ID,
			Details:      role.Name,
			IPAddress:    c.ClientIP(),
			UserAgent:    c.Request.UserAgent(),
			Timestamp:    time.Now(),
		}
		h.userUsecase.CreateAuditLog(c.Request.Context(), auditLog)
	}

	c.JSON(http.StatusOK, gin.H{"role": role})
}

// DeleteRole handles deleting a role
func (h *RoleHandler) DeleteRole(c *gin.Context) {
	// Parse role ID
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid role ID"})
		return
	}

	// Get existing role to verify it exists and to include its name in the audit log
	role, err := h.roleUsecase.GetRole(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if role == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Role not found"})
		return
	}

	// Delete role
	err = h.roleUsecase.DeleteRole(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Create audit log
	userID, exists := c.Get("user_id")
	if exists {
		auditLog := &entity.AuditLog{
			UserID:       &userID.(uint),
			Action:       "role_deleted",
			ResourceType: "role",
			ResourceID:   uint(id),
			Details:      role.Name,
			IPAddress:    c.ClientIP(),
			UserAgent:    c.Request.UserAgent(),
			Timestamp:    time.Now(),
		}
		h.userUsecase.CreateAuditLog(c.Request.Context(), auditLog)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Role deleted successfully"})
}

// AssignRoleToUser handles assigning a role to a user
func (h *RoleHandler) AssignRoleToUser(c *gin.Context) {
	// Parse role ID
	roleID, err := strconv.ParseUint(c.Param("roleId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid role ID"})
		return
	}

	// Parse user ID
	userID, err := strconv.ParseUint(c.Param("userId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Assign role to user
	err = h.userUsecase.AssignRole(c.Request.Context(), uint(userID), uint(roleID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Get role name for the audit log
	role, err := h.roleUsecase.GetRole(c.Request.Context(), uint(roleID))
	if err != nil {
		// Non-critical error, we can continue
	}

	roleName := "unknown"
	if role != nil {
		roleName = role.Name
	}

	// Create audit log
	currentUserID, exists := c.Get("user_id")
	if exists {
		auditLog := &entity.AuditLog{
			UserID:       &currentUserID.(uint),
			Action:       "role_assigned",
			ResourceType: "user",
			ResourceID:   uint(userID),
			Details:      roleName,
			IPAddress:    c.ClientIP(),
			UserAgent:    c.Request.UserAgent(),
			Timestamp:    time.Now(),
		}
		h.userUsecase.CreateAuditLog(c.Request.Context(), auditLog)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Role assigned to user successfully"})
}

// RemoveRoleFromUser handles removing a role from a user
func (h *RoleHandler) RemoveRoleFromUser(c *gin.Context) {
	// Parse role ID
	roleID, err := strconv.ParseUint(c.Param("roleId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid role ID"})
		return
	}

	// Parse user ID
	userID, err := strconv.ParseUint(c.Param("userId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Remove role from user
	err = h.userUsecase.RemoveRole(c.Request.Context(), uint(userID), uint(roleID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Get role name for the audit log
	role, err := h.roleUsecase.GetRole(c.Request.Context(), uint(roleID))
	if err != nil {
		// Non-critical error, we can continue
	}

	roleName := "unknown"
	if role != nil {
		roleName = role.Name
	}

	// Create audit log
	currentUserID, exists := c.Get("user_id")
	if exists {
		auditLog := &entity.AuditLog{
			UserID:       &currentUserID.(uint),
			Action:       "role_removed",
			ResourceType: "user",
			ResourceID:   uint(userID),
			Details:      roleName,
			IPAddress:    c.ClientIP(),
			UserAgent:    c.Request.UserAgent(),
			Timestamp:    time.Now(),
		}
		h.userUsecase.CreateAuditLog(c.Request.Context(), auditLog)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Role removed from user successfully"})
}