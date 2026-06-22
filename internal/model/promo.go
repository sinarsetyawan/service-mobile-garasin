package model

import "time"

// Promo is the header of a promo/voucher. Tables are owned & written by the
// admin service (service-mitra-bengkel, V4__promo.sql); the customer app only
// reads them. Scoped per perusahaan_id, optionally narrowed to a cabang
// (cabang_id NULL = berlaku untuk semua cabang tenant).
type Promo struct {
	ID             uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	PerusahaanID   uint64    `gorm:"column:perusahaan_id;not null" json:"perusahaan_id"`
	CabangID       *uint64   `gorm:"column:cabang_id" json:"cabang_id"`
	Kode           *string   `gorm:"column:kode" json:"kode"`
	Nama           string    `gorm:"column:nama;not null" json:"nama"`
	Deskripsi      *string   `gorm:"column:deskripsi" json:"deskripsi"`
	PromoKind      string    `gorm:"column:promo_kind;not null" json:"promo_kind"`
	TanggalMulai   time.Time `gorm:"column:tanggal_mulai;not null" json:"tanggal_mulai"`
	TanggalSelesai time.Time `gorm:"column:tanggal_selesai;not null" json:"tanggal_selesai"`
	Kuota          *int      `gorm:"column:kuota" json:"kuota"`
	KuotaTerpakai  int       `gorm:"column:kuota_terpakai" json:"kuota_terpakai"`
	Status         string    `gorm:"column:status;default:1" json:"status"`

	Cabang   *Cabang        `gorm:"foreignKey:CabangID" json:"cabang,omitempty"`
	Targets  []PromoTarget  `gorm:"foreignKey:PromoID" json:"targets,omitempty"`
	Rules    []PromoRule    `gorm:"foreignKey:PromoID" json:"rules,omitempty"`
	Benefits []PromoBenefit `gorm:"foreignKey:PromoID" json:"benefits,omitempty"`
}

func (Promo) TableName() string {
	return "promo"
}

// PromoTarget — promo berlaku untuk apa (SERVICE/PRODUCT/ALL_TRANSACTION/...).
type PromoTarget struct {
	ID         uint64  `gorm:"primaryKey;autoIncrement" json:"id"`
	PromoID    uint64  `gorm:"column:promo_id;not null" json:"promo_id"`
	TargetType string  `gorm:"column:target_type;not null" json:"target_type"`
	TargetID   *uint64 `gorm:"column:target_id" json:"target_id"`
}

func (PromoTarget) TableName() string {
	return "promo_target"
}

// PromoRule — syarat promo (mis. MIN_AMOUNT >= 300000).
type PromoRule struct {
	ID        uint64  `gorm:"primaryKey;autoIncrement" json:"id"`
	PromoID   uint64  `gorm:"column:promo_id;not null" json:"promo_id"`
	RuleType  string  `gorm:"column:rule_type;not null" json:"rule_type"`
	Operator  *string `gorm:"column:operator" json:"operator"`
	RuleValue *string `gorm:"column:rule_value" json:"rule_value"`
}

func (PromoRule) TableName() string {
	return "promo_rule"
}

// PromoBenefit — manfaat/hadiah promo (mis. PERCENTAGE_DISCOUNT 10).
type PromoBenefit struct {
	ID           uint64   `gorm:"primaryKey;autoIncrement" json:"id"`
	PromoID      uint64   `gorm:"column:promo_id;not null" json:"promo_id"`
	BenefitType  string   `gorm:"column:benefit_type;not null" json:"benefit_type"`
	BenefitValue *float64 `gorm:"column:benefit_value" json:"benefit_value"`
	TargetType   *string  `gorm:"column:target_type" json:"target_type"`
	TargetID     *uint64  `gorm:"column:target_id" json:"target_id"`
}

func (PromoBenefit) TableName() string {
	return "promo_benefit"
}
