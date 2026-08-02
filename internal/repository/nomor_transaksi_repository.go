package repository

import (
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"mitra-bengkel/internal/config"
	"mitra-bengkel/internal/model"
)

type NomorTransaksiRepository struct {
	db *gorm.DB
}

func NewNomorTransaksiRepository() *NomorTransaksiRepository {
	return &NomorTransaksiRepository{db: config.DB}
}

// NextKodeBooking generates BKyyMMddNN for the given cabang and booking date.
func (r *NomorTransaksiRepository) NextKodeBooking(perusahaanID, cabangID uint64, bookingDate time.Time) (string, error) {
	periode := bookingDate.Format("060102")
	var kode string

	err := r.db.Transaction(func(tx *gorm.DB) error {
		var nomor model.NomorTransaksi
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("perusahaan_id = ? AND cabang_id = ? AND tipe_transaksi = ? AND periode = ?",
				perusahaanID, cabangID, "BK", periode).
			First(&nomor).Error

		if err == gorm.ErrRecordNotFound {
			nomor = model.NomorTransaksi{
				PerusahaanID:  perusahaanID,
				CabangID:      cabangID,
				TipeTransaksi: "BK",
				Periode:       periode,
				NomorTerakhir: 0,
			}
			if err := tx.Create(&nomor).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}

		nomor.NomorTerakhir++
		if err := tx.Save(&nomor).Error; err != nil {
			return err
		}
		kode = fmt.Sprintf("BK%s%02d", periode, nomor.NomorTerakhir)
		return nil
	})
	return kode, err
}
