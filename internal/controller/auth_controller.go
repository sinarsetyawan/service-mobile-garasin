package controller

import (
	"log"

	"mitra-bengkel/internal/dto/auth"
	"mitra-bengkel/internal/dto/response"
	"mitra-bengkel/internal/service"
	"mitra-bengkel/internal/util"

	"github.com/gofiber/fiber/v2"
)

type AuthController struct {
	authService   *service.AuthService
	googleService *service.GoogleOAuthService
}

func NewAuthController(authService *service.AuthService, googleService *service.GoogleOAuthService) *AuthController {
	return &AuthController{authService: authService, googleService: googleService}
}

// Login godoc
//
//	@Summary		Login dengan email & password
//	@Description	Autentikasi pengguna menggunakan email dan password
//	@Tags			Auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		auth.LoginRequest	true	"Kredensial login"
//	@Success		200		{object}	response.SwaggerJwtResponse
//	@Failure		400		{object}	response.SwaggerErrorResponse
//	@Failure		401		{object}	response.SwaggerErrorResponse
//	@Router			/api/auth/login [post]
func (h *AuthController) Login(c *fiber.Ctx) error {
	var req auth.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Body tidak valid", err.Error()))
	}
	if err := util.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validasi gagal", err.Error()))
	}

	log.Printf("[auth] login request: %s", req.Email)
	resp, err := h.authService.Login(req.Email, req.Password)
	if err != nil {
		return err
	}
	return c.JSON(response.Success("Login berhasil", resp))
}

// Register godoc
//
//	@Summary		Registrasi pengguna baru
//	@Description	Mendaftarkan akun pengguna baru
//	@Tags			Auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		auth.RegisterRequest	true	"Data registrasi"
//	@Success		201		{object}	response.SwaggerUserResponse
//	@Failure		400		{object}	response.SwaggerErrorResponse
//	@Router			/api/auth/register [post]
func (h *AuthController) Register(c *fiber.Ctx) error {
	var req auth.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Body tidak valid", err.Error()))
	}
	if err := util.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validasi gagal", err.Error()))
	}

	log.Printf("[auth] register request: %s", req.Email)
	resp, err := h.authService.Register(req)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(response.Success("Registrasi berhasil", resp))
}

// SelectPerusahaan godoc
//
//	@Summary		Pilih perusahaan aktif
//	@Description	Memilih perusahaan aktif bagi pelanggan dengan banyak membership; menerbitkan ulang token dengan perusahaan terpilih
//	@Tags			Auth
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		auth.SelectPerusahaanRequest	true	"Perusahaan yang dipilih"
//	@Success		200		{object}	response.SwaggerJwtResponse
//	@Failure		400		{object}	response.SwaggerErrorResponse
//	@Failure		401		{object}	response.SwaggerErrorResponse
//	@Router			/api/auth/select-perusahaan [post]
func (h *AuthController) SelectPerusahaan(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal memilih perusahaan", "User tidak terautentikasi"))
	}

	var req auth.SelectPerusahaanRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Body tidak valid", err.Error()))
	}
	if err := util.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validasi gagal", err.Error()))
	}

	resp, err := h.authService.SelectPerusahaan(email, req.PerusahaanID)
	if err != nil {
		return err
	}
	return c.JSON(response.Success("Perusahaan aktif berhasil dipilih", resp))
}

// GoogleAuth godoc
//
//	@Summary		Login / registrasi dengan Google OAuth
//	@Description	Autentikasi pengguna menggunakan Google ID token
//	@Tags			Auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		auth.GoogleAuthRequest	true	"Google ID token"
//	@Success		200		{object}	response.SwaggerJwtResponse
//	@Failure		400		{object}	response.SwaggerErrorResponse
//	@Failure		401		{object}	response.SwaggerErrorResponse
//	@Router			/api/auth/google-auth [post]
func (h *AuthController) GoogleAuth(c *fiber.Ctx) error {
	var req auth.GoogleAuthRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Body tidak valid", err.Error()))
	}
	if err := util.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validasi gagal", err.Error()))
	}

	log.Printf("[auth] google login request")
	resp, err := h.googleService.AuthenticateWithGoogle(req.IDToken)
	if err != nil {
		return err
	}
	return c.JSON(response.Success("Google OAuth login berhasil", resp))
}

// GetProfile godoc
//
//	@Summary		Ambil profil pengguna
//	@Description	Mengambil data profil pengguna yang sedang login
//	@Tags			Auth
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	response.SwaggerUserResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Router			/api/auth/profile [get]
func (h *AuthController) GetProfile(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal mengambil profil", "User tidak terautentikasi"))
	}

	resp, err := h.authService.GetProfile(email)
	if err != nil {
		return err
	}
	return c.JSON(response.Success("Berhasil mengambil profil", resp))
}

// UpdateProfile godoc
//
//	@Summary		Update profil pengguna
//	@Description	Memperbarui data profil pengguna yang sedang login
//	@Tags			Auth
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		auth.UpdateProfileRequest	true	"Data profil yang diperbarui"
//	@Success		200		{object}	response.SwaggerUserResponse
//	@Failure		400		{object}	response.SwaggerErrorResponse
//	@Failure		401		{object}	response.SwaggerErrorResponse
//	@Router			/api/auth/profile [put]
func (h *AuthController) UpdateProfile(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal mengupdate profil", "User tidak terautentikasi"))
	}

	var req auth.UpdateProfileRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Body tidak valid", err.Error()))
	}

	resp, err := h.authService.UpdateProfile(email, req)
	if err != nil {
		return err
	}
	return c.JSON(response.Success("Berhasil mengupdate profil", resp))
}

// Logout godoc
//
//	@Summary		Logout pengguna
//	@Description	Mengakhiri sesi pengguna yang sedang login
//	@Tags			Auth
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	response.SwaggerMessageResponse
//	@Failure		401	{object}	response.SwaggerErrorResponse
//	@Router			/api/auth/logout [post]
func (h *AuthController) Logout(c *fiber.Ctx) error {
	email := util.GetCurrentUserEmail(c)
	if email == "" {
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Gagal melakukan logout", "User tidak terautentikasi"))
	}
	token := util.GetCurrentUserToken(c)
	resp := h.authService.Logout(email, token)
	return c.JSON(response.Success("Logout berhasil", resp))
}

// RefreshToken godoc
//
//	@Summary		Refresh access token
//	@Description	Memperbarui access token menggunakan refresh token
//	@Tags			Auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		auth.RefreshTokenRequest	true	"Refresh token"
//	@Success		200		{object}	response.SwaggerJwtResponse
//	@Failure		400		{object}	response.SwaggerErrorResponse
//	@Failure		401		{object}	response.SwaggerErrorResponse
//	@Router			/api/auth/refresh [post]
func (h *AuthController) RefreshToken(c *fiber.Ctx) error {
	var req auth.RefreshTokenRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Body tidak valid", err.Error()))
	}
	if err := util.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Validasi gagal", err.Error()))
	}

	resp, err := h.authService.RefreshToken(req.RefreshToken)
	if err != nil {
		return err
	}
	return c.JSON(response.Success("Token berhasil di-refresh", resp))
}
