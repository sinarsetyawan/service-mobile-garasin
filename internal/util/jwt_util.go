package util

import (
	"errors"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"mitra-bengkel/internal/config"
)

var (
	blacklist   = make(map[string]struct{})
	blacklistMu sync.RWMutex
)

func BlacklistToken(token string) {
	blacklistMu.Lock()
	defer blacklistMu.Unlock()
	blacklist[token] = struct{}{}
}

func IsTokenBlacklisted(token string) bool {
	blacklistMu.RLock()
	defer blacklistMu.RUnlock()
	_, ok := blacklist[token]
	return ok
}

func signingKey() []byte {
	return []byte(config.App.JWTSecret)
}

func GenerateToken(email, role string, userID uint64, perusahaanID, cabangID *uint64) (string, error) {
	claims := jwt.MapClaims{
		"sub":    email,
		"role":   role,
		"userId": userID,
		"jti":    uuid.NewString(),
		"iat":    time.Now().Unix(),
		"exp":    time.Now().Add(time.Duration(config.App.JWTExpirationMs) * time.Millisecond).Unix(),
	}
	if perusahaanID != nil {
		claims["perusahaan_id"] = *perusahaanID
	}
	if cabangID != nil {
		claims["cabang_id"] = *cabangID
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(signingKey())
}

func GenerateRefreshToken(email string, userID uint64) (string, error) {
	claims := jwt.MapClaims{
		"sub":       email,
		"userId":    userID,
		"tokenType": "refresh",
		"jti":       uuid.NewString(),
		"iat":       time.Now().Unix(),
		"exp":       time.Now().Add(time.Duration(config.App.JWTRefreshExpirationMs) * time.Millisecond).Unix(),
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(signingKey())
}

func ParseToken(tokenStr string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return signingKey(), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

func ValidateToken(tokenStr string) bool {
	_, err := ParseToken(tokenStr)
	return err == nil
}

func IsRefreshToken(tokenStr string) bool {
	claims, err := ParseToken(tokenStr)
	if err != nil {
		return false
	}
	v, _ := claims["tokenType"].(string)
	return v == "refresh"
}

func ExtractEmail(tokenStr string) string {
	claims, err := ParseToken(tokenStr)
	if err != nil {
		return ""
	}
	v, _ := claims["sub"].(string)
	return v
}

func ExtractRole(tokenStr string) string {
	claims, err := ParseToken(tokenStr)
	if err != nil {
		return ""
	}
	v, _ := claims["role"].(string)
	return v
}

func ExtractUserID(tokenStr string) *uint64 {
	claims, err := ParseToken(tokenStr)
	if err != nil {
		return nil
	}
	return toUint64(claims["userId"])
}

func ExtractPerusahaanID(tokenStr string) *uint64 {
	claims, err := ParseToken(tokenStr)
	if err != nil {
		return nil
	}
	return toUint64(claims["perusahaan_id"])
}

func ExtractCabangID(tokenStr string) *uint64 {
	claims, err := ParseToken(tokenStr)
	if err != nil {
		return nil
	}
	return toUint64(claims["cabang_id"])
}

func toUint64(v interface{}) *uint64 {
	if v == nil {
		return nil
	}
	switch n := v.(type) {
	case float64:
		u := uint64(n)
		return &u
	case int64:
		u := uint64(n)
		return &u
	case int:
		u := uint64(n)
		return &u
	case uint64:
		return &n
	}
	return nil
}
