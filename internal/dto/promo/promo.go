package promo

import "time"

// PromoResponse mirrors the web admin promo shape (ui-bengkel src/types/promo.ts)
// so the same field names work across clients. The customer app reads this
// read-only to display active promos.
type PromoResponse struct {
	ID             uint64            `json:"id"`
	Kode           *string           `json:"kode"`
	Nama           string            `json:"nama"`
	Deskripsi      *string           `json:"deskripsi"`
	PromoKind      string            `json:"promoKind"`
	CabangID       *uint64           `json:"cabangId"`
	NamaCabang     *string           `json:"namaCabang"`
	TanggalMulai   time.Time         `json:"tanggalMulai"`
	TanggalSelesai time.Time         `json:"tanggalSelesai"`
	Kuota          *int              `json:"kuota"`
	KuotaTerpakai  int               `json:"kuotaTerpakai"`
	Status         string            `json:"status"`
	Targets        []PromoTargetDto  `json:"targets"`
	Rules          []PromoRuleDto    `json:"rules"`
	Benefits       []PromoBenefitDto `json:"benefits"`
}

type PromoTargetDto struct {
	TargetType string  `json:"targetType"`
	TargetID   *uint64 `json:"targetId"`
}

type PromoRuleDto struct {
	RuleType  string  `json:"ruleType"`
	Operator  *string `json:"operator"`
	RuleValue *string `json:"ruleValue"`
}

type PromoBenefitDto struct {
	BenefitType  string   `json:"benefitType"`
	BenefitValue *float64 `json:"benefitValue"`
	TargetType   *string  `json:"targetType"`
	TargetID     *uint64  `json:"targetId"`
}

// PromoListResponse is a paginated page of promos. Field names mirror
// PenjualanListResponse so the same client pagination shape works.
type PromoListResponse struct {
	Data        []PromoResponse `json:"data"`
	CurrentPage int             `json:"currentPage"`
	PerPage     int             `json:"perPage"`
	TotalPages  int             `json:"totalPages"`
	TotalItems  int64           `json:"totalItems"`
	HasNext     bool            `json:"hasNext"`
	HasPrevious bool            `json:"hasPrevious"`
}
