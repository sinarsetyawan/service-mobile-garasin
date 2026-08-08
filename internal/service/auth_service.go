package service

import (
	"crypto/rand"
	"fmt"
	"log"
	"math/big"
	"time"

	authdto "mitra-bengkel/internal/dto/auth"
	"mitra-bengkel/internal/exception"
	"mitra-bengkel/internal/model"
	"mitra-bengkel/internal/repository"
	"mitra-bengkel/internal/util"

	"golang.org/x/crypto/bcrypt"
)

const rolePelanggan = "pelanggan"
const otpExpirationMinutes = 10

type AuthService struct {
	pelangganRepo  *repository.PelangganRepository
	perusahaanRepo *repository.PerusahaanRepository
	ppRepo         *repository.PelangganPerusahaanRepository
	loginAttempt   *LoginAttemptService
	otpAttempt     *OtpAttemptService
	emailService   *EmailService
}

func NewAuthService(
	pelangganRepo *repository.PelangganRepository,
	perusahaanRepo *repository.PerusahaanRepository,
	ppRepo *repository.PelangganPerusahaanRepository,
	loginAttempt *LoginAttemptService,
	otpAttempt *OtpAttemptService,
	emailService *EmailService,
) *AuthService {
	return &AuthService{
		pelangganRepo:  pelangganRepo,
		perusahaanRepo: perusahaanRepo,
		ppRepo:         ppRepo,
		loginAttempt:   loginAttempt,
		otpAttempt:     otpAttempt,
		emailService:   emailService,
	}
}

// RequestPasswordResetOtp generates and emails a 6-digit OTP for password
// reset. Always succeeds from the caller's perspective when the email isn't
// registered, to avoid leaking which emails have accounts.
func (s *AuthService) RequestPasswordResetOtp(email string) error {
	email = util.NormalizeEmail(email)
	if blocked := s.otpAttempt.GetBlockedSeconds(email); blocked > 0 {
		return exception.NewBusinessException(s.otpAttempt.GetErrorMessage(blocked))
	}
	s.otpAttempt.RequestSent(email)

	pelanggan, err := s.pelangganRepo.FindByEmail(email)
	if err != nil {
		return err
	}
	if pelanggan == nil {
		return nil
	}

	otp, err := generateOtp()
	if err != nil {
		return err
	}
	expiredAt := time.Now().Add(otpExpirationMinutes * time.Minute)
	pelanggan.OtpCode = otp
	pelanggan.OtpExpiredAt = &expiredAt
	if err := s.pelangganRepo.Save(pelanggan); err != nil {
		return err
	}

	if err := s.emailService.SendPasswordResetOtp(pelanggan.Email, pelanggan.Nama, otp); err != nil {
		log.Printf("[auth] gagal mengirim email OTP reset password ke %s: %v", email, err)
	}
	return nil
}

// ResetPasswordWithOtp validates the OTP previously sent to email and, if
// valid, sets newPassword as the account's new password.
func (s *AuthService) ResetPasswordWithOtp(email, otp, newPassword string) error {
	email = util.NormalizeEmail(email)
	pelanggan, err := s.pelangganRepo.FindByEmail(email)
	if err != nil {
		return err
	}
	if pelanggan == nil || pelanggan.OtpCode == "" || pelanggan.OtpCode != otp {
		return exception.NewBusinessException("Kode OTP tidak valid atau kadaluarsa")
	}
	if pelanggan.OtpExpiredAt == nil || time.Now().After(*pelanggan.OtpExpiredAt) {
		return exception.NewBusinessException("Kode OTP tidak valid atau kadaluarsa")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	pelanggan.Password = string(hashed)
	pelanggan.OtpCode = ""
	pelanggan.OtpExpiredAt = nil
	if err := s.pelangganRepo.Save(pelanggan); err != nil {
		return err
	}
	s.otpAttempt.RequestSucceeded(email)
	return nil
}

func generateOtp() (string, error) {
	max := big.NewInt(1000000)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func (s *AuthService) Login(req authdto.LoginRequest) (map[string]any, error) {
	email, password := util.NormalizeEmail(req.Email), req.Password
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

	// Backfill provider/provider_id bila pelanggan lama belum punya. Akun
	// email/password default ke "local"; jalur sosial mengirim provider sendiri.
	if pelanggan.Provider == "" {
		pelanggan.Provider = derefOr(req.Provider, "local")
		pelanggan.ProviderID = derefOr(req.ProviderID, "")
		if err := s.pelangganRepo.Save(pelanggan); err != nil {
			return nil, err
		}
	}

	pps, err := s.ppRepo.FindAllByPelangganID(pelanggan.ID)
	if err != nil {
		return nil, err
	}

	// Bila hanya 1 membership, jadikan perusahaan aktif langsung. Bila >1, token
	// terbit tanpa perusahaan_id; client wajib memanggil /select-perusahaan dulu.
	var perusahaanID *uint64
	var perusahaan *model.Perusahaan
	if len(pps) == 1 {
		perusahaanID = &pps[0].PerusahaanID
		perusahaan = pps[0].Perusahaan
	}

	resp := s.toPelangganResponse(pelanggan, perusahaan)
	resp.Memberships = toMemberships(pps)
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
		"access_token":              accessToken,
		"refresh_token":             refreshToken,
		"token_type":                "Bearer",
		"expires_in":                3600,
		"requires_tenant_selection": len(pps) > 1,
		"data":                      resp,
	}, nil
}

func (s *AuthService) Register(req authdto.RegisterRequest) (*authdto.UserResponse, error) {
	req.Email = util.NormalizeEmail(req.Email)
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
		Email:      req.Email,
		Password:   string(hashed),
		Nama:       req.Nama,
		NoHp:       req.NoHp,
		Status:     "1",
		Provider:   derefOr(req.Provider, "local"),
		ProviderID: derefOr(req.ProviderID, ""),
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

	pps, err := s.ppRepo.FindAllByPelangganID(pelanggan.ID)
	if err != nil {
		return nil, err
	}
	var perusahaan *model.Perusahaan
	if len(pps) == 1 {
		perusahaan = pps[0].Perusahaan
	}

	resp := s.toPelangganResponse(pelanggan, perusahaan)
	resp.Memberships = toMemberships(pps)
	return &resp, nil
}

// SelectPerusahaan menerbitkan ulang token dengan perusahaan_id terpilih, setelah
// memastikan pelanggan memang anggota aktif perusahaan tersebut.
func (s *AuthService) SelectPerusahaan(email string, perusahaanID uint64) (map[string]any, error) {
	pelanggan, err := s.pelangganRepo.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	if pelanggan == nil {
		return nil, exception.NewResourceNotFoundException("Pelanggan tidak ditemukan")
	}

	pp, err := s.ppRepo.FindByPelangganAndPerusahaan(pelanggan.ID, perusahaanID)
	if err != nil {
		return nil, err
	}
	if pp == nil {
		return nil, exception.NewBusinessException("Anda bukan anggota perusahaan ini")
	}

	resp := s.toPelangganResponse(pelanggan, pp.Perusahaan)
	accessToken, err := util.GenerateToken(email, rolePelanggan, pelanggan.ID, &perusahaanID, nil)
	if err != nil {
		return nil, err
	}
	refreshToken, err := util.GenerateRefreshToken(email, pelanggan.ID)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"access_token":              accessToken,
		"refresh_token":             refreshToken,
		"token_type":                "Bearer",
		"expires_in":                3600,
		"requires_tenant_selection": false,
		"data":                      resp,
	}, nil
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

// Logout bersifat stateless: client membuang token-nya sendiri. Tidak ada
// blacklist server-side karena (a) manfaatnya kecil untuk app pelanggan dan
// (b) blacklist in-memory sebelumnya menyebabkan token segar salah-tolak (401)
// setelah logout→login. Token tetap dibatasi oleh exp.
//
// Memperbarui last_login_at saat logout (best-effort): kegagalan update tidak
// menggagalkan logout karena token tetap dibuang di sisi client.
func (s *AuthService) Logout(email, token string) map[string]string {
	if pelanggan, err := s.pelangganRepo.FindByEmail(email); err == nil && pelanggan != nil {
		now := time.Now()
		pelanggan.LastLoginAt = &now
		_ = s.pelangganRepo.Save(pelanggan)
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

	pps, err := s.ppRepo.FindAllByPelangganID(pelanggan.ID)
	if err != nil {
		return nil, err
	}
	var perusahaanID *uint64
	if len(pps) == 1 {
		perusahaanID = &pps[0].PerusahaanID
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
		LastLoginAt:  p.LastLoginAt,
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

// toMemberships membangun daftar perusahaan yang diikuti pelanggan dari relasi
// pelanggan_perusahaan. Baris tanpa Perusahaan terpreload dilewati.
func toMemberships(pps []model.PelangganPerusahaan) []authdto.MembershipResponse {
	memberships := make([]authdto.MembershipResponse, 0, len(pps))
	for i := range pps {
		p := pps[i].Perusahaan
		if p == nil {
			continue
		}
		memberships = append(memberships, authdto.MembershipResponse{
			PerusahaanID:   p.ID,
			NamaPerusahaan: p.NamaPerusahaan,
			StatusPlatform: p.StatusPlatform,
			Logo:           p.Logo,
		})
	}
	return memberships
}

// derefOr mengembalikan nilai yang ditunjuk *s, atau def bila nil/kosong.
func derefOr(s *string, def string) string {
	if s == nil || *s == "" {
		return def
	}
	return *s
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
