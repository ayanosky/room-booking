package dto

// Error code constants matching the enum in api.yaml.
const (
	ErrCodeInvalidRequest  = "INVALID_REQUEST"
	ErrCodeUnauthorized    = "UNAUTHORIZED"
	ErrCodeNotFound        = "NOT_FOUND"
	ErrCodeRoomNotFound    = "ROOM_NOT_FOUND"
	ErrCodeSlotNotFound    = "SLOT_NOT_FOUND"
	ErrCodeSlotBooked      = "SLOT_ALREADY_BOOKED"
	ErrCodeBookingNotFound = "BOOKING_NOT_FOUND"
	ErrCodeForbidden       = "FORBIDDEN"
	ErrCodeScheduleExists  = "SCHEDULE_EXISTS"
	ErrCodeInternalError   = "INTERNAL_ERROR"
)

// ErrorDetail содержит код и описание ошибки.
type ErrorDetail struct {
	Code    string `json:"code"    example:"INVALID_REQUEST"`
	Message string `json:"message" example:"invalid request"`
}

// ErrorResponse — стандартный ответ с ошибкой.
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

func NewErrorResponse(code, message string) ErrorResponse {
	return ErrorResponse{Error: ErrorDetail{Code: code, Message: message}}
}
