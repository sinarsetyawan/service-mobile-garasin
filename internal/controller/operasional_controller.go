package controller

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"mitra-bengkel/internal/dto/response"
	"mitra-bengkel/internal/util"
)

// GetOperasionalBengkel godoc
//
//	@Summary		Jadwal operasional cabang
//	@Description	Mengambil jadwal operasional harian (Senin-Minggu) sebuah cabang milik perusahaan pelanggan
//	@Tags			Booking
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ID Cabang"
//	@Success		200	{object}	response.SwaggerMessageResponse
//	@Failure		400	{object}	response.SwaggerErrorResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Router			/api/booking/bengkel/{id}/operasional [get]
func (h *BookingController) GetOperasionalBengkel(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal mengambil jadwal operasional", "User tidak terautentikasi"))
	}

	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("ID tidak valid", err.Error()))
	}

	resp, err := h.bookingService.GetOperasionalByCabang(email, util.GetCurrentPerusahaanID(c), id)
	if err != nil {
		return err
	}
	return c.JSON(response.Success("Berhasil mengambil jadwal operasional", resp))
}

// GetOperasionalKhususBengkel godoc
//
//	@Summary		Hari libur khusus cabang
//	@Description	Mengambil daftar tanggal libur khusus sebuah cabang milik perusahaan pelanggan
//	@Tags			Booking
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ID Cabang"
//	@Success		200	{object}	response.SwaggerMessageResponse
//	@Failure		400	{object}	response.SwaggerErrorResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Router			/api/booking/bengkel/{id}/operasional-khusus [get]
func (h *BookingController) GetOperasionalKhususBengkel(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal mengambil libur khusus", "User tidak terautentikasi"))
	}

	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("ID tidak valid", err.Error()))
	}

	resp, err := h.bookingService.GetOperasionalKhususByCabang(email, util.GetCurrentPerusahaanID(c), id)
	if err != nil {
		return err
	}
	return c.JSON(response.Success("Berhasil mengambil libur khusus", resp))
}
