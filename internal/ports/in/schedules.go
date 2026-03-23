package in

import (
	"context"

	"github.com/room-booking/internal/domain"
	"github.com/google/uuid"
)

type ScheduleService interface {
	CreateSchedule(ctx context.Context, roomID uuid.UUID, daysOfWeek []int, startTime, endTime string) (*domain.Schedule, error)
}
