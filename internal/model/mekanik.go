package model

// Mekanik maps the shared `mekanik` table. Only the fields the customer app
// needs (mechanic name) are mapped.
type Mekanik struct {
	ID          uint64 `gorm:"primaryKey;autoIncrement" json:"id"`
	KodeMekanik string `gorm:"column:kode_mekanik" json:"kode_mekanik"`
	Nama        string `gorm:"column:nama" json:"nama"`
}

func (Mekanik) TableName() string {
	return "mekanik"
}
