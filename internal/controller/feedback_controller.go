package controller

import (
	"strconv"

	feedbackdto "mitra-bengkel/internal/dto/feedback"
	"mitra-bengkel/internal/dto/response"
	"mitra-bengkel/internal/service"
	"mitra-bengkel/internal/util"

	"github.com/gofiber/fiber/v2"
)

type FeedbackController struct {
	feedbackService *service.FeedbackService
}

func NewFeedbackController(feedbackService *service.FeedbackService) *FeedbackController {
	return &FeedbackController{feedbackService: feedbackService}
}

// SubmitFeedback godoc
//
//	@Summary		Kirim feedback transaksi
//	@Description	Pelanggan menilai seluruh aspek layanan (rating 1-5 tiap kategori) untuk transaksi yang sudah selesai. Satu transaksi hanya bisa difeedback sekali.
//	@Tags			Feedback
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		feedback.SubmitFeedbackRequest	true	"Data feedback"
//	@Success		201	{object}	response.SwaggerMessageResponse
//	@Failure		400	{object}	response.SwaggerErrorResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Router			/api/feedback [post]
func (h *FeedbackController) SubmitFeedback(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal mengirim feedback", "User tidak terautentikasi"))
	}

	var req feedbackdto.SubmitFeedbackRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Payload tidak valid", err.Error()))
	}

	resp, err := h.feedbackService.SubmitFeedback(email, util.GetCurrentPerusahaanID(c), req)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(response.Success("Feedback berhasil dikirim", resp))
}

// GetFeedback godoc
//
//	@Summary		Detail feedback transaksi
//	@Description	Mengembalikan feedback pelanggan untuk sebuah transaksi: rating tiap aspek, komentar, status, dan balasan (tanggapan) cabang.
//	@Tags			Feedback
//	@Produce		json
//	@Security		BearerAuth
//	@Param			transaksiId	path		int	true	"ID transaksi"
//	@Success		200	{object}	response.SwaggerMessageResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Failure		404	{object}	response.SwaggerErrorResponse
//	@Router			/api/feedback/{transaksiId} [get]
func (h *FeedbackController) GetFeedback(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal mengambil feedback", "User tidak terautentikasi"))
	}

	transaksiID, err := strconv.ParseUint(c.Params("transaksiId", ""), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("transaksiId tidak valid", err.Error()))
	}

	resp, err := h.feedbackService.GetByTransaksi(email, util.GetCurrentPerusahaanID(c), transaksiID)
	if err != nil {
		return err
	}
	return c.JSON(response.Success("Berhasil mengambil feedback", resp))
}

// FeedbackExists godoc
//
//	@Summary		Cek status feedback transaksi
//	@Description	Mengembalikan apakah transaksi milik pelanggan sudah pernah difeedback.
//	@Tags			Feedback
//	@Produce		json
//	@Security		BearerAuth
//	@Param			transaksiId	query		int	true	"ID transaksi"
//	@Success		200	{object}	response.SwaggerMessageResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Router			/api/feedback/exists [get]
func (h *FeedbackController) FeedbackExists(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal memeriksa feedback", "User tidak terautentikasi"))
	}

	transaksiID, err := strconv.ParseUint(c.Query("transaksiId", ""), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("transaksiId tidak valid", err.Error()))
	}

	exists, err := h.feedbackService.FeedbackExists(email, util.GetCurrentPerusahaanID(c), transaksiID)
	if err != nil {
		return err
	}
	return c.JSON(response.Success("Berhasil memeriksa feedback", feedbackdto.FeedbackExistsResponse{Exists: exists}))
}
