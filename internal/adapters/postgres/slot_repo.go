package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/room-booking/internal/domain"
)

type SlotRepo struct {
	db *sql.DB
}

func NewSlotRepo(db *sql.DB) *SlotRepo {
	return &SlotRepo{db: db}
}

func (r *SlotRepo) UpsertSlots(ctx context.Context, slots []domain.Slot) error {
	if len(slots) == 0 {
		return nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO slots (id, room_id, start_time, end_time) VALUES ($1, $2, $3, $4) ON CONFLICT (id) DO NOTHING`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	defer func() { _ = stmt.Close() }()

	for _, s := range slots {
		if _, err := stmt.ExecContext(ctx, s.ID, s.RoomID, s.Start, s.End); err != nil {
			_ = tx.Rollback()
			// exclusion_violation (23P01) — overlapping slot, should never happen with
			// correct generateSlots logic, but we surface it clearly just in case.
			var pgErr *pq.Error
			if errors.As(err, &pgErr) && pgErr.Code == "23P01" {
				return fmt.Errorf("%w: overlapping slot detected", domain.ErrInvalidRequest)
			}
			return err
		}
	}

	return tx.Commit()
}

func (r *SlotRepo) ListAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error) {
	dayStart := date
	dayEnd := date.Add(24 * time.Hour)
	// LEFT JOIN + IS NULL выгоднее NOT EXISTS при наличии индекса на bookings(slot_id):
	// планировщик делает один проход по slots и один index lookup по bookings,
	// а не коррелированный подзапрос для каждой строки.
	rows, err := r.db.QueryContext(ctx, `
		SELECT s.id, s.room_id, s.start_time, s.end_time
		FROM slots s
		LEFT JOIN bookings b ON b.slot_id = s.id AND b.status = 'active'
		WHERE s.room_id = $1
		  AND s.start_time >= $2
		  AND s.start_time < $3
		  AND b.id IS NULL
		ORDER BY s.start_time ASC
	`, roomID, dayStart, dayEnd)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var slots []domain.Slot
	for rows.Next() {
		var s domain.Slot
		if err := rows.Scan(&s.ID, &s.RoomID, &s.Start, &s.End); err != nil {
			return nil, err
		}
		slots = append(slots, s)
	}
	if slots == nil {
		slots = []domain.Slot{}
	}
	return slots, rows.Err()
}

func (r *SlotRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Slot, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, room_id, start_time, end_time FROM slots WHERE id=$1`, id)
	var s domain.Slot
	if err := row.Scan(&s.ID, &s.RoomID, &s.Start, &s.End); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrSlotNotFound
		}
		return nil, err
	}
	return &s, nil
}
