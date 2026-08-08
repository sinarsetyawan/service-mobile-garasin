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

// ListActiveByPelangganAndPerusahaan returns active vehicles owned by the
// customer within the selected tenant, newest first.
func (r *KendaraanRepository) ListActiveByPelangganAndPerusahaan(pelangganID, perusahaanID uint64) ([]model.Kendaraan, error) {
	var list []model.Kendaraan
	err := r.db.
		Where("pelanggan_id = ? AND perusahaan_id = ? AND status = ?", pelangganID, perusahaanID, "1").
		Order("created_at DESC").
		Find(&list).Error
	return list, err
}
