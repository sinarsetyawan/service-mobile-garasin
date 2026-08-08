package repository

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"gorm.io/gorm"
	"mitra-bengkel/internal/config"
	"mitra-bengkel/internal/model"
)

type AntrianRepository struct {
	db *gorm.DB
}

func NewAntrianRepository() *AntrianRepository {
	return &AntrianRepository{db: config.DB}
}

// activeStatuses are the non-terminal antrian states.
var activeStatuses = []string{
	model.AntrianStatusWaiting,
	model.AntrianStatusCalling,
	model.AntrianStatusOnProgress,
}

// terminalStatuses are the finished antrian states shown in history.
var terminalStatuses = []string{
	model.AntrianStatusDone,
	model.AntrianStatusSkipped,
	model.AntrianStatusCancel,
}

func (r *AntrianRepository) Create(a *model.Antrian) error {
	return r.db.Create(a).Error
}

// FindActiveByPelangganID returns the latest active antrian for the pelanggan,
// preloading Cabang, or (nil, nil) when none exists.
func (r *AntrianRepository) FindActiveByPelangganID(pelangganID uint64) (*model.Antrian, error) {
	var a model.Antrian
	err := r.db.Preload("Cabang").Preload("Loket").
		Where("pelanggan_id = ? AND status_antrian IN ?", pelangganID, activeStatuses).
		Order("created_at DESC").
		First(&a).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &a, nil
}

// FindHistoryByPelangganID returns the latest terminal (finished) antrian for
// the pelanggan, preloading Cabang, ordered newest-first and capped at limit.
func (r *AntrianRepository) FindHistoryByPelangganID(pelangganID uint64, limit int) ([]model.Antrian, error) {
	var list []model.Antrian
	err := r.db.Preload("Cabang").
		Where("pelanggan_id = ? AND status_antrian IN ?", pelangganID, terminalStatuses).
		Order("created_at DESC").
		Limit(limit).
		Find(&list).Error
	return list, err
}

func dayBounds(t time.Time) (time.Time, time.Time) {
	start := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	return start, start.Add(24*time.Hour - time.Nanosecond)
}

// ListActiveByCabangAndDate returns active antrian for a cabang/day ordered by queue number.
func (r *AntrianRepository) ListActiveByCabangAndDate(
	perusahaanID *uint64, cabangID *uint64, tanggal time.Time,
) ([]model.Antrian, error) {
	startOfDay, endOfDay := dayBounds(tanggal)

	q := r.db.Model(&model.Antrian{}).
		Where("status_antrian IN ? AND tanggal_antrian BETWEEN ? AND ?",
			activeStatuses, startOfDay, endOfDay)
	if perusahaanID != nil {
		q = q.Where("perusahaan_id = ?", *perusahaanID)
	}
	if cabangID != nil {
		q = q.Where("cabang_id = ?", *cabangID)
	}

	var list []model.Antrian
	err := q.Order("nomor_antrian ASC").Find(&list).Error
	return list, err
}

// CountAhead counts active antrian on the same cabang and day with a lower
// nomor_antrian than the given one (i.e. people ahead in line).
func (r *AntrianRepository) CountAhead(perusahaanID *uint64, cabangID *uint64, nomorAntrian string, tanggal time.Time) (int64, error) {
	startOfDay, endOfDay := dayBounds(tanggal)

	q := r.db.Model(&model.Antrian{}).
		Where("status_antrian IN ? AND tanggal_antrian BETWEEN ? AND ? AND nomor_antrian < ?",
			activeStatuses, startOfDay, endOfDay, nomorAntrian)
	if perusahaanID != nil {
		q = q.Where("perusahaan_id = ?", *perusahaanID)
	}
	if cabangID != nil {
		q = q.Where("cabang_id = ?", *cabangID)
	}

	var count int64
	err := q.Count(&count).Error
	return count, err
}

// NextNomorAntrian generates the next zero-padded queue number (e.g. "001")
// for the given perusahaan/cabang and date, mirroring the Spring service.
func (r *AntrianRepository) NextNomorAntrian(perusahaanID *uint64, cabangID *uint64, tanggal time.Time) (string, error) {
	startOfDay, endOfDay := dayBounds(tanggal)

	q := r.db.Model(&model.Antrian{}).
		Where("tanggal_antrian BETWEEN ? AND ?", startOfDay, endOfDay)
	if perusahaanID != nil {
		q = q.Where("perusahaan_id = ?", *perusahaanID)
	}
	if cabangID != nil {
		q = q.Where("cabang_id = ?", *cabangID)
	}

	var maxNomor *string
	if err := q.Select("MAX(nomor_antrian)").Scan(&maxNomor).Error; err != nil {
		return "", err
	}

	next := 1
	if maxNomor != nil {
		if n, err := strconv.Atoi(*maxNomor); err == nil {
			next = n + 1
		}
	}
	return fmt.Sprintf("%03d", next), nil
}
