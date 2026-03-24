package bookings_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/room-booking/internal/app/bookings"
	"github.com/room-booking/internal/domain"
	"github.com/room-booking/tests/mocks"
)

var (
	testUserID    = uuid.New()
	testSlotID    = uuid.New()
	testBookingID = uuid.New()
)

func futureSlot() *domain.Slot {
	start := time.Now().UTC().Add(2 * time.Hour)
	return &domain.Slot{ID: testSlotID, RoomID: uuid.New(), Start: start, End: start.Add(30 * time.Minute)}
}

func pastSlot() *domain.Slot {
	start := time.Now().UTC().Add(-2 * time.Hour)
	return &domain.Slot{ID: testSlotID, RoomID: uuid.New(), Start: start, End: start.Add(30 * time.Minute)}
}

// newSvc creates a service with no conference service (nil = disabled).
func newSvc(bookingRepo *mocks.BookingRepository, slotRepo *mocks.SlotRepository) *bookings.Service {
	return bookings.NewService(bookingRepo, slotRepo, nil)
}

// newSvcWithConference creates a service with a mock conference service.
func newSvcWithConference(bookingRepo *mocks.BookingRepository, slotRepo *mocks.SlotRepository, confSvc *mocks.ConferenceService) *bookings.Service {
	return bookings.NewService(bookingRepo, slotRepo, confSvc)
}

// ── CreateBooking ─────────────────────────────────────────────────────────────

func TestCreateBooking_Success(t *testing.T) {
	bookingRepo := new(mocks.BookingRepository)
	slotRepo := new(mocks.SlotRepository)
	svc := newSvc(bookingRepo, slotRepo)

	slotRepo.On("GetByID", context.Background(), testSlotID).Return(futureSlot(), nil)
	bookingRepo.On("HasActiveBooking", context.Background(), testSlotID).Return(false, nil)
	bookingRepo.On("Create", context.Background(), mock.AnythingOfType("*domain.Booking")).Return(nil)

	booking, err := svc.CreateBooking(context.Background(), testUserID, testSlotID, false)
	require.NoError(t, err)
	assert.Equal(t, testSlotID, booking.SlotID)
	assert.Equal(t, testUserID, booking.UserID)
	assert.Equal(t, domain.BookingStatusActive, booking.Status)
	assert.Nil(t, booking.ConferenceLink)
}

func TestCreateBooking_SlotNotFound(t *testing.T) {
	bookingRepo := new(mocks.BookingRepository)
	slotRepo := new(mocks.SlotRepository)
	svc := newSvc(bookingRepo, slotRepo)

	slotRepo.On("GetByID", context.Background(), testSlotID).Return(nil, domain.ErrSlotNotFound)

	_, err := svc.CreateBooking(context.Background(), testUserID, testSlotID, false)
	assert.ErrorIs(t, err, domain.ErrSlotNotFound)
}

func TestCreateBooking_SlotInPast(t *testing.T) {
	bookingRepo := new(mocks.BookingRepository)
	slotRepo := new(mocks.SlotRepository)
	svc := newSvc(bookingRepo, slotRepo)

	slotRepo.On("GetByID", context.Background(), testSlotID).Return(pastSlot(), nil)

	_, err := svc.CreateBooking(context.Background(), testUserID, testSlotID, false)
	assert.ErrorIs(t, err, domain.ErrSlotInPast)
}

func TestCreateBooking_SlotAlreadyBooked(t *testing.T) {
	bookingRepo := new(mocks.BookingRepository)
	slotRepo := new(mocks.SlotRepository)
	svc := newSvc(bookingRepo, slotRepo)

	slotRepo.On("GetByID", context.Background(), testSlotID).Return(futureSlot(), nil)
	bookingRepo.On("HasActiveBooking", context.Background(), testSlotID).Return(true, nil)

	_, err := svc.CreateBooking(context.Background(), testUserID, testSlotID, false)
	assert.ErrorIs(t, err, domain.ErrSlotBooked)
}

// ── Conference link ───────────────────────────────────────────────────────────

func TestCreateBooking_WithConferenceLink_Success(t *testing.T) {
	bookingRepo := new(mocks.BookingRepository)
	slotRepo := new(mocks.SlotRepository)
	confSvc := new(mocks.ConferenceService)
	svc := newSvcWithConference(bookingRepo, slotRepo, confSvc)

	expectedLink := "https://meet.example.com/conf-abc"

	slotRepo.On("GetByID", mock.Anything, testSlotID).Return(futureSlot(), nil)
	bookingRepo.On("HasActiveBooking", mock.Anything, testSlotID).Return(false, nil)
	bookingRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.Booking")).Return(nil)
	confSvc.On("CreateLink", mock.Anything, mock.AnythingOfType("uuid.UUID")).Return(expectedLink, nil)
	bookingRepo.On("UpdateConferenceLink", mock.Anything, mock.AnythingOfType("uuid.UUID"), expectedLink).
		Return(&domain.Booking{ID: testBookingID, ConferenceLink: &expectedLink}, nil)

	booking, err := svc.CreateBooking(context.Background(), testUserID, testSlotID, true)
	require.NoError(t, err)
	require.NotNil(t, booking.ConferenceLink)
	assert.Equal(t, expectedLink, *booking.ConferenceLink)
}

func TestCreateBooking_ConferenceServiceFails_BookingStillCreated(t *testing.T) {
	// Key scenario: conference service is down — booking must succeed without a link.
	bookingRepo := new(mocks.BookingRepository)
	slotRepo := new(mocks.SlotRepository)
	confSvc := new(mocks.ConferenceService)
	svc := newSvcWithConference(bookingRepo, slotRepo, confSvc)

	slotRepo.On("GetByID", mock.Anything, testSlotID).Return(futureSlot(), nil)
	bookingRepo.On("HasActiveBooking", mock.Anything, testSlotID).Return(false, nil)
	bookingRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.Booking")).Return(nil)
	confSvc.On("CreateLink", mock.Anything, mock.AnythingOfType("uuid.UUID")).
		Return("", errors.New("conference service unavailable"))

	booking, err := svc.CreateBooking(context.Background(), testUserID, testSlotID, true)
	// Booking must succeed
	require.NoError(t, err)
	assert.Equal(t, domain.BookingStatusActive, booking.Status)
	// No conference link, but no error
	assert.Nil(t, booking.ConferenceLink)
	// UpdateConferenceLink must NOT be called when CreateLink fails
	bookingRepo.AssertNotCalled(t, "UpdateConferenceLink")
}

func TestCreateBooking_ConferenceLinkPersistFails_BookingStillReturned(t *testing.T) {
	// Conference service returned a link, but DB update failed — booking still stands.
	bookingRepo := new(mocks.BookingRepository)
	slotRepo := new(mocks.SlotRepository)
	confSvc := new(mocks.ConferenceService)
	svc := newSvcWithConference(bookingRepo, slotRepo, confSvc)

	link := "https://meet.example.com/conf-xyz"

	slotRepo.On("GetByID", mock.Anything, testSlotID).Return(futureSlot(), nil)
	bookingRepo.On("HasActiveBooking", mock.Anything, testSlotID).Return(false, nil)
	bookingRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.Booking")).Return(nil)
	confSvc.On("CreateLink", mock.Anything, mock.AnythingOfType("uuid.UUID")).Return(link, nil)
	bookingRepo.On("UpdateConferenceLink", mock.Anything, mock.AnythingOfType("uuid.UUID"), link).
		Return(nil, errors.New("db error"))

	booking, err := svc.CreateBooking(context.Background(), testUserID, testSlotID, true)
	require.NoError(t, err)
	assert.Equal(t, domain.BookingStatusActive, booking.Status)
	// Link is nil because persist failed
	assert.Nil(t, booking.ConferenceLink)
}

func TestCreateBooking_NilConferenceService_IgnoresFlag(t *testing.T) {
	// createConferenceLink=true but service is nil — should not panic.
	bookingRepo := new(mocks.BookingRepository)
	slotRepo := new(mocks.SlotRepository)
	svc := newSvc(bookingRepo, slotRepo) // nil conference service

	slotRepo.On("GetByID", mock.Anything, testSlotID).Return(futureSlot(), nil)
	bookingRepo.On("HasActiveBooking", mock.Anything, testSlotID).Return(false, nil)
	bookingRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.Booking")).Return(nil)

	booking, err := svc.CreateBooking(context.Background(), testUserID, testSlotID, true)
	require.NoError(t, err)
	assert.Nil(t, booking.ConferenceLink)
}

// ── CancelBooking ─────────────────────────────────────────────────────────────

func TestCancelBooking_Success(t *testing.T) {
	bookingRepo := new(mocks.BookingRepository)
	slotRepo := new(mocks.SlotRepository)
	svc := newSvc(bookingRepo, slotRepo)

	active := &domain.Booking{ID: testBookingID, SlotID: testSlotID, UserID: testUserID, Status: domain.BookingStatusActive}
	cancelled := &domain.Booking{ID: testBookingID, SlotID: testSlotID, UserID: testUserID, Status: domain.BookingStatusCancelled}

	bookingRepo.On("GetByID", context.Background(), testBookingID).Return(active, nil)
	bookingRepo.On("UpdateStatus", context.Background(), testBookingID, domain.BookingStatusCancelled).Return(cancelled, nil)

	booking, err := svc.CancelBooking(context.Background(), testUserID, testBookingID)
	require.NoError(t, err)
	assert.Equal(t, domain.BookingStatusCancelled, booking.Status)
}

func TestCancelBooking_Idempotent(t *testing.T) {
	bookingRepo := new(mocks.BookingRepository)
	slotRepo := new(mocks.SlotRepository)
	svc := newSvc(bookingRepo, slotRepo)

	already := &domain.Booking{ID: testBookingID, UserID: testUserID, Status: domain.BookingStatusCancelled}
	bookingRepo.On("GetByID", context.Background(), testBookingID).Return(already, nil)

	booking, err := svc.CancelBooking(context.Background(), testUserID, testBookingID)
	require.NoError(t, err)
	assert.Equal(t, domain.BookingStatusCancelled, booking.Status)
	bookingRepo.AssertNotCalled(t, "UpdateStatus")
}

func TestCancelBooking_Forbidden(t *testing.T) {
	bookingRepo := new(mocks.BookingRepository)
	slotRepo := new(mocks.SlotRepository)
	svc := newSvc(bookingRepo, slotRepo)

	other := &domain.Booking{ID: testBookingID, UserID: uuid.New(), Status: domain.BookingStatusActive}
	bookingRepo.On("GetByID", context.Background(), testBookingID).Return(other, nil)

	_, err := svc.CancelBooking(context.Background(), testUserID, testBookingID)
	assert.ErrorIs(t, err, domain.ErrForbidden)
}

func TestCancelBooking_NotFound(t *testing.T) {
	bookingRepo := new(mocks.BookingRepository)
	slotRepo := new(mocks.SlotRepository)
	svc := newSvc(bookingRepo, slotRepo)

	bookingRepo.On("GetByID", context.Background(), testBookingID).Return(nil, domain.ErrBookingNotFound)

	_, err := svc.CancelBooking(context.Background(), testUserID, testBookingID)
	assert.ErrorIs(t, err, domain.ErrBookingNotFound)
}

// ── ListAllBookings ───────────────────────────────────────────────────────────

func TestListAllBookings(t *testing.T) {
	bookingRepo := new(mocks.BookingRepository)
	slotRepo := new(mocks.SlotRepository)
	svc := newSvc(bookingRepo, slotRepo)

	expected := []domain.Booking{{ID: uuid.New()}, {ID: uuid.New()}}
	bookingRepo.On("ListAll", context.Background(), 0, 20).Return(expected, 2, nil)

	result, total, err := svc.ListAllBookings(context.Background(), 1, 20)
	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, 2, total)
}

func TestListMyBookings(t *testing.T) {
	bookingRepo := new(mocks.BookingRepository)
	slotRepo := new(mocks.SlotRepository)
	svc := newSvc(bookingRepo, slotRepo)

	expected := []domain.Booking{{ID: uuid.New(), UserID: testUserID}}
	bookingRepo.On("ListByUserFuture", context.Background(), testUserID, mock.AnythingOfType("time.Time")).Return(expected, nil)

	result, err := svc.ListMyBookings(context.Background(), testUserID)
	require.NoError(t, err)
	assert.Len(t, result, 1)
}
