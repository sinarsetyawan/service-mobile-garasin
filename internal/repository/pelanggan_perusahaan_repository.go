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

// FindAllByPelangganID returns all active memberships for a pelanggan,
// each with Perusahaan preloaded, ordered by ID ascending.
func (r *PelangganPerusahaanRepository) FindAllByPelangganID(pelangganID uint64) ([]model.PelangganPerusahaan, error) {
	var pps []model.PelangganPerusahaan
	err := r.db.Preload("Perusahaan").
		Where("pelanggan_id = ? AND status = '1'", pelangganID).
		Order("id ASC").
		Find(&pps).Error
	if err != nil {
		return nil, err
	}
	return pps, nil
}

// FindByPelangganAndPerusahaan returns the active membership linking a pelanggan
// to a specific perusahaan, with Perusahaan preloaded. Returns (nil, nil) if none.
func (r *PelangganPerusahaanRepository) FindByPelangganAndPerusahaan(pelangganID, perusahaanID uint64) (*model.PelangganPerusahaan, error) {
	var pp model.PelangganPerusahaan
	err := r.db.Preload("Perusahaan").
		Where("pelanggan_id = ? AND perusahaan_id = ? AND status = '1'", pelangganID, perusahaanID).
		First(&pp).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &pp, nil
}
