package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"room-booking/internal/domain"
)

type ScheduleRepo interface {
	GetByRoomID(ctx context.Context, roomID uuid.UUID) (*domain.Schedule, error)
	CreateWithSlots(ctx context.Context, roomID uuid.UUID, daysOfWeek []int, startTime, endTime string, slots []domain.SlotInput) (*domain.Schedule, error)
	ListAll(ctx context.Context) ([]*domain.Schedule, error)
	BulkInsertFutureSlots(ctx context.Context, roomID uuid.UUID, slots []domain.SlotInput) error
	GetMaxSlotStart(ctx context.Context, roomID uuid.UUID) (*time.Time, error)
}

type ScheduleService struct {
	repo     ScheduleRepo
	roomRepo RoomRepo
	days     int
}

func NewScheduleService(repo ScheduleRepo, roomRepo RoomRepo, generationDays int) *ScheduleService {
	return &ScheduleService{
		repo:     repo,
		roomRepo: roomRepo,
		days:     generationDays,
	}
}

func (s *ScheduleService) Create(ctx context.Context, roomID uuid.UUID, daysOfWeek []int, startTime, endTime string) (*domain.Schedule, error) {
	_, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return nil, ErrNotFound
	}

	_, err = s.repo.GetByRoomID(ctx, roomID)
	if err == nil {
		return nil, ErrAlreadyExists
	}

	slots := GenerateSlots(daysOfWeek, startTime, endTime, time.Now().UTC(), s.days)
	sch, err := s.repo.CreateWithSlots(ctx, roomID, daysOfWeek, startTime, endTime, slots)
	if err != nil {
		// тут нам строго обязательно нужно проверить на ошибку от базы данных на уникальность!!  (когда два запроса одновременно создают расписание, они могут пройти проверку на отсутвие расписания для команты, но кто-то из них быстрее запишет инсерт, а второй без этой проверки вернет 500 ошибку, что не очень корректно)
		if isUniqueViolation(err) {
			return nil, ErrAlreadyExists
		}
		return nil, fmt.Errorf("create schedule with slots: %w", err)
	}
	return sch, nil
}

func (s *ScheduleService) ExtendSlotsForAllRooms(ctx context.Context) error {
	schedules, err := s.repo.ListAll(ctx)
	if err != nil {
		return fmt.Errorf("list schedules: %w", err)
	}
	horizon := time.Now().UTC().AddDate(0, 0, s.days)
	for _, sch := range schedules {
		maxStart, err := s.repo.GetMaxSlotStart(ctx, sch.RoomID)
		if err != nil {
			continue
		}
		var from time.Time
		if maxStart != nil {
			from = maxStart.Add(30 * time.Minute)
		} else {
			from = time.Now().UTC()
		}
		if from.After(horizon) {
			continue
		}
		days := int(horizon.Sub(from).Hours()/24) + 1
		if days <= 0 {
			continue
		}
		slots := GenerateSlots(sch.DaysOfWeek, sch.StartTime, sch.EndTime, from, days)
		if len(slots) == 0 {
			continue
		}
		if err := s.repo.BulkInsertFutureSlots(ctx, sch.RoomID, slots); err != nil {
			return fmt.Errorf("extend slots for room %s: %w", sch.RoomID, err)
		}
	}
	return nil
}

func GenerateSlots(daysOfWeek []int, startTimeStr, endTimeStr string, from time.Time, days int) []domain.SlotInput {
	dowSet := make(map[time.Weekday]bool, len(daysOfWeek))
	for _, d := range daysOfWeek {
		dowSet[isoToGoWeekday(d)] = true
	}

	startH, startM := parseHHMM(startTimeStr)
	endH, endM := parseHHMM(endTimeStr)

	var slots []domain.SlotInput
	for i := 0; i < days; i++ {
		day := from.AddDate(0, 0, i)
		if !dowSet[day.Weekday()] {
			continue
		}
		dayDate := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.UTC)
		boundary := dayDate.Add(time.Duration(endH)*time.Hour + time.Duration(endM)*time.Minute)
		slotStart := dayDate.Add(time.Duration(startH)*time.Hour + time.Duration(startM)*time.Minute)
		for {
			slotEnd := slotStart.Add(30 * time.Minute)
			if slotEnd.After(boundary) {
				break
			}
			slots = append(slots, domain.SlotInput{Start: slotStart, End: slotEnd})
			slotStart = slotEnd
		}
	}
	return slots
}

func isoToGoWeekday(d int) time.Weekday {
	switch d {
	case 1:
		return time.Monday
	case 2:
		return time.Tuesday
	case 3:
		return time.Wednesday
	case 4:
		return time.Thursday
	case 5:
		return time.Friday
	case 6:
		return time.Saturday
	case 7:
		return time.Sunday
	default:
		return time.Sunday
	}
}

func parseHHMM(s string) (int, int) {
	var h, m int
	fmt.Sscanf(s, "%d:%d", &h, &m)
	return h, m
}
