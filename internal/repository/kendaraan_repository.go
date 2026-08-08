package repository

import (
	"gorm.io/gorm"
	"mitra-bengkel/internal/config"
	"mitra-bengkel/internal/model"
)

type KendaraanRepository struct {
	db *gorm.DB
}

func NewKendaraanRepository() *KendaraanRepository {
	return &KendaraanRepository{db: config.DB}
}

// ListByPelanggan returns active vehicles owned by the customer (pelanggan-scoped),
// regardless of perusahaan_id — aligned with Spring convertToResponse. Soft-deleted
// rows (status "0" + counter_servis > 0) are excluded.
func (r *KendaraanRepository) ListByPelanggan(pelangganID uint64) ([]model.Kendaraan, error) {
	var list []model.Kendaraan
	err := r.db.
		Where("pelanggan_id = ?", pelangganID).
		Where("status = ? OR COALESCE(counter_servis, 0) = 0", "1").
		Order("created_at DESC").
		Find(&list).Error
	return list, err
}
