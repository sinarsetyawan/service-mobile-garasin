package transaksi

import "time"

// TransaksiResponse is shaped so the garasin_app `ServiceHistory` model can be
// mapped directly: jasa + sparepart lists, a single mekanik label, km, total
// and status.
type TransaksiResponse struct {
	ID               uint64           `json:"id"`
	KodeTransaksi    string           `json:"kodeTransaksi"`
	Tanggal          time.Time        `json:"tanggal"`
	TenantNama       string           `json:"tenantNama"`
	NamaCabang       string           `json:"namaCabang"`
	Vehicle          TransaksiVehicle `json:"vehicle"`
	Mekanik          string           `json:"mekanik"`
	NamaKasir        string           `json:"namaKasir"`
	KmServis         int              `json:"kmServis"`
	Keluhan          string           `json:"keluhan"`
	Jasa             []TransaksiItem  `json:"jasa"`
	Sparepart        []TransaksiItem  `json:"sparepart"`
	SubtotalLayanan  float64          `json:"subtotalLayanan"`
	SubtotalBarang   float64          `json:"subtotalBarang"`
	Diskon           float64          `json:"diskon"`
	DiskonPersen     float64          `json:"diskonPersen"`
	PromoKode        string           `json:"promoKode,omitempty"`
	PromoNama        string           `json:"promoNama,omitempty"`
	NominalPromo     float64          `json:"nominalPromo"`
	Pajak            float64          `json:"pajak"`
	FeePlatform      float64          `json:"feePlatform"`
	Total            float64          `json:"total"`
	MetodeBayar      string           `json:"metodeBayar"`
	NominalDiterima  float64          `json:"nominalDiterima"`
	Kembalian        float64          `json:"kembalian"`
	StatusServis     string           `json:"statusServis"`
	StatusPembayaran string           `json:"statusPembayaran"`
	FotoUrls         []string         `json:"fotoUrls"`
}

// TransaksiVehicle is the vehicle snapshot for a transaksi.
type TransaksiVehicle struct {
	Merk      string `json:"merk"`
	Tipe      string `json:"tipe"`
	PlatNomor string `json:"platNomor"`
	Tahun     int    `json:"tahun"`
}

// TransaksiItem is a service (jasa) or goods (sparepart) line item. The
// barang-specific fields (KodeBarang, Satuan) are only populated for sparepart
// items so the detail screen can show the goods used in full.
type TransaksiItem struct {
	Nama        string  `json:"nama"`
	Harga       float64 `json:"harga"`
	Qty         int     `json:"qty"`
	IsSparepart bool    `json:"isSparepart"`
	Subtotal    float64 `json:"subtotal"`
	Mekanik     string  `json:"mekanik,omitempty"`
	KodeBarang  string  `json:"kodeBarang,omitempty"`
	Satuan      string  `json:"satuan,omitempty"`
}

// TransaksiListResponse is a paginated page of transaksi for a status group.
type TransaksiListResponse struct {
	Items   []TransaksiResponse `json:"items"`
	Page    int                 `json:"page"`
	Limit   int                 `json:"limit"`
	Total   int64               `json:"total"`
	HasMore bool                `json:"hasMore"`
}
