package persistence

import (
	"context"
	"errors"

	"github.com/user-management/domain/entity"
	"github.com/user-management/domain/repository"
	"gorm.io/gorm"
)

// userRepository implements repository.UserRepository interface
type userRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *gorm.DB) repository.UserRepository {
	return &userRepository{
		db: db,
	}
}

// GetByID gets a user by ID
func (r *userRepository) GetByID(ctx context.Context, id uint) (*entity.User, error) {
	var user entity.User
	result := r.db.Preload("Roles").First(&user, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, result.Error
	}
	return &user, nil
}

// GetByEmail gets a user by email
func (r *userRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	var user entity.User
	result := r.db.Preload("Roles").Where("email = ?", email).First(&user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, result.Error
	}
	return &user, nil
}

// Create creates a new user
func (r *userRepository) Create(ctx context.Context, user *entity.User) error {
	return r.db.Create(user).Error
}

// Update updates an existing user
func (r *userRepository) Update(ctx context.Context, user *entity.User) error {
	return r.db.Save(user).Error
}

// Delete deletes a user
func (r *userRepository) Delete(ctx context.Context, id uint) error {
	return r.db.Delete(&entity.User{}, id).Error
}

// List lists users with pagination
func (r *userRepository) List(ctx context.Context, page, limit int) ([]*entity.User, int64, error) {
	var users []*entity.User
	var count int64

	// Calculate offset
	offset := (page - 1) * limit

	// Get total count
	if err := r.db.Model(&entity.User{}).Count(&count).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated data
	if err := r.db.Preload("Roles").Offset(offset).Limit(limit).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, count, nil
}

// GetRoles gets a user's roles
func (r *userRepository) GetRoles(ctx context.Context, userID uint) ([]entity.Role, error) {
	var roles []entity.Role
	err := r.db.Model(&entity.User{Model: gorm.Model{ID: userID}}).Association("Roles").Find(&roles)
	return roles, err
}

// AddRole adds a role to a user
func (r *userRepository) AddRole(ctx context.Context, userID uint, roleID uint) error {
	user := entity.User{Model: gorm.Model{ID: userID}}
	role := entity.Role{Model: gorm.Model{ID: roleID}}
	return r.db.Model(&user).Association("Roles").Append(&role)
}

// RemoveRole removes a role from a user
func (r *userRepository) RemoveRole(ctx context.Context, userID uint, roleID uint) error {
	user := entity.User{Model: gorm.Model{ID: userID}}
	role := entity.Role{Model: gorm.Model{ID: roleID}}
	return r.db.Model(&user).Association("Roles").Delete(&role)
}