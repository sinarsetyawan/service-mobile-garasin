package service

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	bookingdto "mitra-bengkel/internal/dto/booking"
	"mitra-bengkel/internal/exception"
	"mitra-bengkel/internal/model"
	"mitra-bengkel/internal/repository"
)

type BookingService struct {
	bookingRepo           *repository.BookingRepository
	bookingLayananRepo    *repository.BookingServiceLayananRepository
	kuotaRepo             *repository.KuotaAntrianRepository
	cabangRepo            *repository.CabangRepository
	pelangganRepo         *repository.PelangganRepository
	ppRepo                *repository.PelangganPerusahaanRepository
	antrianRepo           *repository.AntrianRepository
	operasionalRepo       *repository.OperasionalRepository
	operasionalKhususRepo *repository.OperasionalKhususRepository
	layananRepo           *repository.LayananRepository
	nomorTransaksiRepo    *repository.NomorTransaksiRepository
}

func NewBookingService(
	bookingRepo *repository.BookingRepository,
	bookingLayananRepo *repository.BookingServiceLayananRepository,
	kuotaRepo *repository.KuotaAntrianRepository,
	cabangRepo *repository.CabangRepository,
	pelangganRepo *repository.PelangganRepository,
	ppRepo *repository.PelangganPerusahaanRepository,
	antrianRepo *repository.AntrianRepository,
	operasionalRepo *repository.OperasionalRepository,
	operasionalKhususRepo *repository.OperasionalKhususRepository,
	layananRepo *repository.LayananRepository,
	nomorTransaksiRepo *repository.NomorTransaksiRepository,
) *BookingService {
	return &BookingService{
		bookingRepo:           bookingRepo,
		bookingLayananRepo:    bookingLayananRepo,
		kuotaRepo:             kuotaRepo,
		cabangRepo:            cabangRepo,
		pelangganRepo:         pelangganRepo,
		ppRepo:                ppRepo,
		antrianRepo:           antrianRepo,
		operasionalRepo:       operasionalRepo,
		operasionalKhususRepo: operasionalKhususRepo,
		layananRepo:           layananRepo,
		nomorTransaksiRepo:    nomorTransaksiRepo,
	}
}

// resolve maps a logged-in email to its pelanggan id and active perusahaan id.
// When selectedPerusahaanID is provided (a tenant was actively selected), it
// resolves to that tenant after validating membership; otherwise it falls back
// to the customer's first active membership (single-tenant customers).
func (s *BookingService) resolve(email string, selectedPerusahaanID *uint64) (pelangganID uint64, perusahaanID uint64, err error) {
	pelanggan, err := s.pelangganRepo.FindByEmail(email)
	if err != nil {
		return 0, 0, err
	}
	if pelanggan == nil {
		return 0, 0, exception.NewResourceNotFoundException("Pelanggan tidak ditemukan")
	}

	if selectedPerusahaanID != nil {
		pp, err := s.ppRepo.FindByPelangganAndPerusahaan(pelanggan.ID, *selectedPerusahaanID)
		if err != nil {
			return 0, 0, err
		}
		if pp == nil {
			return 0, 0, exception.NewBusinessException("Pelanggan tidak terhubung dengan tenant yang dipilih")
		}
		return pelanggan.ID, pp.PerusahaanID, nil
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

// ListBengkel returns the cabang of the customer's perusahaan.
func (s *BookingService) ListBengkel(email string, selectedPerusahaanID *uint64) ([]bookingdto.BengkelResponse, error) {
	_, perusahaanID, err := s.resolve(email, selectedPerusahaanID)
	if err != nil {
		return nil, err
	}

	cabangList, err := s.cabangRepo.ListByPerusahaanID(perusahaanID)
	if err != nil {
		return nil, err
	}

	resp := make([]bookingdto.BengkelResponse, 0, len(cabangList))
	for _, c := range cabangList {
		resp = append(resp, bookingdto.BengkelResponse{
			ID:         c.ID,
			KodeCabang: c.KodeCabang,
			NamaCabang: c.NamaCabang,
			Alamat:     c.Alamat,
			Telepon:    c.Telepon,
			Latitude:   c.Latitude,
			Longitude:  c.Longitude,
		})
	}
	return resp, nil
}

// ListBengkelNearby returns active cabang across ALL tenants, sorted by
// distance from (lat, lng). Intentionally skips tenant resolution.
func (s *BookingService) ListBengkelNearby(lat, lng float64) ([]bookingdto.BengkelNearbyResponse, error) {
	cabangList, err := s.cabangRepo.ListAllActiveWithCoordinates()
	if err != nil {
		return nil, err
	}

	resp := make([]bookingdto.BengkelNearbyResponse, 0, len(cabangList))
	for _, c := range cabangList {
		namaPerusahaan := ""
		if c.Perusahaan != nil {
			namaPerusahaan = c.Perusahaan.NamaPerusahaan
		}
		resp = append(resp, bookingdto.BengkelNearbyResponse{
			ID:             c.ID,
			KodeCabang:     c.KodeCabang,
			NamaCabang:     c.NamaCabang,
			Alamat:         c.Alamat,
			Telepon:        c.Telepon,
			Latitude:       c.Latitude,
			Longitude:      c.Longitude,
			NamaPerusahaan: namaPerusahaan,
			JarakMeter:     haversineMeter(lat, lng, *c.Latitude, *c.Longitude),
		})
	}
	sort.Slice(resp, func(i, j int) bool { return resp[i].JarakMeter < resp[j].JarakMeter })
	return resp, nil
}

// GetOperasionalByCabang returns the weekly operating schedule of a cabang that
// belongs to the customer's perusahaan.
func (s *BookingService) GetOperasionalByCabang(email string, selectedPerusahaanID *uint64, cabangID uint64) ([]bookingdto.OperasionalResponse, error) {
	if err := s.assertCabangOwned(email, selectedPerusahaanID, cabangID); err != nil {
		return nil, err
	}

	list, err := s.operasionalRepo.ListByCabangID(cabangID)
	if err != nil {
		return nil, err
	}

	resp := make([]bookingdto.OperasionalResponse, 0, len(list))
	for _, o := range list {
		resp = append(resp, bookingdto.OperasionalResponse{
			ID:       o.ID,
			Hari:     o.Hari,
			NamaHari: o.NamaHari,
			IsLibur:  o.IsLibur,
			JamBuka:  o.JamBuka,
			JamTutup: o.JamTutup,
		})
	}
	return resp, nil
}

// GetOperasionalKhususByCabang returns the special closed dates of a cabang that
// belongs to the customer's perusahaan.
func (s *BookingService) GetOperasionalKhususByCabang(email string, selectedPerusahaanID *uint64, cabangID uint64) ([]bookingdto.OperasionalKhususResponse, error) {
	if err := s.assertCabangOwned(email, selectedPerusahaanID, cabangID); err != nil {
		return nil, err
	}

	list, err := s.operasionalKhususRepo.ListByCabangID(cabangID)
	if err != nil {
		return nil, err
	}

	resp := make([]bookingdto.OperasionalKhususResponse, 0, len(list))
	for _, o := range list {
		resp = append(resp, bookingdto.OperasionalKhususResponse{
			ID:         o.ID,
			Tanggal:    o.Tanggal.Format("2006-01-02"),
			Keterangan: o.Keterangan,
		})
	}
	return resp, nil
}

// assertCabangOwned verifies the cabang exists and belongs to the customer's
// resolved perusahaan, guarding against cross-tenant access.
func (s *BookingService) assertCabangOwned(email string, selectedPerusahaanID *uint64, cabangID uint64) error {
	_, perusahaanID, err := s.resolve(email, selectedPerusahaanID)
	if err != nil {
		return err
	}
	cabang, err := s.cabangRepo.FindByIDAndPerusahaanID(cabangID, perusahaanID)
	if err != nil {
		return err
	}
	if cabang == nil {
		return exception.NewResourceNotFoundException("Bengkel tidak ditemukan")
	}
	return nil
}

// ListPublishedLayanan returns a paginated page of layanan published for booking at a cabang.
func (s *BookingService) ListPublishedLayanan(
	email string,
	selectedPerusahaanID *uint64,
	cabangID uint64,
	page, limit int,
	keyword string,
) (*bookingdto.PublishedLayananListResponse, error) {
	if err := s.assertCabangOwned(email, selectedPerusahaanID, cabangID); err != nil {
		return nil, err
	}
	_, perusahaanID, err := s.resolve(email, selectedPerusahaanID)
	if err != nil {
		return nil, err
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}
	offset := (page - 1) * limit

	rows, total, err := s.layananRepo.ListPublishedByCabangPaged(
		perusahaanID, cabangID, keyword, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	items := make([]bookingdto.PublishedLayananResponse, 0, len(rows))
	for _, row := range rows {
		items = append(items, bookingdto.PublishedLayananResponse{
			LayananID:    row.LayananID,
			KodeLayanan:  row.KodeLayanan,
			NamaLayanan:  row.NamaLayanan,
			HargaLayanan: row.HargaLayanan,
			Durasi:       row.Durasi,
		})
	}
	return &bookingdto.PublishedLayananListResponse{
		Items:   items,
		Page:    page,
		Limit:   limit,
		Total:   total,
		HasMore: int64(offset+len(items)) < total,
	}, nil
}

// CreateBooking creates an ONLINE booking after double-booking and quota checks.
func (s *BookingService) CreateBooking(email string, selectedPerusahaanID *uint64, req bookingdto.CreateBookingRequest) (*bookingdto.BookingResponse, error) {
	pelangganID, perusahaanID, err := s.resolve(email, selectedPerusahaanID)
	if err != nil {
		return nil, err
	}

	// Validate cabang belongs to this perusahaan.
	cabang, err := s.cabangRepo.FindByIDAndPerusahaanID(req.CabangID, perusahaanID)
	if err != nil {
		return nil, err
	}
	if cabang == nil {
		return nil, exception.NewResourceNotFoundException("Bengkel tidak ditemukan")
	}

	// Parse the booking date (start of day, local time) and reject past dates.
	bookingDate, err := time.ParseInLocation("2006-01-02", req.TanggalBooking, time.Local)
	if err != nil {
		return nil, exception.NewBusinessException("Format tanggal tidak valid (gunakan YYYY-MM-DD)")
	}
	today := time.Now().In(time.Local)
	startToday := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.Local)
	if bookingDate.Before(startToday) {
		return nil, exception.NewBusinessException("Tanggal booking tidak boleh di masa lalu")
	}

	// Double-booking guard (per bengkel).
	active, err := s.bookingRepo.ExistsActiveByPelangganAndCabang(pelangganID, req.CabangID)
	if err != nil {
		return nil, err
	}
	if active {
		return nil, exception.NewBusinessException("Anda masih memiliki booking aktif di bengkel ini")
	}

	// Quota guard — skip when no quota is configured (unlimited).
	kuota, err := s.kuotaRepo.FindByPerusahaanIDAndCabangID(perusahaanID, req.CabangID)
	if err != nil {
		return nil, err
	}
	if kuota != nil {
		startOfDay := bookingDate
		endOfDay := bookingDate.Add(24*time.Hour - time.Nanosecond)
		count, err := s.bookingRepo.CountActiveOnlineByCabangAndDate(req.CabangID, startOfDay, endOfDay)
		if err != nil {
			return nil, err
		}
		if count >= int64(kuota.KuotaOnline) {
			return nil, exception.NewBusinessException(fmt.Sprintf(
				"Kuota online untuk tanggal %s sudah penuh (%d/%d)",
				req.TanggalBooking, count, kuota.KuotaOnline))
		}
	}

	kodeBooking, err := s.nomorTransaksiRepo.NextKodeBooking(perusahaanID, req.CabangID, bookingDate)
	if err != nil {
		return nil, err
	}

	var publishedRows []model.PublishedLayananRow
	if len(req.LayananIDs) > 0 {
		publishedRows, err = s.layananRepo.FindPublishedByIDs(perusahaanID, req.CabangID, req.LayananIDs)
		if err != nil {
			return nil, err
		}
		if len(publishedRows) != len(req.LayananIDs) {
			return nil, exception.NewBusinessException("Satu atau lebih layanan tidak tersedia untuk booking")
		}
	}

	booking := &model.BookingService{
		PelangganID:    pelangganID,
		PerusahaanID:   perusahaanID,
		CabangID:       req.CabangID,
		TanggalBooking: bookingDate,
		StatusBooking:  model.BookingStatusBooked,
		ChannelBooking: model.ChannelOnline,
		Keluhan:        req.Keluhan,
		KodeBooking:    &kodeBooking,
		CreatedBy:      &pelangganID,
	}
	if err := s.bookingRepo.Create(booking); err != nil {
		return nil, err
	}

	if len(publishedRows) > 0 {
		lineItems := make([]model.BookingServiceLayanan, 0, len(publishedRows))
		for _, row := range publishedRows {
			kode := row.KodeLayanan
			lineItems = append(lineItems, model.BookingServiceLayanan{
				BookingServiceID:     booking.ID,
				LayananID:            row.LayananID,
				KodeLayananSnapshot:  &kode,
				NamaLayananSnapshot:  row.NamaLayanan,
				HargaLayananSnapshot: row.HargaLayanan,
				DurasiSnapshot:       row.Durasi,
				PerusahaanID:         perusahaanID,
				CabangID:             req.CabangID,
			})
		}
		if err := s.bookingLayananRepo.BulkCreate(lineItems); err != nil {
			return nil, err
		}
	}

	resp := mapBookingToResponse(booking, cabang)
	if err := s.attachBookingDetails(&resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Booking status groups used to filter the customer's list into the
// Aktif (upcoming) and Riwayat (finished/cancelled) tabs.
var (
	activeBookingStatuses  = []string{model.BookingStatusBooked, model.BookingStatusCheckin}
	historyBookingStatuses = []string{model.BookingStatusDone, model.BookingStatusCancel, model.BookingStatusNoShow}
)

// ListBookings returns a paginated page of the customer's bookings for the given
// status group ("history" → finished/cancelled, anything else → active).
func (s *BookingService) ListBookings(email string, selectedPerusahaanID *uint64, statusGroup string, page, limit int) (*bookingdto.BookingListResponse, error) {
	pelangganID, _, err := s.resolve(email, selectedPerusahaanID)
	if err != nil {
		return nil, err
	}

	statuses := activeBookingStatuses
	if statusGroup == "history" {
		statuses = historyBookingStatuses
	}

	offset := (page - 1) * limit
	list, total, err := s.bookingRepo.ListByPelangganPaged(pelangganID, statuses, limit, offset)
	if err != nil {
		return nil, err
	}

	items := make([]bookingdto.BookingResponse, 0, len(list))
	for i := range list {
		item := mapBookingToResponse(&list[i], list[i].Cabang)
		_ = s.attachBookingDetails(&item)
		items = append(items, item)
	}

	return &bookingdto.BookingListResponse{
		Items:   items,
		Page:    page,
		Limit:   limit,
		Total:   total,
		HasMore: int64(offset+len(items)) < total,
	}, nil
}

// CancelBooking sets an active booking to CANCEL.
func (s *BookingService) CancelBooking(email string, selectedPerusahaanID *uint64, id uint64) error {
	pelangganID, _, err := s.resolve(email, selectedPerusahaanID)
	if err != nil {
		return err
	}

	booking, err := s.bookingRepo.FindByIDAndPelanggan(id, pelangganID)
	if err != nil {
		return err
	}
	if booking == nil {
		return exception.NewResourceNotFoundException("Booking tidak ditemukan")
	}
	if booking.StatusBooking != model.BookingStatusBooked &&
		booking.StatusBooking != model.BookingStatusCheckin {
		return exception.NewBusinessException("Booking ini tidak dapat dibatalkan")
	}

	booking.StatusBooking = model.BookingStatusCancel
	booking.UpdatedBy = &pelangganID
	return s.bookingRepo.Save(booking)
}

// CheckinBooking sets a BOOKED booking to CHECKIN after verifying it is the
// booking date (hari-H) and that the scanned QR (cabang code) matches the
// booking's cabang. waktu_mulai is left untouched — it is the service start
// time-of-day, recorded later by the operator, not the check-in time.
func (s *BookingService) CheckinBooking(email string, selectedPerusahaanID *uint64, id uint64, req bookingdto.CheckinBookingRequest) (*bookingdto.BookingResponse, error) {
	pelangganID, perusahaanID, err := s.resolve(email, selectedPerusahaanID)
	if err != nil {
		return nil, err
	}

	booking, err := s.bookingRepo.FindByIDAndPelanggan(id, pelangganID)
	if err != nil {
		return nil, err
	}
	if booking == nil {
		return nil, exception.NewResourceNotFoundException("Booking tidak ditemukan")
	}

	// Idempotent (mirror Spring): kalau sudah CHECKIN dan antriannya sudah dibuat,
	// kembalikan data eksisting tanpa membuat antrian baru.
	if booking.StatusBooking == model.BookingStatusCheckin && booking.AntrianID != nil {
		cabang, err := s.cabangRepo.FindByIDAndPerusahaanID(booking.CabangID, perusahaanID)
		if err != nil {
			return nil, err
		}
		resp := mapBookingToResponse(booking, cabang)
		return &resp, nil
	}
	if booking.StatusBooking != model.BookingStatusBooked {
		return nil, exception.NewBusinessException("Booking ini tidak dapat di-check-in")
	}

	// Hari-H guard: tanggal booking harus hari ini (local time).
	now := time.Now().In(time.Local)
	startToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	bookingDay := booking.TanggalBooking.In(time.Local)
	startBooking := time.Date(bookingDay.Year(), bookingDay.Month(), bookingDay.Day(), 0, 0, 0, 0, time.Local)
	if !startBooking.Equal(startToday) {
		return nil, exception.NewBusinessException("Check-in hanya bisa dilakukan pada tanggal booking")
	}

	// Validasi jam operasional: check-in ditolak jika sudah melewati jam tutup
	// cabang hari ini. Jika tidak ada jadwal untuk hari ini (termasuk hari
	// libur) atau jam tutup tidak valid/tidak diset, validasi dilewati.
	todayOperasional := operasionalForDate(now, booking.CabangID, s.operasionalRepo)
	if todayOperasional != nil {
		jamTutup := effectiveJamTutup(now, todayOperasional.JamBuka, todayOperasional.JamTutup)
		if jamTutup != nil && now.After(*jamTutup) {
			return nil, exception.NewBusinessException(fmt.Sprintf(
				"Check-in tidak dapat dilakukan, bengkel sudah tutup pukul %s", jamTutup.Format("15:04")))
		}
	}

	// Validasi QR: kode cabang yang di-scan harus cocok dengan cabang booking.
	cabang, err := s.cabangRepo.FindByIDAndPerusahaanID(booking.CabangID, perusahaanID)
	if err != nil {
		return nil, err
	}
	if cabang == nil {
		return nil, exception.NewResourceNotFoundException("Bengkel tidak ditemukan")
	}
	if !strings.EqualFold(strings.TrimSpace(req.KodeCabang), cabang.KodeCabang) {
		return nil, exception.NewBusinessException("QR code bengkel tidak sesuai dengan booking ini")
	}

	// Validasi geofence: pelanggan harus berada dalam radius lokasi cabang.
	// Dilewati bila cabang belum punya koordinat atau radius belum di-set
	// (opt-in per cabang, aman untuk data lama).
	if cabang.RadiusMeter != nil && *cabang.RadiusMeter > 0 &&
		cabang.Latitude != nil && cabang.Longitude != nil {
		if req.Latitude == nil || req.Longitude == nil {
			return nil, exception.NewBusinessException("Lokasi GPS diperlukan untuk check-in. Aktifkan izin lokasi.")
		}
		jarak := haversineMeter(*cabang.Latitude, *cabang.Longitude, *req.Latitude, *req.Longitude)
		if jarak > float64(*cabang.RadiusMeter) {
			return nil, exception.NewBusinessException(fmt.Sprintf(
				"Anda berada %.0f m dari lokasi bengkel. Check-in hanya dalam radius %d m — mohon hadir di tempat.",
				jarak, *cabang.RadiusMeter))
		}
	}

	// Saat check-in, otomatis buatkan antrian untuk booking ini (mirror Spring
	// checkinBooking → createAntrianForBooking): generate nomor antrian harian
	// per cabang, status WAITING, lalu tautkan ke booking.
	cabangID := booking.CabangID
	nomorAntrian, err := s.antrianRepo.NextNomorAntrian(&perusahaanID, &cabangID, now)
	if err != nil {
		return nil, err
	}
	checkinAt := time.Now()
	antrian := &model.Antrian{
		PelangganID:      pelangganID,
		NomorAntrian:     nomorAntrian,
		StatusAntrian:    model.AntrianStatusWaiting,
		TanggalAntrian:   now,
		PerusahaanID:     &perusahaanID,
		CabangID:         &cabangID,
		BookingServiceID: &booking.ID,
		CheckinAt:        &checkinAt,
		CreatedBy:        &pelangganID,
		UpdatedBy:        &pelangganID,
	}
	if err := s.antrianRepo.Create(antrian); err != nil {
		return nil, err
	}

	booking.AntrianID = &antrian.ID
	booking.StatusBooking = model.BookingStatusCheckin
	booking.UpdatedBy = &pelangganID
	if err := s.bookingRepo.Save(booking); err != nil {
		return nil, err
	}

	resp := mapBookingToResponse(booking, cabang)
	return &resp, nil
}

// haversineMeter mengembalikan jarak great-circle antara dua titik koordinat
// dalam meter (rumus Haversine).
func haversineMeter(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371000 // radius bumi (meter)
	dLat := (lat2 - lat1) * math.Pi / 180
	dLon := (lon2 - lon1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	return R * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

func mapBookingToResponse(b *model.BookingService, cabang *model.Cabang) bookingdto.BookingResponse {
	resp := bookingdto.BookingResponse{
		ID:             b.ID,
		CabangID:       b.CabangID,
		TanggalBooking: b.TanggalBooking,
		StatusBooking:  b.StatusBooking,
		ChannelBooking: b.ChannelBooking,
		Keluhan:        b.Keluhan,
		CreatedAt:      b.CreatedAt,
	}
	if b.KodeBooking != nil {
		resp.KodeBooking = *b.KodeBooking
	}
	if cabang != nil {
		resp.KodeCabang = cabang.KodeCabang
		resp.NamaCabang = cabang.NamaCabang
		resp.AlamatCabang = cabang.Alamat
		resp.TeleponCabang = cabang.Telepon
		if cabang.Perusahaan != nil {
			resp.NamaPerusahaan = cabang.Perusahaan.NamaPerusahaan
		}
	}
	return resp
}

func (s *BookingService) attachBookingDetails(resp *bookingdto.BookingResponse) error {
	items, err := s.bookingLayananRepo.ListByBookingID(resp.ID)
	if err != nil {
		return err
	}
	if len(items) == 0 {
		return nil
	}
	layananItems := make([]bookingdto.BookingLayananItemResponse, 0, len(items))
	for _, item := range items {
		kode := ""
		if item.KodeLayananSnapshot != nil {
			kode = *item.KodeLayananSnapshot
		}
		layananItems = append(layananItems, bookingdto.BookingLayananItemResponse{
			LayananID:    item.LayananID,
			KodeLayanan:  kode,
			NamaLayanan:  item.NamaLayananSnapshot,
			HargaLayanan: item.HargaLayananSnapshot,
			Durasi:       item.DurasiSnapshot,
		})
	}
	resp.LayananItems = layananItems
	return nil
}
