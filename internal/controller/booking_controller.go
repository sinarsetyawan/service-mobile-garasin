package controller

import (
	"log"
	"strconv"
	"strings"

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

// ListBengkelNearby godoc
//
//	@Summary		Daftar bengkel terdekat
//	@Description	Mengambil daftar bengkel (cabang) lintas tenant, diurutkan dari yang terdekat ke lokasi yang diberikan
//	@Tags			Booking
//	@Produce		json
//	@Security		BearerAuth
//	@Param			lat	query		number	true	"Latitude lokasi pelanggan"
//	@Param			lng	query		number	true	"Longitude lokasi pelanggan"
//	@Success		200	{object}	response.SwaggerMessageResponse
//	@Failure		400	{object}	response.SwaggerErrorResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Router			/api/booking/bengkel/nearby [get]
func (h *BookingController) ListBengkelNearby(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal mengambil bengkel", "User tidak terautentikasi"))
	}

	lat, errLat := strconv.ParseFloat(c.Query("lat"), 64)
	lng, errLng := strconv.ParseFloat(c.Query("lng"), 64)
	if errLat != nil || errLng != nil {
		return c.Status(fiber.StatusBadRequest).
			JSON(response.Error("Parameter tidak valid", "lat dan lng wajib diisi"))
	}

	resp, err := h.bookingService.ListBengkelNearby(lat, lng)
	if err != nil {
		return err
	}
	return c.JSON(response.Success("Berhasil mengambil bengkel terdekat", resp))
}

// ListPublishedLayanan godoc
//
//	@Summary		Daftar layanan published untuk booking
//	@Tags			Booking
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int		true	"ID Cabang"
//	@Param			page	query		int		false	"Nomor halaman (default 1)"
//	@Param			limit	query		int		false	"Jumlah per halaman (default 20, maks 50)"
//	@Param			q		query		string	false	"Cari nama atau kode layanan"
//	@Success		200		{object}	response.SwaggerMessageResponse
//	@Router			/api/booking/bengkel/{id}/layanan [get]
func (h *BookingController) ListPublishedLayanan(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal mengambil layanan", "User tidak terautentikasi"))
	}

	cabangID, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("ID tidak valid", err.Error()))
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
	keyword := strings.TrimSpace(c.Query("q", ""))

	resp, err := h.bookingService.ListPublishedLayanan(
		email, util.GetCurrentPerusahaanID(c), cabangID, page, limit, keyword,
	)
	if err != nil {
		return err
	}
	return c.JSON(response.Success("Berhasil mengambil layanan booking", resp))
}

// ListBookings godoc
//
//	@Summary		Daftar booking saya
//	@Description	Mengambil booking milik pelanggan yang sedang login (paginasi per grup status)
//	@Tags			Booking
//	@Produce		json
//	@Security		BearerAuth
//	@Param			status	query		string	false	"Grup status: active (default) atau history"
//	@Param			page	query		int		false	"Nomor halaman (default 1)"
//	@Param			limit	query		int		false	"Jumlah per halaman (default 10, maks 50)"
//	@Success		200	{object}	response.SwaggerMessageResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Router			/api/booking [get]
func (h *BookingController) ListBookings(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal mengambil booking", "User tidak terautentikasi"))
	}

	status := c.Query("status", "active")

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

	resp, err := h.bookingService.ListBookings(email, util.GetCurrentPerusahaanID(c), status, page, limit)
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

// CheckinBooking godoc
//
//	@Summary		Check-in booking via QR
//	@Description	Check-in booking milik pelanggan dengan memindai QR code (kode cabang) yang ada di bengkel. Hanya berlaku pada tanggal booking. Jika cabang mengaktifkan radius, koordinat GPS (latitude/longitude) wajib dan harus berada dalam radius lokasi cabang. Saat check-in, antrian otomatis dibuat dan status booking diubah ke CHECKIN.
//	@Tags			Booking
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int								true	"ID Booking"
//	@Param			request	body		booking.CheckinBookingRequest	true	"Kode cabang dari QR code"
//	@Success		200		{object}	response.SwaggerMessageResponse
//	@Failure		400		{object}	response.SwaggerErrorResponse
//	@Failure		401		{object}	response.SwaggerErrorResponse
//	@Failure		404		{object}	response.SwaggerErrorResponse
//	@Router			/api/booking/{id}/checkin [post]
func (h *BookingController) CheckinBooking(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal check-in booking", "User tidak terautentikasi"))
	}

	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("ID tidak valid", err.Error()))
	}

	var req bookingdto.CheckinBookingRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Body tidak valid", err.Error()))
	}
	if err := util.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validasi gagal", err.Error()))
	}

	resp, err := h.bookingService.CheckinBooking(email, util.GetCurrentPerusahaanID(c), id, req)
	if err != nil {
		return err
	}
	return c.JSON(response.Success("Berhasil check-in booking", resp))
}
