package persistence

import (
	"context"

	"github.com/user-management/domain/entity"
	"github.com/user-management/domain/repository"
	"gorm.io/gorm"
)

// auditLogRepository implements repository.AuditLogRepository interface
type auditLogRepository struct {
	db *gorm.DB
}

// NewAuditLogRepository creates a new audit log repository
func NewAuditLogRepository(db *gorm.DB) repository.AuditLogRepository {
	return &auditLogRepository{
		db: db,
	}
}

// Create creates a new audit log entry
func (r *auditLogRepository) Create(ctx context.Context, log *entity.AuditLog) error {
	return r.db.Create(log).Error
}

// GetByUserID gets audit logs for a user
func (r *auditLogRepository) GetByUserID(ctx context.Context, userID uint, page, limit int) ([]*entity.AuditLog, int64, error) {
	var logs []*entity.AuditLog
	var count int64

	// Calculate offset
	offset := (page - 1) * limit

	// Get total count
	if err := r.db.Model(&entity.AuditLog{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated data
	if err := r.db.Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&logs).Error; err != nil {
		return nil, 0, err
	}

	return logs, count, nil
}

// List lists all audit logs with pagination
func (r *auditLogRepository) List(ctx context.Context, page, limit int) ([]*entity.AuditLog, int64, error) {
	var logs []*entity.AuditLog
	var count int64

	// Calculate offset
	offset := (page - 1) * limit

	// Get total count
	if err := r.db.Model(&entity.AuditLog{}).Count(&count).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated data
	if err := r.db.
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&logs).Error; err != nil {
		return nil, 0, err
	}

	return logs, count, nil
}