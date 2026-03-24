package slots

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/room-booking/internal/domain"
	"github.com/room-booking/internal/ports/out"
)

type Service struct {
	roomRepo     out.RoomRepository
	scheduleRepo out.ScheduleRepository
	slotRepo     out.SlotRepository
}

func NewService(roomRepo out.RoomRepository, scheduleRepo out.ScheduleRepository, slotRepo out.SlotRepository) *Service {
	return &Service{roomRepo: roomRepo, scheduleRepo: scheduleRepo, slotRepo: slotRepo}
}

func (s *Service) ListAvailableSlots(ctx context.Context, roomID uuid.UUID, dateStr string) ([]domain.Slot, error) {
	if _, err := s.roomRepo.GetByID(ctx, roomID); err != nil {
		return nil, domain.ErrRoomNotFound
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid date format", domain.ErrInvalidRequest)
	}
	date = time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)

	schedule, err := s.scheduleRepo.GetByRoomID(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if schedule == nil {
		return []domain.Slot{}, nil
	}

	goWeekday := int(date.Weekday())
	isoWeekday := goWeekday
	if isoWeekday == 0 {
		isoWeekday = 7
	}
	dayAllowed := false
	for _, d := range schedule.DaysOfWeek {
		if d == isoWeekday {
			dayAllowed = true
			break
		}
	}
	if !dayAllowed {
		return []domain.Slot{}, nil
	}

	generatedSlots := generateSlots(roomID, date, schedule)
	if len(generatedSlots) > 0 {
		if err := s.slotRepo.UpsertSlots(ctx, generatedSlots); err != nil {
			return nil, err
		}
	}

	return s.slotRepo.ListAvailable(ctx, roomID, date)
}

func generateSlots(roomID uuid.UUID, date time.Time, schedule *domain.Schedule) []domain.Slot {
	startMins := toMinutes(schedule.StartTime)
	endMins := toMinutes(schedule.EndTime)
	var slots []domain.Slot
	for cur := startMins; cur+30 <= endMins; cur += 30 {
		slotStart := date.Add(time.Duration(cur) * time.Minute)
		slotEnd := slotStart.Add(domain.SlotDuration)
		slots = append(slots, domain.Slot{
			ID:     deterministicSlotID(roomID, slotStart),
			RoomID: roomID,
			Start:  slotStart,
			End:    slotEnd,
		})
	}
	return slots
}

func deterministicSlotID(roomID uuid.UUID, start time.Time) uuid.UUID {
	namespace := uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")
	name := fmt.Sprintf("%s-%d", roomID.String(), start.Unix())
	return uuid.NewSHA1(namespace, []byte(name))
}

func toMinutes(t string) int {
	parts := strings.Split(t, ":")
	h, _ := strconv.Atoi(parts[0])
	m, _ := strconv.Atoi(parts[1])
	return h*60 + m
}
