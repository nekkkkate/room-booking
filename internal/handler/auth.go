package handler

import (
	"encoding/json"
	"net/http"

	"room-booking/internal/domain"
	"room-booking/internal/handler/middleware"
	"room-booking/internal/service"
)

type AuthHandler struct {
	authSvc *service.AuthService
}

func NewAuthHandler(authSvc *service.AuthService) *AuthHandler {
	return &AuthHandler{authSvc: authSvc}
}

// DummyLogin godoc
// @Summary      Получить тестовый JWT по роли
// @Description  Выдаёт тестовый JWT для указанной роли (admin / user). Для каждой роли возвращается фиксированный UUID пользователя.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body  body      dummyLoginRequest  true  "Роль"
// @Success      200   {object}  tokenResponse
// @Failure      400   {object}  swaggerErrorResponse
// @Failure      500   {object}  swaggerErrorResponse
// @Router       /dummyLogin [post]
func (h *AuthHandler) DummyLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Role string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}
	role := domain.Role(req.Role)
	if role != domain.RoleAdmin && role != domain.RoleUser {
		middleware.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "role must be 'admin' or 'user'")
		return
	}
	token, err := h.authSvc.DummyLogin(r.Context(), role)
	if err != nil {
		middleware.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}
	middleware.WriteJSON(w, http.StatusOK, map[string]string{"token": token})
}

// Register godoc
// @Summary      Регистрация пользователя
// @Description  Создаёт нового пользователя и возвращает его данные. Дополнительное задание.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body  body      registerRequest  true  "Данные для регистрации"
// @Success      201   {object}  userResponse
// @Failure      400   {object}  swaggerErrorResponse
// @Failure      500   {object}  swaggerErrorResponse
// @Router       /register [post]
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}
	if req.Email == "" || req.Password == "" {
		middleware.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "email and password are required")
		return
	}
	role := domain.Role(req.Role)
	if role != domain.RoleAdmin && role != domain.RoleUser {
		middleware.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "role must be 'admin' or 'user'")
		return
	}
	user, err := h.authSvc.Register(r.Context(), req.Email, req.Password, role)
	if err != nil {
		if err == service.ErrAlreadyExists {
			middleware.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "email already taken")
			return
		}
		middleware.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}
	middleware.WriteJSON(w, http.StatusCreated, map[string]any{"user": user})
}

// Login godoc
// @Summary      Авторизация по email и паролю
// @Description  Авторизует пользователя по email и паролю, возвращает JWT
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body  body      loginRequest  true  "Учётные данные"
// @Success      200   {object}  tokenResponse
// @Failure      401   {object}  swaggerErrorResponse
// @Failure      500   {object}  swaggerErrorResponse
// @Router       /login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}
	token, err := h.authSvc.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		middleware.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid credentials")
		return
	}
	middleware.WriteJSON(w, http.StatusOK, map[string]string{"token": token})
}
