package schedules_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/room-booking/internal/app/schedules"
	"github.com/room-booking/internal/domain"
	"github.com/room-booking/tests/mocks"
)

var (
	testRoomID = uuid.New()
	testRoom   = &domain.Room{ID: testRoomID, Name: "Test Room"}
)

func TestCreateSchedule_Success(t *testing.T) {
	roomRepo := new(mocks.RoomRepository)
	schedRepo := new(mocks.ScheduleRepository)
	svc := schedules.NewService(roomRepo, schedRepo)

	roomRepo.On("GetByID", context.Background(), testRoomID).Return(testRoom, nil)
	schedRepo.On("GetByRoomID", context.Background(), testRoomID).Return(nil, nil)
	schedRepo.On("Create", context.Background(), mock.AnythingOfType("*domain.Schedule")).Return(nil)

	sched, err := svc.CreateSchedule(context.Background(), testRoomID, []int{1, 2, 3}, "09:00", "18:00")
	require.NoError(t, err)
	assert.Equal(t, testRoomID, sched.RoomID)
	assert.Equal(t, "09:00", sched.StartTime)
	assert.Equal(t, "18:00", sched.EndTime)
}

func TestCreateSchedule_RoomNotFound(t *testing.T) {
	roomRepo := new(mocks.RoomRepository)
	schedRepo := new(mocks.ScheduleRepository)
	svc := schedules.NewService(roomRepo, schedRepo)

	roomRepo.On("GetByID", context.Background(), testRoomID).Return(nil, domain.ErrRoomNotFound)

	_, err := svc.CreateSchedule(context.Background(), testRoomID, []int{1}, "09:00", "17:00")
	assert.ErrorIs(t, err, domain.ErrRoomNotFound)
}

func TestCreateSchedule_AlreadyExists(t *testing.T) {
	roomRepo := new(mocks.RoomRepository)
	schedRepo := new(mocks.ScheduleRepository)
	svc := schedules.NewService(roomRepo, schedRepo)

	existing := &domain.Schedule{RoomID: testRoomID}
	roomRepo.On("GetByID", context.Background(), testRoomID).Return(testRoom, nil)
	schedRepo.On("GetByRoomID", context.Background(), testRoomID).Return(existing, nil)

	_, err := svc.CreateSchedule(context.Background(), testRoomID, []int{1}, "09:00", "17:00")
	assert.ErrorIs(t, err, domain.ErrScheduleExists)
}

func TestCreateSchedule_InvalidDaysOfWeek(t *testing.T) {
	roomRepo := new(mocks.RoomRepository)
	schedRepo := new(mocks.ScheduleRepository)
	svc := schedules.NewService(roomRepo, schedRepo)

	roomRepo.On("GetByID", context.Background(), testRoomID).Return(testRoom, nil)
	schedRepo.On("GetByRoomID", context.Background(), testRoomID).Return(nil, nil)

	_, err := svc.CreateSchedule(context.Background(), testRoomID, []int{0, 8}, "09:00", "17:00")
	assert.ErrorIs(t, err, domain.ErrInvalidRequest)
}

func TestCreateSchedule_EmptyDays(t *testing.T) {
	roomRepo := new(mocks.RoomRepository)
	schedRepo := new(mocks.ScheduleRepository)
	svc := schedules.NewService(roomRepo, schedRepo)

	roomRepo.On("GetByID", context.Background(), testRoomID).Return(testRoom, nil)
	schedRepo.On("GetByRoomID", context.Background(), testRoomID).Return(nil, nil)

	_, err := svc.CreateSchedule(context.Background(), testRoomID, []int{}, "09:00", "17:00")
	assert.ErrorIs(t, err, domain.ErrInvalidRequest)
}

func TestCreateSchedule_StartAfterEnd(t *testing.T) {
	roomRepo := new(mocks.RoomRepository)
	schedRepo := new(mocks.ScheduleRepository)
	svc := schedules.NewService(roomRepo, schedRepo)

	roomRepo.On("GetByID", context.Background(), testRoomID).Return(testRoom, nil)
	schedRepo.On("GetByRoomID", context.Background(), testRoomID).Return(nil, nil)

	_, err := svc.CreateSchedule(context.Background(), testRoomID, []int{1}, "17:00", "09:00")
	assert.ErrorIs(t, err, domain.ErrInvalidRequest)
}

func TestCreateSchedule_RangeTooShort(t *testing.T) {
	roomRepo := new(mocks.RoomRepository)
	schedRepo := new(mocks.ScheduleRepository)
	svc := schedules.NewService(roomRepo, schedRepo)

	roomRepo.On("GetByID", context.Background(), testRoomID).Return(testRoom, nil)
	schedRepo.On("GetByRoomID", context.Background(), testRoomID).Return(nil, nil)

	_, err := svc.CreateSchedule(context.Background(), testRoomID, []int{1}, "09:00", "09:20")
	assert.ErrorIs(t, err, domain.ErrInvalidRequest)
}
