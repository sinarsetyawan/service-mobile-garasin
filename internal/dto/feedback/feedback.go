package feedback

import "time"

// FeedbackRatingInput adalah rating satu aspek layanan.
type FeedbackRatingInput struct {
	Kategori string `json:"kategori"`
	Rating   int    `json:"rating"`
}

// SubmitFeedbackRequest adalah payload submit feedback dari app pelanggan.
type SubmitFeedbackRequest struct {
	TransaksiID uint64                `json:"transaksiId"`
	Ratings     []FeedbackRatingInput `json:"ratings"`
	Komentar    *string               `json:"komentar,omitempty"`
}

// FeedbackRatingDto adalah rating tiap aspek pada response.
type FeedbackRatingDto struct {
	Kategori string `json:"kategori"`
	Rating   int    `json:"rating"`
}

// FeedbackResponse adalah feedback ter-agregat per transaksi.
type FeedbackResponse struct {
	TransaksiID uint64              `json:"transaksiId"`
	Komentar    *string             `json:"komentar,omitempty"`
	Balasan     *string             `json:"balasan,omitempty"`
	Status      string              `json:"status"`
	AvgRating   float64             `json:"avgRating"`
	CreatedAt   time.Time           `json:"createdAt"`
	Ratings     []FeedbackRatingDto `json:"ratings"`
}

// FeedbackExistsResponse dipakai app untuk cek apakah transaksi sudah difeedback.
type FeedbackExistsResponse struct {
	Exists bool `json:"exists"`
}
