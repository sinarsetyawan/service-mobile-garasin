package repository

import (
	"errors"

	"gorm.io/gorm"
	"mitra-bengkel/internal/config"
	"mitra-bengkel/internal/model"
)

type KuotaAntrianRepository struct {
	db *gorm.DB
}

func NewKuotaAntrianRepository() *KuotaAntrianRepository {
	return &KuotaAntrianRepository{db: config.DB}
}

// FindByPerusahaanIDAndCabangID returns the quota config for a cabang, or
// (nil, nil) when none is configured (treated as unlimited by the caller).
func (r *KuotaAntrianRepository) FindByPerusahaanIDAndCabangID(perusahaanID, cabangID uint64) (*model.KuotaAntrian, error) {
	var k model.KuotaAntrian
	err := r.db.Where("perusahaan_id = ? AND cabang_id = ?", perusahaanID, cabangID).First(&k).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &k, nil
}
