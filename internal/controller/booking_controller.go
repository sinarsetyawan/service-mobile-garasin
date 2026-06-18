package controller

import (
	"log"
	"strconv"

	"github.com/gofiber/fiber/v2"
	bookingdto "mitra-bengkel/internal/dto/booking"
	"mitra-bengkel/internal/dto/response"
	"mitra-bengkel/internal/service"
	"mitra-bengkel/internal/util"
)

type BookingController struct {
	bookingService *service.BookingService
}

func NewBookingController(bookingService *service.BookingService) *BookingController {
	return &BookingController{bookingService: bookingService}
}

// ListBengkel godoc
//
//	@Summary		Daftar bengkel
//	@Description	Mengambil daftar bengkel (cabang) milik perusahaan pelanggan
//	@Tags			Booking
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	response.SwaggerMessageResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Router			/api/booking/bengkel [get]
func (h *BookingController) ListBengkel(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal mengambil bengkel", "User tidak terautentikasi"))
	}

	resp, err := h.bookingService.ListBengkel(email, util.GetCurrentPerusahaanID(c))
	if err != nil {
		return err
	}
	return c.JSON(response.Success("Berhasil mengambil daftar bengkel", resp))
}

// ListBookings godoc
//
//	@Summary		Daftar booking saya
//	@Description	Mengambil semua booking milik pelanggan yang sedang login
//	@Tags			Booking
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	response.SwaggerMessageResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Router			/api/booking [get]
func (h *BookingController) ListBookings(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal mengambil booking", "User tidak terautentikasi"))
	}

	resp, err := h.bookingService.ListBookings(email, util.GetCurrentPerusahaanID(c))
	if err != nil {
		return err
	}
	return c.JSON(response.Success("Berhasil mengambil daftar booking", resp))
}

// CreateBooking godoc
//
//	@Summary		Buat booking baru
//	@Description	Membuat booking service baru pada bengkel dan tanggal yang dipilih
//	@Tags			Booking
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		booking.CreateBookingRequest	true	"Data booking"
//	@Success		201		{object}	response.SwaggerMessageResponse
//	@Failure		400		{object}	response.SwaggerErrorResponse
//	@Failure		401		{object}	response.SwaggerErrorResponse
//	@Router			/api/booking [post]
func (h *BookingController) CreateBooking(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal membuat booking", "User tidak terautentikasi"))
	}

	var req bookingdto.CreateBookingRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Body tidak valid", err.Error()))
	}
	if err := util.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validasi gagal", err.Error()))
	}

	log.Printf("[booking] create request: cabang=%d tanggal=%s", req.CabangID, req.TanggalBooking)
	resp, err := h.bookingService.CreateBooking(email, util.GetCurrentPerusahaanID(c), req)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(response.Success("Berhasil membuat booking", resp))
}

// CancelBooking godoc
//
//	@Summary		Batalkan booking
//	@Description	Membatalkan booking milik pelanggan yang sedang login
//	@Tags			Booking
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ID Booking"
//	@Success		200	{object}	response.SwaggerMessageResponse
//	@Failure		400	{object}	response.SwaggerErrorResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Router			/api/booking/{id}/cancel [post]
func (h *BookingController) CancelBooking(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal membatalkan booking", "User tidak terautentikasi"))
	}

	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("ID tidak valid", err.Error()))
	}

	if err := h.bookingService.CancelBooking(email, util.GetCurrentPerusahaanID(c), id); err != nil {
		return err
	}
	return c.JSON(response.SuccessNoData("Berhasil membatalkan booking"))
}
