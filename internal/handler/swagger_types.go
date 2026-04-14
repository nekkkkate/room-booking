package handler

import "room-booking/internal/domain"

type dummyLoginRequest struct {
	Role string `json:"role" example:"user" enums:"admin,user"`
}

type registerRequest struct {
	Email    string `json:"email" example:"user@example.com"`
	Password string `json:"password" example:"secret"`
	Role     string `json:"role" example:"user" enums:"admin,user"`
}

type loginRequest struct {
	Email    string `json:"email" example:"user@example.com"`
	Password string `json:"password" example:"secret"`
}

type createRoomRequest struct {
	Name        string  `json:"name" example:"Main Conference Room"`
	Description *string `json:"description,omitempty" example:"Big room on 3rd floor"`
	Capacity    *int    `json:"capacity,omitempty" example:"10"`
}

type createScheduleRequest struct {
	DaysOfWeek []int  `json:"daysOfWeek" example:"1,2,3,4,5"`
	StartTime  string `json:"startTime" example:"09:00"`
	EndTime    string `json:"endTime" example:"18:00"`
}

type createBookingRequest struct {
	SlotID               string `json:"slotId" example:"550e8400-e29b-41d4-a716-446655440000"`
	CreateConferenceLink bool   `json:"createConferenceLink" example:"false"`
}

type tokenResponse struct {
	Token string `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
}

type infoResponse struct {
	Status string `json:"status" example:"ok"`
}

type userResponse struct {
	User domain.User `json:"user"`
}

type roomResponse struct {
	Room domain.Room `json:"room"`
}

type roomsResponse struct {
	Rooms []domain.Room `json:"rooms"`
}

type scheduleResponse struct {
	Schedule domain.Schedule `json:"schedule"`
}

type slotsResponse struct {
	Slots []domain.Slot `json:"slots"`
}

type bookingResponse struct {
	Booking domain.Booking `json:"booking"`
}

type bookingsListResponse struct {
	Bookings   []domain.Booking `json:"bookings"`
	Pagination paginationInfo   `json:"pagination"`
}

type myBookingsResponse struct {
	Bookings []domain.Booking `json:"bookings"`
}

type paginationInfo struct {
	Page     int `json:"page" example:"1"`
	PageSize int `json:"pageSize" example:"20"`
	Total    int `json:"total" example:"100"`
}

type swaggerErrorBody struct {
	Code    string `json:"code" example:"INVALID_REQUEST"`
	Message string `json:"message" example:"invalid request"`
}

type swaggerErrorResponse struct {
	Error swaggerErrorBody `json:"error"`
}
