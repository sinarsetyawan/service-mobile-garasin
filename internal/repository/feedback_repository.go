package repository

import (
	"gorm.io/gorm"
	"mitra-bengkel/internal/config"
	"mitra-bengkel/internal/model"
)

type FeedbackRepository struct {
	db *gorm.DB
}

func NewFeedbackRepository() *FeedbackRepository {
	return &FeedbackRepository{db: config.DB}
}

// CreateAll menyimpan seluruh baris feedback (satu per aspek) dalam satu transaksi DB.
func (r *FeedbackRepository) CreateAll(rows []model.Feedback) error {
	if len(rows) == 0 {
		return nil
	}
	return r.db.Create(&rows).Error
}

// ExistsByTransaksi mengembalikan true bila transaksi sudah pernah difeedback.
func (r *FeedbackRepository) ExistsByTransaksi(transaksiID uint64) (bool, error) {
	var count int64
	err := r.db.Model(&model.Feedback{}).
		Where("transaksi_id = ?", transaksiID).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// ListByTransaksi mengembalikan seluruh baris feedback untuk sebuah transaksi.
func (r *FeedbackRepository) ListByTransaksi(transaksiID uint64) ([]model.Feedback, error) {
	var list []model.Feedback
	err := r.db.Where("transaksi_id = ?", transaksiID).
		Order("kategori ASC").
		Find(&list).Error
	return list, err
}
