package repository

import (
	"mitra-bengkel/internal/config"
	"mitra-bengkel/internal/model"
	"strings"

	"gorm.io/gorm"
)

type LayananRepository struct {
	db *gorm.DB
}

func NewLayananRepository() *LayananRepository {
	return &LayananRepository{db: config.DB}
}

func (r *LayananRepository) ListPublishedByCabang(perusahaanID, cabangID uint64) ([]model.PublishedLayananRow, error) {
	var rows []model.PublishedLayananRow
	err := r.db.Raw(`
		SELECT l.id AS layanan_id,
		       l.kode_layanan,
		       COALESCE(NULLIF(TRIM(lc.nama_override), ''), l.nama_layanan) AS nama_layanan,
		       COALESCE(lc.harga_layanan_override, l.harga_layanan) AS harga_layanan,
		       COALESCE(lc.durasi_override, l.durasi) AS durasi
		FROM layanan l
		INNER JOIN layanan_cabang lc ON lc.layanan_id = l.id AND lc.cabang_id = ?
		WHERE l.perusahaan_id = ?
		  AND lc.is_publish = TRUE
		  AND lc.status = 'AKTIF'
		  AND l.status_layanan = '1'
		ORDER BY l.nama_layanan ASC
	`, cabangID, perusahaanID).Scan(&rows).Error
	return rows, err
}

func (r *LayananRepository) ListPublishedByCabangPaged(
	perusahaanID, cabangID uint64,
	keyword string,
	limit, offset int,
) ([]model.PublishedLayananRow, int64, error) {
	baseFrom := `
		FROM layanan l
		INNER JOIN layanan_cabang lc ON lc.layanan_id = l.id AND lc.cabang_id = ?
		WHERE l.perusahaan_id = ?
		  AND lc.is_publish = TRUE
		  AND lc.status = 'AKTIF'
		  AND l.status_layanan = '1'
	`
	args := []interface{}{cabangID, perusahaanID}
	keywordFilter := ""
	if kw := strings.TrimSpace(keyword); kw != "" {
		like := "%" + strings.ToLower(kw) + "%"
		keywordFilter = `
		  AND (
		    LOWER(l.kode_layanan) LIKE ?
		    OR LOWER(COALESCE(NULLIF(TRIM(lc.nama_override), ''), l.nama_layanan)) LIKE ?
		  )
		`
		args = append(args, like, like)
	}

	var total int64
	countSQL := "SELECT COUNT(*) " + baseFrom + keywordFilter
	if err := r.db.Raw(countSQL, args...).Scan(&total).Error; err != nil {
		return nil, 0, err
	}

	selectSQL := `
		SELECT l.id AS layanan_id,
		       l.kode_layanan,
		       COALESCE(NULLIF(TRIM(lc.nama_override), ''), l.nama_layanan) AS nama_layanan,
		       COALESCE(lc.harga_layanan_override, l.harga_layanan) AS harga_layanan,
		       COALESCE(lc.durasi_override, l.durasi) AS durasi
	` + baseFrom + keywordFilter + `
		ORDER BY nama_layanan ASC
		LIMIT ? OFFSET ?
	`
	selectArgs := append(append([]interface{}{}, args...), limit, offset)

	var rows []model.PublishedLayananRow
	err := r.db.Raw(selectSQL, selectArgs...).Scan(&rows).Error
	return rows, total, err
}

func (r *LayananRepository) FindPublishedByIDs(perusahaanID, cabangID uint64, layananIDs []uint64) ([]model.PublishedLayananRow, error) {
	if len(layananIDs) == 0 {
		return nil, nil
	}
	var rows []model.PublishedLayananRow
	err := r.db.Raw(`
		SELECT l.id AS layanan_id,
		       l.kode_layanan,
		       COALESCE(NULLIF(TRIM(lc.nama_override), ''), l.nama_layanan) AS nama_layanan,
		       COALESCE(lc.harga_layanan_override, l.harga_layanan) AS harga_layanan,
		       COALESCE(lc.durasi_override, l.durasi) AS durasi
		FROM layanan l
		INNER JOIN layanan_cabang lc ON lc.layanan_id = l.id AND lc.cabang_id = ?
		WHERE l.perusahaan_id = ?
		  AND l.id IN ?
		  AND lc.is_publish = TRUE
		  AND lc.status = 'AKTIF'
		  AND l.status_layanan = '1'
	`, cabangID, perusahaanID, layananIDs).Scan(&rows).Error
	return rows, err
}
