package service

import (
	"context"
	"time"

	"google.golang.org/api/idtoken"
	"mitra-bengkel/internal/config"
	authdto "mitra-bengkel/internal/dto/auth"
	"mitra-bengkel/internal/exception"
	"mitra-bengkel/internal/model"
	"mitra-bengkel/internal/repository"
	"mitra-bengkel/internal/util"
)

type GoogleOAuthService struct {
	pelangganRepo *repository.PelangganRepository
}

func NewGoogleOAuthService(pelangganRepo *repository.PelangganRepository) *GoogleOAuthService {
	return &GoogleOAuthService{pelangganRepo: pelangganRepo}
}

func (s *GoogleOAuthService) AuthenticateWithGoogle(idTokenStr string) (*authdto.JwtResponse, error) {
	payload, err := idtoken.Validate(context.Background(), idTokenStr, config.App.GoogleOAuthClientID)
	if err != nil {
		return nil, exception.NewBusinessException("Gagal memverifikasi Google token: " + err.Error())
	}

	email, _ := payload.Claims["email"].(string)
	googleID := payload.Subject
	name, _ := payload.Claims["name"].(string)
	picture, _ := payload.Claims["picture"].(string)
	emailVerified, _ := payload.Claims["email_verified"].(bool)

	if !emailVerified {
		return nil, exception.NewBusinessException("Email Google belum terverifikasi")
	}

	pelanggan, err := s.pelangganRepo.FindByEmailOrProviderID(email, googleID)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	if pelanggan != nil {
		pelanggan.Provider = "google"
		pelanggan.ProviderID = googleID
		pelanggan.FotoProfile = picture
		if pelanggan.EmailVerifiedAt == nil {
			pelanggan.EmailVerifiedAt = &now
		}
		if pelanggan.Nama == "" {
			pelanggan.Nama = name
		}
		pelanggan.UpdatedAt = now
		if err := s.pelangganRepo.Save(pelanggan); err != nil {
			return nil, err
		}
	} else {
		pelanggan, err = s.createGooglePelanggan(email, name, picture, googleID)
		if err != nil {
			return nil, err
		}
	}

	accessToken, err := util.GenerateToken(pelanggan.Email, rolePelanggan, pelanggan.ID, pelanggan.PerusahaanID, nil)
	if err != nil {
		return nil, err
	}
	refreshToken, err := util.GenerateRefreshToken(pelanggan.Email, pelanggan.ID)
	if err != nil {
		return nil, err
	}

	return &authdto.JwtResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    86400,
		User:         s.convertToUserResponse(pelanggan),
	}, nil
}

func (s *GoogleOAuthService) createGooglePelanggan(email, name, picture, googleID string) (*model.Pelanggan, error) {
	displayName := name
	if displayName == "" {
		displayName = "Google User"
	}

	now := time.Now()
	pelanggan := &model.Pelanggan{
		Email:           email,
		Nama:            displayName,
		FotoProfile:     picture,
		Status:          "1",
		Provider:        "google",
		ProviderID:      googleID,
		EmailVerifiedAt: &now,
	}
	if err := s.pelangganRepo.Create(pelanggan); err != nil {
		return nil, err
	}
	return pelanggan, nil
}

func (s *GoogleOAuthService) convertToUserResponse(p *model.Pelanggan) authdto.UserResponse {
	resp := authdto.UserResponse{
		ID:          p.ID,
		Email:       p.Email,
		Nama:        p.Nama,
		Role:        rolePelanggan,
		NoHp:        p.NoHp,
		Alamat:      p.Alamat,
		FotoProfile: p.FotoProfile,
		Provider:    p.Provider,
		ProviderID:  p.ProviderID,
		Status:      p.Status,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
	emailVerified := p.EmailVerifiedAt != nil
	resp.EmailVerified = &emailVerified
	if p.Perusahaan != nil {
		resp.NamaPerusahaan = p.Perusahaan.NamaPerusahaan
		resp.StatusPlatform = p.Perusahaan.StatusPlatform
	}
	return resp
}
