package model

import "time"

type Cabang struct {
	ID           uint64      `gorm:"primaryKey;autoIncrement" json:"id"`
	KodeCabang   string      `gorm:"column:kode_cabang;not null" json:"kode_cabang"`
	NamaCabang   string      `gorm:"column:nama_cabang;not null" json:"nama_cabang"`
	Alamat       string      `gorm:"column:alamat" json:"alamat"`
	Telepon      string      `gorm:"column:telepon" json:"telepon"`
	PerusahaanID uint64      `gorm:"column:perusahaan_id;not null" json:"perusahaan_id"`
	Perusahaan   *Perusahaan `gorm:"foreignKey:PerusahaanID" json:"perusahaan,omitempty"`
	NomorUrut    int         `gorm:"column:nomor_urut" json:"nomor_urut"`
	Status       string      `gorm:"column:status;default:1" json:"status"`
	CreatedAt    time.Time   `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (Cabang) TableName() string {
	return "cabang"
}
