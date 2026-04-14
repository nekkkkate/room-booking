package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"room-booking/internal/handler/middleware"
	"room-booking/internal/service"
)

type BookingHandler struct {
	bookingSvc *service.BookingService
}

func NewBookingHandler(bookingSvc *service.BookingService) *BookingHandler {
	return &BookingHandler{bookingSvc: bookingSvc}
}

// Create godoc
// @Summary      Создать бронь на слот
// @Description  Создаёт бронь на указанный слот от имени пользователя из JWT. Слот не должен быть в прошлом. Доступно только роли user.
// @Tags         Bookings
// @Accept       json
// @Produce      json
// @Param        body  body      createBookingRequest  true  "Данные для бронирования"
// @Success      201   {object}  bookingResponse
// @Failure      400   {object}  swaggerErrorResponse  "Неверный запрос или слот в прошлом (INVALID_REQUEST)"
// @Failure      401   {object}  swaggerErrorResponse
// @Failure      403   {object}  swaggerErrorResponse  "Бронирование доступно только роли user"
// @Failure      404   {object}  swaggerErrorResponse  "Слот не найден (SLOT_NOT_FOUND)"
// @Failure      409   {object}  swaggerErrorResponse  "Слот уже занят (SLOT_ALREADY_BOOKED)"
// @Failure      500   {object}  swaggerErrorResponse
// @Security     BearerAuth
// @Router       /bookings/create [post]
func (h *BookingHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.ContextKeyUserID).(uuid.UUID)

	var req struct {
		SlotID               string `json:"slotId"`
		CreateConferenceLink bool   `json:"createConferenceLink"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}
	slotID, err := uuid.Parse(req.SlotID)
	if err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid slotId")
		return
	}

	booking, err := h.bookingSvc.Create(r.Context(), slotID, userID, req.CreateConferenceLink)
	if err != nil {
		switch err {
		case service.ErrNotFound:
			middleware.WriteError(w, http.StatusNotFound, "SLOT_NOT_FOUND", "slot not found")
		case service.ErrSlotBooked:
			middleware.WriteError(w, http.StatusConflict, "SLOT_ALREADY_BOOKED", "slot is already booked")
		case service.ErrSlotInPast:
			middleware.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "cannot book a slot in the past")
		default:
			middleware.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		}
		return
	}
	middleware.WriteJSON(w, http.StatusCreated, map[string]any{"booking": booking})
}

// ListAll godoc
// @Summary      Список всех броней
// @Description  Возвращает список всех броней с пагинацией. Доступно только роли admin!
// @Tags         Bookings
// @Produce      json
// @Param        page      query     int  false  "Номер страницы (начиная с 1)"  default(1)   minimum(1)
// @Param        pageSize  query     int  false  "Размер страницы"               default(20)  minimum(1)  maximum(100)
// @Success      200  {object}  bookingsListResponse
// @Failure      400  {object}  swaggerErrorResponse
// @Failure      401  {object}  swaggerErrorResponse
// @Failure      403  {object}  swaggerErrorResponse
// @Failure      500  {object}  swaggerErrorResponse
// @Security     BearerAuth
// @Router       /bookings/list [get]
func (h *BookingHandler) ListAll(w http.ResponseWriter, r *http.Request) {
	page := 1
	pageSize := 20

	if p := r.URL.Query().Get("page"); p != "" {
		v, err := strconv.Atoi(p)
		if err != nil || v < 1 {
			middleware.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid page parameter")
			return
		}
		page = v
	}
	if ps := r.URL.Query().Get("pageSize"); ps != "" {
		v, err := strconv.Atoi(ps)
		if err != nil || v < 1 || v > 100 {
			middleware.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "pageSize must be between 1 and 100")
			return
		}
		pageSize = v
	}

	bookings, total, err := h.bookingSvc.ListAll(r.Context(), page, pageSize)
	if err != nil {
		middleware.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}
	middleware.WriteJSON(w, http.StatusOK, map[string]any{
		"bookings": bookings,
		"pagination": map[string]int{
			"page":     page,
			"pageSize": pageSize,
			"total":    total,
		},
	})
}

// ListMy godoc
// @Summary      Мои брони
// @Description  Возвращает брони текущего пользователя (из JWT) только на будущие слоты. Доступно только роли user!
// @Tags         Bookings
// @Produce      json
// @Success      200  {object}  myBookingsResponse
// @Failure      401  {object}  swaggerErrorResponse
// @Failure      403  {object}  swaggerErrorResponse
// @Failure      500  {object}  swaggerErrorResponse
// @Security     BearerAuth
// @Router       /bookings/my [get]
func (h *BookingHandler) ListMy(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.ContextKeyUserID).(uuid.UUID)
	bookings, err := h.bookingSvc.ListMyFuture(r.Context(), userID)
	if err != nil {
		middleware.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}
	middleware.WriteJSON(w, http.StatusOK, map[string]any{"bookings": bookings})
}

// Cancel godoc
// @Summary      Отменить бронь
// @Description  Отменяет бронь пользователя. Идемпотентная операция: повторный вызов на уже отменённой брони возвращает 200. Доступно только user для своей брони
// @Tags         Bookings
// @Produce      json
// @Param        bookingId  path      string  true  "UUID брони"  format(uuid)
// @Success      200        {object}  bookingResponse
// @Failure      401        {object}  swaggerErrorResponse
// @Failure      403        {object}  swaggerErrorResponse  "Чужая бронь или роль не user (FORBIDDEN)"
// @Failure      404        {object}  swaggerErrorResponse  "Бронь не найдена (BOOKING_NOT_FOUND)"
// @Failure      500        {object}  swaggerErrorResponse
// @Security     BearerAuth
// @Router       /bookings/{bookingId}/cancel [post]
func (h *BookingHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.ContextKeyUserID).(uuid.UUID)
	bookingID, err := uuid.Parse(chi.URLParam(r, "bookingId"))
	if err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid bookingId")
		return
	}

	booking, err := h.bookingSvc.Cancel(r.Context(), bookingID, userID)
	if err != nil {
		switch err {
		case service.ErrNotFound:
			middleware.WriteError(w, http.StatusNotFound, "BOOKING_NOT_FOUND", "booking not found")
		case service.ErrForbidden:
			middleware.WriteError(w, http.StatusForbidden, "FORBIDDEN", "cannot cancel another user's booking")
		default:
			middleware.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		}
		return
	}
	middleware.WriteJSON(w, http.StatusOK, map[string]any{"booking": booking})
}
