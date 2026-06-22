package repository

import (
	"gorm.io/gorm"
	"mitra-bengkel/internal/config"
	"mitra-bengkel/internal/model"
)

type OperasionalKhususRepository struct {
	db *gorm.DB
}

func NewOperasionalKhususRepository() *OperasionalKhususRepository {
	return &OperasionalKhususRepository{db: config.DB}
}

// ListByCabangID returns a cabang's special closed dates ordered by date.
func (r *OperasionalKhususRepository) ListByCabangID(cabangID uint64) ([]model.OperasionalKhusus, error) {
	var list []model.OperasionalKhusus
	err := r.db.
		Where("cabang_id = ?", cabangID).
		Order("tanggal").
		Find(&list).Error
	return list, err
}
