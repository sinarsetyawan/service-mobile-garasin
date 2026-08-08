package repository

import (
	"gorm.io/gorm"
	"mitra-bengkel/internal/config"
)

type MekanikRepository struct {
	db *gorm.DB
}

func NewMekanikRepository() *MekanikRepository {
	return &MekanikRepository{db: config.DB}
}

// CountAktifByCabang counts mechanics assigned to a cabang with active membership.
func (r *MekanikRepository) CountAktifByCabang(perusahaanID, cabangID uint64) (int, error) {
	var count int64
	err := r.db.Raw(`
		SELECT COUNT(DISTINCT m.id)
		FROM mekanik m
		INNER JOIN users u ON u.id = m.user_id
		INNER JOIN mekanik_cabang mc ON mc.mekanik_id = m.id
		INNER JOIN user_perusahaan up ON up.user_id = u.id AND up.perusahaan_id = ?
		WHERE m.perusahaan_id = ?
		  AND mc.cabang_id = ?
		  AND mc.status = '1'
		  AND up.status = '1'
	`, perusahaanID, perusahaanID, cabangID).Scan(&count).Error
	return int(count), err
}
