package service

import (
	kendaraandto "mitra-bengkel/internal/dto/kendaraan"
	"mitra-bengkel/internal/exception"
	"mitra-bengkel/internal/model"
	"mitra-bengkel/internal/repository"
)

type VehicleService struct {
	kendaraanRepo *repository.KendaraanRepository
	pelangganRepo *repository.PelangganRepository
	ppRepo        *repository.PelangganPerusahaanRepository
}

func NewVehicleService(
	kendaraanRepo *repository.KendaraanRepository,
	pelangganRepo *repository.PelangganRepository,
	ppRepo *repository.PelangganPerusahaanRepository,
) *VehicleService {
	return &VehicleService{
		kendaraanRepo: kendaraanRepo,
		pelangganRepo: pelangganRepo,
		ppRepo:        ppRepo,
	}
}

func (s *VehicleService) resolve(email string, selectedPerusahaanID *uint64) (pelangganID uint64, perusahaanID uint64, err error) {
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

// ListMyVehicles returns active vehicles for the logged-in customer. Membership
// in the selected tenant is verified; vehicles are listed pelanggan-scoped (all
// kendaraan rows for that customer, any perusahaan_id).
func (s *VehicleService) ListMyVehicles(email string, selectedPerusahaanID *uint64) ([]kendaraandto.VehicleResponse, error) {
	pelangganID, _, err := s.resolve(email, selectedPerusahaanID)
	if err != nil {
		return nil, err
	}

	list, err := s.kendaraanRepo.ListByPelanggan(pelangganID)
	if err != nil {
		return nil, err
	}

	resp := make([]kendaraandto.VehicleResponse, 0, len(list))
	for i := range list {
		resp = append(resp, mapKendaraanToResponse(&list[i]))
	}
	return resp, nil
}

func mapKendaraanToResponse(k *model.Kendaraan) kendaraandto.VehicleResponse {
	return kendaraandto.VehicleResponse{
		ID:         k.ID,
		PlatNomor:  k.NomorPolisi,
		Merk:       k.Merk,
		Tipe:       k.Tipe,
		Tahun:      k.Tahun,
		KmTerakhir: k.KilometerTerakhir,
		CreatedAt:  k.CreatedAt,
	}
}
