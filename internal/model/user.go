package model

import "time"

type User struct {
	ID             uint64      `gorm:"primaryKey;autoIncrement" json:"id"`
	Email          string      `gorm:"column:email;unique;not null" json:"email"`
	Password       string      `gorm:"column:password" json:"-"`
	Nama           string      `gorm:"column:nama" json:"nama"`
	NoTelepon      string      `gorm:"column:no_telepon" json:"no_telepon"`
	Alamat         string      `gorm:"column:alamat" json:"alamat"`
	Status         string      `gorm:"column:status" json:"status"`
	GoogleID       string      `gorm:"column:google_id" json:"google_id"`
	ProfilePicture string      `gorm:"column:profile_picture" json:"profile_picture"`
	EmailVerified  bool        `gorm:"column:email_verified;default:false" json:"email_verified"`
	PerusahaanID   *uint64     `gorm:"column:perusahaan_id" json:"perusahaan_id"`
	Perusahaan     *Perusahaan `gorm:"foreignKey:PerusahaanID" json:"perusahaan,omitempty"`
	CabangID       *uint64     `gorm:"column:cabang_id" json:"cabang_id"`
	Cabang         *Cabang     `gorm:"foreignKey:CabangID" json:"cabang,omitempty"`
	RoleID         *uint64     `gorm:"column:role_id" json:"role_id"`
	UserRole       *Role       `gorm:"foreignKey:RoleID" json:"user_role,omitempty"`
	CreatedAt      time.Time   `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time   `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (User) TableName() string {
	return "users"
}
