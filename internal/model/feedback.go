package model

import "time"

// Feedback kategori (aspek layanan). Mirror konstanta Spring FeedbackKategori.
const (
	FeedbackKategoriPelayananKasir   = "PELAYANAN_KASIR"
	FeedbackKategoriKecepatanServis  = "KECEPATAN_SERVIS"
	FeedbackKategoriKeramahanMekanik = "KERAMAHAN_MEKANIK"
	FeedbackKategoriKebersihan       = "KEBERSIHAN_BENGKEL"
)

// FeedbackKategoriAll adalah urutan kanonik keempat aspek yang wajib dinilai.
var FeedbackKategoriAll = []string{
	FeedbackKategoriPelayananKasir,
	FeedbackKategoriKecepatanServis,
	FeedbackKategoriKeramahanMekanik,
	FeedbackKategoriKebersihan,
}

// Feedback status tindak lanjut oleh admin.
const (
	FeedbackStatusOpen     = "OPEN"
	FeedbackStatusResolved = "RESOLVED"
	FeedbackStatusClosed   = "CLOSED"
)

// Feedback maps the shared `feedback` table. Satu submit menghasilkan satu baris
// per kategori, berbagi transaksi_id & komentar.
type Feedback struct {
	ID           uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	TransaksiID  uint64     `gorm:"column:transaksi_id" json:"transaksi_id"`
	PelangganID  uint64     `gorm:"column:pelanggan_id" json:"pelanggan_id"`
	CabangID     uint64     `gorm:"column:cabang_id" json:"cabang_id"`
	PerusahaanID uint64     `gorm:"column:perusahaan_id" json:"perusahaan_id"`
	Rating       int        `gorm:"column:rating" json:"rating"`
	Kategori     string     `gorm:"column:kategori" json:"kategori"`
	Komentar     *string    `gorm:"column:komentar" json:"komentar,omitempty"`
	Balasan      *string    `gorm:"column:balasan" json:"balasan,omitempty"`
	Status       string     `gorm:"column:status;default:OPEN" json:"status"`
	CreatedAt    time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt    *time.Time `gorm:"column:updated_at" json:"updated_at,omitempty"`
}

func (Feedback) TableName() string {
	return "feedback"
}
