package handler

import (
	"encoding/json"
	"net/http"

	"room-booking/internal/handler/middleware"
	"room-booking/internal/service"
)

type RoomHandler struct {
	roomSvc *service.RoomService
}

func NewRoomHandler(roomSvc *service.RoomService) *RoomHandler {
	return &RoomHandler{roomSvc: roomSvc}
}

// Create godoc
// @Summary      Создать переговорку
// @Description  Создаёт новую переговорку. Доступно только роли admin.
// @Tags         Rooms
// @Accept       json
// @Produce      json
// @Param        body  body      createRoomRequest  true  "Данные переговорки"
// @Success      201   {object}  roomResponse
// @Failure      400   {object}  swaggerErrorResponse
// @Failure      401   {object}  swaggerErrorResponse
// @Failure      403   {object}  swaggerErrorResponse
// @Failure      500   {object}  swaggerErrorResponse
// @Security     BearerAuth
// @Router       /rooms/create [post]
func (h *RoomHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string  `json:"name"`
		Description *string `json:"description"`
		Capacity    *int    `json:"capacity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}
	if req.Name == "" {
		middleware.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "name is required")
		return
	}
	room, err := h.roomSvc.Create(r.Context(), req.Name, req.Description, req.Capacity)
	if err != nil {
		middleware.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}
	middleware.WriteJSON(w, http.StatusCreated, map[string]any{"room": room})
}

// List godoc
// @Summary      Список переговорок
// @Description  Возвращает список всех переговорок. Доступно admin и user.
// @Tags         Rooms
// @Produce      json
// @Success      200  {object}  roomsResponse
// @Failure      401  {object}  swaggerErrorResponse
// @Failure      500  {object}  swaggerErrorResponse
// @Security     BearerAuth
// @Router       /rooms/list [get]
func (h *RoomHandler) List(w http.ResponseWriter, r *http.Request) {
	rooms, err := h.roomSvc.List(r.Context())
	if err != nil {
		middleware.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}
	middleware.WriteJSON(w, http.StatusOK, map[string]any{"rooms": rooms})
}
