package model

import "time"

// Booking status values (mirrors the Spring service constants).
const (
	BookingStatusBooked  = "BOOKED"
	BookingStatusCheckin = "CHECKIN"
	BookingStatusCancel  = "CANCEL"
	BookingStatusNoShow  = "NO_SHOW"
	BookingStatusDone    = "DONE"
)

// Booking channel values. Customer (garasin_app) bookings are always ONLINE.
const (
	ChannelOnline    = "ONLINE"
	ChannelWalkIn    = "WALK_IN"
	ChannelFrontdesk = "FRONTDESK"
)

// BookingService maps the shared `booking_service` table.
type BookingService struct {
	ID             uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	AntrianID      *uint64    `gorm:"column:antrian_id" json:"antrian_id,omitempty"`
	PelangganID    uint64     `gorm:"column:pelanggan_id" json:"pelanggan_id"`
	TanggalBooking time.Time  `gorm:"column:tanggal_booking" json:"tanggal_booking"`
	StatusBooking  string     `gorm:"column:status_booking" json:"status_booking"`
	// waktu_mulai/waktu_selesai are SQL `time(6)` (time-of-day) columns — Spring
	// maps them as LocalTime. The pq/pgx driver returns them as strings (e.g.
	// "14:30:00"), so they must be scanned into *string, not *time.Time.
	WaktuMulai     *string    `gorm:"column:waktu_mulai" json:"waktu_mulai,omitempty"`
	WaktuSelesai   *string    `gorm:"column:waktu_selesai" json:"waktu_selesai,omitempty"`
	PerusahaanID   uint64     `gorm:"column:perusahaan_id" json:"perusahaan_id"`
	CabangID       uint64     `gorm:"column:cabang_id" json:"cabang_id"`
	ChannelBooking string     `gorm:"column:jenis_booking" json:"jenis_booking"`
	Keluhan        *string    `gorm:"column:keluhan" json:"keluhan,omitempty"`
	KodeBooking    *string    `gorm:"column:kode_booking" json:"kode_booking,omitempty"`
	CreatedBy      *uint64    `gorm:"column:created_by" json:"created_by,omitempty"`
	UpdatedBy      *uint64    `gorm:"column:updated_by" json:"updated_by,omitempty"`
	CreatedAt      time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`

	Cabang *Cabang `gorm:"foreignKey:CabangID" json:"cabang,omitempty"`
}

func (BookingService) TableName() string {
	return "booking_service"
}
