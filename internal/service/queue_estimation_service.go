package service

import (
	"math"
	"strings"
	"time"

	"mitra-bengkel/internal/model"
	"mitra-bengkel/internal/repository"
)

const (
	defaultSlotMinutes       = 45
	queueEstimationBuffer    = 15
	queueEstimationRound     = 10
	recommendedArrivalOffset = 15
)

// QueueEstimation holds customer-facing queue time estimates.
type QueueEstimation struct {
	Posisi             int
	EstimasiMenit      int
	PerkiraanDipanggil *time.Time
	PerkiraanSelesai   *time.Time
	DisarankanDatang   *time.Time
	DurasiLayananMenit int
}

type QueueEstimationService struct {
	antrianRepo        *repository.AntrianRepository
	bookingLayananRepo *repository.BookingServiceLayananRepository
	mekanikRepo        *repository.MekanikRepository
	operasionalRepo    *repository.OperasionalRepository
}

func NewQueueEstimationService(
	antrianRepo *repository.AntrianRepository,
	bookingLayananRepo *repository.BookingServiceLayananRepository,
	mekanikRepo *repository.MekanikRepository,
	operasionalRepo *repository.OperasionalRepository,
) *QueueEstimationService {
	return &QueueEstimationService{
		antrianRepo:        antrianRepo,
		bookingLayananRepo: bookingLayananRepo,
		mekanikRepo:        mekanikRepo,
		operasionalRepo:    operasionalRepo,
	}
}

func (s *QueueEstimationService) Estimate(target *model.Antrian, perusahaanID uint64) (*QueueEstimation, error) {
	if target == nil || target.CabangID == nil {
		return &QueueEstimation{}, nil
	}

	cabangID := *target.CabangID
	now := time.Now().In(time.Local)

	active, err := s.antrianRepo.ListActiveByCabangAndDate(&perusahaanID, &cabangID, target.TanggalAntrian)
	if err != nil {
		return nil, err
	}

	durasiByBooking, err := s.loadDurasiByBooking(active)
	if err != nil {
		return nil, err
	}

	posisi := countAhead(active, target.NomorAntrian)
	targetDurasi := bookingDurasi(target, durasiByBooking)

	switch target.StatusAntrian {
	case model.AntrianStatusCalling:
		calledAt := roundTimeDown(now, queueEstimationRound)
		return &QueueEstimation{
			Posisi:             posisi,
			EstimasiMenit:      0,
			PerkiraanDipanggil: &calledAt,
			DurasiLayananMenit: targetDurasi,
		}, nil

	case model.AntrianStatusOnProgress:
		remaining := effectiveRemainingMinutes(target, durasiByBooking, now)
		waitMinutes := roundDownMinutes(remaining+queueEstimationBuffer, queueEstimationRound)
		finishAt := clampToOperasional(now.Add(time.Duration(waitMinutes)*time.Minute), cabangID, s.operasionalRepo)
		finishAt = roundTimeDown(finishAt, queueEstimationRound)
		return &QueueEstimation{
			Posisi:             posisi,
			EstimasiMenit:      waitMinutes,
			PerkiraanSelesai:   &finishAt,
			DurasiLayananMenit: targetDurasi,
		}, nil
	}

	totalWork := 0
	for _, a := range active {
		if a.NomorAntrian >= target.NomorAntrian {
			break
		}
		totalWork += effectiveRemainingMinutes(&a, durasiByBooking, now)
	}

	mechanicCount, err := s.mekanikRepo.CountAktifByCabang(perusahaanID, cabangID)
	if err != nil {
		return nil, err
	}
	if mechanicCount < 1 {
		mechanicCount = 1
	}

	rawWait := int(math.Ceil(float64(totalWork) / float64(mechanicCount)))
	waitMinutes := roundDownMinutes(rawWait+queueEstimationBuffer, queueEstimationRound)
	if waitMinutes < queueEstimationRound && totalWork > 0 {
		waitMinutes = queueEstimationRound
	}

	baseTime := now
	if opening := s.jamBukaOnDate(now, cabangID); opening != nil && now.Before(*opening) {
		baseTime = *opening
	}

	minCalled := roundTimeDown(baseTime.Add(time.Duration(waitMinutes)*time.Minute), queueEstimationRound)
	calledAt := clampToOperasional(minCalled, cabangID, s.operasionalRepo)
	if calledAt.Before(minCalled) {
		calledAt = minCalled
	}

	finishAt := calledAt.Add(time.Duration(targetDurasi) * time.Minute)
	finishAt = clampToOperasional(finishAt, cabangID, s.operasionalRepo)
	if finishAt.Before(calledAt) {
		finishAt = calledAt.Add(time.Duration(targetDurasi) * time.Minute)
	}
	finishAt = roundTimeDown(finishAt, queueEstimationRound)

	arrivalAt := calledAt.Add(-time.Duration(recommendedArrivalOffset) * time.Minute)
	displayWait := int(calledAt.Sub(now).Minutes())
	if displayWait < 0 {
		displayWait = 0
	}
	displayWait = roundDownMinutes(displayWait, queueEstimationRound)

	return &QueueEstimation{
		Posisi:             posisi,
		EstimasiMenit:      displayWait,
		PerkiraanDipanggil: &calledAt,
		PerkiraanSelesai:   &finishAt,
		DisarankanDatang:   &arrivalAt,
		DurasiLayananMenit: targetDurasi,
	}, nil
}

func (s *QueueEstimationService) loadDurasiByBooking(active []model.Antrian) (map[uint64]int, error) {
	ids := make([]uint64, 0)
	seen := make(map[uint64]struct{})
	for i := range active {
		if active[i].BookingServiceID == nil {
			continue
		}
		id := *active[i].BookingServiceID
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return map[uint64]int{}, nil
	}

	items, err := s.bookingLayananRepo.ListByBookingIDs(ids)
	if err != nil {
		return nil, err
	}

	out := make(map[uint64]int, len(ids))
	for _, item := range items {
		if item.DurasiSnapshot == nil {
			continue
		}
		out[item.BookingServiceID] += *item.DurasiSnapshot
	}
	return out, nil
}

func countAhead(active []model.Antrian, nomorAntrian string) int {
	count := 0
	for _, a := range active {
		if a.NomorAntrian < nomorAntrian {
			count++
		}
	}
	return count
}

func bookingDurasi(a *model.Antrian, durasiByBooking map[uint64]int) int {
	if a.BookingServiceID != nil {
		if total, ok := durasiByBooking[*a.BookingServiceID]; ok && total > 0 {
			return total
		}
	}
	return defaultSlotMinutes
}

func effectiveRemainingMinutes(a *model.Antrian, durasiByBooking map[uint64]int, now time.Time) int {
	total := bookingDurasi(a, durasiByBooking)
	if a.StatusAntrian != model.AntrianStatusOnProgress {
		return total
	}

	elapsed := int(now.Sub(a.UpdatedAt).Minutes())
	if elapsed < 0 {
		elapsed = 0
	}
	remaining := total - elapsed
	if remaining < 0 {
		return 0
	}
	return remaining
}

func roundDownMinutes(minutes, interval int) int {
	if interval <= 1 {
		return minutes
	}
	return (minutes / interval) * interval
}

func roundTimeDown(t time.Time, intervalMin int) time.Time {
	if intervalMin <= 1 {
		return t.Truncate(time.Minute)
	}
	t = t.Truncate(time.Minute)
	roundedMin := (t.Minute() / intervalMin) * intervalMin
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), roundedMin, 0, 0, t.Location())
}

func isoWeekday(t time.Time) int {
	wd := int(t.Weekday())
	if wd == 0 {
		return 7
	}
	return wd
}

func parseClockOnDate(date time.Time, clock *string) *time.Time {
	if clock == nil {
		return nil
	}
	value := strings.TrimSpace(*clock)
	if value == "" {
		return nil
	}
	if len(value) == 5 {
		value += ":00"
	}
	parsed, err := time.ParseInLocation("15:04:05", value, date.Location())
	if err != nil {
		return nil
	}
	result := time.Date(date.Year(), date.Month(), date.Day(), parsed.Hour(), parsed.Minute(), 0, 0, date.Location())
	return &result
}

func clampToOperasional(t time.Time, cabangID uint64, operasionalRepo *repository.OperasionalRepository) time.Time {
	today := operasionalForDate(t, cabangID, operasionalRepo)
	if today == nil {
		return t
	}

	jamTutup := effectiveJamTutup(t, today.JamBuka, today.JamTutup)
	if jamTutup == nil {
		return t
	}
	if t.After(*jamTutup) {
		return *jamTutup
	}
	return t
}

func (s *QueueEstimationService) jamBukaOnDate(date time.Time, cabangID uint64) *time.Time {
	today := operasionalForDate(date, cabangID, s.operasionalRepo)
	if today == nil {
		return nil
	}
	opening := parseClockOnDate(date, today.JamBuka)
	if opening == nil {
		return nil
	}
	if opening.Hour() == 0 && opening.Minute() == 0 {
		return nil
	}
	return opening
}

func operasionalForDate(date time.Time, cabangID uint64, operasionalRepo *repository.OperasionalRepository) *model.Operasional {
	list, err := operasionalRepo.ListByCabangID(cabangID)
	if err != nil || len(list) == 0 {
		return nil
	}

	hari := isoWeekday(date)
	for i := range list {
		if list[i].Hari == hari {
			if list[i].IsLibur {
				return nil
			}
			return &list[i]
		}
	}
	return nil
}

// effectiveJamTutup returns a usable closing time for the given date.
// Midnight (00:00) jam_tutup is treated as invalid/unset — clamp is skipped.
func effectiveJamTutup(date time.Time, jamBuka, jamTutup *string) *time.Time {
	closing := parseClockOnDate(date, jamTutup)
	if closing == nil {
		return nil
	}
	// DB sometimes stores 00:00:00 for unset closing time; clamping to that
	// would force every post-midnight estimate back to 00:00.
	if closing.Hour() == 0 && closing.Minute() == 0 {
		return nil
	}
	opening := parseClockOnDate(date, jamBuka)
	if opening != nil && !closing.After(*opening) {
		return nil
	}
	return closing
}
