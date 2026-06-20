package penjualan

import "time"

// PenjualanResponse is shaped so the garasin_app `SaleHistory` model can be
// mapped directly (camelCase keys, snapshot item lines, full financial &
// payment breakdown).
type PenjualanResponse struct {
	ID                uint64                    `json:"id"`
	NoFaktur          string                    `json:"noFaktur"`
	TanggalBayar      *time.Time                `json:"tanggalBayar,omitempty"`
	CreatedAt         time.Time                 `json:"createdAt"`
	TenantNama        string                    `json:"tenantNama"`
	NamaCabang        string                    `json:"namaCabang"`
	PelangganNama     string                    `json:"pelangganNama"`
	PelangganHp       string                    `json:"pelangganHp"`
	PelangganEmail    string                    `json:"pelangganEmail"`
	PelangganAlamat   string                    `json:"pelangganAlamat"`
	SubtotalPenjualan float64                   `json:"subtotalPenjualan"`
	DiskonPersen      float64                   `json:"diskonPersen"`
	Diskon            float64                   `json:"diskon"`
	PromoNama         string                    `json:"promoNama"`
	NominalPromo      float64                   `json:"nominalPromo"`
	PajakPersen       float64                   `json:"pajakPersen"`
	NilaiPajak        float64                   `json:"nilaiPajak"`
	FeePlatform       float64                   `json:"feePlatform"`
	Pembulatan        float64                   `json:"pembulatan"`
	TotalPenjualan    float64                   `json:"totalPenjualan"`
	FinalTotal        float64                   `json:"finalTotal"`
	MetodeBayar       string                    `json:"metodeBayar"`
	NominalDiterima   float64                   `json:"nominalDiterima"`
	Kembalian         float64                   `json:"kembalian"`
	StatusPembayaran  string                    `json:"statusPembayaran"`
	Keterangan        string                    `json:"keterangan"`
	Details           []PenjualanDetailResponse `json:"details"`
}

// PenjualanDetailResponse is a single goods line item snapshot.
type PenjualanDetailResponse struct {
	ID                  uint64  `json:"id"`
	BarangID            uint64  `json:"barangId"`
	KodeBarang          string  `json:"kodeBarang"`
	NamaBarangSnapshot  string  `json:"namaBarangSnapshot"`
	Jumlah              int     `json:"jumlah"`
	HargaBarangSnapshot float64 `json:"hargaBarangSnapshot"`
	TotalHarga          float64 `json:"totalHarga"`
}

// PenjualanListResponse is a paginated page of penjualan. The field names mirror
// the web `PaginationResponse` so the same client shape works; the customer app
// reads `data` for the list.
type PenjualanListResponse struct {
	Data        []PenjualanResponse `json:"data"`
	CurrentPage int                 `json:"currentPage"`
	PerPage     int                 `json:"perPage"`
	TotalPages  int                 `json:"totalPages"`
	TotalItems  int64               `json:"totalItems"`
	HasNext     bool                `json:"hasNext"`
	HasPrevious bool                `json:"hasPrevious"`
}
