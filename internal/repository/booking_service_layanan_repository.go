package repository

import (
	"mitra-bengkel/internal/config"
	"mitra-bengkel/internal/model"

	"gorm.io/gorm"
)

type BookingServiceLayananRepository struct {
	db *gorm.DB
}

func NewBookingServiceLayananRepository() *BookingServiceLayananRepository {
	return &BookingServiceLayananRepository{db: config.DB}
}

func (r *BookingServiceLayananRepository) BulkCreate(items []model.BookingServiceLayanan) error {
	if len(items) == 0 {
		return nil
	}
	return r.db.Create(&items).Error
}

func (r *BookingServiceLayananRepository) ListByBookingID(bookingID uint64) ([]model.BookingServiceLayanan, error) {
	var items []model.BookingServiceLayanan
	err := r.db.Where("booking_service_id = ?", bookingID).Order("id ASC").Find(&items).Error
	return items, err
}

func (r *BookingServiceLayananRepository) ListByBookingIDs(bookingIDs []uint64) ([]model.BookingServiceLayanan, error) {
	if len(bookingIDs) == 0 {
		return nil, nil
	}
	var items []model.BookingServiceLayanan
	err := r.db.Where("booking_service_id IN ?", bookingIDs).Order("booking_service_id ASC, id ASC").Find(&items).Error
	return items, err
}

// SumDurasiByBookingID returns the total durasi_snapshot (minutes) for a booking.
func (r *BookingServiceLayananRepository) SumDurasiByBookingID(bookingID uint64) (int, error) {
	var total int64
	err := r.db.Model(&model.BookingServiceLayanan{}).
		Where("booking_service_id = ?", bookingID).
		Select("COALESCE(SUM(durasi_snapshot), 0)").
		Scan(&total).Error
	return int(total), err
}
