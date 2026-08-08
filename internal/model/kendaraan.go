package model

import "time"

// Kendaraan maps the shared `kendaraan` table (customer vehicles).
type Kendaraan struct {
	ID                uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	PelangganID       uint64    `gorm:"column:pelanggan_id" json:"pelanggan_id"`
	NomorPolisi       string    `gorm:"column:nomor_polisi" json:"nomor_polisi"`
	Merk              string    `gorm:"column:merk" json:"merk"`
	Tipe              string    `gorm:"column:tipe" json:"tipe"`
	Tahun             int       `gorm:"column:tahun" json:"tahun"`
	KilometerTerakhir int       `gorm:"column:kilometer_terakhir;default:0" json:"kilometer_terakhir"`
	CounterServis      int       `gorm:"column:counter_servis;default:0" json:"counter_servis"`
	PerusahaanID      uint64    `gorm:"column:perusahaan_id" json:"perusahaan_id"`
	Status            string    `gorm:"column:status" json:"status"`
	CreatedAt         time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (Kendaraan) TableName() string {
	return "kendaraan"
}
