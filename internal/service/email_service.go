package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

const resendAPIURL = "https://api.resend.com/emails"

// EmailService sends transactional emails via the Resend HTTP API.
type EmailService struct {
	apiKey string
	from   string
}

func NewEmailService(apiKey, from string) *EmailService {
	return &EmailService{apiKey: apiKey, from: from}
}

type resendEmailRequest struct {
	From    string   `json:"from"`
	To      []string `json:"to"`
	Subject string   `json:"subject"`
	Html    string   `json:"html"`
}

// SendPasswordResetOtp emails a 6-digit password reset code to toEmail.
func (s *EmailService) SendPasswordResetOtp(toEmail, name, otp string) error {
	if s.apiKey == "" {
		return fmt.Errorf("resend api key belum dikonfigurasi")
	}

	greeting := "Halo"
	if name != "" {
		greeting = "Halo " + name
	}

	html := fmt.Sprintf(`
<div style="font-family: Arial, sans-serif; max-width: 560px; margin: 0 auto; padding: 24px;">
  <h2 style="color: #1d4ed8;">Reset Password</h2>
  <p>%s,</p>
  <p>Gunakan kode berikut untuk reset password akun Garasin Anda:</p>
  <div style="font-family: monospace; font-size: 28px; letter-spacing: 6px; text-align: center; border: 1px dashed #1d4ed8; border-radius: 8px; padding: 16px; margin: 24px 0;">%s</div>
  <p>Kode berlaku 10 menit. Abaikan email ini jika Anda tidak meminta reset password.</p>
  <p style="color: #6b7280; font-size: 12px; margin-top: 32px;">Tim Mitra Garasin</p>
</div>`, greeting, otp)

	body, err := json.Marshal(resendEmailRequest{
		From:    s.from,
		To:      []string{toEmail},
		Subject: "Kode Reset Password — Mitra Garasin",
		Html:    html,
	})
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, resendAPIURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("resend API mengembalikan status %d", resp.StatusCode)
	}
	return nil
}
