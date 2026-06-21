package repository

import (
	"errors"

	"gorm.io/gorm"
	"mitra-bengkel/internal/config"
	"mitra-bengkel/internal/model"
)

type ReminderRepository struct {
	db *gorm.DB
}

func NewReminderRepository() *ReminderRepository {
	return &ReminderRepository{db: config.DB}
}

// ListOpenByPelangganPaged returns a page of OPEN service reminders
// (transaksi_barang rows) owned by the given pelanggan, with the related barang
// and kendaraan preloaded, soonest-due first. It also returns the total count.
func (r *ReminderRepository) ListOpenByPelangganPaged(pelangganID uint64, limit, offset int) ([]model.TransaksiBarang, int64, error) {
	var total int64
	if err := r.db.Model(&model.TransaksiBarang{}).
		Where("pelanggan_id = ? AND status_reminder = ?", pelangganID, model.StatusReminderOpen).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var list []model.TransaksiBarang
	err := r.db.
		Preload("Barang").
		Preload("Kendaraan").
		Where("pelanggan_id = ? AND status_reminder = ?", pelangganID, model.StatusReminderOpen).
		Order("tanggal_reminder ASC, km_reminder ASC").
		Limit(limit).
		Offset(offset).
		Find(&list).Error
	return list, total, err
}

// FindByIDAndPelanggan returns a transaksi_barang reminder owned by the given
// pelanggan, or (nil, nil) when not found.
func (r *ReminderRepository) FindByIDAndPelanggan(id, pelangganID uint64) (*model.TransaksiBarang, error) {
	var tb model.TransaksiBarang
	err := r.db.
		Where("id = ? AND pelanggan_id = ?", id, pelangganID).
		First(&tb).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &tb, nil
}

// Save persists changes to a transaksi_barang row.
func (r *ReminderRepository) Save(tb *model.TransaksiBarang) error {
	return r.db.Save(tb).Error
}
