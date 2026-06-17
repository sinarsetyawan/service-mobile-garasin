package service

import (
	"time"

	"golang.org/x/crypto/bcrypt"
	authdto "mitra-bengkel/internal/dto/auth"
	"mitra-bengkel/internal/exception"
	"mitra-bengkel/internal/model"
	"mitra-bengkel/internal/repository"
	"mitra-bengkel/internal/util"
)

const rolePelanggan = "pelanggan"

type AuthService struct {
	pelangganRepo  *repository.PelangganRepository
	perusahaanRepo *repository.PerusahaanRepository
	ppRepo         *repository.PelangganPerusahaanRepository
	loginAttempt   *LoginAttemptService
}

func NewAuthService(
	pelangganRepo *repository.PelangganRepository,
	perusahaanRepo *repository.PerusahaanRepository,
	ppRepo *repository.PelangganPerusahaanRepository,
	loginAttempt *LoginAttemptService,
) *AuthService {
	return &AuthService{
		pelangganRepo:  pelangganRepo,
		perusahaanRepo: perusahaanRepo,
		ppRepo:         ppRepo,
		loginAttempt:   loginAttempt,
	}
}

func (s *AuthService) Login(email, password string) (map[string]any, error) {
	if blocked := s.loginAttempt.GetBlockedSeconds(email); blocked > 0 {
		return nil, exception.NewBusinessException(s.loginAttempt.GetErrorMessage(blocked))
	}

	pelanggan, err := s.pelangganRepo.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	if pelanggan == nil || bcrypt.CompareHashAndPassword([]byte(pelanggan.Password), []byte(password)) != nil {
		s.loginAttempt.LoginFailed(email)
		return nil, exception.NewBusinessException("Email atau password salah")
	}

	pp, err := s.ppRepo.FindFirstByPelangganID(pelanggan.ID)
	if err != nil {
		return nil, err
	}

	var perusahaanID *uint64
	var perusahaan *model.Perusahaan
	if pp != nil {
		perusahaanID = &pp.PerusahaanID
		perusahaan = pp.Perusahaan
	}

	resp := s.toPelangganResponse(pelanggan, perusahaan)
	accessToken, err := util.GenerateToken(email, rolePelanggan, pelanggan.ID, perusahaanID, nil)
	if err != nil {
		return nil, err
	}
	refreshToken, err := util.GenerateRefreshToken(email, pelanggan.ID)
	if err != nil {
		return nil, err
	}

	s.loginAttempt.LoginSucceeded(email)

	return map[string]any{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"token_type":    "Bearer",
		"expires_in":    3600,
		"data":          resp,
	}, nil
}

func (s *AuthService) Register(req authdto.RegisterRequest) (*authdto.UserResponse, error) {
	exists, err := s.pelangganRepo.ExistsByEmail(req.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, exception.NewBusinessException("Email sudah terdaftar")
	}

	perusahaan, err := s.perusahaanRepo.FindByKodeLangganan(req.KodeLangganan)
	if err != nil {
		return nil, err
	}
	if perusahaan == nil {
		return nil, exception.NewBusinessException("Kode langganan tidak ditemukan")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	pelanggan := &model.Pelanggan{
		Email:    req.Email,
		Password: string(hashed),
		Nama:     req.Nama,
		NoHp:     req.NoHp,
		Status:   "1",
	}
	if req.Alamat != nil {
		pelanggan.Alamat = *req.Alamat
	}
	if req.JenisKelamin != nil {
		pelanggan.JenisKelamin = *req.JenisKelamin
	}
	if tgl := parseDate(req.TanggalLahir); tgl != nil {
		pelanggan.TanggalLahir = tgl
	}

	if err := s.pelangganRepo.Create(pelanggan); err != nil {
		return nil, err
	}

	pp := &model.PelangganPerusahaan{
		PelangganID:  pelanggan.ID,
		PerusahaanID: perusahaan.ID,
	}
	if err := s.ppRepo.Create(pp); err != nil {
		return nil, err
	}

	resp := s.toPelangganResponse(pelanggan, perusahaan)
	return &resp, nil
}

func (s *AuthService) GetProfile(email string) (*authdto.UserResponse, error) {
	pelanggan, err := s.pelangganRepo.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	if pelanggan == nil {
		return nil, exception.NewResourceNotFoundException("Pelanggan tidak ditemukan")
	}

	pp, err := s.ppRepo.FindFirstByPelangganID(pelanggan.ID)
	if err != nil {
		return nil, err
	}
	var perusahaan *model.Perusahaan
	if pp != nil {
		perusahaan = pp.Perusahaan
	}

	resp := s.toPelangganResponse(pelanggan, perusahaan)
	return &resp, nil
}

func (s *AuthService) UpdateProfile(email string, req authdto.UpdateProfileRequest) (*authdto.UserResponse, error) {
	pelanggan, err := s.pelangganRepo.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	if pelanggan == nil {
		return nil, exception.NewResourceNotFoundException("Pelanggan tidak ditemukan")
	}

	if req.Nama != nil {
		pelanggan.Nama = *req.Nama
	}
	if req.NoHp != nil {
		pelanggan.NoHp = *req.NoHp
	}
	if req.Alamat != nil {
		pelanggan.Alamat = *req.Alamat
	}
	if req.JenisKelamin != nil {
		pelanggan.JenisKelamin = *req.JenisKelamin
	}
	if req.FotoProfile != nil {
		pelanggan.FotoProfile = *req.FotoProfile
	}
	if tgl := parseDate(req.TanggalLahir); tgl != nil {
		pelanggan.TanggalLahir = tgl
	}

	if req.NewPassword != nil && *req.NewPassword != "" {
		if pelanggan.Password != "" {
			if req.Password == nil || bcrypt.CompareHashAndPassword([]byte(pelanggan.Password), []byte(*req.Password)) != nil {
				return nil, exception.NewBusinessException("Password lama tidak sesuai")
			}
		}
		hashed, err := bcrypt.GenerateFromPassword([]byte(*req.NewPassword), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		pelanggan.Password = string(hashed)
	}

	if err := s.pelangganRepo.Save(pelanggan); err != nil {
		return nil, err
	}

	pp, err := s.ppRepo.FindFirstByPelangganID(pelanggan.ID)
	if err != nil {
		return nil, err
	}
	var perusahaan *model.Perusahaan
	if pp != nil {
		perusahaan = pp.Perusahaan
	}

	resp := s.toPelangganResponse(pelanggan, perusahaan)
	return &resp, nil
}

func (s *AuthService) Logout(email, token string) map[string]string {
	if token != "" {
		util.BlacklistToken(token)
	}
	return map[string]string{"message": "Logout berhasil"}
}

func (s *AuthService) RefreshToken(refreshToken string) (map[string]any, error) {
	if !util.ValidateToken(refreshToken) || !util.IsRefreshToken(refreshToken) {
		return nil, exception.NewBusinessException("Refresh token tidak valid")
	}

	email := util.ExtractEmail(refreshToken)
	if email == "" {
		return nil, exception.NewBusinessException("Refresh token tidak memiliki email")
	}

	pelanggan, err := s.pelangganRepo.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	if pelanggan == nil {
		return nil, exception.NewResourceNotFoundException("Pelanggan tidak ditemukan untuk email: " + email)
	}

	pp, err := s.ppRepo.FindFirstByPelangganID(pelanggan.ID)
	if err != nil {
		return nil, err
	}
	var perusahaanID *uint64
	if pp != nil {
		perusahaanID = &pp.PerusahaanID
	}

	accessToken, err := util.GenerateToken(email, rolePelanggan, pelanggan.ID, perusahaanID, nil)
	if err != nil {
		return nil, err
	}
	newRefresh, err := util.GenerateRefreshToken(email, pelanggan.ID)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"access_token":  accessToken,
		"refresh_token": newRefresh,
		"token_type":    "Bearer",
		"expires_in":    3600,
	}, nil
}

func (s *AuthService) toPelangganResponse(p *model.Pelanggan, perusahaan *model.Perusahaan) authdto.UserResponse {
	resp := authdto.UserResponse{
		ID:           p.ID,
		Email:        p.Email,
		Nama:         p.Nama,
		Role:         rolePelanggan,
		NoHp:         p.NoHp,
		Alamat:       p.Alamat,
		TanggalLahir: p.TanggalLahir,
		JenisKelamin: p.JenisKelamin,
		FotoProfile:  p.FotoProfile,
		Provider:     p.Provider,
		ProviderID:   p.ProviderID,
		Status:       p.Status,
		CreatedAt:    p.CreatedAt,
		UpdatedAt:    p.UpdatedAt,
	}
	emailVerified := p.EmailVerifiedAt != nil
	resp.EmailVerified = &emailVerified
	if perusahaan != nil {
		resp.NamaPerusahaan = perusahaan.NamaPerusahaan
		resp.StatusPlatform = perusahaan.StatusPlatform
		resp.PlatformExpiredAt = perusahaan.PlatformExpiredAt
		resp.PlatformGraceUntil = perusahaan.PlatformGraceUntil
	}
	return resp
}

// parseDate mengubah string "YYYY-MM-DD" menjadi *time.Time. Mengembalikan nil bila kosong/invalid.
func parseDate(s *string) *time.Time {
	if s == nil || *s == "" {
		return nil
	}
	t, err := time.Parse("2006-01-02", *s)
	if err != nil {
		return nil
	}
	return &t
}
