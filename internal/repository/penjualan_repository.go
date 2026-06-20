package repository

import (
	"gorm.io/gorm"
	"mitra-bengkel/internal/config"
	"mitra-bengkel/internal/model"
)

type PenjualanRepository struct {
	db *gorm.DB
}

func NewPenjualanRepository() *PenjualanRepository {
	return &PenjualanRepository{db: config.DB}
}

// preloads applies the relations needed to render a penjualan for the customer
// app (customer, branch/company, and goods lines with their barang code).
func (r *PenjualanRepository) preloads(tx *gorm.DB) *gorm.DB {
	return tx.
		Preload("Pelanggan").
		Preload("Cabang.Perusahaan").
		Preload("Perusahaan").
		Preload("DetailList.Barang")
}

// ListByPelangganPaged returns a page of penjualan for a pelanggan, newest
// first, with related rows preloaded. When statuses is non-empty the result is
// filtered by status_pembayaran. It also returns the total count matching the
// filter (for pagination).
func (r *PenjualanRepository) ListByPelangganPaged(pelangganID uint64, statuses []string, limit, offset int) ([]model.Penjualan, int64, error) {
	where := r.db.Model(&model.Penjualan{}).Where("pelanggan_id = ?", pelangganID)
	if len(statuses) > 0 {
		where = where.Where("status_pembayaran IN ?", statuses)
	}

	var total int64
	if err := where.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	query := r.preloads(r.db).Where("pelanggan_id = ?", pelangganID)
	if len(statuses) > 0 {
		query = query.Where("status_pembayaran IN ?", statuses)
	}

	var list []model.Penjualan
	err := query.
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&list).Error
	return list, total, err
}
