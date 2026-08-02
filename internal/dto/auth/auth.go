package auth

import "time"

type LoginRequest struct {
	Email      string  `json:"email" validate:"required,email"`
	Password   string  `json:"password" validate:"required"`
	Provider   *string `json:"provider"`
	ProviderID *string `json:"providerId"`
}

type RegisterRequest struct {
	Email         string  `json:"email" validate:"required,email"`
	Password      string  `json:"password" validate:"required,min=6"`
	Nama          string  `json:"nama" validate:"required"`
	NoHp          string  `json:"noHp" validate:"required"`
	Alamat        *string `json:"alamat"`
	TanggalLahir  *string `json:"tanggalLahir"`
	JenisKelamin  *string `json:"jenisKelamin"`
	Provider      *string `json:"provider"`
	ProviderID    *string `json:"providerId"`
	KodeLangganan string  `json:"kodeLangganan" validate:"required"`
}

type GoogleAuthRequest struct {
	IDToken string `json:"idToken" validate:"required"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type SelectPerusahaanRequest struct {
	PerusahaanID uint64 `json:"perusahaanId" validate:"required"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type ResetPasswordRequest struct {
	Email       string `json:"email" validate:"required,email"`
	Otp         string `json:"otp" validate:"required,len=6"`
	NewPassword string `json:"newPassword" validate:"required,min=6"`
}

type MembershipResponse struct {
	PerusahaanID   uint64 `json:"perusahaanId"`
	NamaPerusahaan string `json:"namaPerusahaan"`
	StatusPlatform string `json:"statusPlatform,omitempty"`
	Logo           string `json:"logo,omitempty"`
}

type UpdateProfileRequest struct {
	Nama         *string `json:"nama"`
	NoHp         *string `json:"noHp"`
	Alamat       *string `json:"alamat"`
	TanggalLahir *string `json:"tanggalLahir"`
	JenisKelamin *string `json:"jenisKelamin"`
	FotoProfile  *string `json:"fotoProfile"`
	Password     *string `json:"password"`
	NewPassword  *string `json:"newPassword"`
}

type UserResponse struct {
	ID                 uint64               `json:"id"`
	Email              string               `json:"email"`
	Nama               string               `json:"nama,omitempty"`
	Role               string               `json:"role,omitempty"`
	NoHp               string               `json:"noHp,omitempty"`
	Alamat             string               `json:"alamat,omitempty"`
	TanggalLahir       *time.Time           `json:"tanggalLahir,omitempty"`
	JenisKelamin       string               `json:"jenisKelamin,omitempty"`
	FotoProfile        string               `json:"fotoProfile,omitempty"`
	Provider           string               `json:"provider,omitempty"`
	ProviderID         string               `json:"providerId,omitempty"`
	EmailVerified      *bool                `json:"emailVerified,omitempty"`
	Status             string               `json:"status,omitempty"`
	LastLoginAt        *time.Time           `json:"lastLoginAt,omitempty"`
	NamaPerusahaan     string               `json:"namaPerusahaan,omitempty"`
	StatusPlatform     string               `json:"statusPlatform,omitempty"`
	PlatformExpiredAt  *time.Time           `json:"platformExpiredAt,omitempty"`
	PlatformGraceUntil *time.Time           `json:"platformGraceUntil,omitempty"`
	Memberships        []MembershipResponse `json:"memberships,omitempty"`
	CreatedAt          time.Time            `json:"createdAt"`
	UpdatedAt          time.Time            `json:"updatedAt"`
}

type JwtResponse struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	TokenType    string       `json:"token_type"`
	ExpiresIn    int64        `json:"expires_in"`
	User         UserResponse `json:"user"`
}
