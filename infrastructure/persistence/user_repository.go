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

// GetByUsername gets a user by username
func (r *userRepository) GetByUsername(ctx context.Context, username string) (*entity.User, error) {
	var user entity.User
	result := r.db.Preload("Roles").Where("username = ?", username).First(&user)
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
	var total int64
	
	offset := (page - 1) * limit
	
	// Get total count
	if err := r.db.Model(&entity.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	
	// Get users with pagination
	if err := r.db.Preload("Roles").Offset(offset).Limit(limit).Find(&users).Error; err != nil {
		return nil, 0, err
	}
	
	return users, total, nil
}

// GetRoles gets a user's roles
func (r *userRepository) GetRoles(ctx context.Context, userID uint) ([]entity.Role, error) {
	var user entity.User
	if err := r.db.Preload("Roles").First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	
	return user.Roles, nil
}

// AddRole adds a role to a user
func (r *userRepository) AddRole(ctx context.Context, userID, roleID uint) error {
	// Check if user exists
	var user entity.User
	if err := r.db.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("user not found")
		}
		return err
	}
	
	// Check if role exists
	var role entity.Role
	if err := r.db.First(&role, roleID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("role not found")
		}
		return err
	}
	
	// Check if user already has the role
	var count int64
	if err := r.db.Model(&entity.UserRole{}).Where("user_id = ? AND role_id = ?", userID, roleID).Count(&count).Error; err != nil {
		return err
	}
	
	if count > 0 {
		return nil // User already has the role
	}
	
	// Add role to user
	userRole := entity.UserRole{
		UserID: userID,
		RoleID: roleID,
	}
	
	return r.db.Create(&userRole).Error
}

// RemoveRole removes a role from a user
func (r *userRepository) RemoveRole(ctx context.Context, userID, roleID uint) error {
	// Check if user exists
	var user entity.User
	if err := r.db.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("user not found")
		}
		return err
	}
	
	// Check if role exists
	var role entity.Role
	if err := r.db.First(&role, roleID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("role not found")
		}
		return err
	}
	
	// Remove role from user
	return r.db.Where("user_id = ? AND role_id = ?", userID, roleID).Delete(&entity.UserRole{}).Error
}