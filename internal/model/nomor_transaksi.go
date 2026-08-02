package model

type NomorTransaksi struct {
	ID            uint64 `gorm:"primaryKey;autoIncrement" json:"id"`
	PerusahaanID  uint64 `gorm:"column:perusahaan_id;not null" json:"perusahaan_id"`
	CabangID      uint64 `gorm:"column:cabang_id;not null" json:"cabang_id"`
	TipeTransaksi string `gorm:"column:tipe_transaksi;not null" json:"tipe_transaksi"`
	Periode       string `gorm:"column:periode;not null" json:"periode"`
	NomorTerakhir int    `gorm:"column:nomor_terakhir;not null" json:"nomor_terakhir"`
}

func (NomorTransaksi) TableName() string {
	return "nomor_transaksi"
}
