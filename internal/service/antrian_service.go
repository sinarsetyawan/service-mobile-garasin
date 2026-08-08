package service

import (
	"time"

	antrianDto "mitra-bengkel/internal/dto/antrian"
	"mitra-bengkel/internal/exception"
	"mitra-bengkel/internal/model"
	"mitra-bengkel/internal/repository"
)

const historyLimit = 7 // max riwayat antrian, no pagination

type AntrianService struct {
	antrianRepo        *repository.AntrianRepository
	cabangRepo         *repository.CabangRepository
	pelangganRepo      *repository.PelangganRepository
	ppRepo             *repository.PelangganPerusahaanRepository
	bookingLayananRepo *repository.BookingServiceLayananRepository
	queueEstimation    *QueueEstimationService
}

func NewAntrianService(
	antrianRepo *repository.AntrianRepository,
	cabangRepo *repository.CabangRepository,
	pelangganRepo *repository.PelangganRepository,
	ppRepo *repository.PelangganPerusahaanRepository,
	bookingLayananRepo *repository.BookingServiceLayananRepository,
	queueEstimation *QueueEstimationService,
) *AntrianService {
	return &AntrianService{
		antrianRepo:        antrianRepo,
		cabangRepo:         cabangRepo,
		pelangganRepo:      pelangganRepo,
		ppRepo:             ppRepo,
		bookingLayananRepo: bookingLayananRepo,
		queueEstimation:    queueEstimation,
	}
}

func (s *AntrianService) resolve(email string) (pelangganID uint64, perusahaanID uint64, err error) {
	pelanggan, err := s.pelangganRepo.FindByEmail(email)
	if err != nil {
		return 0, 0, err
	}
	if pelanggan == nil {
		return 0, 0, exception.NewResourceNotFoundException("Pelanggan tidak ditemukan")
	}

	pp, err := s.ppRepo.FindFirstByPelangganID(pelanggan.ID)
	if err != nil {
		return 0, 0, err
	}
	if pp == nil {
		return 0, 0, exception.NewBusinessException("Pelanggan belum terhubung dengan bengkel manapun")
	}
	return pelanggan.ID, pp.PerusahaanID, nil
}

// GetCurrentAntrian returns the active antrian for the logged-in customer,
// including their queue position and estimated wait time.
func (s *AntrianService) GetCurrentAntrian(email string) (*antrianDto.AntrianResponse, error) {
	pelangganID, perusahaanID, err := s.resolve(email)
	if err != nil {
		return nil, err
	}

	antrian, err := s.antrianRepo.FindActiveByPelangganID(pelangganID)
	if err != nil {
		return nil, err
	}
	if antrian == nil {
		return nil, exception.NewResourceNotFoundException("Tidak ada antrian aktif")
	}

	estimation, err := s.queueEstimation.Estimate(antrian, perusahaanID)
	if err != nil {
		return nil, err
	}

	durasiMenit, err := s.durasiPengerjaanForAntrian(antrian)
	if err != nil {
		return nil, err
	}

	return mapAntrianToResponse(antrian, estimation, durasiMenit), nil
}

// GetAntrianHistory returns the logged-in customer's finished antrian history,
// newest-first and capped at historyLimit (no pagination).
func (s *AntrianService) GetAntrianHistory(email string) ([]antrianDto.AntrianResponse, error) {
	pelangganID, _, err := s.resolve(email)
	if err != nil {
		return nil, err
	}

	list, err := s.antrianRepo.FindHistoryByPelangganID(pelangganID, historyLimit)
	if err != nil {
		return nil, err
	}

	resp := make([]antrianDto.AntrianResponse, 0, len(list))
	for i := range list {
		resp = append(resp, *mapAntrianToResponse(&list[i], nil, nil))
	}
	return resp, nil
}

// CreateAntrian registers a new antrian (self check-in) for the logged-in customer.
func (s *AntrianService) CreateAntrian(email string, req antrianDto.CreateAntrianRequest) (*antrianDto.AntrianResponse, error) {
	pelangganID, perusahaanID, err := s.resolve(email)
	if err != nil {
		return nil, err
	}

	cabang, err := s.cabangRepo.FindByIDAndPerusahaanID(req.CabangID, perusahaanID)
	if err != nil {
		return nil, err
	}
	if cabang == nil {
		return nil, exception.NewResourceNotFoundException("Bengkel tidak ditemukan")
	}

	// Guard: only one active antrian per pelanggan at a time.
	existing, err := s.antrianRepo.FindActiveByPelangganID(pelangganID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, exception.NewBusinessException("Anda masih memiliki antrian aktif")
	}

	today := time.Now().In(time.Local)
	cabangID := req.CabangID
	nomorAntrian, err := s.antrianRepo.NextNomorAntrian(&perusahaanID, &cabangID, today)
	if err != nil {
		return nil, err
	}

	antrian := &model.Antrian{
		PelangganID:    pelangganID,
		NomorAntrian:   nomorAntrian,
		StatusAntrian:  model.AntrianStatusWaiting,
		TanggalAntrian: today,
		PerusahaanID:   &perusahaanID,
		CabangID:       &cabangID,
		CreatedBy:      &pelangganID,
		UpdatedBy:      &pelangganID,
	}
	if err := s.antrianRepo.Create(antrian); err != nil {
		return nil, err
	}
	antrian.Cabang = cabang

	estimation, err := s.queueEstimation.Estimate(antrian, perusahaanID)
	if err != nil {
		return nil, err
	}

	return mapAntrianToResponse(antrian, estimation, nil), nil
}

func (s *AntrianService) durasiPengerjaanForAntrian(a *model.Antrian) (*int, error) {
	if a.StatusAntrian != model.AntrianStatusOnProgress || a.BookingServiceID == nil {
		return nil, nil
	}
	total, err := s.bookingLayananRepo.SumDurasiByBookingID(*a.BookingServiceID)
	if err != nil {
		return nil, err
	}
	if total <= 0 {
		return nil, nil
	}
	return &total, nil
}

func mapAntrianToResponse(a *model.Antrian, estimation *QueueEstimation, durasiMenit *int) *antrianDto.AntrianResponse {
	tenantNama := ""
	if a.Cabang != nil {
		tenantNama = a.Cabang.NamaCabang
	}

	posisi := 0
	estimasiMenit := 0
	if estimation != nil {
		posisi = estimation.Posisi
		estimasiMenit = estimation.EstimasiMenit
	}

	resp := &antrianDto.AntrianResponse{
		ID:            a.ID,
		NomorAntrian:  a.NomorAntrian,
		TenantNama:    tenantNama,
		StatusAntrian: a.StatusAntrian,
		Posisi:        posisi,
		EstimasiMenit: estimasiMenit,
		Tanggal:       a.TanggalAntrian.Format(time.RFC3339),
	}

	if estimation != nil {
		if estimation.DurasiLayananMenit > 0 {
			durasi := estimation.DurasiLayananMenit
			resp.DurasiLayananMenit = &durasi
		}
		resp.PerkiraanDipanggil = formatOptionalTime(estimation.PerkiraanDipanggil)
		resp.PerkiraanSelesai = formatOptionalTime(estimation.PerkiraanSelesai)
		resp.DisarankanDatang = formatOptionalTime(estimation.DisarankanDatang)
	}

	if durasiMenit != nil && *durasiMenit > 0 {
		resp.DurasiPengerjaanMenit = durasiMenit
	}
	if a.Loket != nil {
		nl := a.Loket.NomorLoket
		resp.NomorLoket = &nl
	}
	return resp
}

func formatOptionalTime(t *time.Time) *string {
	if t == nil {
		return nil
	}
	formatted := t.Format(time.RFC3339)
	return &formatted
}
