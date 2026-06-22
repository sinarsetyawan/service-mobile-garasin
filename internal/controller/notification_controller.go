package controller

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	notificationdto "mitra-bengkel/internal/dto/notification"
	"mitra-bengkel/internal/dto/response"
	"mitra-bengkel/internal/service"
	"mitra-bengkel/internal/util"
)

type NotificationController struct {
	notificationService *service.NotificationService
}

func NewNotificationController(notificationService *service.NotificationService) *NotificationController {
	return &NotificationController{notificationService: notificationService}
}

// List godoc
//
//	@Summary		Histori notifikasi saya
//	@Description	Daftar histori notifikasi (mis. antrian) untuk pelanggan yang sedang login, terbaru dulu
//	@Tags			Notification
//	@Produce		json
//	@Security		BearerAuth
//	@Param			page	query		int	false	"Nomor halaman (default 1)"
//	@Param			limit	query		int	false	"Jumlah per halaman (default 20, maks 50)"
//	@Success		200	{object}	response.SwaggerMessageResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Router			/api/notification [get]
func (h *NotificationController) List(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal mengambil notifikasi", "User tidak terautentikasi"))
	}

	page, err := strconv.Atoi(c.Query("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}
	limit, err := strconv.Atoi(c.Query("limit", "20"))
	if err != nil || limit < 1 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}

	resp, err := h.notificationService.List(email, page, limit)
	if err != nil {
		return err
	}
	return c.JSON(response.Success("Berhasil mengambil notifikasi", resp))
}

// UnreadCount godoc
//
//	@Summary		Jumlah notifikasi belum dibaca
//	@Tags			Notification
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	response.SwaggerMessageResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Router			/api/notification/unread-count [get]
func (h *NotificationController) UnreadCount(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal mengambil jumlah belum dibaca", "User tidak terautentikasi"))
	}

	count, err := h.notificationService.UnreadCount(email)
	if err != nil {
		return err
	}
	return c.JSON(response.Success("Berhasil mengambil jumlah belum dibaca", fiber.Map{"unreadCount": count}))
}

// MarkRead godoc
//
//	@Summary		Tandai notifikasi sudah dibaca
//	@Tags			Notification
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ID notifikasi"
//	@Success		200	{object}	response.SwaggerMessageResponse
//	@Failure		400	{object}	response.SwaggerErrorResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Router			/api/notification/{id}/read [put]
func (h *NotificationController) MarkRead(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal menandai notifikasi", "User tidak terautentikasi"))
	}

	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("ID tidak valid", err.Error()))
	}

	if err := h.notificationService.MarkRead(email, id); err != nil {
		return err
	}
	return c.JSON(response.SuccessNoData("Notifikasi ditandai sudah dibaca"))
}

// RegisterDeviceToken godoc
//
//	@Summary		Daftarkan/replace FCM device token
//	@Description	Menyimpan device token pelanggan untuk push FCM (satu device aktif per pelanggan)
//	@Tags			Notification
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		notification.DeviceTokenRequest	true	"Device token"
//	@Success		200	{object}	response.SwaggerMessageResponse
//	@Failure		400	{object}	response.SwaggerErrorResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Router			/api/notification/device-token [post]
func (h *NotificationController) RegisterDeviceToken(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal menyimpan device token", "User tidak terautentikasi"))
	}

	var req notificationdto.DeviceTokenRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Body tidak valid", err.Error()))
	}
	if req.DeviceToken == "" {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("deviceToken wajib diisi", "deviceToken kosong"))
	}

	if err := h.notificationService.RegisterDeviceToken(email, req.DeviceToken, req.DeviceType); err != nil {
		return err
	}
	return c.JSON(response.SuccessNoData("Device token tersimpan"))
}

// ClearDeviceToken godoc
//
//	@Summary		Hapus FCM device token
//	@Description	Mengosongkan device token pelanggan (mis. saat logout)
//	@Tags			Notification
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	response.SwaggerMessageResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Router			/api/notification/device-token [delete]
func (h *NotificationController) ClearDeviceToken(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal menghapus device token", "User tidak terautentikasi"))
	}

	if err := h.notificationService.ClearDeviceToken(email); err != nil {
		return err
	}
	return c.JSON(response.SuccessNoData("Device token dihapus"))
}
