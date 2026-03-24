package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	httpadapter "github.com/room-booking/internal/adapters/http"
	appauth "github.com/room-booking/internal/app/auth"
	"github.com/room-booking/internal/domain"
)

const testSecret = "handler-test-secret"

// ── mocks ────────────────────────────────────────────────────────────────────

type mockUserSvc struct{ mock.Mock }

func (m *mockUserSvc) Register(ctx context.Context, email, password, role string) (*domain.User, error) {
	args := m.Called(ctx, email, password, role)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *mockUserSvc) Login(ctx context.Context, email, password string) (string, error) {
	args := m.Called(ctx, email, password)
	return args.String(0), args.Error(1)
}

type mockRoomSvc struct{ mock.Mock }

func (m *mockRoomSvc) CreateRoom(ctx context.Context, name string, desc *string, cap *int) (*domain.Room, error) {
	args := m.Called(ctx, name, desc, cap)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Room), args.Error(1)
}
func (m *mockRoomSvc) ListRooms(ctx context.Context) ([]domain.Room, error) {
	args := m.Called(ctx)
	return args.Get(0).([]domain.Room), args.Error(1)
}

type mockScheduleSvc struct{ mock.Mock }

func (m *mockScheduleSvc) CreateSchedule(ctx context.Context, roomID uuid.UUID, days []int, start, end string) (*domain.Schedule, error) {
	args := m.Called(ctx, roomID, days, start, end)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Schedule), args.Error(1)
}

type mockSlotSvc struct{ mock.Mock }

func (m *mockSlotSvc) ListAvailableSlots(ctx context.Context, roomID uuid.UUID, date string) ([]domain.Slot, error) {
	args := m.Called(ctx, roomID, date)
	return args.Get(0).([]domain.Slot), args.Error(1)
}

type mockBookingSvc struct{ mock.Mock }

func (m *mockBookingSvc) CreateBooking(ctx context.Context, userID, slotID uuid.UUID, conf bool) (*domain.Booking, error) {
	args := m.Called(ctx, userID, slotID, conf)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Booking), args.Error(1)
}
func (m *mockBookingSvc) CancelBooking(ctx context.Context, userID, bookingID uuid.UUID) (*domain.Booking, error) {
	args := m.Called(ctx, userID, bookingID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Booking), args.Error(1)
}
func (m *mockBookingSvc) ListAllBookings(ctx context.Context, page, pageSize int) ([]domain.Booking, int, error) {
	args := m.Called(ctx, page, pageSize)
	return args.Get(0).([]domain.Booking), args.Int(1), args.Error(2)
}
func (m *mockBookingSvc) ListMyBookings(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]domain.Booking), args.Error(1)
}

// ── helpers ──────────────────────────────────────────────────────────────────

func setupServer(t *testing.T) (*httptest.Server, *appauth.Service, *mockUserSvc, *mockRoomSvc, *mockScheduleSvc, *mockSlotSvc, *mockBookingSvc) {
	t.Helper()
	authSvc := appauth.NewService(testSecret)
	userSvc := new(mockUserSvc)
	roomSvc := new(mockRoomSvc)
	schedSvc := new(mockScheduleSvc)
	slotSvc := new(mockSlotSvc)
	bookSvc := new(mockBookingSvc)

	mux := http.NewServeMux()
	h := httpadapter.NewHandler(authSvc, userSvc, roomSvc, schedSvc, slotSvc, bookSvc)
	h.RegisterRoutes(mux)

	return httptest.NewServer(mux), authSvc, userSvc, roomSvc, schedSvc, slotSvc, bookSvc
}

func adminToken(t *testing.T, authSvc *appauth.Service) string {
	t.Helper()
	tok, err := authSvc.DummyLogin(context.Background(), "admin")
	require.NoError(t, err)
	return tok
}

func userToken(t *testing.T, authSvc *appauth.Service) string {
	t.Helper()
	tok, err := authSvc.DummyLogin(context.Background(), "user")
	require.NoError(t, err)
	return tok
}

func doRequest(t *testing.T, method, url string, body interface{}, token string) *http.Response {
	t.Helper()
	var buf *bytes.Buffer
	if body != nil {
		b, _ := json.Marshal(body)
		buf = bytes.NewBuffer(b)
	} else {
		buf = bytes.NewBuffer(nil)
	}
	req, err := http.NewRequest(method, url, buf)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

// ── tests ─────────────────────────────────────────────────────────────────────

func TestHandleInfo(t *testing.T) {
	srv, _, _, _, _, _, _ := setupServer(t)
	defer srv.Close()

	// Spec says: return 200 for ANY request method
	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodHead} {
		req, err := http.NewRequest(method, srv.URL+"/_info", nil)
		require.NoError(t, err)
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode, "method %s should return 200", method)
		resp.Body.Close()
	}
}

func TestHandleDummyLogin_Admin(t *testing.T) {
	srv, _, _, _, _, _, _ := setupServer(t)
	defer srv.Close()

	resp := doRequest(t, http.MethodPost, srv.URL+"/dummyLogin", map[string]string{"role": "admin"}, "")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	var body map[string]string
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	assert.NotEmpty(t, body["token"])
}

func TestHandleDummyLogin_InvalidRole(t *testing.T) {
	srv, _, _, _, _, _, _ := setupServer(t)
	defer srv.Close()

	resp := doRequest(t, http.MethodPost, srv.URL+"/dummyLogin", map[string]string{"role": "superuser"}, "")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestHandleDummyLogin_NoBody(t *testing.T) {
	srv, _, _, _, _, _, _ := setupServer(t)
	defer srv.Close()

	resp := doRequest(t, http.MethodPost, srv.URL+"/dummyLogin", nil, "")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestHandleListRooms_Unauthorized(t *testing.T) {
	srv, _, _, _, _, _, _ := setupServer(t)
	defer srv.Close()

	resp := doRequest(t, http.MethodGet, srv.URL+"/rooms/list", nil, "")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestHandleListRooms_Success(t *testing.T) {
	srv, authSvc, _, roomSvc, _, _, _ := setupServer(t)
	defer srv.Close()

	rooms := []domain.Room{{ID: uuid.New(), Name: "A"}, {ID: uuid.New(), Name: "B"}}
	roomSvc.On("ListRooms", mock.Anything).Return(rooms, nil)

	resp := doRequest(t, http.MethodGet, srv.URL+"/rooms/list", nil, adminToken(t, authSvc))
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	var body struct {
		Rooms []domain.Room `json:"rooms"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	assert.Len(t, body.Rooms, 2)
}

func TestHandleCreateRoom_AdminOnly(t *testing.T) {
	srv, authSvc, _, _, _, _, _ := setupServer(t)
	defer srv.Close()

	resp := doRequest(t, http.MethodPost, srv.URL+"/rooms/create",
		map[string]string{"name": "Test"}, userToken(t, authSvc))
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
}

func TestHandleCreateRoom_Success(t *testing.T) {
	srv, authSvc, _, roomSvc, _, _, _ := setupServer(t)
	defer srv.Close()

	room := &domain.Room{ID: uuid.New(), Name: "New Room", CreatedAt: time.Now()}
	roomSvc.On("CreateRoom", mock.Anything, "New Room", (*string)(nil), (*int)(nil)).Return(room, nil)

	resp := doRequest(t, http.MethodPost, srv.URL+"/rooms/create",
		map[string]string{"name": "New Room"}, adminToken(t, authSvc))
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}

func TestHandleCreateRoom_EmptyName(t *testing.T) {
	srv, authSvc, _, _, _, _, _ := setupServer(t)
	defer srv.Close()

	resp := doRequest(t, http.MethodPost, srv.URL+"/rooms/create",
		map[string]string{"name": ""}, adminToken(t, authSvc))
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestHandleCreateSchedule_RoomNotFound(t *testing.T) {
	srv, authSvc, _, _, schedSvc, _, _ := setupServer(t)
	defer srv.Close()

	roomID := uuid.New()
	schedSvc.On("CreateSchedule", mock.Anything, roomID, mock.Anything, "09:00", "17:00").
		Return(nil, domain.ErrRoomNotFound)

	resp := doRequest(t, http.MethodPost, srv.URL+"/rooms/"+roomID.String()+"/schedule/create",
		map[string]interface{}{"daysOfWeek": []int{1}, "startTime": "09:00", "endTime": "17:00"},
		adminToken(t, authSvc))
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestHandleCreateSchedule_AlreadyExists(t *testing.T) {
	srv, authSvc, _, _, schedSvc, _, _ := setupServer(t)
	defer srv.Close()

	roomID := uuid.New()
	schedSvc.On("CreateSchedule", mock.Anything, roomID, mock.Anything, "09:00", "17:00").
		Return(nil, domain.ErrScheduleExists)

	resp := doRequest(t, http.MethodPost, srv.URL+"/rooms/"+roomID.String()+"/schedule/create",
		map[string]interface{}{"daysOfWeek": []int{1}, "startTime": "09:00", "endTime": "17:00"},
		adminToken(t, authSvc))
	assert.Equal(t, http.StatusConflict, resp.StatusCode)
}

func TestHandleCreateSchedule_InvalidRoomID(t *testing.T) {
	srv, authSvc, _, _, _, _, _ := setupServer(t)
	defer srv.Close()

	resp := doRequest(t, http.MethodPost, srv.URL+"/rooms/not-a-uuid/schedule/create",
		map[string]interface{}{"daysOfWeek": []int{1}, "startTime": "09:00", "endTime": "17:00"},
		adminToken(t, authSvc))
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestHandleListSlots_MissingDate(t *testing.T) {
	srv, authSvc, _, _, _, _, _ := setupServer(t)
	defer srv.Close()

	roomID := uuid.New()
	resp := doRequest(t, http.MethodGet, srv.URL+"/rooms/"+roomID.String()+"/slots/list",
		nil, userToken(t, authSvc))
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestHandleListSlots_RoomNotFound(t *testing.T) {
	srv, authSvc, _, _, _, slotSvc, _ := setupServer(t)
	defer srv.Close()

	roomID := uuid.New()
	slotSvc.On("ListAvailableSlots", mock.Anything, roomID, "2030-01-07").
		Return([]domain.Slot{}, domain.ErrRoomNotFound)

	resp := doRequest(t, http.MethodGet, srv.URL+"/rooms/"+roomID.String()+"/slots/list?date=2030-01-07",
		nil, userToken(t, authSvc))
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestHandleListSlots_Success(t *testing.T) {
	srv, authSvc, _, _, _, slotSvc, _ := setupServer(t)
	defer srv.Close()

	roomID := uuid.New()
	slots := []domain.Slot{
		{ID: uuid.New(), RoomID: roomID, Start: time.Now().Add(time.Hour), End: time.Now().Add(90 * time.Minute)},
	}
	slotSvc.On("ListAvailableSlots", mock.Anything, roomID, "2030-01-07").Return(slots, nil)

	resp := doRequest(t, http.MethodGet, srv.URL+"/rooms/"+roomID.String()+"/slots/list?date=2030-01-07",
		nil, userToken(t, authSvc))
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestHandleCreateBooking_UserOnly(t *testing.T) {
	srv, authSvc, _, _, _, _, _ := setupServer(t)
	defer srv.Close()

	resp := doRequest(t, http.MethodPost, srv.URL+"/bookings/create",
		map[string]string{"slotId": uuid.New().String()}, adminToken(t, authSvc))
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
}

func TestHandleCreateBooking_SlotNotFound(t *testing.T) {
	srv, authSvc, _, _, _, _, bookSvc := setupServer(t)
	defer srv.Close()

	slotID := uuid.New()
	bookSvc.On("CreateBooking", mock.Anything, appauth.RegularUserID, slotID, false).
		Return(nil, domain.ErrSlotNotFound)

	resp := doRequest(t, http.MethodPost, srv.URL+"/bookings/create",
		map[string]interface{}{"slotId": slotID.String()}, userToken(t, authSvc))
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestHandleCreateBooking_SlotAlreadyBooked(t *testing.T) {
	srv, authSvc, _, _, _, _, bookSvc := setupServer(t)
	defer srv.Close()

	slotID := uuid.New()
	bookSvc.On("CreateBooking", mock.Anything, appauth.RegularUserID, slotID, false).
		Return(nil, domain.ErrSlotBooked)

	resp := doRequest(t, http.MethodPost, srv.URL+"/bookings/create",
		map[string]interface{}{"slotId": slotID.String()}, userToken(t, authSvc))
	assert.Equal(t, http.StatusConflict, resp.StatusCode)
}

func TestHandleCreateBooking_SlotInPast(t *testing.T) {
	srv, authSvc, _, _, _, _, bookSvc := setupServer(t)
	defer srv.Close()

	slotID := uuid.New()
	bookSvc.On("CreateBooking", mock.Anything, appauth.RegularUserID, slotID, false).
		Return(nil, domain.ErrSlotInPast)

	resp := doRequest(t, http.MethodPost, srv.URL+"/bookings/create",
		map[string]interface{}{"slotId": slotID.String()}, userToken(t, authSvc))
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestHandleCreateBooking_Success(t *testing.T) {
	srv, authSvc, _, _, _, _, bookSvc := setupServer(t)
	defer srv.Close()

	slotID := uuid.New()
	booking := &domain.Booking{
		ID:        uuid.New(),
		SlotID:    slotID,
		UserID:    appauth.RegularUserID,
		Status:    domain.BookingStatusActive,
		CreatedAt: time.Now(),
	}
	bookSvc.On("CreateBooking", mock.Anything, appauth.RegularUserID, slotID, false).Return(booking, nil)

	resp := doRequest(t, http.MethodPost, srv.URL+"/bookings/create",
		map[string]interface{}{"slotId": slotID.String()}, userToken(t, authSvc))
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}

func TestHandleListAllBookings_AdminOnly(t *testing.T) {
	srv, authSvc, _, _, _, _, _ := setupServer(t)
	defer srv.Close()

	resp := doRequest(t, http.MethodGet, srv.URL+"/bookings/list", nil, userToken(t, authSvc))
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
}

func TestHandleListAllBookings_Success(t *testing.T) {
	srv, authSvc, _, _, _, _, bookSvc := setupServer(t)
	defer srv.Close()

	bookings := []domain.Booking{{ID: uuid.New(), Status: "active"}}
	bookSvc.On("ListAllBookings", mock.Anything, 1, 20).Return(bookings, 1, nil)

	resp := doRequest(t, http.MethodGet, srv.URL+"/bookings/list", nil, adminToken(t, authSvc))
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	var body struct {
		Bookings   []domain.Booking       `json:"bookings"`
		Pagination map[string]interface{} `json:"pagination"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	assert.Len(t, body.Bookings, 1)
}

func TestHandleListAllBookings_InvalidPageSize(t *testing.T) {
	srv, authSvc, _, _, _, _, _ := setupServer(t)
	defer srv.Close()

	resp := doRequest(t, http.MethodGet, srv.URL+"/bookings/list?pageSize=999", nil, adminToken(t, authSvc))
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestHandleMyBookings_UserOnly(t *testing.T) {
	srv, authSvc, _, _, _, _, _ := setupServer(t)
	defer srv.Close()

	resp := doRequest(t, http.MethodGet, srv.URL+"/bookings/my", nil, adminToken(t, authSvc))
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
}

func TestHandleMyBookings_Success(t *testing.T) {
	srv, authSvc, _, _, _, _, bookSvc := setupServer(t)
	defer srv.Close()

	bookings := []domain.Booking{{ID: uuid.New(), UserID: appauth.RegularUserID, Status: "active"}}
	bookSvc.On("ListMyBookings", mock.Anything, appauth.RegularUserID).Return(bookings, nil)

	resp := doRequest(t, http.MethodGet, srv.URL+"/bookings/my", nil, userToken(t, authSvc))
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestHandleCancelBooking_NotFound(t *testing.T) {
	srv, authSvc, _, _, _, _, bookSvc := setupServer(t)
	defer srv.Close()

	bookingID := uuid.New()
	bookSvc.On("CancelBooking", mock.Anything, appauth.RegularUserID, bookingID).
		Return(nil, domain.ErrBookingNotFound)

	resp := doRequest(t, http.MethodPost, srv.URL+"/bookings/"+bookingID.String()+"/cancel",
		nil, userToken(t, authSvc))
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestHandleCancelBooking_Forbidden(t *testing.T) {
	srv, authSvc, _, _, _, _, bookSvc := setupServer(t)
	defer srv.Close()

	bookingID := uuid.New()
	bookSvc.On("CancelBooking", mock.Anything, appauth.RegularUserID, bookingID).
		Return(nil, domain.ErrForbidden)

	resp := doRequest(t, http.MethodPost, srv.URL+"/bookings/"+bookingID.String()+"/cancel",
		nil, userToken(t, authSvc))
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
}

func TestHandleCancelBooking_Success(t *testing.T) {
	srv, authSvc, _, _, _, _, bookSvc := setupServer(t)
	defer srv.Close()

	bookingID := uuid.New()
	booking := &domain.Booking{ID: bookingID, Status: domain.BookingStatusCancelled}
	bookSvc.On("CancelBooking", mock.Anything, appauth.RegularUserID, bookingID).Return(booking, nil)

	resp := doRequest(t, http.MethodPost, srv.URL+"/bookings/"+bookingID.String()+"/cancel",
		nil, userToken(t, authSvc))
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestHandleCancelBooking_InvalidID(t *testing.T) {
	srv, authSvc, _, _, _, _, _ := setupServer(t)
	defer srv.Close()

	resp := doRequest(t, http.MethodPost, srv.URL+"/bookings/not-a-uuid/cancel",
		nil, userToken(t, authSvc))
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

// ── /register ─────────────────────────────────────────────────────────────────

func TestHandleRegister_Success(t *testing.T) {
	srv, _, userSvc, _, _, _, _ := setupServer(t)
	defer srv.Close()

	user := &domain.User{
		ID:    uuid.New(),
		Email: "alice@example.com",
		Role:  "user",
	}
	userSvc.On("Register", mock.Anything, "alice@example.com", "password123", "user").
		Return(user, nil)

	resp := doRequest(t, http.MethodPost, srv.URL+"/register",
		map[string]string{"email": "alice@example.com", "password": "password123", "role": "user"}, "")
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var body struct {
		User struct {
			ID    string `json:"id"`
			Email string `json:"email"`
			Role  string `json:"role"`
		} `json:"user"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	assert.Equal(t, "alice@example.com", body.User.Email)
	assert.Equal(t, "user", body.User.Role)
}

func TestHandleRegister_EmailTaken(t *testing.T) {
	srv, _, userSvc, _, _, _, _ := setupServer(t)
	defer srv.Close()

	userSvc.On("Register", mock.Anything, "alice@example.com", "password123", "user").
		Return(nil, domain.ErrEmailTaken)

	resp := doRequest(t, http.MethodPost, srv.URL+"/register",
		map[string]string{"email": "alice@example.com", "password": "password123", "role": "user"}, "")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestHandleRegister_InvalidRequest(t *testing.T) {
	srv, _, userSvc, _, _, _, _ := setupServer(t)
	defer srv.Close()

	userSvc.On("Register", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(nil, domain.ErrInvalidRequest)

	resp := doRequest(t, http.MethodPost, srv.URL+"/register",
		map[string]string{"email": "bad", "password": "short", "role": "user"}, "")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestHandleRegister_InvalidBody(t *testing.T) {
	srv, _, _, _, _, _, _ := setupServer(t)
	defer srv.Close()

	resp := doRequest(t, http.MethodPost, srv.URL+"/register", nil, "")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

// ── /login ────────────────────────────────────────────────────────────────────

func TestHandleLogin_Success(t *testing.T) {
	srv, _, userSvc, _, _, _, _ := setupServer(t)
	defer srv.Close()

	userSvc.On("Login", mock.Anything, "alice@example.com", "password123").
		Return("jwt-token-string", nil)

	resp := doRequest(t, http.MethodPost, srv.URL+"/login",
		map[string]string{"email": "alice@example.com", "password": "password123"}, "")
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var body struct {
		Token string `json:"token"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	assert.Equal(t, "jwt-token-string", body.Token)
}

func TestHandleLogin_InvalidCredentials(t *testing.T) {
	srv, _, userSvc, _, _, _, _ := setupServer(t)
	defer srv.Close()

	userSvc.On("Login", mock.Anything, "alice@example.com", "wrongpass").
		Return("", domain.ErrInvalidCredentials)

	resp := doRequest(t, http.MethodPost, srv.URL+"/login",
		map[string]string{"email": "alice@example.com", "password": "wrongpass"}, "")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestHandleLogin_InvalidBody(t *testing.T) {
	srv, _, _, _, _, _, _ := setupServer(t)
	defer srv.Close()

	resp := doRequest(t, http.MethodPost, srv.URL+"/login", nil, "")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}
