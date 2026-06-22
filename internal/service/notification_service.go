package service

import (
	"time"

	notificationdto "mitra-bengkel/internal/dto/notification"
	"mitra-bengkel/internal/exception"
	"mitra-bengkel/internal/repository"
)

type NotificationService struct {
	notificationRepo *repository.NotificationRepository
	pelangganRepo    *repository.PelangganRepository
}

func NewNotificationService(
	notificationRepo *repository.NotificationRepository,
	pelangganRepo *repository.PelangganRepository,
) *NotificationService {
	return &NotificationService{
		notificationRepo: notificationRepo,
		pelangganRepo:    pelangganRepo,
	}
}

// resolve maps a logged-in email to its pelanggan id.
func (s *NotificationService) resolve(email string) (uint64, error) {
	pelanggan, err := s.pelangganRepo.FindByEmail(email)
	if err != nil {
		return 0, err
	}
	if pelanggan == nil {
		return 0, exception.NewResourceNotFoundException("Pelanggan tidak ditemukan")
	}
	return pelanggan.ID, nil
}

// List returns a paginated page of the customer's notification history.
func (s *NotificationService) List(email string, page, limit int) (*notificationdto.NotificationListResponse, error) {
	pelangganID, err := s.resolve(email)
	if err != nil {
		return nil, err
	}

	offset := (page - 1) * limit
	list, total, err := s.notificationRepo.ListByPelangganPaged(pelangganID, limit, offset)
	if err != nil {
		return nil, err
	}

	items := make([]notificationdto.NotificationResponse, 0, len(list))
	for i := range list {
		n := list[i]
		items = append(items, notificationdto.NotificationResponse{
			ID:               n.ID,
			Title:            n.Title,
			Message:          n.Message,
			NotificationType: n.NotificationType,
			ReferenceID:      n.ReferenceID,
			IsRead:           n.IsRead,
			ReadAt:           n.ReadAt,
			SentAt:           n.SentAt,
			CreatedAt:        n.CreatedAt,
		})
	}

	return &notificationdto.NotificationListResponse{
		Items:   items,
		Page:    page,
		Limit:   limit,
		Total:   total,
		HasMore: int64(offset+len(items)) < total,
	}, nil
}

// UnreadCount returns the number of unread notifications for the customer.
func (s *NotificationService) UnreadCount(email string) (int64, error) {
	pelangganID, err := s.resolve(email)
	if err != nil {
		return 0, err
	}
	return s.notificationRepo.CountUnreadByPelanggan(pelangganID)
}

// MarkRead flags a notification as read (idempotent).
func (s *NotificationService) MarkRead(email string, id uint64) error {
	pelangganID, err := s.resolve(email)
	if err != nil {
		return err
	}

	n, err := s.notificationRepo.FindByIDAndPelanggan(id, pelangganID)
	if err != nil {
		return err
	}
	if n == nil {
		return exception.NewResourceNotFoundException("Notifikasi tidak ditemukan")
	}
	if n.IsRead {
		return nil
	}

	now := time.Now()
	n.IsRead = true
	n.ReadAt = &now
	return s.notificationRepo.Save(n)
}

// RegisterDeviceToken stores/replaces the pelanggan's FCM device token.
func (s *NotificationService) RegisterDeviceToken(email, deviceToken, deviceType string) error {
	pelanggan, err := s.pelangganRepo.FindByEmail(email)
	if err != nil {
		return err
	}
	if pelanggan == nil {
		return exception.NewResourceNotFoundException("Pelanggan tidak ditemukan")
	}
	pelanggan.DeviceToken = deviceToken
	if deviceType != "" {
		pelanggan.DeviceType = deviceType
	}
	return s.pelangganRepo.Save(pelanggan)
}

// ClearDeviceToken empties the pelanggan's FCM device token (e.g. on logout).
func (s *NotificationService) ClearDeviceToken(email string) error {
	pelanggan, err := s.pelangganRepo.FindByEmail(email)
	if err != nil {
		return err
	}
	if pelanggan == nil {
		return exception.NewResourceNotFoundException("Pelanggan tidak ditemukan")
	}
	pelanggan.DeviceToken = ""
	return s.pelangganRepo.Save(pelanggan)
}
