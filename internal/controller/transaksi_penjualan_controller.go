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

type PenjualanController struct {
	penjualanService *service.PenjualanService
}

func NewPenjualanController(penjualanService *service.PenjualanService) *PenjualanController {
	return &PenjualanController{penjualanService: penjualanService}
}

// ListPenjualan godoc
//
//	@Summary		Riwayat penjualan saya
//	@Description	Mengambil riwayat penjualan (pembelian) milik pelanggan yang sedang login dengan pagination
//	@Tags			Penjualan
//	@Produce		json
//	@Security		BearerAuth
//	@Param			status	query		string	false	"Filter status_pembayaran (kosong = semua)"
//	@Param			page	query		int		false	"Nomor halaman (default 1)"
//	@Param			perPage	query		int		false	"Jumlah per halaman (default 10, maks 50)"
//	@Param			q	query		string	false	"Cari berdasarkan no faktur"
//	@Param			startDate	query		string	false	"Filter tanggal mulai (YYYY-MM-DD)"
//	@Param			endDate	query		string	false	"Filter tanggal sampai (YYYY-MM-DD)"
//	@Success		200	{object}	response.SwaggerMessageResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Router			/api/penjualan [get]
func (h *PenjualanController) ListPenjualan(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal mengambil penjualan", "User tidak terautentikasi"))
	}

	status := c.Query("status", "")

	page, err := strconv.Atoi(c.Query("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}
	perPage, err := strconv.Atoi(c.Query("perPage", "10"))
	if err != nil || perPage < 1 {
		perPage = 10
	}
	if perPage > 50 {
		perPage = 50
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

	resp, err := h.penjualanService.ListPenjualan(email, util.GetCurrentPerusahaanID(c), status, page, perPage, q, startDate, endDate)
	if err != nil {
		return err
	}
	return c.JSON(response.Success("Berhasil mengambil riwayat penjualan", resp))
}
