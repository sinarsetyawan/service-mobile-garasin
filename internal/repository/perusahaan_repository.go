package repository

import (
	"errors"

	"gorm.io/gorm"
	"mitra-bengkel/internal/config"
	"mitra-bengkel/internal/model"
)

type PerusahaanRepository struct {
	db *gorm.DB
}

func NewPerusahaanRepository() *PerusahaanRepository {
	return &PerusahaanRepository{db: config.DB}
}

func (r *PerusahaanRepository) Save(p *model.Perusahaan) error {
	return r.db.Save(p).Error
}

func (r *PerusahaanRepository) FindByKodeLangganan(kode string) (*model.Perusahaan, error) {
	var perusahaan model.Perusahaan
	err := r.db.Where("kode_langganan = ?", kode).First(&perusahaan).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &perusahaan, nil
}
