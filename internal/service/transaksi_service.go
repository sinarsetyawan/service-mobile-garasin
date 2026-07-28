package service

import (
	"time"

	transaksidto "mitra-bengkel/internal/dto/transaksi"
	"mitra-bengkel/internal/exception"
	"mitra-bengkel/internal/model"
	"mitra-bengkel/internal/repository"
)

type TransaksiService struct {
	transaksiRepo *repository.TransaksiRepository
	pelangganRepo *repository.PelangganRepository
	ppRepo        *repository.PelangganPerusahaanRepository
}

func NewTransaksiService(
	transaksiRepo *repository.TransaksiRepository,
	pelangganRepo *repository.PelangganRepository,
	ppRepo *repository.PelangganPerusahaanRepository,
) *TransaksiService {
	return &TransaksiService{
		transaksiRepo: transaksiRepo,
		pelangganRepo: pelangganRepo,
		ppRepo:        ppRepo,
	}
}

// resolve maps a logged-in email to its pelanggan id, validating membership of
// the selected tenant when provided. Mirrors BookingService.resolve.
func (s *TransaksiService) resolve(email string, selectedPerusahaanID *uint64) (pelangganID uint64, err error) {
	pelanggan, err := s.pelangganRepo.FindByEmail(email)
	if err != nil {
		return 0, err
	}
	if pelanggan == nil {
		return 0, exception.NewResourceNotFoundException("Pelanggan tidak ditemukan")
	}

	if selectedPerusahaanID != nil {
		pp, err := s.ppRepo.FindByPelangganAndPerusahaan(pelanggan.ID, *selectedPerusahaanID)
		if err != nil {
			return 0, err
		}
		if pp == nil {
			return 0, exception.NewBusinessException("Pelanggan tidak terhubung dengan tenant yang dipilih")
		}
	}
	return pelanggan.ID, nil
}

// Transaksi status groups used to split the customer's list into the Aktif
// (in-progress) and Riwayat (finished/cancelled) tabs.
var (
	activeTransaksiStatuses  = []string{model.StatusServisDraft, model.StatusServisProses}
	historyTransaksiStatuses = []string{model.StatusServisSelesai, model.StatusServisBatal}
)

// ListTransaksi returns a paginated page of the customer's transaksi for the
// given status group ("history" → finished/cancelled, anything else → active).
// keyword filters by kode_transaksi (substring match); startDate/endDate
// filter by tanggal_servis when non-nil.
func (s *TransaksiService) ListTransaksi(email string, selectedPerusahaanID *uint64, statusGroup string, page, limit int, keyword string, startDate, endDate *time.Time) (*transaksidto.TransaksiListResponse, error) {
	pelangganID, err := s.resolve(email, selectedPerusahaanID)
	if err != nil {
		return nil, err
	}

	statuses := activeTransaksiStatuses
	if statusGroup == "history" {
		statuses = historyTransaksiStatuses
	}

	offset := (page - 1) * limit
	list, total, err := s.transaksiRepo.ListByPelangganPaged(pelangganID, statuses, limit, offset, keyword, startDate, endDate)
	if err != nil {
		return nil, err
	}

	items := make([]transaksidto.TransaksiResponse, 0, len(list))
	for i := range list {
		items = append(items, mapTransaksiToResponse(&list[i]))
	}

	return &transaksidto.TransaksiListResponse{
		Items:   items,
		Page:    page,
		Limit:   limit,
		Total:   total,
		HasMore: int64(offset+len(items)) < total,
	}, nil
}

// GetTransaksiByID returns a single transaksi owned by the logged-in customer.
func (s *TransaksiService) GetTransaksiByID(email string, selectedPerusahaanID *uint64, id uint64) (*transaksidto.TransaksiResponse, error) {
	pelangganID, err := s.resolve(email, selectedPerusahaanID)
	if err != nil {
		return nil, err
	}

	t, err := s.transaksiRepo.FindByIDAndPelanggan(id, pelangganID)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, exception.NewResourceNotFoundException("Transaksi tidak ditemukan")
	}

	resp := mapTransaksiToResponse(t)
	return &resp, nil
}

func mapTransaksiToResponse(t *model.Transaksi) transaksidto.TransaksiResponse {
	resp := transaksidto.TransaksiResponse{
		ID:               t.ID,
		KodeTransaksi:    t.KodeTransaksi,
		Tanggal:          t.TanggalServis,
		Mekanik:          "-",
		Keluhan:          t.Keluhan,
		SubtotalLayanan:  t.SubtotalLayanan,
		SubtotalBarang:   t.SubtotalBarang,
		Diskon:           t.Diskon,
		DiskonPersen:     t.DiskonPersen,
		PromoKode:        t.PromoKode,
		PromoNama:        t.PromoNama,
		NominalPromo:     t.NominalPromo,
		Pajak:            t.NilaiPajak,
		FeePlatform:      t.FeePlatform,
		Total:            t.FinalTotalBiaya,
		MetodeBayar:      t.MetodeBayar,
		NominalDiterima:  t.NominalDiterima,
		Kembalian:        t.Kembalian,
		StatusServis:     t.StatusServis,
		StatusPembayaran: t.StatusPembayaran,
		Jasa:             make([]transaksidto.TransaksiItem, 0),
		Sparepart:        make([]transaksidto.TransaksiItem, 0),
		FotoUrls:         make([]string, 0),
	}

	if t.KmServis != nil {
		resp.KmServis = *t.KmServis
	}

	// Kasir yang menangani transaksi (created_by → users.nama).
	if t.CreatedByUser != nil {
		resp.NamaKasir = t.CreatedByUser.Nama
	}

	// Tenant = nama perusahaan; cabang ditampilkan terpisah.
	if t.Perusahaan != nil {
		resp.TenantNama = t.Perusahaan.NamaPerusahaan
	}
	if t.Cabang != nil {
		resp.NamaCabang = t.Cabang.NamaCabang
		if resp.TenantNama == "" && t.Cabang.Perusahaan != nil {
			resp.TenantNama = t.Cabang.Perusahaan.NamaPerusahaan
		}
	}

	if t.Kendaraan != nil {
		resp.Vehicle = transaksidto.TransaksiVehicle{
			Merk:      t.Kendaraan.Merk,
			Tipe:      t.Kendaraan.Tipe,
			PlatNomor: t.Kendaraan.NomorPolisi,
			Tahun:     t.Kendaraan.Tahun,
		}
	}

	for _, l := range t.LayananList {
		mekanik := ""
		if l.Mekanik != nil {
			mekanik = l.Mekanik.Nama
		}
		resp.Jasa = append(resp.Jasa, transaksidto.TransaksiItem{
			Nama:        l.NamaLayananSnapshot,
			Harga:       l.HargaLayananSnapshot,
			Qty:         1,
			IsSparepart: false,
			Subtotal:    l.HargaLayananSnapshot,
			Mekanik:     mekanik,
		})
		// First mechanic encountered becomes the displayed mekanik label.
		if resp.Mekanik == "-" && mekanik != "" {
			resp.Mekanik = mekanik
		}
	}

	for _, b := range t.BarangList {
		resp.Sparepart = append(resp.Sparepart, transaksidto.TransaksiItem{
			Nama:        b.NamaBarangSnapshot,
			Harga:       b.HargaBarangSnapshot,
			Qty:         b.Jumlah,
			IsSparepart: true,
			Subtotal:    b.Subtotal,
			KodeBarang:  b.KodeBarang,
			Satuan:      b.Satuan,
		})
	}

	return resp
}
