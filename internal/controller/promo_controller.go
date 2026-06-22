package controller

import (
	"strconv"

	"mitra-bengkel/internal/dto/response"
	"mitra-bengkel/internal/service"
	"mitra-bengkel/internal/util"

	"github.com/gofiber/fiber/v2"
)

type PromoController struct {
	promoService *service.PromoService
}

func NewPromoController(promoService *service.PromoService) *PromoController {
	return &PromoController{promoService: promoService}
}

// ListPromo godoc
//
//	@Summary		Daftar promo aktif
//	@Description	Mengambil promo aktif milik perusahaan pelanggan. Hanya promo berstatus aktif, dalam periode berlaku, dan kuota masih tersisa. Filter cabangId opsional (promo cabang tsb + promo semua cabang).
//	@Tags			Promo
//	@Produce		json
//	@Security		BearerAuth
//	@Param			cabangId	query		int		false	"Filter cabang (kosong = semua promo tenant)"
//	@Param			search		query		string	false	"Cari berdasarkan nama / kode"
//	@Param			page		query		int		false	"Nomor halaman (default 1)"
//	@Param			perPage		query		int		false	"Jumlah per halaman (default 10, maks 50)"
//	@Success		200	{object}	response.SwaggerMessageResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Router			/api/promo [get]
func (h *PromoController) ListPromo(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal mengambil promo", "User tidak terautentikasi"))
	}

	search := c.Query("search", "")

	var cabangID *uint64
	if raw := c.Query("cabangId", ""); raw != "" {
		id, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(response.Error("cabangId tidak valid", err.Error()))
		}
		cabangID = &id
	}

	page, err := strconv.Atoi(c.Query("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}
	perPage, err := strconv.Atoi(c.Query("perPage", "2"))
	if err != nil || perPage < 1 {
		perPage = 10
	}
	if perPage > 50 {
		perPage = 50
	}

	resp, err := h.promoService.ListPromo(email, util.GetCurrentPerusahaanID(c), cabangID, search, page, perPage)
	if err != nil {
		return err
	}
	return c.JSON(response.Success("Berhasil mengambil data promo", resp))
}
