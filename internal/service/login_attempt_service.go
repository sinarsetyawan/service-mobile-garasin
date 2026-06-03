package service

import (
	"fmt"
	"sync"
	"time"
)

type loginAttempt struct {
	attempts       int
	lastAttempt    time.Time
	lockExpiration *time.Time
}

type LoginAttemptService struct {
	mu       sync.Mutex
	attempts map[string]*loginAttempt
}

func NewLoginAttemptService() *LoginAttemptService {
	return &LoginAttemptService{attempts: make(map[string]*loginAttempt)}
}

func (s *LoginAttemptService) LoginFailed(email string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	a, ok := s.attempts[email]
	if !ok {
		a = &loginAttempt{}
		s.attempts[email] = a
	}
	a.attempts++
	a.lastAttempt = time.Now()

	var lock *time.Time
	switch {
	case a.attempts == 5:
		t := time.Now().Add(30 * time.Second)
		lock = &t
	case a.attempts == 6:
		t := time.Now().Add(2 * time.Minute)
		lock = &t
	case a.attempts == 7:
		t := time.Now().Add(5 * time.Minute)
		lock = &t
	case a.attempts >= 10:
		t := time.Now().Add(15 * time.Minute)
		lock = &t
	}
	if lock != nil {
		a.lockExpiration = lock
	}
}

func (s *LoginAttemptService) LoginSucceeded(email string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.attempts, email)
}

func (s *LoginAttemptService) GetBlockedSeconds(email string) int64 {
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

func (s *LoginAttemptService) GetErrorMessage(seconds int64) string {
	if seconds <= 0 {
		return ""
	}
	if seconds >= 60 {
		minutes := (seconds + 59) / 60
		return fmt.Sprintf("Terlalu banyak percobaan login. Silakan coba lagi dalam %d menit.", minutes)
	}
	return fmt.Sprintf("Terlalu banyak percobaan login. Silakan coba lagi dalam %d detik.", seconds)
}
