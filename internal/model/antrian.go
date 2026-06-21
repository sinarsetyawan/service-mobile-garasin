package model

import "time"

// Antrian status values (mirrors the Spring service AntrianStatus constants).
const (
	AntrianStatusWaiting    = "WAITING"
	AntrianStatusCalling    = "CALLING"
	AntrianStatusOnProgress = "ON_PROGRESS"
	AntrianStatusSkipped    = "SKIPPED"
	AntrianStatusDone       = "DONE"
	AntrianStatusCancel     = "CANCEL"
)

// Antrian maps the shared `antrian` table (owned/auto-migrated by the Spring
// service-mitra-bengkel). Column names mirror that schema exactly.
type Antrian struct {
	ID               uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	PelangganID      uint64     `gorm:"column:pelanggan_id;not null" json:"pelanggan_id"`
	NomorAntrian     string     `gorm:"column:nomor_antrian;not null" json:"nomor_antrian"`
	StatusAntrian    string     `gorm:"column:status_antrian" json:"status_antrian"`
	TanggalAntrian   time.Time  `gorm:"column:tanggal_antrian" json:"tanggal_antrian"`
	PerusahaanID     *uint64    `gorm:"column:perusahaan_id" json:"perusahaan_id,omitempty"`
	CabangID         *uint64    `gorm:"column:cabang_id" json:"cabang_id,omitempty"`
	BookingServiceID *uint64    `gorm:"column:booking_service_id" json:"booking_service_id,omitempty"`
	LoketID          *uint64    `gorm:"column:loket_id" json:"loket_id,omitempty"`
	CheckinAt        *time.Time `gorm:"column:checkin_at" json:"checkin_at,omitempty"`
	CreatedBy        *uint64    `gorm:"column:created_by" json:"created_by,omitempty"`
	UpdatedBy        *uint64    `gorm:"column:updated_by" json:"updated_by,omitempty"`
	CreatedAt        time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt        time.Time  `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`

	Cabang *Cabang `gorm:"foreignKey:CabangID" json:"cabang,omitempty"`
	Loket  *Loket  `gorm:"foreignKey:LoketID" json:"loket,omitempty"`
}

func (Antrian) TableName() string {
	return "antrian"
}
