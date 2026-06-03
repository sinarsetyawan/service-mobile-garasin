package model

import "time"

type Pelanggan struct {
	ID              uint64      `gorm:"primaryKey;autoIncrement" json:"id"`
	Nama            string      `gorm:"column:nama" json:"nama"`
	Email           string      `gorm:"column:email" json:"email"`
	Password        string      `gorm:"column:password" json:"-"`
	Alamat          string      `gorm:"column:alamat" json:"alamat"`
	NoHp            string      `gorm:"column:no_hp" json:"no_hp"`
	TanggalLahir    *time.Time  `gorm:"column:tanggal_lahir" json:"tanggal_lahir,omitempty"`
	JenisKelamin    string      `gorm:"column:jenis_kelamin" json:"jenis_kelamin,omitempty"`
	FotoProfile     string      `gorm:"column:foto_profile" json:"foto_profile,omitempty"`
	Status          string      `gorm:"column:status" json:"status"`
	Provider        string      `gorm:"column:provider" json:"provider,omitempty"`
	ProviderID      string      `gorm:"column:provider_id" json:"provider_id,omitempty"`
	EmailVerifiedAt *time.Time  `gorm:"column:email_verified_at" json:"email_verified_at,omitempty"`
	PhoneVerifiedAt *time.Time  `gorm:"column:phone_verified_at" json:"phone_verified_at,omitempty"`
	OtpCode         string      `gorm:"column:otp_code" json:"-"`
	OtpExpiredAt    *time.Time  `gorm:"column:otp_expired_at" json:"-"`
	DeviceToken     string      `gorm:"column:device_token" json:"-"`
	DeviceType      string      `gorm:"column:device_type" json:"-"`
	LoginAttempt    int         `gorm:"column:login_attempt;default:0" json:"-"`
	BlockedUntil    *time.Time  `gorm:"column:blocked_until" json:"-"`
	LastLoginAt     *time.Time  `gorm:"column:last_login_at" json:"last_login_at,omitempty"`
	PerusahaanID    *uint64     `gorm:"column:perusahaan_id" json:"perusahaan_id"`
	Perusahaan      *Perusahaan `gorm:"foreignKey:PerusahaanID" json:"perusahaan,omitempty"`
	CreatedBy       *uint64     `gorm:"column:created_by" json:"created_by,omitempty"`
	UpdatedBy       *uint64     `gorm:"column:updated_by" json:"updated_by,omitempty"`
	CreatedAt       time.Time   `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time   `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (Pelanggan) TableName() string {
	return "pelanggan"
}
