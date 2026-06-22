package repository

import (
	"gorm.io/gorm"
	"mitra-bengkel/internal/config"
	"mitra-bengkel/internal/model"
)

type OperasionalRepository struct {
	db *gorm.DB
}

func NewOperasionalRepository() *OperasionalRepository {
	return &OperasionalRepository{db: config.DB}
}

// ListByCabangID returns a cabang's weekly schedule ordered by day (Senin..Minggu).
func (r *OperasionalRepository) ListByCabangID(cabangID uint64) ([]model.Operasional, error) {
	var list []model.Operasional
	err := r.db.
		Where("cabang_id = ?", cabangID).
		Order("hari").
		Find(&list).Error
	return list, err
}
