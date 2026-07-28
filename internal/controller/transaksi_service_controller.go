package controller

import (
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"mitra-bengkel/internal/dto/response"
	"mitra-bengkel/internal/service"
	"mitra-bengkel/internal/util"
)

type TransaksiController struct {
	transaksiService *service.TransaksiService
}

func NewTransaksiController(transaksiService *service.TransaksiService) *TransaksiController {
	return &TransaksiController{transaksiService: transaksiService}
}

// ListTransaksi godoc
//
//	@Summary		Riwayat transaksi service saya
//	@Description	Mengambil transaksi service milik pelanggan yang sedang login (paginasi per grup status)
//	@Tags			Transaksi
//	@Produce		json
//	@Security		BearerAuth
//	@Param			status	query		string	false	"Grup status: history (default) atau active"
//	@Param			page	query		int		false	"Nomor halaman (default 1)"
//	@Param			limit	query		int		false	"Jumlah per halaman (default 10, maks 50)"
//	@Param			q	query		string	false	"Cari berdasarkan kode transaksi"
//	@Param			startDate	query		string	false	"Filter tanggal servis mulai (YYYY-MM-DD)"
//	@Param			endDate	query		string	false	"Filter tanggal servis sampai (YYYY-MM-DD)"
//	@Success		200	{object}	response.SwaggerMessageResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Router			/api/transaksi [get]
func (h *TransaksiController) ListTransaksi(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal mengambil transaksi", "User tidak terautentikasi"))
	}

	status := c.Query("status", "history")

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

	q := strings.TrimSpace(c.Query("q", ""))
	var startDate, endDate *time.Time
	if v := c.Query("startDate", ""); v != "" {
		if t, err := time.Parse("2006-01-02", v); err == nil {
			startDate = &t
		}
	}
	if v := c.Query("endDate", ""); v != "" {
		if t, err := time.Parse("2006-01-02", v); err == nil {
			end := t.Add(24*time.Hour - time.Second)
			endDate = &end
		}
	}

	resp, err := h.transaksiService.ListTransaksi(email, util.GetCurrentPerusahaanID(c), status, page, limit, q, startDate, endDate)
	if err != nil {
		return err
	}
	return c.JSON(response.Success("Berhasil mengambil riwayat transaksi", resp))
}

// GetTransaksiByID godoc
//
//	@Summary		Detail transaksi service
//	@Description	Mengambil detail transaksi service milik pelanggan yang sedang login
//	@Tags			Transaksi
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ID Transaksi"
//	@Success		200	{object}	response.SwaggerMessageResponse
//	@Failure		400	{object}	response.SwaggerErrorResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Router			/api/transaksi/{id} [get]
func (h *TransaksiController) GetTransaksiByID(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal mengambil transaksi", "User tidak terautentikasi"))
	}

	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("ID tidak valid", err.Error()))
	}

	resp, err := h.transaksiService.GetTransaksiByID(email, util.GetCurrentPerusahaanID(c), id)
	if err != nil {
		return err
	}
	return c.JSON(response.Success("Berhasil mengambil transaksi", resp))
}
