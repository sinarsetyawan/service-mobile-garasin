package booking

import "time"

// CreateBookingRequest is the payload from the customer app. TanggalBooking is a
// date string in `YYYY-MM-DD` format.
type CreateBookingRequest struct {
	CabangID       uint64 `json:"cabangId" validate:"required"`
	TanggalBooking string `json:"tanggalBooking" validate:"required"`
}

// CheckinBookingRequest is the payload for QR-based check-in. KodeCabang is the
// cabang code encoded in the QR shown at the bengkel; the customer scans it and
// the app sends it so the backend can verify the customer is at the right branch.
type CheckinBookingRequest struct {
	KodeCabang string `json:"kodeCabang" validate:"required"`
	// Latitude/Longitude adalah koordinat GPS pelanggan saat check-in. Opsional:
	// dipakai backend untuk memvalidasi kehadiran dalam radius lokasi cabang.
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
}

// BookingResponse mirrors the subset of the Spring BookingServiceResponse that
// the app needs.
type BookingResponse struct {
	ID             uint64    `json:"id"`
	CabangID       uint64    `json:"cabangId"`
	KodeCabang     string    `json:"kodeCabang"`
	NamaCabang     string    `json:"namaCabang"`
	NamaPerusahaan string    `json:"namaPerusahaan"`
	AlamatCabang   string    `json:"alamatCabang"`
	TeleponCabang  string    `json:"teleponCabang"`
	TanggalBooking time.Time `json:"tanggalBooking"`
	StatusBooking  string    `json:"statusBooking"`
	ChannelBooking string    `json:"channelBooking"`
	NomorAntrian   *string   `json:"nomorAntrian,omitempty"`
	CreatedAt      time.Time `json:"createdAt"`
}

// BookingListResponse is a paginated page of bookings for a single status group.
type BookingListResponse struct {
	Items   []BookingResponse `json:"items"`
	Page    int               `json:"page"`
	Limit   int               `json:"limit"`
	Total   int64             `json:"total"`
	HasMore bool              `json:"hasMore"`
}

// BengkelResponse is a cabang entry for the bengkel picker.
type BengkelResponse struct {
	ID         uint64   `json:"id"`
	KodeCabang string   `json:"kodeCabang"`
	NamaCabang string   `json:"namaCabang"`
	Alamat     string   `json:"alamat"`
	Telepon    string   `json:"telepon"`
	Latitude   *float64 `json:"latitude"`
	Longitude  *float64 `json:"longitude"`
}

// BengkelNearbyResponse is a cabang entry across all tenants, sorted by
// distance from the customer's current location.
type BengkelNearbyResponse struct {
	ID             uint64   `json:"id"`
	KodeCabang     string   `json:"kodeCabang"`
	NamaCabang     string   `json:"namaCabang"`
	Alamat         string   `json:"alamat"`
	Telepon        string   `json:"telepon"`
	Latitude       *float64 `json:"latitude"`
	Longitude      *float64 `json:"longitude"`
	NamaPerusahaan string   `json:"namaPerusahaan"`
	JarakMeter     float64  `json:"jarakMeter"`
}
