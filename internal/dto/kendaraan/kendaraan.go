package kendaraan

import "time"

// VehicleResponse is shaped so garasin_app `Vehicle.fromJson` can map directly.
type VehicleResponse struct {
	ID         uint64    `json:"id"`
	PlatNomor  string    `json:"platNomor"`
	Merk       string    `json:"merk"`
	Tipe       string    `json:"tipe"`
	Tahun      int       `json:"tahun"`
	KmTerakhir int       `json:"kmTerakhir"`
	CreatedAt  time.Time `json:"createdAt"`
}
