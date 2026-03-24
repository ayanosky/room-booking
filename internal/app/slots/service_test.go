package slots_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/room-booking/internal/app/slots"
	"github.com/room-booking/internal/domain"
	"github.com/room-booking/tests/mocks"
)

var (
	testRoomID = uuid.New()
	testRoom   = &domain.Room{ID: testRoomID, Name: "Test Room"}
)

func TestListAvailableSlots_RoomNotFound(t *testing.T) {
	roomRepo := new(mocks.RoomRepository)
	schedRepo := new(mocks.ScheduleRepository)
	slotRepo := new(mocks.SlotRepository)
	svc := slots.NewService(roomRepo, schedRepo, slotRepo)

	roomRepo.On("GetByID", context.Background(), testRoomID).Return(nil, domain.ErrRoomNotFound)

	_, err := svc.ListAvailableSlots(context.Background(), testRoomID, "2025-01-06")
	assert.ErrorIs(t, err, domain.ErrRoomNotFound)
}

func TestListAvailableSlots_InvalidDate(t *testing.T) {
	roomRepo := new(mocks.RoomRepository)
	schedRepo := new(mocks.ScheduleRepository)
	slotRepo := new(mocks.SlotRepository)
	svc := slots.NewService(roomRepo, schedRepo, slotRepo)

	roomRepo.On("GetByID", context.Background(), testRoomID).Return(testRoom, nil)

	_, err := svc.ListAvailableSlots(context.Background(), testRoomID, "bad-date")
	assert.ErrorIs(t, err, domain.ErrInvalidRequest)
}

func TestListAvailableSlots_NoSchedule(t *testing.T) {
	roomRepo := new(mocks.RoomRepository)
	schedRepo := new(mocks.ScheduleRepository)
	slotRepo := new(mocks.SlotRepository)
	svc := slots.NewService(roomRepo, schedRepo, slotRepo)

	roomRepo.On("GetByID", context.Background(), testRoomID).Return(testRoom, nil)
	schedRepo.On("GetByRoomID", context.Background(), testRoomID).Return(nil, nil)

	result, err := svc.ListAvailableSlots(context.Background(), testRoomID, "2025-01-06")
	require.NoError(t, err)
	assert.Empty(t, result)
}

func TestListAvailableSlots_DayNotInSchedule(t *testing.T) {
	roomRepo := new(mocks.RoomRepository)
	schedRepo := new(mocks.ScheduleRepository)
	slotRepo := new(mocks.SlotRepository)
	svc := slots.NewService(roomRepo, schedRepo, slotRepo)

	// 2025-01-06 is Monday (ISO=1)
	schedule := &domain.Schedule{
		RoomID:     testRoomID,
		DaysOfWeek: []int{6, 7}, // Saturday, Sunday only
		StartTime:  "09:00",
		EndTime:    "11:00",
	}
	roomRepo.On("GetByID", context.Background(), testRoomID).Return(testRoom, nil)
	schedRepo.On("GetByRoomID", context.Background(), testRoomID).Return(schedule, nil)

	result, err := svc.ListAvailableSlots(context.Background(), testRoomID, "2025-01-06")
	require.NoError(t, err)
	assert.Empty(t, result)
}

func TestListAvailableSlots_Success(t *testing.T) {
	roomRepo := new(mocks.RoomRepository)
	schedRepo := new(mocks.ScheduleRepository)
	slotRepo := new(mocks.SlotRepository)
	svc := slots.NewService(roomRepo, schedRepo, slotRepo)

	// 2025-01-06 is Monday (ISO=1)
	schedule := &domain.Schedule{
		RoomID:     testRoomID,
		DaysOfWeek: []int{1}, // Monday
		StartTime:  "09:00",
		EndTime:    "10:00",
	}
	date := time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC)
	expectedSlots := []domain.Slot{
		{ID: uuid.New(), RoomID: testRoomID, Start: date.Add(9 * time.Hour), End: date.Add(9*time.Hour + 30*time.Minute)},
		{ID: uuid.New(), RoomID: testRoomID, Start: date.Add(9*time.Hour + 30*time.Minute), End: date.Add(10 * time.Hour)},
	}

	roomRepo.On("GetByID", context.Background(), testRoomID).Return(testRoom, nil)
	schedRepo.On("GetByRoomID", context.Background(), testRoomID).Return(schedule, nil)
	slotRepo.On("UpsertSlots", context.Background(), mock.Anything).Return(nil)
	slotRepo.On("ListAvailable", context.Background(), testRoomID, date).Return(expectedSlots, nil)

	result, err := svc.ListAvailableSlots(context.Background(), testRoomID, "2025-01-06")
	require.NoError(t, err)
	assert.Len(t, result, 2)
}
