package model

import "time"

// KuotaAntrian maps the shared `kuota_antrian` table — daily booking quota per
// cabang. Customer bookings are validated against KuotaOnline.
type KuotaAntrian struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	PerusahaanID uint64    `gorm:"column:perusahaan_id" json:"perusahaan_id"`
	CabangID     uint64    `gorm:"column:cabang_id" json:"cabang_id"`
	KuotaOnline  int       `gorm:"column:kuota_online" json:"kuota_online"`
	KuotaWalkin  int       `gorm:"column:kuota_walkin" json:"kuota_walkin"`
	ForceWalkin  bool      `gorm:"column:force_walkin" json:"force_walkin"`
	CreatedBy    *uint64   `gorm:"column:created_by" json:"created_by,omitempty"`
	UpdatedBy    *uint64   `gorm:"column:updated_by" json:"updated_by,omitempty"`
	CreatedAt    time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (KuotaAntrian) TableName() string {
	return "kuota_antrian"
}
