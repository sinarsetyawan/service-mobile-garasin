package model

import "time"

// Operasional is a cabang's weekly daily operating schedule. Hari follows ISO
// DayOfWeek (1=Senin .. 7=Minggu). JamBuka/JamTutup are SQL TIME columns mapped
// as *string ("HH:mm:ss") and are absent when the day is a day off (IsLibur).
type Operasional struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	CabangID  uint64    `gorm:"column:cabang_id;not null" json:"cabang_id"`
	Hari      int       `gorm:"column:hari;not null" json:"hari"`
	NamaHari  string    `gorm:"column:nama_hari" json:"nama_hari"`
	IsLibur   bool      `gorm:"column:is_libur;default:false" json:"is_libur"`
	JamBuka   *string   `gorm:"column:jam_buka" json:"jam_buka,omitempty"`
	JamTutup  *string   `gorm:"column:jam_tutup" json:"jam_tutup,omitempty"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (Operasional) TableName() string {
	return "operasional"
}
