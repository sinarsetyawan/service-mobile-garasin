package notification

import "time"

// NotificationResponse is a single notification history item for the mobile inbox.
type NotificationResponse struct {
	ID               uint64     `json:"id"`
	Title            string     `json:"title"`
	Message          string     `json:"message"`
	NotificationType string     `json:"notificationType"`
	ReferenceID      *string    `json:"referenceId,omitempty"`
	IsRead           bool       `json:"isRead"`
	ReadAt           *time.Time `json:"readAt,omitempty"`
	SentAt           *time.Time `json:"sentAt,omitempty"`
	CreatedAt        time.Time  `json:"createdAt"`
}

// NotificationListResponse is the paginated envelope (mirrors ReminderListResponse).
type NotificationListResponse struct {
	Items   []NotificationResponse `json:"items"`
	Page    int                    `json:"page"`
	Limit   int                    `json:"limit"`
	Total   int64                  `json:"total"`
	HasMore bool                   `json:"hasMore"`
}

// DeviceTokenRequest registers/replaces the pelanggan's FCM device token.
type DeviceTokenRequest struct {
	DeviceToken string `json:"deviceToken"`
	DeviceType  string `json:"deviceType"`
}
