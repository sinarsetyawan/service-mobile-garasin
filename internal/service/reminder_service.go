package service

import (
	reminderdto "mitra-bengkel/internal/dto/reminder"
	"mitra-bengkel/internal/exception"
	"mitra-bengkel/internal/model"
	"mitra-bengkel/internal/repository"
)

type ReminderService struct {
	reminderRepo  *repository.ReminderRepository
	pelangganRepo *repository.PelangganRepository
	ppRepo        *repository.PelangganPerusahaanRepository
}

func NewReminderService(
	reminderRepo *repository.ReminderRepository,
	pelangganRepo *repository.PelangganRepository,
	ppRepo *repository.PelangganPerusahaanRepository,
) *ReminderService {
	return &ReminderService{
		reminderRepo:  reminderRepo,
		pelangganRepo: pelangganRepo,
		ppRepo:        ppRepo,
	}
}

// resolve maps a logged-in email to its pelanggan id, validating membership of
// the selected tenant when provided. Mirrors TransaksiService.resolve.
func (s *ReminderService) resolve(email string, selectedPerusahaanID *uint64) (pelangganID uint64, err error) {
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

// ListReminders returns a paginated page of the customer's active (OPEN) service
// reminders, one per replaced component (transaksi_barang row).
func (s *ReminderService) ListReminders(email string, selectedPerusahaanID *uint64, page, limit int) (*reminderdto.ReminderListResponse, error) {
	pelangganID, err := s.resolve(email, selectedPerusahaanID)
	if err != nil {
		return nil, err
	}

	offset := (page - 1) * limit
	list, total, err := s.reminderRepo.ListOpenByPelangganPaged(pelangganID, limit, offset)
	if err != nil {
		return nil, err
	}

	items := make([]reminderdto.ReminderResponse, 0, len(list))
	for i := range list {
		items = append(items, mapReminderToResponse(&list[i]))
	}

	return &reminderdto.ReminderListResponse{
		Items:   items,
		Page:    page,
		Limit:   limit,
		Total:   total,
		HasMore: int64(offset+len(items)) < total,
	}, nil
}

// UpdateStatus closes an OPEN reminder by setting it to DONE or DISMISS.
func (s *ReminderService) UpdateStatus(email string, selectedPerusahaanID *uint64, id uint64, newStatus string) error {
	if newStatus != model.StatusReminderDone && newStatus != model.StatusReminderDismiss {
		return exception.NewBusinessException("Status reminder tidak valid")
	}

	pelangganID, err := s.resolve(email, selectedPerusahaanID)
	if err != nil {
		return err
	}

	tb, err := s.reminderRepo.FindByIDAndPelanggan(id, pelangganID)
	if err != nil {
		return err
	}
	if tb == nil {
		return exception.NewResourceNotFoundException("Reminder tidak ditemukan")
	}
	if tb.StatusReminder != model.StatusReminderOpen {
		return exception.NewBusinessException("Reminder ini sudah tidak aktif")
	}

	tb.StatusReminder = newStatus
	return s.reminderRepo.Save(tb)
}

func mapReminderToResponse(tb *model.TransaksiBarang) reminderdto.ReminderResponse {
	resp := reminderdto.ReminderResponse{
		ID:              tb.ID,
		NamaBarang:      tb.NamaBarangSnapshot,
		KodeBarang:      tb.KodeBarang,
		KmService:       tb.KmService,
		KmReminder:      tb.KmReminder,
		TanggalService:  tb.TanggalService,
		TanggalReminder: tb.TanggalReminder,
		StatusReminder:  tb.StatusReminder,
	}

	if tb.Barang != nil {
		if tb.Barang.NamaBarang != "" {
			resp.NamaBarang = tb.Barang.NamaBarang
		}
		resp.IntervalKm = tb.Barang.IntervalKm
		resp.IntervalBulan = tb.Barang.IntervalBulan
	}

	if tb.Kendaraan != nil {
		resp.Vehicle = reminderdto.ReminderVehicle{
			Merk:      tb.Kendaraan.Merk,
			Tipe:      tb.Kendaraan.Tipe,
			PlatNomor: tb.Kendaraan.NomorPolisi,
			Tahun:     tb.Kendaraan.Tahun,
		}
		km := tb.Kendaraan.KilometerTerakhir
		resp.KmTerakhir = &km
	}

	return resp
}
