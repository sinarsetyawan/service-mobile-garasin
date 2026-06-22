package repository

import (
	"time"

	"gorm.io/gorm"
	"mitra-bengkel/internal/config"
	"mitra-bengkel/internal/model"
)

type PromoRepository struct {
	db *gorm.DB
}

func NewPromoRepository() *PromoRepository {
	return &PromoRepository{db: config.DB}
}

// ListActiveByPerusahaan returns a paginated page of currently-active promos for
// a tenant. "Active" = status '1', within the date period and with quota left.
// When cabangID is provided, only promos for that cabang or those that apply to
// all cabang (cabang_id IS NULL) are returned. search matches nama or kode.
func (r *PromoRepository) ListActiveByPerusahaan(perusahaanID uint64, cabangID *uint64, search string, limit, offset int) ([]model.Promo, int64, error) {
	now := time.Now()

	query := r.db.Model(&model.Promo{}).
		Where("perusahaan_id = ?", perusahaanID).
		Where("status = ?", "1").
		Where("tanggal_mulai <= ? AND tanggal_selesai >= ?", now, now).
		Where("kuota IS NULL OR kuota_terpakai < kuota")

	if cabangID != nil {
		query = query.Where("cabang_id = ? OR cabang_id IS NULL", *cabangID)
	}
	if search != "" {
		like := "%" + search + "%"
		query = query.Where("nama ILIKE ? OR kode ILIKE ?", like, like)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var list []model.Promo
	err := query.
		Preload("Cabang").
		Preload("Targets").
		Preload("Rules").
		Preload("Benefits").
		Order("tanggal_mulai DESC").
		Limit(limit).
		Offset(offset).
		Find(&list).Error
	if err != nil {
		return nil, 0, err
	}

	return list, total, nil
}
