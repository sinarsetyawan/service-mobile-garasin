package antrian

type AntrianResponse struct {
	ID                    uint64 `json:"id"`
	NomorAntrian          string `json:"nomorAntrian"`
	TenantNama            string `json:"tenantNama"`
	StatusAntrian         string `json:"statusAntrian"`
	Posisi                int    `json:"posisi"`
	EstimasiMenit         int    `json:"estimasiMenit"`
	DurasiPengerjaanMenit *int   `json:"durasiPengerjaanMenit,omitempty"`
	Tanggal               string `json:"tanggal"`
	NomorLoket            *int   `json:"nomorLoket,omitempty"`
}

type CreateAntrianRequest struct {
	CabangID uint64 `json:"cabangId" validate:"required"`
}
