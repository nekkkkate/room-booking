package load_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	vegeta "github.com/tsenart/vegeta/v12/lib"

	"room-booking/internal/config"
	"room-booking/internal/handler"
	"room-booking/internal/repository"
	"room-booking/internal/service"
)

type loadServer struct {
	URL        string
	AdminToken string
	UserToken  string
	cleanup    func()
}

func setupLoadServer(t *testing.T) *loadServer {
	t.Helper()
	ctx := context.Background()

	pgc, err := tcpostgres.Run(ctx,
		"postgres:16-alpine",
		tcpostgres.WithDatabase("room_booking_load"),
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
		JWTSecret:          "load-test-secret-key-1234567890ab",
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

	srv := httptest.NewServer(router)

	adminToken := mustGetToken(t, srv.URL, "admin")
	userToken := mustGetToken(t, srv.URL, "user")

	return &loadServer{
		URL:        srv.URL,
		AdminToken: adminToken,
		UserToken:  userToken,
		cleanup: func() {
			srv.Close()
			pool.Close()
			_ = pgc.Terminate(ctx)
		},
	}
}

func mustGetToken(t *testing.T, baseURL, role string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"role": role})
	resp, err := http.Post(baseURL+"/dummyLogin", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var r map[string]string
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&r))
	return r["token"]
}

func mustCreateRoom(t *testing.T, s *loadServer) string {
	t.Helper()
	body, _ := json.Marshal(map[string]any{
		"name":        "Load Test Room",
		"description": "Room for load testing",
		"capacity":    20,
	})
	req, _ := http.NewRequest(http.MethodPost, s.URL+"/rooms/create", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.AdminToken)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode, "create room failed")

	var r struct {
		Room struct {
			ID string `json:"id"`
		} `json:"room"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&r))
	require.NotEmpty(t, r.Room.ID)
	return r.Room.ID
}

func mustCreateSchedule(t *testing.T, s *loadServer, roomID string) {
	t.Helper()
	body, _ := json.Marshal(map[string]any{
		"daysOfWeek": []int{1, 2, 3, 4, 5},
		"startTime":  "09:00",
		"endTime":    "18:00",
	})
	req, _ := http.NewRequest(http.MethodPost,
		fmt.Sprintf("%s/rooms/%s/schedule/create", s.URL, roomID),
		bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.AdminToken)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode, "create schedule failed")
}

func nextWeekday(offset int) string {
	d := time.Now().UTC().AddDate(0, 0, offset)
	switch d.Weekday() {
	case time.Saturday:
		d = d.AddDate(0, 0, 2)
	case time.Sunday:
		d = d.AddDate(0, 0, 1)
	}
	return d.Format("2006-01-02")
}

func mustListSlots(t *testing.T, s *loadServer, roomID, date string) []string {
	t.Helper()
	url := fmt.Sprintf("%s/rooms/%s/slots/list?date=%s", s.URL, roomID, date)
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	req.Header.Set("Authorization", "Bearer "+s.UserToken)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var r struct {
		Slots []struct {
			ID string `json:"id"`
		} `json:"slots"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&r))
	ids := make([]string, len(r.Slots))
	for i, sl := range r.Slots {
		ids[i] = sl.ID
	}
	return ids
}

func printReport(t *testing.T, name string, m *vegeta.Metrics) {
	t.Helper()
	t.Logf("Report: %s"+
		"Requests : %d   Duration: %s   RPS: %.1f\n"+
		"Latency  : p50=%s  p95=%s  p99=%s  max=%s\n"+
		"Success  : %.2f%%   Errors: %s\n",
		name,
		m.Requests, m.Duration.Round(time.Millisecond), m.Rate,
		m.Latencies.P50.Round(time.Millisecond),
		m.Latencies.P95.Round(time.Millisecond),
		m.Latencies.P99.Round(time.Millisecond),
		m.Latencies.Max.Round(time.Millisecond),
		m.Success*100,
		strings.Join(m.Errors, ", "),
	)
}

func authHeader(token string) http.Header {
	h := http.Header{}
	h.Set("Authorization", "Bearer "+token)
	h.Set("Content-Type", "application/json")
	return h
}

func TestLoad_SlotsHotPath(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}

	s := setupLoadServer(t)
	defer s.cleanup()

	roomID := mustCreateRoom(t, s)
	mustCreateSchedule(t, s, roomID)

	date := nextWeekday(1)
	url := fmt.Sprintf("%s/rooms/%s/slots/list?date=%s", s.URL, roomID, date)

	targeter := vegeta.NewStaticTargeter(vegeta.Target{
		Method: http.MethodGet,
		URL:    url,
		Header: authHeader(s.UserToken),
	})

	rate := vegeta.Rate{Freq: 50, Per: time.Second}
	duration := 30 * time.Second

	attacker := vegeta.NewAttacker()
	var m vegeta.Metrics
	for res := range attacker.Attack(targeter, rate, duration, "slots-hot-path") {
		m.Add(res)
	}
	m.Close()

	printReport(t, "slots hot path", &m)

	assert.LessOrEqualf(t, m.Latencies.P95, 200*time.Millisecond,
		"p95 latency %s exceeds 200ms threshold", m.Latencies.P95)
	assert.Emptyf(t, m.Errors, "unexpected errors during slots load test: %v", m.Errors)
	assert.GreaterOrEqualf(t, m.Success, 0.99,
		"success rate %.2f%% is below 99%%", m.Success*100)
}

func TestLoad_BookingConcurrent(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}

	s := setupLoadServer(t)
	defer s.cleanup()

	roomID := mustCreateRoom(t, s)
	mustCreateSchedule(t, s, roomID)

	date := nextWeekday(1)
	slotIDs := mustListSlots(t, s, roomID, date)
	require.NotEmpty(t, slotIDs, "need at least one slot to test concurrent booking")
	slotID := slotIDs[0]

	const goroutines = 20
	var (
		created   int64
		conflicts int64
		other     int64
		wg        sync.WaitGroup
		start     = make(chan struct{})
	)

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			body, _ := json.Marshal(map[string]string{"slotId": slotID})

			<-start

			req, _ := http.NewRequest(http.MethodPost, s.URL+"/bookings/create", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+s.UserToken)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				atomic.AddInt64(&other, 1)
				return
			}
			defer resp.Body.Close()

			switch resp.StatusCode {
			case http.StatusCreated, http.StatusOK:
				atomic.AddInt64(&created, 1)
			case http.StatusConflict:
				atomic.AddInt64(&conflicts, 1)
			default:
				atomic.AddInt64(&other, 1)
			}
		}()
	}

	close(start)
	wg.Wait()

	t.Logf("Report: concurrent booking"+
		"Goroutines: %d\n"+
		"Created  : %d  (expected 1)\n"+
		"Conflicts: %d  (expected %d)\n"+
		"Other    : %d  (expected 0)\n",
		goroutines, created, conflicts, goroutines-1, other,
	)

	assert.EqualValues(t, 1, created,
		"exactly 1 booking should succeed in a concurrent scenario")
	assert.EqualValues(t, goroutines-1, conflicts,
		"all other goroutines should receive 409 SLOT_ALREADY_BOOKED")
	assert.EqualValues(t, 0, other,
		"no unexpected status codes")
}

func TestLoad_Mixed(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}

	s := setupLoadServer(t)
	defer s.cleanup()

	roomID := mustCreateRoom(t, s)
	mustCreateSchedule(t, s, roomID)

	date := nextWeekday(1)
	slotsURL := fmt.Sprintf("%s/rooms/%s/slots/list?date=%s", s.URL, roomID, date)
	bookingsMyURL := s.URL + "/bookings/my"
	roomsListURL := s.URL + "/rooms/list"
	adminBookingsURL := s.URL + "/bookings/list?page=1&pageSize=20"

	targets := make([]vegeta.Target, 100)
	for i := range targets {
		switch {
		case i < 60:
			targets[i] = vegeta.Target{
				Method: http.MethodGet,
				URL:    slotsURL,
				Header: authHeader(s.UserToken),
			}
		case i < 80:
			targets[i] = vegeta.Target{
				Method: http.MethodGet,
				URL:    bookingsMyURL,
				Header: authHeader(s.UserToken),
			}
		case i < 90:
			targets[i] = vegeta.Target{
				Method: http.MethodGet,
				URL:    roomsListURL,
				Header: authHeader(s.UserToken),
			}
		default:
			targets[i] = vegeta.Target{
				Method: http.MethodGet,
				URL:    adminBookingsURL,
				Header: authHeader(s.AdminToken),
			}
		}
	}

	var idx int64
	targeter := func(t *vegeta.Target) error {
		i := atomic.AddInt64(&idx, 1) - 1
		*t = targets[i%int64(len(targets))]
		return nil
	}

	rate := vegeta.Rate{Freq: 30, Per: time.Second}
	duration := 60 * time.Second

	attacker := vegeta.NewAttacker()
	var m vegeta.Metrics
	for res := range attacker.Attack(targeter, rate, duration, "mixed") {
		m.Add(res)
	}
	m.Close()

	printReport(t, "mixed traffic", &m)

	assert.LessOrEqualf(t, m.Latencies.P95, 500*time.Millisecond,
		"p95 latency %s exceeds 500ms threshold", m.Latencies.P95)
	assert.Emptyf(t, m.Errors, "unexpected errors during mixed load test: %v", m.Errors)
	assert.GreaterOrEqualf(t, m.Success, 0.99,
		"success rate %.2f%% is below 99%%", m.Success*100)
}
