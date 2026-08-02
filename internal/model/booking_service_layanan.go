package model

import "time"

type BookingServiceLayanan struct {
	ID                   uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	BookingServiceID     uint64    `gorm:"column:booking_service_id;not null" json:"booking_service_id"`
	LayananID            uint64    `gorm:"column:layanan_id;not null" json:"layanan_id"`
	KodeLayananSnapshot  *string   `gorm:"column:kode_layanan_snapshot" json:"kode_layanan_snapshot,omitempty"`
	NamaLayananSnapshot  string    `gorm:"column:nama_layanan_snapshot;not null" json:"nama_layanan_snapshot"`
	HargaLayananSnapshot float64   `gorm:"column:harga_layanan_snapshot;not null" json:"harga_layanan_snapshot"`
	DurasiSnapshot       *int      `gorm:"column:durasi_snapshot" json:"durasi_snapshot,omitempty"`
	PerusahaanID         uint64    `gorm:"column:perusahaan_id;not null" json:"perusahaan_id"`
	CabangID             uint64    `gorm:"column:cabang_id;not null" json:"cabang_id"`
	CreatedAt            time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (BookingServiceLayanan) TableName() string {
	return "booking_service_layanan"
}

type PublishedLayananRow struct {
	LayananID    uint64  `gorm:"column:layanan_id"`
	KodeLayanan  string  `gorm:"column:kode_layanan"`
	NamaLayanan  string  `gorm:"column:nama_layanan"`
	HargaLayanan float64 `gorm:"column:harga_layanan"`
	Durasi       *int    `gorm:"column:durasi"`
}
