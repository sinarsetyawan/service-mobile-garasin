package controller

import (
	"log"

	"github.com/gofiber/fiber/v2"
	antrianDto "mitra-bengkel/internal/dto/antrian"
	"mitra-bengkel/internal/dto/response"
	"mitra-bengkel/internal/service"
	"mitra-bengkel/internal/util"
)

type AntrianController struct {
	antrianService *service.AntrianService
}

func NewAntrianController(antrianService *service.AntrianService) *AntrianController {
	return &AntrianController{antrianService: antrianService}
}

// GetCurrentAntrian godoc
//
//	@Summary		Antrian aktif saya
//	@Description	Mengambil antrian aktif milik pelanggan yang sedang login beserta posisi dan estimasi waktu tunggu
//	@Tags			Antrian
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	response.SwaggerMessageResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Failure		404	{object}	response.SwaggerErrorResponse
//	@Router			/api/antrian/current [get]
func (h *AntrianController) GetCurrentAntrian(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal mengambil antrian", "User tidak terautentikasi"))
	}

	resp, err := h.antrianService.GetCurrentAntrian(email)
	if err != nil {
		return err
	}
	return c.JSON(response.Success("Berhasil mengambil antrian", resp))
}

// GetAntrianHistory godoc
//
//	@Summary		Riwayat antrian saya
//	@Description	Mengambil riwayat antrian (status selesai/dilewati/dibatalkan) milik pelanggan yang sedang login, maksimal 7 data terbaru tanpa paging
//	@Tags			Antrian
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	response.SwaggerMessageResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Router			/api/antrian/history [get]
func (h *AntrianController) GetAntrianHistory(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal mengambil riwayat antrian", "User tidak terautentikasi"))
	}

	resp, err := h.antrianService.GetAntrianHistory(email)
	if err != nil {
		return err
	}
	return c.JSON(response.Success("Berhasil mengambil riwayat antrian", resp))
}

// CreateAntrian godoc
//
//	@Summary		Daftar antrian baru
//	@Description	Mendaftarkan antrian baru untuk pelanggan yang sedang login. Nomor antrian di-generate otomatis per hari per bengkel.
//	@Tags			Antrian
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		antrian.CreateAntrianRequest	true	"Data antrian"
//	@Success		201		{object}	response.SwaggerMessageResponse
//	@Failure		400		{object}	response.SwaggerErrorResponse
//	@Failure		401		{object}	response.SwaggerErrorResponse
//	@Router			/api/antrian [post]
func (h *AntrianController) CreateAntrian(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal membuat antrian", "User tidak terautentikasi"))
	}

	var req antrianDto.CreateAntrianRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Body tidak valid", err.Error()))
	}
	if err := util.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validasi gagal", err.Error()))
	}

	log.Printf("[antrian] create request: cabang=%d", req.CabangID)
	resp, err := h.antrianService.CreateAntrian(email, req)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(response.Success("Berhasil mendaftar antrian", resp))
}
