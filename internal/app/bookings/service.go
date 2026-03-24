package bookings

import (
	"context"
	"log"
	"time"

	"github.com/google/uuid"

	"github.com/room-booking/internal/domain"
	"github.com/room-booking/internal/ports/out"
)

type Service struct {
	bookingRepo   out.BookingRepository
	slotRepo      out.SlotRepository
	conferenceSvc out.ConferenceService // optional: nil means disabled
}

func NewService(bookingRepo out.BookingRepository, slotRepo out.SlotRepository, conferenceSvc out.ConferenceService) *Service {
	return &Service{
		bookingRepo:   bookingRepo,
		slotRepo:      slotRepo,
		conferenceSvc: conferenceSvc,
	}
}

func (s *Service) CreateBooking(ctx context.Context, userID uuid.UUID, slotID uuid.UUID, createConferenceLink bool) (*domain.Booking, error) {
	// Validate slot exists
	slot, err := s.slotRepo.GetByID(ctx, slotID)
	if err != nil {
		return nil, domain.ErrSlotNotFound
	}

	// Reject past slots
	if slot.Start.Before(time.Now().UTC()) {
		return nil, domain.ErrSlotInPast
	}

	// Check for existing active booking (optimistic check before insert)
	booked, err := s.bookingRepo.HasActiveBooking(ctx, slotID)
	if err != nil {
		return nil, err
	}
	if booked {
		return nil, domain.ErrSlotBooked
	}

	// Persist booking first — conference link is best-effort and must not block this.
	booking := &domain.Booking{
		ID:        uuid.New(),
		SlotID:    slotID,
		UserID:    userID,
		Status:    domain.BookingStatusActive,
		CreatedAt: time.Now().UTC(),
	}
	if err := s.bookingRepo.Create(ctx, booking); err != nil {
		return nil, err
	}

	// Attempt to obtain conference link after the booking is safely stored.
	// Any failure here is logged and swallowed — the booking is NOT rolled back.
	// Rationale: conference links are a convenience feature; a degraded external
	// service must not prevent users from making reservations.
	if createConferenceLink && s.conferenceSvc != nil {
		// Use a short-lived context so a slow conference service does not hold
		// up the HTTP response beyond the overall request deadline.
		confCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()

		link, err := s.conferenceSvc.CreateLink(confCtx, booking.ID)
		if err != nil {
			// Non-fatal: log and continue without a link.
			log.Printf("[bookings] conference link unavailable for booking %s: %v", booking.ID, err)
		} else {
			booking.ConferenceLink = &link
			// Best-effort update — if this fails the booking still stands.
			if _, updateErr := s.bookingRepo.UpdateConferenceLink(ctx, booking.ID, link); updateErr != nil {
				log.Printf("[bookings] failed to persist conference link for booking %s: %v", booking.ID, updateErr)
				booking.ConferenceLink = nil
			}
		}
	}

	return booking, nil
}

func (s *Service) CancelBooking(ctx context.Context, userID uuid.UUID, bookingID uuid.UUID) (*domain.Booking, error) {
	booking, err := s.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, domain.ErrBookingNotFound
	}
	if booking.UserID != userID {
		return nil, domain.ErrForbidden
	}
	// Idempotent: already cancelled → return current state without another UPDATE
	if booking.Status == domain.BookingStatusCancelled {
		return booking, nil
	}
	return s.bookingRepo.UpdateStatus(ctx, bookingID, domain.BookingStatusCancelled)
}

func (s *Service) ListAllBookings(ctx context.Context, page, pageSize int) ([]domain.Booking, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	offset := (page - 1) * pageSize
	return s.bookingRepo.ListAll(ctx, offset, pageSize)
}

func (s *Service) ListMyBookings(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error) {
	return s.bookingRepo.ListByUserFuture(ctx, userID, time.Now().UTC())
}
