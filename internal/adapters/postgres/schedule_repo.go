package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/room-booking/internal/domain"
)

type ScheduleRepo struct {
	db *sql.DB
}

func NewScheduleRepo(db *sql.DB) *ScheduleRepo {
	return &ScheduleRepo{db: db}
}

func (r *ScheduleRepo) Create(ctx context.Context, schedule *domain.Schedule) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time) VALUES ($1,$2,$3,$4,$5)`,
		schedule.ID, schedule.RoomID, pq.Array(schedule.DaysOfWeek), schedule.StartTime, schedule.EndTime,
	)
	if err != nil {
		// unique_violation on room_id UNIQUE constraint
		var pgErr *pq.Error
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrScheduleExists
		}
		return err
	}
	return nil
}

func (r *ScheduleRepo) GetByRoomID(ctx context.Context, roomID uuid.UUID) (*domain.Schedule, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, room_id, days_of_week, start_time, end_time FROM schedules WHERE room_id=$1`, roomID)
	var s domain.Schedule
	// pq cannot scan integer[] directly into []int — scan into []int64 then convert
	var days []int64
	if err := row.Scan(&s.ID, &s.RoomID, pq.Array(&days), &s.StartTime, &s.EndTime); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	s.DaysOfWeek = make([]int, len(days))
	for i, d := range days {
		s.DaysOfWeek[i] = int(d)
	}
	return &s, nil
}
