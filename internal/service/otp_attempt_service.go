package service

import (
	"fmt"
	"sync"
	"time"
)

type otpAttempt struct {
	attempts       int
	lastAttempt    time.Time
	lockExpiration *time.Time
}

// OtpAttemptService rate-limits password-reset OTP requests per email, so a
// single address can't be used to spam Resend sends.
type OtpAttemptService struct {
	mu       sync.Mutex
	attempts map[string]*otpAttempt
}

func NewOtpAttemptService() *OtpAttemptService {
	return &OtpAttemptService{attempts: make(map[string]*otpAttempt)}
}

func (s *OtpAttemptService) RequestSent(email string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	a, ok := s.attempts[email]
	if !ok {
		a = &otpAttempt{}
		s.attempts[email] = a
	}
	a.attempts++
	a.lastAttempt = time.Now()

	var lock *time.Time
	switch {
	case a.attempts == 3:
		t := time.Now().Add(1 * time.Minute)
		lock = &t
	case a.attempts == 4:
		t := time.Now().Add(5 * time.Minute)
		lock = &t
	case a.attempts >= 5:
		t := time.Now().Add(15 * time.Minute)
		lock = &t
	}
	if lock != nil {
		a.lockExpiration = lock
	}
}

func (s *OtpAttemptService) RequestSucceeded(email string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.attempts, email)
}

func (s *OtpAttemptService) GetBlockedSeconds(email string) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()

	a, ok := s.attempts[email]
	if !ok || a.lockExpiration == nil {
		return 0
	}
	if time.Now().After(*a.lockExpiration) {
		return 0
	}
	return int64(time.Until(*a.lockExpiration).Seconds())
}

func (s *OtpAttemptService) GetErrorMessage(seconds int64) string {
	if seconds <= 0 {
		return ""
	}
	if seconds >= 60 {
		minutes := (seconds + 59) / 60
		return fmt.Sprintf("Terlalu banyak permintaan kode OTP. Silakan coba lagi dalam %d menit.", minutes)
	}
	return fmt.Sprintf("Terlalu banyak permintaan kode OTP. Silakan coba lagi dalam %d detik.", seconds)
}
