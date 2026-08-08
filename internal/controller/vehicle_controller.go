package controller

import (
	"github.com/gofiber/fiber/v2"
	"mitra-bengkel/internal/dto/response"
	"mitra-bengkel/internal/service"
	"mitra-bengkel/internal/util"
)

type VehicleController struct {
	vehicleService *service.VehicleService
}

func NewVehicleController(vehicleService *service.VehicleService) *VehicleController {
	return &VehicleController{vehicleService: vehicleService}
}

// ListMyVehicles godoc
//
//	@Summary		Kendaraan saya
//	@Description	Mengambil daftar kendaraan aktif milik pelanggan yang sedang login (pelanggan-scoped; keanggotaan tenant diverifikasi)
//	@Tags			Kendaraan
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	response.SwaggerMessageResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Router			/api/kendaraan [get]
func (h *VehicleController) ListMyVehicles(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal mengambil kendaraan", "User tidak terautentikasi"))
	}

	resp, err := h.vehicleService.ListMyVehicles(email, util.GetCurrentPerusahaanID(c))
	if err != nil {
		return err
	}
	return c.JSON(response.Success("Berhasil mengambil kendaraan", resp))
}
