package repository

import (
	"errors"

	"mitra-bengkel/internal/config"
	"mitra-bengkel/internal/model"
	"mitra-bengkel/internal/util"

	"gorm.io/gorm"
)

type PelangganRepository struct {
	db *gorm.DB
}

func NewPelangganRepository() *PelangganRepository {
	return &PelangganRepository{db: config.DB}
}

func (r *PelangganRepository) FindByEmail(email string) (*model.Pelanggan, error) {
	email = util.NormalizeEmail(email)
	var pelanggan model.Pelanggan
	err := r.db.
		Where("LOWER(email) = ?", email).First(&pelanggan).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &pelanggan, nil
}

func (r *PelangganRepository) ExistsByEmail(email string) (bool, error) {
	email = util.NormalizeEmail(email)
	var count int64
	err := r.db.Model(&model.Pelanggan{}).Where("LOWER(email) = ?", email).Count(&count).Error
	return count > 0, err
}

func (r *PelangganRepository) FindByEmailOrProviderID(email, providerID string) (*model.Pelanggan, error) {
	email = util.NormalizeEmail(email)
	var pelanggan model.Pelanggan
	err := r.db.
		Where("LOWER(email) = ? OR provider_id = ?", email, providerID).First(&pelanggan).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &pelanggan, nil
}

func (r *PelangganRepository) Save(pelanggan *model.Pelanggan) error {
	return r.db.Save(pelanggan).Error
}

func (r *PelangganRepository) Create(pelanggan *model.Pelanggan) error {
	return r.db.Create(pelanggan).Error
}
