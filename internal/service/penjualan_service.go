package service

import (
	"time"

	penjualandto "mitra-bengkel/internal/dto/penjualan"
	"mitra-bengkel/internal/exception"
	"mitra-bengkel/internal/model"
	"mitra-bengkel/internal/repository"
)

type PenjualanService struct {
	penjualanRepo *repository.PenjualanRepository
	pelangganRepo *repository.PelangganRepository
	ppRepo        *repository.PelangganPerusahaanRepository
}

func NewPenjualanService(
	penjualanRepo *repository.PenjualanRepository,
	pelangganRepo *repository.PelangganRepository,
	ppRepo *repository.PelangganPerusahaanRepository,
) *PenjualanService {
	return &PenjualanService{
		penjualanRepo: penjualanRepo,
		pelangganRepo: pelangganRepo,
		ppRepo:        ppRepo,
	}
}

// resolve maps a logged-in email to its pelanggan id, validating membership of
// the selected tenant when provided. Mirrors TransaksiService.resolve.
func (s *PenjualanService) resolve(email string, selectedPerusahaanID *uint64) (pelangganID uint64, err error) {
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

// ListPenjualan returns a paginated page of the customer's penjualan. When
// status is non-empty it filters by status_pembayaran; otherwise all the
// customer's purchases are returned. keyword filters by no_faktur (substring
// match); startDate/endDate filter by tanggal_bayar (fallback created_at)
// when non-nil.
func (s *PenjualanService) ListPenjualan(email string, selectedPerusahaanID *uint64, status string, page, perPage int, keyword string, startDate, endDate *time.Time) (*penjualandto.PenjualanListResponse, error) {
	pelangganID, err := s.resolve(email, selectedPerusahaanID)
	if err != nil {
		return nil, err
	}

	var statuses []string
	if status != "" {
		statuses = []string{status}
	}

	offset := (page - 1) * perPage
	list, total, err := s.penjualanRepo.ListByPelangganPaged(pelangganID, statuses, perPage, offset, keyword, startDate, endDate)
	if err != nil {
		return nil, err
	}

	items := make([]penjualandto.PenjualanResponse, 0, len(list))
	for i := range list {
		items = append(items, mapPenjualanToResponse(&list[i]))
	}

	totalPages := 0
	if perPage > 0 {
		totalPages = int((total + int64(perPage) - 1) / int64(perPage))
	}

	return &penjualandto.PenjualanListResponse{
		Data:        items,
		CurrentPage: page,
		PerPage:     perPage,
		TotalPages:  totalPages,
		TotalItems:  total,
		HasNext:     int64(offset+len(items)) < total,
		HasPrevious: page > 1,
	}, nil
}

func mapPenjualanToResponse(p *model.Penjualan) penjualandto.PenjualanResponse {
	resp := penjualandto.PenjualanResponse{
		ID:                p.ID,
		NoFaktur:          p.NoFaktur,
		TanggalBayar:      p.TanggalBayar,
		CreatedAt:         p.CreatedAt,
		SubtotalPenjualan: p.SubtotalPenjualan,
		DiskonPersen:      p.DiskonPersen,
		Diskon:            p.Diskon,
		PromoNama:         p.PromoNama,
		NominalPromo:      p.NominalPromo,
		PajakPersen:       p.PajakPersen,
		NilaiPajak:        p.NilaiPajak,
		FeePlatform:       p.FeePlatform,
		Pembulatan:        p.Pembulatan,
		TotalPenjualan:    p.TotalPenjualan,
		FinalTotal:        p.FinalTotal,
		MetodeBayar:       p.MetodeBayar,
		NominalDiterima:   p.NominalDiterima,
		Kembalian:         p.Kembalian,
		StatusPembayaran:  p.StatusPembayaran,
		Keterangan:        p.Keterangan,
		Details:           make([]penjualandto.PenjualanDetailResponse, 0),
	}

	if p.Pelanggan != nil {
		resp.PelangganNama = p.Pelanggan.Nama
		resp.PelangganHp = p.Pelanggan.NoHp
		resp.PelangganEmail = p.Pelanggan.Email
		resp.PelangganAlamat = p.Pelanggan.Alamat
	}

	// Tenant = nama perusahaan; cabang ditampilkan terpisah.
	if p.Perusahaan != nil {
		resp.TenantNama = p.Perusahaan.NamaPerusahaan
	}
	if p.Cabang != nil {
		resp.NamaCabang = p.Cabang.NamaCabang
		if resp.TenantNama == "" && p.Cabang.Perusahaan != nil {
			resp.TenantNama = p.Cabang.Perusahaan.NamaPerusahaan
		}
	}

	for _, d := range p.DetailList {
		kodeBarang := ""
		if d.Barang != nil {
			kodeBarang = d.Barang.KodeBarang
		}
		resp.Details = append(resp.Details, penjualandto.PenjualanDetailResponse{
			ID:                  d.ID,
			BarangID:            d.BarangID,
			KodeBarang:          kodeBarang,
			NamaBarangSnapshot:  d.NamaBarangSnapshot,
			Jumlah:              d.Jumlah,
			HargaBarangSnapshot: d.HargaBarangSnapshot,
			TotalHarga:          d.TotalHarga,
		})
	}

	return resp
}
