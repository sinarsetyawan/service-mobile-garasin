package repository

import (
	"errors"
	"time"

	"gorm.io/gorm"
	"mitra-bengkel/internal/config"
	"mitra-bengkel/internal/model"
)

type TransaksiRepository struct {
	db *gorm.DB
}

func NewTransaksiRepository() *TransaksiRepository {
	return &TransaksiRepository{db: config.DB}
}

// preloads applies the relations needed to render a transaksi for the customer
// app (vehicle, branch/company, service lines with mechanic, and goods lines).
func (r *TransaksiRepository) preloads(tx *gorm.DB) *gorm.DB {
	return tx.
		Preload("Kendaraan").
		Preload("Cabang.Perusahaan").
		Preload("Perusahaan").
		Preload("CreatedByUser").
		Preload("LayananList.Mekanik").
		Preload("BarangList")
}

// ListByPelangganPaged returns a page of transaksi for a pelanggan filtered by
// the given status_servis set, newest first, with related rows preloaded. It
// also returns the total count matching the filter (for hasMore computation).
// keyword filters by kode_transaksi (substring match, case-insensitive) when
// non-empty; startDate/endDate filter by tanggal_servis when non-nil.
func (r *TransaksiRepository) ListByPelangganPaged(pelangganID uint64, statuses []string, limit, offset int, keyword string, startDate, endDate *time.Time) ([]model.Transaksi, int64, error) {
	applyFilters := func(tx *gorm.DB) *gorm.DB {
		tx = tx.Where("pelanggan_id = ? AND status_servis IN ?", pelangganID, statuses)
		if keyword != "" {
			tx = tx.Where("kode_transaksi LIKE ?", "%"+keyword+"%")
		}
		if startDate != nil {
			tx = tx.Where("tanggal_servis >= ?", *startDate)
		}
		if endDate != nil {
			tx = tx.Where("tanggal_servis <= ?", *endDate)
		}
		return tx
	}

	var total int64
	if err := applyFilters(r.db.Model(&model.Transaksi{})).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var list []model.Transaksi
	err := applyFilters(r.preloads(r.db)).
		Order("tanggal_servis DESC").
		Limit(limit).
		Offset(offset).
		Find(&list).Error
	return list, total, err
}

// FindByIDAndPelanggan returns a transaksi owned by the given pelanggan, or
// (nil, nil) when not found.
func (r *TransaksiRepository) FindByIDAndPelanggan(id, pelangganID uint64) (*model.Transaksi, error) {
	var t model.Transaksi
	err := r.preloads(r.db).
		Where("id = ? AND pelanggan_id = ?", id, pelangganID).
		First(&t).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}
