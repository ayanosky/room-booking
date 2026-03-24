package schedules

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/room-booking/internal/domain"
	"github.com/room-booking/internal/ports/out"
)

type Service struct {
	roomRepo     out.RoomRepository
	scheduleRepo out.ScheduleRepository
}

func NewService(roomRepo out.RoomRepository, scheduleRepo out.ScheduleRepository) *Service {
	return &Service{roomRepo: roomRepo, scheduleRepo: scheduleRepo}
}

func (s *Service) CreateSchedule(ctx context.Context, roomID uuid.UUID, daysOfWeek []int, startTime, endTime string) (*domain.Schedule, error) {
	// Validate room exists
	if _, err := s.roomRepo.GetByID(ctx, roomID); err != nil {
		return nil, domain.ErrRoomNotFound
	}

	// Check no existing schedule
	existing, _ := s.scheduleRepo.GetByRoomID(ctx, roomID)
	if existing != nil {
		return nil, domain.ErrScheduleExists
	}

	// Validate days of week
	if len(daysOfWeek) == 0 {
		return nil, fmt.Errorf("%w: daysOfWeek must not be empty", domain.ErrInvalidRequest)
	}
	for _, d := range daysOfWeek {
		if d < 1 || d > 7 {
			return nil, fmt.Errorf("%w: daysOfWeek values must be 1-7", domain.ErrInvalidRequest)
		}
	}

	// Validate time format and logic
	if err := validateTime(startTime); err != nil {
		return nil, fmt.Errorf("%w: invalid startTime", domain.ErrInvalidRequest)
	}
	if err := validateTime(endTime); err != nil {
		return nil, fmt.Errorf("%w: invalid endTime", domain.ErrInvalidRequest)
	}
	if !timeBefore(startTime, endTime) {
		return nil, fmt.Errorf("%w: startTime must be before endTime", domain.ErrInvalidRequest)
	}
	// Must allow at least one 30-min slot
	startMins := toMinutes(startTime)
	endMins := toMinutes(endTime)
	if endMins-startMins < 30 {
		return nil, fmt.Errorf("%w: time range must be at least 30 minutes", domain.ErrInvalidRequest)
	}

	schedule := &domain.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: daysOfWeek,
		StartTime:  startTime,
		EndTime:    endTime,
	}
	if err := s.scheduleRepo.Create(ctx, schedule); err != nil {
		if errors.Is(err, domain.ErrScheduleExists) {
			return nil, domain.ErrScheduleExists
		}
		return nil, err
	}
	return schedule, nil
}

func validateTime(t string) error {
	parts := strings.Split(t, ":")
	if len(parts) != 2 {
		return fmt.Errorf("invalid")
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return fmt.Errorf("invalid")
	}
	return nil
}

func toMinutes(t string) int {
	parts := strings.Split(t, ":")
	h, _ := strconv.Atoi(parts[0])
	m, _ := strconv.Atoi(parts[1])
	return h*60 + m
}

func timeBefore(a, b string) bool {
	return toMinutes(a) < toMinutes(b)
}
