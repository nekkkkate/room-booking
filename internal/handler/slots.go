package handler

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"room-booking/internal/handler/middleware"
	"room-booking/internal/service"
)

type SlotHandler struct {
	slotSvc *service.SlotService
}

func NewSlotHandler(slotSvc *service.SlotService) *SlotHandler {
	return &SlotHandler{slotSvc: slotSvc}
}

// List godoc
// @Summary      Список доступных слотов
// @Description  Возвращает слоты, не занятые активной бронью, для указанной переговорки на указанную дату. Наиболее нагруженный эндпоинт (SLI 200 мс). Доступно admin и user.
// @Tags         Slots
// @Produce      json
// @Param        roomId  path      string  true  "UUID переговорки"  format(uuid)
// @Param        date    query     string  true  "Дата в формате YYYY-MM-DD (например: 2024-06-10)"  format(date)
// @Success      200     {object}  slotsResponse
// @Failure      400     {object}  swaggerErrorResponse  "Отсутствует или некорректен параметр date"
// @Failure      401     {object}  swaggerErrorResponse
// @Failure      404     {object}  swaggerErrorResponse  "Переговорка не найдена (ROOM_NOT_FOUND)"
// @Failure      500     {object}  swaggerErrorResponse
// @Security     BearerAuth
// @Router       /rooms/{roomId}/slots/list [get]
func (h *SlotHandler) List(w http.ResponseWriter, r *http.Request) {
	roomID, err := uuid.Parse(chi.URLParam(r, "roomId"))
	if err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid roomId")
		return
	}

	dateStr := r.URL.Query().Get("date")
	if dateStr == "" {
		middleware.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "date query parameter is required")
		return
	}
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "date must be in format YYYY-MM-DD")
		return
	}

	slots, err := h.slotSvc.ListAvailable(r.Context(), roomID, date)
	if err != nil {
		if err == service.ErrNotFound {
			middleware.WriteError(w, http.StatusNotFound, "ROOM_NOT_FOUND", "room not found")
			return
		}
		middleware.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}
	middleware.WriteJSON(w, http.StatusOK, map[string]any{"slots": slots})
}
