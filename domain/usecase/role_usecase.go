package usecase

import (
	"context"

	"github.com/user-management/domain/entity"
)

// RoleUsecase interface for role management operations
type RoleUsecase interface {
	// GetRole gets a role by ID
	GetRole(ctx context.Context, id uint) (*entity.Role, error)
	
	// GetRoleByName gets a role by name
	GetRoleByName(ctx context.Context, name string) (*entity.Role, error)
	
	// CreateRole creates a new role
	CreateRole(ctx context.Context, role *entity.Role) error
	
	// UpdateRole updates an existing role
	UpdateRole(ctx context.Context, role *entity.Role) error
	
	// DeleteRole deletes a role
	DeleteRole(ctx context.Context, id uint) error
	
	// ListRoles lists all roles
	ListRoles(ctx context.Context) ([]*entity.Role, error)
	
	// GetDefaultRole gets or creates the default user role
	GetDefaultRole(ctx context.Context) (*entity.Role, error)
	
	// GetAdminRole gets or creates the admin role
	GetAdminRole(ctx context.Context) (*entity.Role, error)
}