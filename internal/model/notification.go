package model

import "time"

// Notification History notifikasi pelanggan. Tabel `notification` dibuat &
// ditulis oleh service Java (Flyway V13 + trigger antrian); service Go hanya
// membaca/menandai dibaca untuk aplikasi mobile.
type Notification struct {
	ID               uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	PelangganID      uint64     `gorm:"column:pelanggan_id" json:"-"`
	Title            string     `gorm:"column:title" json:"title"`
	Message          string     `gorm:"column:message" json:"message"`
	NotificationType string     `gorm:"column:notification_type" json:"notificationType"`
	ReferenceID      *string    `gorm:"column:reference_id" json:"referenceId,omitempty"`
	IsRead           bool       `gorm:"column:is_read" json:"isRead"`
	ReadAt           *time.Time `gorm:"column:read_at" json:"readAt,omitempty"`
	SentAt           *time.Time `gorm:"column:sent_at" json:"sentAt,omitempty"`
	CreatedAt        time.Time  `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
}

func (Notification) TableName() string {
	return "notification"
}
