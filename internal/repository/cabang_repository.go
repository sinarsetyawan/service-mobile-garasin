package repository

import (
	"errors"

	"gorm.io/gorm"
	"mitra-bengkel/internal/config"
	"mitra-bengkel/internal/model"
)

type CabangRepository struct {
	db *gorm.DB
}

func NewCabangRepository() *CabangRepository {
	return &CabangRepository{db: config.DB}
}

func (r *CabangRepository) Save(c *model.Cabang) error {
	return r.db.Save(c).Error
}

// ListByPerusahaanID returns active cabang for a perusahaan, ordered by nomor_urut.
func (r *CabangRepository) ListByPerusahaanID(perusahaanID uint64) ([]model.Cabang, error) {
	var list []model.Cabang
	err := r.db.
		Where("perusahaan_id = ? AND status = ?", perusahaanID, "1").
		Order("nomor_urut").
		Find(&list).Error
	return list, err
}

// ListAllActiveWithCoordinates returns active cabang across all tenants that
// have a known location, with their Perusahaan preloaded.
func (r *CabangRepository) ListAllActiveWithCoordinates() ([]model.Cabang, error) {
	var list []model.Cabang
	err := r.db.
		Preload("Perusahaan").
		Where("status = ? AND latitude IS NOT NULL AND longitude IS NOT NULL", "1").
		Find(&list).Error
	return list, err
}

// FindByIDAndPerusahaanID returns a cabang scoped to a perusahaan, or (nil, nil)
// when not found.
func (r *CabangRepository) FindByIDAndPerusahaanID(id, perusahaanID uint64) (*model.Cabang, error) {
	var c model.Cabang
	err := r.db.Where("id = ? AND perusahaan_id = ?", id, perusahaanID).First(&c).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}
