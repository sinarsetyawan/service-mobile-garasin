package model

import "time"

// Penjualan payment status values (mirrors the Spring penjualan constants).
const (
	StatusPenjualanDraft      = "draft"
	StatusPenjualanLunas      = "lunas"
	StatusPenjualanBelumLunas = "belum_lunas"
	StatusPenjualanBatal      = "batal"
)

// Penjualan maps the shared `penjualan` table. Only the columns the customer
// app's purchase history needs are mapped.
type Penjualan struct {
	ID                uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	NoFaktur          string     `gorm:"column:no_faktur" json:"no_faktur"`
	TanggalBayar      *time.Time `gorm:"column:tanggal_bayar" json:"tanggal_bayar,omitempty"`
	PelangganID       uint64     `gorm:"column:pelanggan_id" json:"pelanggan_id"`
	SubtotalPenjualan float64    `gorm:"column:subtotal_penjualan" json:"subtotal_penjualan"`
	TotalPenjualan    float64    `gorm:"column:total_penjualan" json:"total_penjualan"`
	Pembulatan        float64    `gorm:"column:pembulatan" json:"pembulatan"`
	FinalTotal        float64    `gorm:"column:final_total" json:"final_total"`
	FeePlatform       float64    `gorm:"column:fee_platform" json:"fee_platform"`
	PajakPersen       float64    `gorm:"column:pajak_persen" json:"pajak_persen"`
	NilaiPajak        float64    `gorm:"column:nilai_pajak" json:"nilai_pajak"`
	DiskonPersen      float64    `gorm:"column:diskon_persen" json:"diskon_persen"`
	Diskon            float64    `gorm:"column:diskon" json:"diskon"`
	PromoNama         string     `gorm:"column:promo_nama" json:"promo_nama"`
	NominalPromo      float64    `gorm:"column:nominal_promo" json:"nominal_promo"`
	MetodeBayar       string     `gorm:"column:metode_bayar" json:"metode_bayar"`
	NominalDiterima   float64    `gorm:"column:nominal_diterima" json:"nominal_diterima"`
	Kembalian         float64    `gorm:"column:kembalian" json:"kembalian"`
	StatusPembayaran  string     `gorm:"column:status_pembayaran" json:"status_pembayaran"`
	Keterangan        string     `gorm:"column:keterangan" json:"keterangan"`
	PerusahaanID      *uint64    `gorm:"column:perusahaan_id" json:"perusahaan_id,omitempty"`
	CabangID          *uint64    `gorm:"column:cabang_id" json:"cabang_id,omitempty"`
	CreatedAt         time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`

	Pelanggan  *Pelanggan        `gorm:"foreignKey:PelangganID" json:"pelanggan,omitempty"`
	Perusahaan *Perusahaan       `gorm:"foreignKey:PerusahaanID" json:"perusahaan,omitempty"`
	Cabang     *Cabang           `gorm:"foreignKey:CabangID" json:"cabang,omitempty"`
	DetailList []PenjualanDetail `gorm:"foreignKey:PenjualanID" json:"penjualan_details,omitempty"`
}

func (Penjualan) TableName() string {
	return "penjualan"
}

// PenjualanDetail maps the shared `penjualan_detail` table (goods line items).
// `kode_barang` is not stored on the detail row; it is read from the joined
// `barang` record.
type PenjualanDetail struct {
	ID                  uint64  `gorm:"primaryKey;autoIncrement" json:"id"`
	PenjualanID         uint64  `gorm:"column:penjualan_id" json:"penjualan_id"`
	BarangID            uint64  `gorm:"column:barang_id" json:"barang_id"`
	Jumlah              int     `gorm:"column:jumlah" json:"jumlah"`
	TotalHarga          float64 `gorm:"column:total_harga" json:"total_harga"`
	NamaBarangSnapshot  string  `gorm:"column:nama_barang_snapshot" json:"nama_barang_snapshot"`
	HargaBarangSnapshot float64 `gorm:"column:harga_barang_snapshot" json:"harga_barang_snapshot"`

	Barang *Barang `gorm:"foreignKey:BarangID" json:"barang,omitempty"`
}

func (PenjualanDetail) TableName() string {
	return "penjualan_detail"
}

// Barang maps the minimal subset of the shared `barang` table needed to surface
// the goods code on a penjualan detail line.
type Barang struct {
	ID            uint64 `gorm:"primaryKey;autoIncrement" json:"id"`
	KodeBarang    string `gorm:"column:kode_barang" json:"kode_barang"`
	NamaBarang    string `gorm:"column:nama_barang" json:"nama_barang"`
	IsReminder    bool   `gorm:"column:is_reminder" json:"is_reminder"`
	IntervalKm    *int   `gorm:"column:interval_km" json:"interval_km,omitempty"`
	IntervalBulan *int   `gorm:"column:interval_bulan" json:"interval_bulan,omitempty"`
}

func (Barang) TableName() string {
	return "barang"
}
