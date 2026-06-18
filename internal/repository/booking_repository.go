package repository

import (
	"errors"
	"time"

	"gorm.io/gorm"
	"mitra-bengkel/internal/config"
	"mitra-bengkel/internal/model"
)

type BookingRepository struct {
	db *gorm.DB
}

func NewBookingRepository() *BookingRepository {
	return &BookingRepository{db: config.DB}
}

func (r *BookingRepository) Create(b *model.BookingService) error {
	return r.db.Create(b).Error
}

func (r *BookingRepository) Save(b *model.BookingService) error {
	return r.db.Save(b).Error
}

// FindByIDAndPelanggan returns a booking owned by the given pelanggan, or
// (nil, nil) when not found.
func (r *BookingRepository) FindByIDAndPelanggan(id, pelangganID uint64) (*model.BookingService, error) {
	var b model.BookingService
	err := r.db.Where("id = ? AND pelanggan_id = ?", id, pelangganID).First(&b).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &b, nil
}

// ListByPelanggan returns all bookings for a pelanggan, newest first, with the
// related cabang preloaded.
func (r *BookingRepository) ListByPelanggan(pelangganID uint64) ([]model.BookingService, error) {
	var list []model.BookingService
	err := r.db.Preload("Cabang.Perusahaan").
		Where("pelanggan_id = ?", pelangganID).
		Order("tanggal_booking DESC").
		Find(&list).Error
	return list, err
}

// ExistsActiveByPelangganAndCabang reports whether the pelanggan still has an
// active (non DONE/CANCEL/NO_SHOW) booking at the given cabang — the
// double-booking guard.
func (r *BookingRepository) ExistsActiveByPelangganAndCabang(pelangganID, cabangID uint64) (bool, error) {
	var count int64
	err := r.db.Model(&model.BookingService{}).
		Where("pelanggan_id = ? AND cabang_id = ? AND status_booking NOT IN ?",
			pelangganID, cabangID,
			[]string{model.BookingStatusCancel, model.BookingStatusNoShow, model.BookingStatusDone}).
		Count(&count).Error
	return count > 0, err
}

// CountActiveOnlineByCabangAndDate counts active online bookings on a cabang
// within [start, end] for quota enforcement (CANCEL/NO_SHOW excluded).
func (r *BookingRepository) CountActiveOnlineByCabangAndDate(cabangID uint64, start, end time.Time) (int64, error) {
	var count int64
	err := r.db.Model(&model.BookingService{}).
		Where("cabang_id = ? AND jenis_booking = ? AND status_booking NOT IN ? AND tanggal_booking BETWEEN ? AND ?",
			cabangID, model.ChannelOnline,
			[]string{model.BookingStatusCancel, model.BookingStatusNoShow},
			start, end).
		Count(&count).Error
	return count, err
}
