package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"room-booking/internal/handler/middleware"
	"room-booking/internal/service"
)

type ScheduleHandler struct {
	schedSvc *service.ScheduleService
}

func NewScheduleHandler(schedSvc *service.ScheduleService) *ScheduleHandler {
	return &ScheduleHandler{schedSvc: schedSvc}
}

// Create godoc
// @Summary      Создать расписание переговорки
// @Description  Создаёт расписание доступности переговорки (только один раз), изменение после создания недоступно. Длительность слота: 30 минут. Доступно только роли admin!
// @Tags         Schedules
// @Accept       json
// @Produce      json
// @Param        roomId  path      string                 true  "UUID переговорки"  format(uuid)
// @Param        body    body      createScheduleRequest  true  "Параметры расписания"
// @Success      201     {object}  scheduleResponse
// @Failure      400     {object}  swaggerErrorResponse
// @Failure      401     {object}  swaggerErrorResponse
// @Failure      403     {object}  swaggerErrorResponse
// @Failure      404     {object}  swaggerErrorResponse
// @Failure      409     {object}  swaggerErrorResponse  "Расписание уже существует (SCHEDULE_EXISTS)"
// @Failure      500     {object}  swaggerErrorResponse
// @Security     BearerAuth
// @Router       /rooms/{roomId}/schedule/create [post]
func (h *ScheduleHandler) Create(w http.ResponseWriter, r *http.Request) {
	roomID, err := uuid.Parse(chi.URLParam(r, "roomId"))
	if err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid roomId")
		return
	}

	var req struct {
		DaysOfWeek []int  `json:"daysOfWeek"`
		StartTime  string `json:"startTime"`
		EndTime    string `json:"endTime"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}
	if len(req.DaysOfWeek) == 0 {
		middleware.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "daysOfWeek is required")
		return
	}
	for _, d := range req.DaysOfWeek {
		if d < 1 || d > 7 {
			middleware.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "daysOfWeek values must be between 1 and 7")
			return
		}
	}
	if req.StartTime == "" || req.EndTime == "" {
		middleware.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "startTime and endTime are required")
		return
	}

	sch, err := h.schedSvc.Create(r.Context(), roomID, req.DaysOfWeek, req.StartTime, req.EndTime)
	if err != nil {
		switch err {
		case service.ErrNotFound:
			middleware.WriteError(w, http.StatusNotFound, "ROOM_NOT_FOUND", "room not found")
		case service.ErrAlreadyExists:
			middleware.WriteError(w, http.StatusConflict, "SCHEDULE_EXISTS", "schedule for this room already exists and cannot be changed")
		default:
			middleware.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		}
		return
	}
	middleware.WriteJSON(w, http.StatusCreated, map[string]any{"schedule": sch})
}
