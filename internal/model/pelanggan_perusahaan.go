package model

import "time"

type PelangganPerusahaan struct {
	ID           uint64      `gorm:"primaryKey;autoIncrement"`
	PelangganID  uint64      `gorm:"column:pelanggan_id;not null"`
	PerusahaanID uint64      `gorm:"column:perusahaan_id;not null"`
	Status       string      `gorm:"column:status;default:1"`
	JoinedAt     time.Time   `gorm:"column:joined_at;autoCreateTime"`
	LeftAt       *time.Time  `gorm:"column:left_at"`
	CreatedAt    time.Time   `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt    time.Time   `gorm:"column:updated_at;autoUpdateTime"`
	Perusahaan   *Perusahaan `gorm:"foreignKey:PerusahaanID"`
}

func (PelangganPerusahaan) TableName() string {
	return "pelanggan_perusahaan"
}
