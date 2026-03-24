package rooms_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/room-booking/internal/app/rooms"
	"github.com/room-booking/internal/domain"
	"github.com/room-booking/tests/mocks"
)

func TestCreateRoom_Success(t *testing.T) {
	repo := new(mocks.RoomRepository)
	svc := rooms.NewService(repo)

	desc := "Nice room"
	cap := 10
	repo.On("Create", context.Background(), mock.AnythingOfType("*domain.Room")).Return(nil)

	room, err := svc.CreateRoom(context.Background(), "Room A", &desc, &cap)
	require.NoError(t, err)
	assert.Equal(t, "Room A", room.Name)
	assert.Equal(t, &desc, room.Description)
	assert.Equal(t, &cap, room.Capacity)
}

func TestCreateRoom_EmptyName(t *testing.T) {
	repo := new(mocks.RoomRepository)
	svc := rooms.NewService(repo)

	_, err := svc.CreateRoom(context.Background(), "", nil, nil)
	assert.ErrorIs(t, err, domain.ErrInvalidRequest)
}

func TestCreateRoom_RepoError(t *testing.T) {
	repo := new(mocks.RoomRepository)
	svc := rooms.NewService(repo)

	repo.On("Create", context.Background(), mock.AnythingOfType("*domain.Room")).Return(errors.New("db error"))

	_, err := svc.CreateRoom(context.Background(), "Room B", nil, nil)
	assert.Error(t, err)
}

func TestListRooms_Success(t *testing.T) {
	repo := new(mocks.RoomRepository)
	svc := rooms.NewService(repo)

	expected := []domain.Room{{Name: "Room A"}, {Name: "Room B"}}
	repo.On("List", context.Background()).Return(expected, nil)

	result, err := svc.ListRooms(context.Background())
	require.NoError(t, err)
	assert.Len(t, result, 2)
}

func TestListRooms_Empty(t *testing.T) {
	repo := new(mocks.RoomRepository)
	svc := rooms.NewService(repo)

	repo.On("List", context.Background()).Return([]domain.Room{}, nil)

	result, err := svc.ListRooms(context.Background())
	require.NoError(t, err)
	assert.Empty(t, result)
}
