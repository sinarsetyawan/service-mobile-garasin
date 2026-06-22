package model

import "time"

// OperasionalKhusus is a cabang's special closed date (e.g. a public holiday).
type OperasionalKhusus struct {
	ID         uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	CabangID   uint64    `gorm:"column:cabang_id;not null" json:"cabang_id"`
	Tanggal    time.Time `gorm:"column:tanggal;not null" json:"tanggal"`
	Keterangan string    `gorm:"column:keterangan" json:"keterangan"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (OperasionalKhusus) TableName() string {
	return "operasional_khusus"
}
