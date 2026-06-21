package controller

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"mitra-bengkel/internal/dto/response"
	"mitra-bengkel/internal/model"
	"mitra-bengkel/internal/service"
	"mitra-bengkel/internal/util"
)

type ReminderController struct {
	reminderService *service.ReminderService
}

func NewReminderController(reminderService *service.ReminderService) *ReminderController {
	return &ReminderController{reminderService: reminderService}
}

// ListReminders godoc
//
//	@Summary		Reminder servis saya
//	@Description	Mengambil reminder servis aktif (OPEN) per komponen untuk kendaraan pelanggan yang sedang login
//	@Tags			Reminder
//	@Produce		json
//	@Security		BearerAuth
//	@Param			page	query		int	false	"Nomor halaman (default 1)"
//	@Param			limit	query		int	false	"Jumlah per halaman (default 10, maks 50)"
//	@Success		200	{object}	response.SwaggerMessageResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Router			/api/reminder [get]
func (h *ReminderController) ListReminders(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal mengambil reminder", "User tidak terautentikasi"))
	}

	page, err := strconv.Atoi(c.Query("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}
	limit, err := strconv.Atoi(c.Query("limit", "10"))
	if err != nil || limit < 1 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}

	resp, err := h.reminderService.ListReminders(email, util.GetCurrentPerusahaanID(c), page, limit)
	if err != nil {
		return err
	}
	return c.JSON(response.Success("Berhasil mengambil reminder", resp))
}

// MarkDone godoc
//
//	@Summary		Tandai reminder selesai
//	@Description	Menandai reminder (transaksi_barang) sebagai DONE — barang sudah diganti
//	@Tags			Reminder
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ID transaksi_barang"
//	@Success		200	{object}	response.SwaggerMessageResponse
//	@Failure		400	{object}	response.SwaggerErrorResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Router			/api/reminder/{id}/done [post]
func (h *ReminderController) MarkDone(c *fiber.Ctx) error {
	return h.updateStatus(c, model.StatusReminderDone, "Gagal menandai reminder selesai", "Reminder ditandai selesai")
}

// Dismiss godoc
//
//	@Summary		Abaikan reminder
//	@Description	Menandai reminder (transaksi_barang) sebagai DISMISS — diabaikan / sudah ditangani di luar bengkel
//	@Tags			Reminder
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ID transaksi_barang"
//	@Success		200	{object}	response.SwaggerMessageResponse
//	@Failure		400	{object}	response.SwaggerErrorResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Router			/api/reminder/{id}/dismiss [post]
func (h *ReminderController) Dismiss(c *fiber.Ctx) error {
	return h.updateStatus(c, model.StatusReminderDismiss, "Gagal mengabaikan reminder", "Reminder diabaikan")
}

func (h *ReminderController) updateStatus(c *fiber.Ctx, newStatus, failMsg, okMsg string) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error(failMsg, "User tidak terautentikasi"))
	}

	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("ID tidak valid", err.Error()))
	}

	if err := h.reminderService.UpdateStatus(email, util.GetCurrentPerusahaanID(c), id, newStatus); err != nil {
		return err
	}
	return c.JSON(response.SuccessNoData(okMsg))
}
