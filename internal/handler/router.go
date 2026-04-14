package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"room-booking/internal/domain"
	authmw "room-booking/internal/handler/middleware"
	"room-booking/internal/service"
)

// infoHandler godoc
// @Summary      Health check
// @Description  Возвращает 200 для любого запроса. Авторизация не требуется.
// @Tags         System
// @Produce      json
// @Success      200  {object}  infoResponse
// @Router       /_info [get]
func infoHandler(w http.ResponseWriter, r *http.Request) {
	authmw.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func NewRouter(
	authSvc *service.AuthService,
	authH *AuthHandler,
	roomH *RoomHandler,
	schedH *ScheduleHandler,
	slotH *SlotHandler,
	bookingH *BookingHandler,
) http.Handler {
	r := chi.NewRouter()

	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Logger)

	r.Get("/_info", infoHandler)

	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	r.Post("/dummyLogin", authH.DummyLogin)
	r.Post("/register", authH.Register)
	r.Post("/login", authH.Login)

	r.Group(func(r chi.Router) {
		r.Use(authmw.Auth(authSvc))

		r.With(authmw.RequireAnyRole(domain.RoleAdmin, domain.RoleUser)).
			Get("/rooms/list", roomH.List)

		r.With(authmw.RequireRole(domain.RoleAdmin)).
			Post("/rooms/create", roomH.Create)

		r.With(authmw.RequireRole(domain.RoleAdmin)).
			Post("/rooms/{roomId}/schedule/create", schedH.Create)

		r.With(authmw.RequireAnyRole(domain.RoleAdmin, domain.RoleUser)).
			Get("/rooms/{roomId}/slots/list", slotH.List)

		r.With(authmw.RequireRole(domain.RoleUser)).
			Post("/bookings/create", bookingH.Create)

		r.With(authmw.RequireRole(domain.RoleUser)).
			Get("/bookings/my", bookingH.ListMy)

		r.With(authmw.RequireRole(domain.RoleUser)).
			Post("/bookings/{bookingId}/cancel", bookingH.Cancel)

		r.With(authmw.RequireRole(domain.RoleAdmin)).
			Get("/bookings/list", bookingH.ListAll)
	})

	return r
}
