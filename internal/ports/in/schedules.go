package in

import (
	"context"

	"github.com/google/uuid"

	"github.com/room-booking/internal/domain"
)

type ScheduleService interface {
	CreateSchedule(ctx context.Context, roomID uuid.UUID, daysOfWeek []int, startTime, endTime string) (*domain.Schedule, error)
}
