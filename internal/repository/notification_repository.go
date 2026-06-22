package repository

import (
	"errors"

	"gorm.io/gorm"
	"mitra-bengkel/internal/config"
	"mitra-bengkel/internal/model"
)

type NotificationRepository struct {
	db *gorm.DB
}

func NewNotificationRepository() *NotificationRepository {
	return &NotificationRepository{db: config.DB}
}

// ListByPelangganPaged returns a page of notifications owned by the given
// pelanggan, newest first, plus the total count.
func (r *NotificationRepository) ListByPelangganPaged(pelangganID uint64, limit, offset int) ([]model.Notification, int64, error) {
	var total int64
	if err := r.db.Model(&model.Notification{}).
		Where("pelanggan_id = ?", pelangganID).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var list []model.Notification
	err := r.db.
		Where("pelanggan_id = ?", pelangganID).
		Order("created_at DESC, id DESC").
		Limit(limit).
		Offset(offset).
		Find(&list).Error
	return list, total, err
}

// CountUnreadByPelanggan returns the number of unread notifications.
func (r *NotificationRepository) CountUnreadByPelanggan(pelangganID uint64) (int64, error) {
	var total int64
	err := r.db.Model(&model.Notification{}).
		Where("pelanggan_id = ? AND is_read = ?", pelangganID, false).
		Count(&total).Error
	return total, err
}

// FindByIDAndPelanggan returns a notification owned by the given pelanggan, or
// (nil, nil) when not found.
func (r *NotificationRepository) FindByIDAndPelanggan(id, pelangganID uint64) (*model.Notification, error) {
	var n model.Notification
	err := r.db.
		Where("id = ? AND pelanggan_id = ?", id, pelangganID).
		First(&n).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &n, nil
}

// Save persists changes to a notification row.
func (r *NotificationRepository) Save(n *model.Notification) error {
	return r.db.Save(n).Error
}
