package e2e_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"room-booking/internal/config"
	"room-booking/internal/handler"
	"room-booking/internal/repository"
	"room-booking/internal/service"
)

func setupTestServer(t *testing.T) (http.Handler, func()) {
	t.Helper()
	ctx := context.Background()

	pgc, err := tcpostgres.Run(ctx,
		"postgres:16-alpine",
		tcpostgres.WithDatabase("room_booking_test"),
		tcpostgres.WithUsername("postgres"),
		tcpostgres.WithPassword("postgres"),
		tcpostgres.BasicWaitStrategies(),
	)
	require.NoError(t, err)

	dsn, err := pgc.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	err = repository.RunMigrations(dsn)
	require.NoError(t, err)

	pool, err := repository.NewPool(ctx, dsn)
	require.NoError(t, err)

	cfg := &config.Config{
		JWTSecret:          "test-secret-key-1234567890abcdef",
		SlotGenerationDays: 30,
	}

	userRepo := repository.NewUserRepository(pool)
	roomRepo := repository.NewRoomRepository(pool)
	schedRepo := repository.NewScheduleRepository(pool)
	slotRepo := repository.NewSlotRepository(pool)
	bookingRepo := repository.NewBookingRepository(pool)

	authSvc := service.NewAuthService(userRepo, cfg.JWTSecret)
	roomSvc := service.NewRoomService(roomRepo)
	schedSvc := service.NewScheduleService(schedRepo, roomRepo, cfg.SlotGenerationDays)
	slotSvc := service.NewSlotService(slotRepo, roomRepo)
	bookingSvc := service.NewBookingService(bookingRepo, slotRepo, nil)

	authH := handler.NewAuthHandler(authSvc)
	roomH := handler.NewRoomHandler(roomSvc)
	schedH := handler.NewScheduleHandler(schedSvc)
	slotH := handler.NewSlotHandler(slotSvc)
	bookingH := handler.NewBookingHandler(bookingSvc)

	router := handler.NewRouter(authSvc, authH, roomH, schedH, slotH, bookingH)

	cleanup := func() {
		pool.Close()
		pgc.Terminate(ctx) //nolint:errcheck
	}
	return router, cleanup
}

func doJSON(t *testing.T, router http.Handler, method, path string, body any, token string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		require.NoError(t, json.NewEncoder(&buf).Encode(body))
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	return rr
}

func getToken(t *testing.T, router http.Handler, role string) string {
	t.Helper()
	rr := doJSON(t, router, http.MethodPost, "/dummyLogin", map[string]string{"role": role}, "")
	require.Equal(t, http.StatusOK, rr.Code, "dummyLogin response: %s", rr.Body.String())
	var resp map[string]string
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	return resp["token"]
}

func decodeJSON(t *testing.T, rr *httptest.ResponseRecorder, v any) {
	t.Helper()
	require.NoError(t, json.NewDecoder(rr.Body).Decode(v))
}

func TestE2E_CreateRoomScheduleBooking(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping e2e test in short mode")
	}
	router, cleanup := setupTestServer(t)
	defer cleanup()

	adminToken := getToken(t, router, "admin")
	userToken := getToken(t, router, "user")

	rr := doJSON(t, router, http.MethodPost, "/rooms/create",
		map[string]any{"name": "Room Alpha", "capacity": 10},
		adminToken,
	)
	require.Equal(t, http.StatusCreated, rr.Code, "create room: %s", rr.Body.String())

	var roomResp struct {
		Room struct {
			ID string `json:"id"`
		} `json:"room"`
	}
	decodeJSON(t, rr, &roomResp)
	roomID := roomResp.Room.ID
	require.NotEmpty(t, roomID)

	weekday := int(time.Now().UTC().Weekday())
	if weekday == 0 {
		weekday = 7
	}
	tomorrow := time.Now().UTC().AddDate(0, 0, 1)
	tomorrowDow := int(tomorrow.Weekday())
	if tomorrowDow == 0 {
		tomorrowDow = 7
	}

	rr = doJSON(t, router, http.MethodPost, fmt.Sprintf("/rooms/%s/schedule/create", roomID),
		map[string]any{
			"daysOfWeek": []int{tomorrowDow},
			"startTime":  "09:00",
			"endTime":    "11:00",
		},
		adminToken,
	)
	require.Equal(t, http.StatusCreated, rr.Code, "create schedule: %s", rr.Body.String())

	tomorrowStr := tomorrow.Format("2006-01-02")
	rr = doJSON(t, router, http.MethodGet,
		fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, tomorrowStr),
		nil, adminToken,
	)
	require.Equal(t, http.StatusOK, rr.Code, "list slots: %s", rr.Body.String())

	var slotsResp struct {
		Slots []struct {
			ID string `json:"id"`
		} `json:"slots"`
	}
	decodeJSON(t, rr, &slotsResp)
	require.NotEmpty(t, slotsResp.Slots, "expected at least one slot for tomorrow")
	slotID := slotsResp.Slots[0].ID

	rr = doJSON(t, router, http.MethodPost, "/bookings/create",
		map[string]any{"slotId": slotID},
		userToken,
	)
	require.Equal(t, http.StatusCreated, rr.Code, "create booking: %s", rr.Body.String())

	var bookingResp struct {
		Booking struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"booking"`
	}
	decodeJSON(t, rr, &bookingResp)
	assert.Equal(t, "active", bookingResp.Booking.Status)
	assert.NotEmpty(t, bookingResp.Booking.ID)

	rr = doJSON(t, router, http.MethodGet,
		fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, tomorrowStr),
		nil, userToken,
	)
	require.Equal(t, http.StatusOK, rr.Code)
	var slotsAfter struct {
		Slots []struct {
			ID string `json:"id"`
		} `json:"slots"`
	}
	decodeJSON(t, rr, &slotsAfter)
	for _, s := range slotsAfter.Slots {
		assert.NotEqual(t, slotID, s.ID, "booked slot should not appear in available list")
	}

	rr = doJSON(t, router, http.MethodGet, "/bookings/my", nil, userToken)
	require.Equal(t, http.StatusOK, rr.Code)
	var myBookings struct {
		Bookings []struct {
			ID string `json:"id"`
		} `json:"bookings"`
	}
	decodeJSON(t, rr, &myBookings)
	found := false
	for _, b := range myBookings.Bookings {
		if b.ID == bookingResp.Booking.ID {
			found = true
			break
		}
	}
	assert.True(t, found, "booking should appear in /bookings/my")
}

func TestE2E_CancelBooking(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping e2e test in short mode")
	}
	router, cleanup := setupTestServer(t)
	defer cleanup()

	adminToken := getToken(t, router, "admin")
	userToken := getToken(t, router, "user")

	rr := doJSON(t, router, http.MethodPost, "/rooms/create",
		map[string]any{"name": "Room Beta"},
		adminToken,
	)
	require.Equal(t, http.StatusCreated, rr.Code)
	var roomResp struct {
		Room struct {
			ID string `json:"id"`
		} `json:"room"`
	}
	decodeJSON(t, rr, &roomResp)
	roomID := roomResp.Room.ID

	tomorrow := time.Now().UTC().AddDate(0, 0, 1)
	tomorrowDow := int(tomorrow.Weekday())
	if tomorrowDow == 0 {
		tomorrowDow = 7
	}
	rr = doJSON(t, router, http.MethodPost, fmt.Sprintf("/rooms/%s/schedule/create", roomID),
		map[string]any{"daysOfWeek": []int{tomorrowDow}, "startTime": "14:00", "endTime": "16:00"},
		adminToken,
	)
	require.Equal(t, http.StatusCreated, rr.Code)

	tomorrowStr := tomorrow.Format("2006-01-02")
	rr = doJSON(t, router, http.MethodGet,
		fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, tomorrowStr),
		nil, userToken,
	)
	require.Equal(t, http.StatusOK, rr.Code)
	var slotsResp struct {
		Slots []struct {
			ID string `json:"id"`
		} `json:"slots"`
	}
	decodeJSON(t, rr, &slotsResp)
	require.NotEmpty(t, slotsResp.Slots)
	slotID := slotsResp.Slots[0].ID

	rr = doJSON(t, router, http.MethodPost, "/bookings/create",
		map[string]any{"slotId": slotID},
		userToken,
	)
	require.Equal(t, http.StatusCreated, rr.Code)
	var bookingResp struct {
		Booking struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"booking"`
	}
	decodeJSON(t, rr, &bookingResp)
	bookingID := bookingResp.Booking.ID

	rr = doJSON(t, router, http.MethodPost,
		fmt.Sprintf("/bookings/%s/cancel", bookingID),
		nil, userToken,
	)
	require.Equal(t, http.StatusOK, rr.Code, "cancel: %s", rr.Body.String())
	var cancelResp struct {
		Booking struct {
			Status string `json:"status"`
		} `json:"booking"`
	}
	decodeJSON(t, rr, &cancelResp)
	assert.Equal(t, "cancelled", cancelResp.Booking.Status)

	rr = doJSON(t, router, http.MethodPost,
		fmt.Sprintf("/bookings/%s/cancel", bookingID),
		nil, userToken,
	)
	require.Equal(t, http.StatusOK, rr.Code, "idempotent cancel: %s", rr.Body.String())
	decodeJSON(t, rr, &cancelResp)
	assert.Equal(t, "cancelled", cancelResp.Booking.Status)

	rr = doJSON(t, router, http.MethodGet,
		fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, tomorrowStr),
		nil, userToken,
	)
	require.Equal(t, http.StatusOK, rr.Code)
	var slotsAfterCancel struct {
		Slots []struct {
			ID string `json:"id"`
		} `json:"slots"`
	}
	decodeJSON(t, rr, &slotsAfterCancel)
	found := false
	for _, s := range slotsAfterCancel.Slots {
		if s.ID == slotID {
			found = true
			break
		}
	}
	assert.True(t, found, "slot should be available again after cancellation")
}

func TestE2E_DoubleBooking_Returns409(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping e2e test in short mode")
	}
	router, cleanup := setupTestServer(t)
	defer cleanup()

	adminToken := getToken(t, router, "admin")
	userToken := getToken(t, router, "user")

	rr := doJSON(t, router, http.MethodPost, "/rooms/create",
		map[string]any{"name": "Room Gamma"},
		adminToken,
	)
	require.Equal(t, http.StatusCreated, rr.Code)
	var roomResp struct {
		Room struct {
			ID string `json:"id"`
		} `json:"room"`
	}
	decodeJSON(t, rr, &roomResp)
	roomID := roomResp.Room.ID

	tomorrow := time.Now().UTC().AddDate(0, 0, 1)
	tomorrowDow := int(tomorrow.Weekday())
	if tomorrowDow == 0 {
		tomorrowDow = 7
	}
	rr = doJSON(t, router, http.MethodPost, fmt.Sprintf("/rooms/%s/schedule/create", roomID),
		map[string]any{"daysOfWeek": []int{tomorrowDow}, "startTime": "15:00", "endTime": "16:00"},
		adminToken,
	)
	require.Equal(t, http.StatusCreated, rr.Code)

	tomorrowStr := tomorrow.Format("2006-01-02")
	rr = doJSON(t, router, http.MethodGet,
		fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, tomorrowStr),
		nil, userToken,
	)
	require.Equal(t, http.StatusOK, rr.Code)
	var slotsResp struct {
		Slots []struct {
			ID string `json:"id"`
		} `json:"slots"`
	}
	decodeJSON(t, rr, &slotsResp)
	require.NotEmpty(t, slotsResp.Slots)
	slotID := slotsResp.Slots[0].ID

	rr = doJSON(t, router, http.MethodPost, "/bookings/create",
		map[string]any{"slotId": slotID}, userToken,
	)
	require.Equal(t, http.StatusCreated, rr.Code)

	rr = doJSON(t, router, http.MethodPost, "/bookings/create",
		map[string]any{"slotId": slotID}, userToken,
	)
	assert.Equal(t, http.StatusConflict, rr.Code)
}

func TestE2E_AdminCannotBook(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping e2e test in short mode")
	}
	router, cleanup := setupTestServer(t)
	defer cleanup()

	adminToken := getToken(t, router, "admin")

	rr := doJSON(t, router, http.MethodPost, "/bookings/create",
		map[string]any{"slotId": "00000000-0000-0000-0000-000000000099"},
		adminToken,
	)
	assert.Equal(t, http.StatusForbidden, rr.Code)
}

func TestE2E_Info(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping e2e test in short mode")
	}
	router, cleanup := setupTestServer(t)
	defer cleanup()

	req := httptest.NewRequest(http.MethodGet, "/_info", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusOK, rr.Code)
}
