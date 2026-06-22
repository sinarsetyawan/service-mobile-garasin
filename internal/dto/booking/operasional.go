package booking

// OperasionalResponse is one day of a cabang's weekly operating schedule. Hari
// follows ISO DayOfWeek (1=Senin .. 7=Minggu). JamBuka/JamTutup are "HH:mm:ss"
// (or null on a day off).
type OperasionalResponse struct {
	ID       uint64  `json:"id"`
	Hari     int     `json:"hari"`
	NamaHari string  `json:"namaHari"`
	IsLibur  bool    `json:"isLibur"`
	JamBuka  *string `json:"jamBuka"`
	JamTutup *string `json:"jamTutup"`
}

// OperasionalKhususResponse is a cabang's special closed date. Tanggal is a date
// string in `YYYY-MM-DD` format.
type OperasionalKhususResponse struct {
	ID         uint64 `json:"id"`
	Tanggal    string `json:"tanggal"`
	Keterangan string `json:"keterangan"`
}
