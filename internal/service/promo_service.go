package service

import (
	promodto "mitra-bengkel/internal/dto/promo"
	"mitra-bengkel/internal/exception"
	"mitra-bengkel/internal/model"
	"mitra-bengkel/internal/repository"
)

type PromoService struct {
	promoRepo     *repository.PromoRepository
	cabangRepo    *repository.CabangRepository
	pelangganRepo *repository.PelangganRepository
	ppRepo        *repository.PelangganPerusahaanRepository
}

func NewPromoService(
	promoRepo *repository.PromoRepository,
	cabangRepo *repository.CabangRepository,
	pelangganRepo *repository.PelangganRepository,
	ppRepo *repository.PelangganPerusahaanRepository,
) *PromoService {
	return &PromoService{
		promoRepo:     promoRepo,
		cabangRepo:    cabangRepo,
		pelangganRepo: pelangganRepo,
		ppRepo:        ppRepo,
	}
}

// resolve maps a logged-in email to its active perusahaan id, validating
// membership of the selected tenant when provided. Mirrors BookingService.resolve.
func (s *PromoService) resolve(email string, selectedPerusahaanID *uint64) (perusahaanID uint64, err error) {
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
		return pp.PerusahaanID, nil
	}

	pp, err := s.ppRepo.FindFirstByPelangganID(pelanggan.ID)
	if err != nil {
		return 0, err
	}
	if pp == nil {
		return 0, exception.NewBusinessException("Pelanggan belum terhubung dengan bengkel manapun")
	}
	return pp.PerusahaanID, nil
}

// ListPromo returns a paginated page of the active promos for the customer's
// tenant. When cabangID is provided the result is narrowed to that cabang (plus
// promos that apply to all cabang); the cabang must belong to the tenant.
func (s *PromoService) ListPromo(email string, selectedPerusahaanID *uint64, cabangID *uint64, search string, page, perPage int) (*promodto.PromoListResponse, error) {
	perusahaanID, err := s.resolve(email, selectedPerusahaanID)
	if err != nil {
		return nil, err
	}

	if cabangID != nil {
		cabang, err := s.cabangRepo.FindByIDAndPerusahaanID(*cabangID, perusahaanID)
		if err != nil {
			return nil, err
		}
		if cabang == nil {
			return nil, exception.NewBusinessException("Cabang tidak ditemukan pada tenant ini")
		}
	}

	offset := (page - 1) * perPage
	list, total, err := s.promoRepo.ListActiveByPerusahaan(perusahaanID, cabangID, search, perPage, offset)
	if err != nil {
		return nil, err
	}

	items := make([]promodto.PromoResponse, 0, len(list))
	for i := range list {
		items = append(items, mapPromoToResponse(&list[i]))
	}

	totalPages := 0
	if perPage > 0 {
		totalPages = int((total + int64(perPage) - 1) / int64(perPage))
	}

	return &promodto.PromoListResponse{
		Data:        items,
		CurrentPage: page,
		PerPage:     perPage,
		TotalPages:  totalPages,
		TotalItems:  total,
		HasNext:     int64(offset+len(items)) < total,
		HasPrevious: page > 1,
	}, nil
}

func mapPromoToResponse(p *model.Promo) promodto.PromoResponse {
	resp := promodto.PromoResponse{
		ID:             p.ID,
		Kode:           p.Kode,
		Nama:           p.Nama,
		Deskripsi:      p.Deskripsi,
		PromoKind:      p.PromoKind,
		CabangID:       p.CabangID,
		TanggalMulai:   p.TanggalMulai,
		TanggalSelesai: p.TanggalSelesai,
		Kuota:          p.Kuota,
		KuotaTerpakai:  p.KuotaTerpakai,
		Status:         p.Status,
		Targets:        make([]promodto.PromoTargetDto, 0, len(p.Targets)),
		Rules:          make([]promodto.PromoRuleDto, 0, len(p.Rules)),
		Benefits:       make([]promodto.PromoBenefitDto, 0, len(p.Benefits)),
	}

	if p.Cabang != nil {
		nama := p.Cabang.NamaCabang
		resp.NamaCabang = &nama
	}

	for _, t := range p.Targets {
		resp.Targets = append(resp.Targets, promodto.PromoTargetDto{
			TargetType: t.TargetType,
			TargetID:   t.TargetID,
		})
	}
	for _, r := range p.Rules {
		resp.Rules = append(resp.Rules, promodto.PromoRuleDto{
			RuleType:  r.RuleType,
			Operator:  r.Operator,
			RuleValue: r.RuleValue,
		})
	}
	for _, b := range p.Benefits {
		resp.Benefits = append(resp.Benefits, promodto.PromoBenefitDto{
			BenefitType:  b.BenefitType,
			BenefitValue: b.BenefitValue,
			TargetType:   b.TargetType,
			TargetID:     b.TargetID,
		})
	}

	return resp
}
