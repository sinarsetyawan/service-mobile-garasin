package repository

import (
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
