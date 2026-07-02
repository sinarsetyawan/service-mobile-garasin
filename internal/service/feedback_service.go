package service

import (
	feedbackdto "mitra-bengkel/internal/dto/feedback"
	"mitra-bengkel/internal/exception"
	"mitra-bengkel/internal/model"
	"mitra-bengkel/internal/repository"
)

type FeedbackService struct {
	feedbackRepo  *repository.FeedbackRepository
	transaksiRepo *repository.TransaksiRepository
	pelangganRepo *repository.PelangganRepository
	ppRepo        *repository.PelangganPerusahaanRepository
}

func NewFeedbackService(
	feedbackRepo *repository.FeedbackRepository,
	transaksiRepo *repository.TransaksiRepository,
	pelangganRepo *repository.PelangganRepository,
	ppRepo *repository.PelangganPerusahaanRepository,
) *FeedbackService {
	return &FeedbackService{
		feedbackRepo:  feedbackRepo,
		transaksiRepo: transaksiRepo,
		pelangganRepo: pelangganRepo,
		ppRepo:        ppRepo,
	}
}

// resolve maps a logged-in email to its pelanggan id, validating membership of
// the selected tenant when provided. Mirrors TransaksiService.resolve.
func (s *FeedbackService) resolve(email string, selectedPerusahaanID *uint64) (pelangganID uint64, err error) {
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

// SubmitFeedback membuat feedback untuk transaksi yang sudah selesai milik
// pelanggan. Menilai seluruh aspek sekaligus (satu baris per kategori).
func (s *FeedbackService) SubmitFeedback(email string, selectedPerusahaanID *uint64, req feedbackdto.SubmitFeedbackRequest) (*feedbackdto.FeedbackResponse, error) {
	pelangganID, err := s.resolve(email, selectedPerusahaanID)
	if err != nil {
		return nil, err
	}

	if req.TransaksiID == 0 {
		return nil, exception.NewBusinessException("transaksiId wajib diisi")
	}

	t, err := s.transaksiRepo.FindByIDAndPelanggan(req.TransaksiID, pelangganID)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, exception.NewResourceNotFoundException("Transaksi tidak ditemukan")
	}
	if t.StatusServis != model.StatusServisSelesai {
		return nil, exception.NewBusinessException("Feedback hanya dapat diberikan untuk transaksi yang sudah selesai")
	}
	if t.CabangID == nil {
		return nil, exception.NewBusinessException("Transaksi tidak memiliki cabang yang valid")
	}

	exists, err := s.feedbackRepo.ExistsByTransaksi(t.ID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, exception.NewBusinessException("Feedback untuk transaksi ini sudah pernah dikirim")
	}

	ratingByKategori, err := validateRatings(req.Ratings)
	if err != nil {
		return nil, err
	}

	komentar := normalizeKomentar(req.Komentar)

	rows := make([]model.Feedback, 0, len(model.FeedbackKategoriAll))
	for _, kategori := range model.FeedbackKategoriAll {
		rows = append(rows, model.Feedback{
			TransaksiID:  t.ID,
			PelangganID:  pelangganID,
			CabangID:     *t.CabangID,
			PerusahaanID: t.PerusahaanID,
			Rating:       ratingByKategori[kategori],
			Kategori:     kategori,
			Komentar:     komentar,
			Status:       model.FeedbackStatusOpen,
		})
	}

	if err := s.feedbackRepo.CreateAll(rows); err != nil {
		return nil, err
	}

	return buildFeedbackResponse(t.ID, komentar, model.FeedbackStatusOpen, ratingByKategori), nil
}

// FeedbackExists memberi tahu app apakah transaksi milik pelanggan sudah difeedback.
func (s *FeedbackService) FeedbackExists(email string, selectedPerusahaanID *uint64, transaksiID uint64) (bool, error) {
	pelangganID, err := s.resolve(email, selectedPerusahaanID)
	if err != nil {
		return false, err
	}
	t, err := s.transaksiRepo.FindByIDAndPelanggan(transaksiID, pelangganID)
	if err != nil {
		return false, err
	}
	if t == nil {
		return false, exception.NewResourceNotFoundException("Transaksi tidak ditemukan")
	}
	return s.feedbackRepo.ExistsByTransaksi(transaksiID)
}

// GetByTransaksi mengembalikan feedback (rating tiap aspek + komentar + balasan
// cabang + status) milik pelanggan untuk sebuah transaksi.
func (s *FeedbackService) GetByTransaksi(email string, selectedPerusahaanID *uint64, transaksiID uint64) (*feedbackdto.FeedbackResponse, error) {
	pelangganID, err := s.resolve(email, selectedPerusahaanID)
	if err != nil {
		return nil, err
	}
	t, err := s.transaksiRepo.FindByIDAndPelanggan(transaksiID, pelangganID)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, exception.NewResourceNotFoundException("Transaksi tidak ditemukan")
	}
	rows, err := s.feedbackRepo.ListByTransaksi(transaksiID)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, exception.NewResourceNotFoundException("Belum ada feedback untuk transaksi ini")
	}
	return buildResponseFromRows(transaksiID, rows), nil
}

// buildResponseFromRows menyusun response dari baris DB (dipakai saat membaca
// feedback yang sudah tersimpan, termasuk balasan cabang).
func buildResponseFromRows(transaksiID uint64, rows []model.Feedback) *feedbackdto.FeedbackResponse {
	ratingByKategori := make(map[string]int, len(rows))
	total := 0
	for _, f := range rows {
		ratingByKategori[f.Kategori] = f.Rating
		total += f.Rating
	}
	ratings := make([]feedbackdto.FeedbackRatingDto, 0, len(model.FeedbackKategoriAll))
	for _, kategori := range model.FeedbackKategoriAll {
		ratings = append(ratings, feedbackdto.FeedbackRatingDto{Kategori: kategori, Rating: ratingByKategori[kategori]})
	}
	avg := 0.0
	if len(rows) > 0 {
		avg = float64(total) / float64(len(rows))
	}
	first := rows[0]
	return &feedbackdto.FeedbackResponse{
		TransaksiID: transaksiID,
		Komentar:    first.Komentar,
		Balasan:     first.Balasan,
		Status:      first.Status,
		AvgRating:   avg,
		CreatedAt:   first.CreatedAt,
		Ratings:     ratings,
	}
}

// validateRatings memastikan keempat aspek dinilai (1-5) tepat satu kali.
func validateRatings(inputs []feedbackdto.FeedbackRatingInput) (map[string]int, error) {
	result := make(map[string]int)
	valid := make(map[string]bool, len(model.FeedbackKategoriAll))
	for _, k := range model.FeedbackKategoriAll {
		valid[k] = true
	}
	for _, in := range inputs {
		if !valid[in.Kategori] {
			return nil, exception.NewBusinessException("Kategori feedback tidak dikenal: " + in.Kategori)
		}
		if in.Rating < 1 || in.Rating > 5 {
			return nil, exception.NewBusinessException("Rating harus antara 1 sampai 5")
		}
		if _, dup := result[in.Kategori]; dup {
			return nil, exception.NewBusinessException("Kategori ganda: " + in.Kategori)
		}
		result[in.Kategori] = in.Rating
	}
	if len(result) != len(model.FeedbackKategoriAll) {
		return nil, exception.NewBusinessException("Seluruh aspek layanan wajib dinilai")
	}
	return result, nil
}

func normalizeKomentar(komentar *string) *string {
	if komentar == nil {
		return nil
	}
	trimmed := *komentar
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func buildFeedbackResponse(transaksiID uint64, komentar *string, status string, ratingByKategori map[string]int) *feedbackdto.FeedbackResponse {
	ratings := make([]feedbackdto.FeedbackRatingDto, 0, len(model.FeedbackKategoriAll))
	total := 0
	for _, kategori := range model.FeedbackKategoriAll {
		r := ratingByKategori[kategori]
		total += r
		ratings = append(ratings, feedbackdto.FeedbackRatingDto{Kategori: kategori, Rating: r})
	}
	avg := 0.0
	if len(ratings) > 0 {
		avg = float64(total) / float64(len(ratings))
	}
	return &feedbackdto.FeedbackResponse{
		TransaksiID: transaksiID,
		Komentar:    komentar,
		Status:      status,
		AvgRating:   avg,
		Ratings:     ratings,
	}
}
