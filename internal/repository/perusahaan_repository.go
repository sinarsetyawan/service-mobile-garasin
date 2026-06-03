package repository

import (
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
