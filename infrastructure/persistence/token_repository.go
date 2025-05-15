package persistence

import (
	"context"
	"time"

	"github.com/user-management/domain/entity"
	"github.com/user-management/domain/repository"
	"gorm.io/gorm"
)

// refreshTokenRepository implements repository.RefreshTokenRepository interface
type refreshTokenRepository struct {
	db *gorm.DB
}

// NewRefreshTokenRepository creates a new refresh token repository
func NewRefreshTokenRepository(db *gorm.DB) repository.RefreshTokenRepository {
	return &refreshTokenRepository{
		db: db,
	}
}

// Create creates a new refresh token
func (r *refreshTokenRepository) Create(ctx context.Context, token *entity.RefreshToken) error {
	return r.db.Create(token).Error
}

// GetByToken gets a refresh token by token string
func (r *refreshTokenRepository) GetByToken(ctx context.Context, token string) (*entity.RefreshToken, error) {
	var refreshToken entity.RefreshToken
	if err := r.db.Where("token = ? AND revoked = ?", token, false).First(&refreshToken).Error; err != nil {
		return nil, err
	}
	return &refreshToken, nil
}

// Revoke revokes a refresh token
func (r *refreshTokenRepository) Revoke(ctx context.Context, token string) error {
	return r.db.Model(&entity.RefreshToken{}).Where("token = ?", token).Update("revoked", true).Error
}

// DeleteByUserID deletes all refresh tokens for a user
func (r *refreshTokenRepository) DeleteByUserID(ctx context.Context, userID uint) error {
	return r.db.Where("user_id = ?", userID).Delete(&entity.RefreshToken{}).Error
}

// CleanupExpired deletes all expired tokens
func (r *refreshTokenRepository) CleanupExpired(ctx context.Context) error {
	return r.db.Where("expires_at < ? OR revoked = ?", time.Now(), true).Delete(&entity.RefreshToken{}).Error
}