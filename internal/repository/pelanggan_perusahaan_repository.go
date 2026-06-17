package repository

import (
	"errors"

	"gorm.io/gorm"
	"mitra-bengkel/internal/config"
	"mitra-bengkel/internal/model"
)

type PelangganPerusahaanRepository struct {
	db *gorm.DB
}

func NewPelangganPerusahaanRepository() *PelangganPerusahaanRepository {
	return &PelangganPerusahaanRepository{db: config.DB}
}

func (r *PelangganPerusahaanRepository) Create(pp *model.PelangganPerusahaan) error {
	return r.db.Create(pp).Error
}

// FindFirstByPelangganID returns the first active membership for a pelanggan,
// with Perusahaan preloaded. Returns (nil, nil) if no active membership exists.
func (r *PelangganPerusahaanRepository) FindFirstByPelangganID(pelangganID uint64) (*model.PelangganPerusahaan, error) {
	var pp model.PelangganPerusahaan
	err := r.db.Preload("Perusahaan").
		Where("pelanggan_id = ? AND status = '1'", pelangganID).
		First(&pp).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &pp, nil
}
