package repository

import (
	"time"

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
// filter (for pagination). keyword filters by no_faktur (substring match)
// when non-empty; startDate/endDate filter by COALESCE(tanggal_bayar,
// created_at) when non-nil, matching the date shown in the customer app.
func (r *PenjualanRepository) ListByPelangganPaged(pelangganID uint64, statuses []string, limit, offset int, keyword string, startDate, endDate *time.Time) ([]model.Penjualan, int64, error) {
	applyFilters := func(tx *gorm.DB) *gorm.DB {
		tx = tx.Where("pelanggan_id = ?", pelangganID)
		if len(statuses) > 0 {
			tx = tx.Where("status_pembayaran IN ?", statuses)
		}
		if keyword != "" {
			tx = tx.Where("no_faktur LIKE ?", "%"+keyword+"%")
		}
		if startDate != nil {
			tx = tx.Where("COALESCE(tanggal_bayar, created_at) >= ?", *startDate)
		}
		if endDate != nil {
			tx = tx.Where("COALESCE(tanggal_bayar, created_at) <= ?", *endDate)
		}
		return tx
	}

	var total int64
	if err := applyFilters(r.db.Model(&model.Penjualan{})).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var list []model.Penjualan
	err := applyFilters(r.preloads(r.db)).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&list).Error
	return list, total, err
}
