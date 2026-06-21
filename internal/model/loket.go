package model

// Loket maps the shared `loket` table (owned/auto-migrated by the Spring
// service-mitra-bengkel). Counter number assigned to an antrian saat CALLING.
type Loket struct {
	ID         uint64 `gorm:"primaryKey;autoIncrement" json:"id"`
	NomorLoket int    `gorm:"column:nomor_loket" json:"nomor_loket"`
	CabangID   uint64 `gorm:"column:cabang_id" json:"cabang_id"`
	Status     string `gorm:"column:status" json:"status"`
}

func (Loket) TableName() string {
	return "loket"
}
