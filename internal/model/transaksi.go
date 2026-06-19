package model

import "time"

// Transaksi service status values (mirrors the Spring service constants).
const (
	StatusServisDraft   = "draft"
	StatusServisProses  = "proses"
	StatusServisSelesai = "selesai"
	StatusServisBatal   = "batal"
)

// Transaksi payment status values.
const (
	StatusBayarBelumLunas = "belum_lunas"
	StatusBayarLunas      = "lunas"
)

// Transaksi maps the shared `transaksi` table. Only the columns the customer
// app's service history needs are mapped.
type Transaksi struct {
	ID               uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	KodeTransaksi    string     `gorm:"column:kode_transaksi" json:"kode_transaksi"`
	PelangganID      uint64     `gorm:"column:pelanggan_id" json:"pelanggan_id"`
	KendaraanID      uint64     `gorm:"column:kendaraan_id" json:"kendaraan_id"`
	TanggalServis    time.Time  `gorm:"column:tanggal_servis" json:"tanggal_servis"`
	KmServis         *int       `gorm:"column:km_servis" json:"km_servis,omitempty"`
	Keluhan          string     `gorm:"column:keluhan" json:"keluhan"`
	SubtotalLayanan  float64    `gorm:"column:subtotal_layanan" json:"subtotal_layanan"`
	SubtotalBarang   float64    `gorm:"column:subtotal_barang" json:"subtotal_barang"`
	Diskon           float64    `gorm:"column:diskon" json:"diskon"`
	NilaiPajak       float64    `gorm:"column:nilai_pajak" json:"nilai_pajak"`
	TotalBiaya       float64    `gorm:"column:total_biaya" json:"total_biaya"`
	FinalTotalBiaya  float64    `gorm:"column:final_total_biaya" json:"final_total_biaya"`
	MetodeBayar      string     `gorm:"column:metode_bayar" json:"metode_bayar"`
	StatusServis     string     `gorm:"column:status_servis" json:"status_servis"`
	StatusPembayaran string     `gorm:"column:status_pembayaran" json:"status_pembayaran"`
	TanggalBayar     *time.Time `gorm:"column:tanggal_bayar" json:"tanggal_bayar,omitempty"`
	PerusahaanID     uint64     `gorm:"column:perusahaan_id" json:"perusahaan_id"`
	CabangID         *uint64    `gorm:"column:cabang_id" json:"cabang_id,omitempty"`
	CreatedAt        time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`

	Kendaraan   *Kendaraan         `gorm:"foreignKey:KendaraanID" json:"kendaraan,omitempty"`
	Cabang      *Cabang            `gorm:"foreignKey:CabangID" json:"cabang,omitempty"`
	Perusahaan  *Perusahaan        `gorm:"foreignKey:PerusahaanID" json:"perusahaan,omitempty"`
	LayananList []TransaksiLayanan `gorm:"foreignKey:TransaksiID" json:"layanan_list,omitempty"`
	BarangList  []TransaksiBarang  `gorm:"foreignKey:TransaksiID" json:"barang_list,omitempty"`
}

func (Transaksi) TableName() string {
	return "transaksi"
}

// TransaksiLayanan maps the shared `transaksi_layanan` table (service line items).
type TransaksiLayanan struct {
	ID                    uint64  `gorm:"primaryKey;autoIncrement" json:"id"`
	TransaksiID           uint64  `gorm:"column:transaksi_id" json:"transaksi_id"`
	MekanikID             *uint64 `gorm:"column:mekanik_id" json:"mekanik_id,omitempty"`
	NamaLayananSnapshot   string  `gorm:"column:nama_layanan_snapshot" json:"nama_layanan_snapshot"`
	HargaLayananSnapshot  float64 `gorm:"column:harga_layanan_snapshot" json:"harga_layanan_snapshot"`
	DurasiLayananSnapshot int     `gorm:"column:durasi_layanan_snapshot" json:"durasi_layanan_snapshot"`
	Keterangan            string  `gorm:"column:keterangan" json:"keterangan"`

	Mekanik *Mekanik `gorm:"foreignKey:MekanikID" json:"mekanik,omitempty"`
}

func (TransaksiLayanan) TableName() string {
	return "transaksi_layanan"
}

// TransaksiBarang maps the shared `transaksi_barang` table (goods/parts line items).
type TransaksiBarang struct {
	ID                  uint64  `gorm:"primaryKey;autoIncrement" json:"id"`
	TransaksiID         uint64  `gorm:"column:transaksi_id" json:"transaksi_id"`
	BarangID            uint64  `gorm:"column:barang_id" json:"barang_id"`
	NamaBarangSnapshot  string  `gorm:"column:nama_barang_snapshot" json:"nama_barang_snapshot"`
	KodeBarang          string  `gorm:"column:kode_barang" json:"kode_barang"`
	Satuan              string  `gorm:"column:satuan" json:"satuan"`
	Jumlah              int     `gorm:"column:jumlah" json:"jumlah"`
	HargaBarangSnapshot float64 `gorm:"column:harga_barang_snapshot" json:"harga_barang_snapshot"`
	Subtotal            float64 `gorm:"column:subtotal" json:"subtotal"`
}

func (TransaksiBarang) TableName() string {
	return "transaksi_barang"
}
