package reminder

import "time"

// ReminderVehicle is the minimal vehicle info shown on a reminder card.
type ReminderVehicle struct {
	Merk      string `json:"merk"`
	Tipe      string `json:"tipe"`
	PlatNomor string `json:"platNomor"`
	Tahun     int    `json:"tahun"`
}

// ReminderResponse is a single active service reminder (one transaksi_barang row).
type ReminderResponse struct {
	ID              uint64          `json:"id"`
	NamaBarang      string          `json:"namaBarang"`
	KodeBarang      string          `json:"kodeBarang"`
	Vehicle         ReminderVehicle `json:"vehicle"`
	KmService       *int            `json:"kmService,omitempty"`
	KmReminder      *int            `json:"kmReminder,omitempty"`
	KmTerakhir      *int            `json:"kmTerakhir,omitempty"`
	TanggalService  *time.Time      `json:"tanggalService,omitempty"`
	TanggalReminder *time.Time      `json:"tanggalReminder,omitempty"`
	IntervalKm      *int            `json:"intervalKm,omitempty"`
	IntervalBulan   *int            `json:"intervalBulan,omitempty"`
	StatusReminder  string          `json:"statusReminder"`
}

// ReminderListResponse is the paginated envelope (mirrors TransaksiListResponse).
type ReminderListResponse struct {
	Items   []ReminderResponse `json:"items"`
	Page    int                `json:"page"`
	Limit   int                `json:"limit"`
	Total   int64              `json:"total"`
	HasMore bool               `json:"hasMore"`
}
