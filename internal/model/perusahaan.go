package model

import "time"

type Perusahaan struct {
	ID                     uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	NamaPerusahaan         string     `gorm:"column:nama_perusahaan;not null" json:"nama_perusahaan"`
	Alamat                 string     `gorm:"column:alamat" json:"alamat"`
	Telepon                string     `gorm:"column:telepon" json:"telepon"`
	EmailOwner             string     `gorm:"column:email_owner" json:"email_owner"`
	StatusPlatform         string     `gorm:"column:status_platform;default:ACTIVE" json:"status_platform"`
	KodeLangganan          string     `gorm:"column:kode_langganan" json:"kode_langganan"`
	Logo                   string     `gorm:"column:logo" json:"logo,omitempty"`
	OnboardingCompleted    *bool      `gorm:"column:onboarding_completed" json:"onboarding_completed,omitempty"`
	BillingDay             *int       `gorm:"column:billing_day" json:"billing_day,omitempty"`
	PlatformExpiredAt      *time.Time `gorm:"column:platform_expired_at" json:"platform_expired_at"`
	PlatformGraceUntil     *time.Time `gorm:"column:platform_grace_until" json:"platform_grace_until"`
	PlatformLimitedUntil   *time.Time `gorm:"column:platform_limited_until" json:"platform_limited_until,omitempty"`
	PlatformSuspendedUntil *time.Time `gorm:"column:platform_suspended_until" json:"platform_suspended_until,omitempty"`
	TrialStartedAt         *time.Time `gorm:"column:trial_started_at" json:"trial_started_at,omitempty"`
	TrialEndedAt           *time.Time `gorm:"column:trial_ended_at" json:"trial_ended_at,omitempty"`
	TerminatedAt           *time.Time `gorm:"column:terminated_at" json:"terminated_at,omitempty"`
	CreatedAt              time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (Perusahaan) TableName() string {
	return "perusahaan"
}
