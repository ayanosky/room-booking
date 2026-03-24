package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/room-booking/internal/domain"
)

type BookingRepo struct {
	db *sql.DB
}

func NewBookingRepo(db *sql.DB) *BookingRepo {
	return &BookingRepo{db: db}
}

func (r *BookingRepo) Create(ctx context.Context, booking *domain.Booking) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO bookings (id, slot_id, user_id, status, conference_link, created_at) VALUES ($1,$2,$3,$4,$5,$6)`,
		booking.ID, booking.SlotID, booking.UserID, booking.Status, booking.ConferenceLink, booking.CreatedAt,
	)
	if err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrSlotBooked
		}
		return err
	}
	return nil
}

func (r *BookingRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Booking, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, slot_id, user_id, status, conference_link, created_at FROM bookings WHERE id=$1`, id)
	return scanBooking(row)
}

func (r *BookingRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status string) (*domain.Booking, error) {
	row := r.db.QueryRowContext(ctx,
		`UPDATE bookings SET status=$1 WHERE id=$2 RETURNING id, slot_id, user_id, status, conference_link, created_at`,
		status, id,
	)
	return scanBooking(row)
}

func (r *BookingRepo) UpdateConferenceLink(ctx context.Context, id uuid.UUID, link string) (*domain.Booking, error) {
	row := r.db.QueryRowContext(ctx,
		`UPDATE bookings SET conference_link=$1 WHERE id=$2 RETURNING id, slot_id, user_id, status, conference_link, created_at`,
		link, id,
	)
	return scanBooking(row)
}

func (r *BookingRepo) ListAll(ctx context.Context, offset, limit int) ([]domain.Booking, int, error) {
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM bookings`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, slot_id, user_id, status, conference_link, created_at FROM bookings ORDER BY created_at DESC LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()
	bookings, err := scanBookings(rows)
	return bookings, total, err
}

func (r *BookingRepo) ListByUserFuture(ctx context.Context, userID uuid.UUID, now time.Time) ([]domain.Booking, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT b.id, b.slot_id, b.user_id, b.status, b.conference_link, b.created_at
		FROM bookings b
		JOIN slots s ON s.id = b.slot_id
		WHERE b.user_id = $1 AND s.start_time >= $2
		ORDER BY s.start_time ASC
	`, userID, now)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	return scanBookings(rows)
}

func (r *BookingRepo) HasActiveBooking(ctx context.Context, slotID uuid.UUID) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM bookings WHERE slot_id=$1 AND status='active'`, slotID).Scan(&count)
	return count > 0, err
}

func scanBooking(row *sql.Row) (*domain.Booking, error) {
	var b domain.Booking
	if err := row.Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrBookingNotFound
		}
		return nil, err
	}
	return &b, nil
}

func scanBookings(rows *sql.Rows) ([]domain.Booking, error) {
	var bookings []domain.Booking
	for rows.Next() {
		var b domain.Booking
		if err := rows.Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt); err != nil {
			return nil, err
		}
		bookings = append(bookings, b)
	}
	if bookings == nil {
		bookings = []domain.Booking{}
	}
	return bookings, rows.Err()
}
