package dto

import "github.com/room-booking/internal/domain"

type Schedule struct {
	ID         string `json:"id,omitempty" example:"550e8400-e29b-41d4-a716-446655440001"`
	RoomID     string `json:"roomId"       example:"550e8400-e29b-41d4-a716-446655440000"`
	DaysOfWeek []int  `json:"daysOfWeek"   example:"1,2,3,4,5"`
	StartTime  string `json:"startTime"    example:"09:00"`
	EndTime    string `json:"endTime"      example:"18:00"`
}

type CreateScheduleRequest struct {
	DaysOfWeek []int  `json:"daysOfWeek" example:"1,2,3,4,5"`
	StartTime  string `json:"startTime"  example:"09:00"`
	EndTime    string `json:"endTime"    example:"18:00"`
}

type CreateScheduleResponse struct {
	Schedule Schedule `json:"schedule"`
}

func ScheduleFromDomain(s domain.Schedule) Schedule {
	return Schedule{
		ID:         s.ID.String(),
		RoomID:     s.RoomID.String(),
		DaysOfWeek: s.DaysOfWeek,
		StartTime:  s.StartTime,
		EndTime:    s.EndTime,
	}
}
