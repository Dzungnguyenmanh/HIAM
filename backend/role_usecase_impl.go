package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/user-management/domain/entity"
	"github.com/user-management/domain/repository"
)

// roleUsecase implements RoleUsecase interface
type roleUsecase struct {
	roleRepo     repository.RoleRepository
	auditLogRepo repository.AuditLogRepository
}

// NewRoleUsecase creates a new role usecase
func NewRoleUsecase(
	roleRepo repository.RoleRepository,
	auditLogRepo repository.AuditLogRepository,
) RoleUsecase {
	return &roleUsecase{
		roleRepo:     roleRepo,
		auditLogRepo: auditLogRepo,
	}
}

// GetRole gets a role by ID
func (u *roleUsecase) GetRole(ctx context.Context, id uint) (*entity.Role, error) {
	return u.roleRepo.GetByID(ctx, id)
}

// GetRoleByName gets a role by name
func (u *roleUsecase) GetRoleByName(ctx context.Context, name string) (*entity.Role, error) {
	return u.roleRepo.GetByName(ctx, name)
}

// CreateRole creates a new role
func (u *roleUsecase) CreateRole(ctx context.Context, role *entity.Role) error {
	// Check if role with the same name already exists
	existingRole, err := u.roleRepo.GetByName(ctx, role.Name)
	if err != nil {
		return err
	}

	if existingRole != nil {
		return errors.New("role name already exists")
	}

	// Create role
	err = u.roleRepo.Create(ctx, role)
	if err != nil {
		return err
	}

	// Create audit log for role creation
	auditLog := &entity.AuditLog{
		Action:       "role_created",
		ResourceType: "role",
		ResourceID:   role.ID,
		Timestamp:    time.Now(),
		Details:      role.Name,
	}

	err = u.auditLogRepo.Create(ctx, auditLog)
	if err != nil {
		// Non-critical error, we can continue
		// But log it in a real app
	}

	return nil
}

// UpdateRole updates an existing role
func (u *roleUsecase) UpdateRole(ctx context.Context, role *entity.Role) error {
	// Get existing role to validate it exists
	existingRole, err := u.roleRepo.GetByID(ctx, role.ID)
	if err != nil {
		return err
	}

	if existingRole == nil {
		return errors.New("role not found")
	}

	// Check if the new name is already used by another role
	if role.Name != existingRole.Name {
		roleWithName, err := u.roleRepo.GetByName(ctx, role.Name)
		if err != nil {
			return err
		}

		if roleWithName != nil && roleWithName.ID != role.ID {
			return errors.New("role name already exists")
		}
	}

	// Update role
	err = u.roleRepo.Update(ctx, role)
	if err != nil {
		return err
	}

	// Create audit log for role update
	auditLog := &entity.AuditLog{
		Action:       "role_updated",
		ResourceType: "role",
		ResourceID:   role.ID,
		Timestamp:    time.Now(),
		Details:      role.Name,
	}

	err = u.auditLogRepo.Create(ctx, auditLog)
	if err != nil {
		// Non-critical error, we can continue
		// But log it in a real app
	}

	return nil
}

// DeleteRole deletes a role
func (u *roleUsecase) DeleteRole(ctx context.Context, id uint) error {
	// Get existing role to validate it exists
	existingRole, err := u.roleRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if existingRole == nil {
		return errors.New("role not found")
	}

	// Delete role
	err = u.roleRepo.Delete(ctx, id)
	if err != nil {
		return err
	}

	// Create audit log for role deletion
	auditLog := &entity.AuditLog{
		Action:       "role_deleted",
		ResourceType: "role",
		ResourceID:   id,
		Timestamp:    time.Now(),
		Details:      existingRole.Name,
	}

	err = u.auditLogRepo.Create(ctx, auditLog)
	if err != nil {
		// Non-critical error, we can continue
		// But log it in a real app
	}

	return nil
}

// ListRoles lists all roles
func (u *roleUsecase) ListRoles(ctx context.Context) ([]*entity.Role, error) {
	return u.roleRepo.List(ctx)
}

// GetDefaultRole gets or creates the default user role
func (u *roleUsecase) GetDefaultRole(ctx context.Context) (*entity.Role, error) {
	// Get role by name
	role, err := u.roleRepo.GetByName(ctx, "user")
	if err != nil {
		return nil, err
	}

	// If role doesn't exist, create it
	if role == nil {
		role = &entity.Role{
			Name:        "user",
			Description: "Default user role",
		}

		err = u.roleRepo.Create(ctx, role)
		if err != nil {
			return nil, err
		}
	}

	return role, nil
}

// GetAdminRole gets or creates the admin role
func (u *roleUsecase) GetAdminRole(ctx context.Context) (*entity.Role, error) {
	// Get role by name
	role, err := u.roleRepo.GetByName(ctx, "admin")
	if err != nil {
		return nil, err
	}

	// If role doesn't exist, create it
	if role == nil {
		role = &entity.Role{
			Name:        "admin",
			Description: "Administrator role",
		}

		err = u.roleRepo.Create(ctx, role)
		if err != nil {
			return nil, err
		}
	}

	return role, nil
}