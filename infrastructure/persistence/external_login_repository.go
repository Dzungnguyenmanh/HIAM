package persistence

import (
	"context"

	"github.com/user-management/domain/entity"
	"github.com/user-management/domain/repository"
	"gorm.io/gorm"
)

// externalLoginRepository implements repository.ExternalLoginRepository interface
type externalLoginRepository struct {
	db *gorm.DB
}

// NewExternalLoginRepository creates a new external login repository
func NewExternalLoginRepository(db *gorm.DB) repository.ExternalLoginRepository {
	return &externalLoginRepository{
		db: db,
	}
}

// Create creates a new external login
func (r *externalLoginRepository) Create(ctx context.Context, login *entity.ExternalLogin) error {
	return r.db.Create(login).Error
}

// GetByProviderAndKey gets an external login by provider and key
func (r *externalLoginRepository) GetByProviderAndKey(ctx context.Context, provider, providerName, providerKey string) (*entity.ExternalLogin, error) {
	var login entity.ExternalLogin
	result := r.db.Where("provider = ? AND provider_name = ? AND provider_key = ?", provider, providerName, providerKey).First(&login)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, result.Error
	}
	return &login, nil
}

// GetByUserID gets all external logins for a user
func (r *externalLoginRepository) GetByUserID(ctx context.Context, userID uint) ([]*entity.ExternalLogin, error) {
	var logins []*entity.ExternalLogin
	if err := r.db.Where("user_id = ?", userID).Find(&logins).Error; err != nil {
		return nil, err
	}
	return logins, nil
}

// Update updates an external login
func (r *externalLoginRepository) Update(ctx context.Context, login *entity.ExternalLogin) error {
	return r.db.Save(login).Error
}

// Delete deletes an external login
func (r *externalLoginRepository) Delete(ctx context.Context, id uint) error {
	return r.db.Delete(&entity.ExternalLogin{}, id).Error
}