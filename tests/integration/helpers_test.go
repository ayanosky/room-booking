package integration

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"

	conferenceadapter "github.com/room-booking/internal/adapters/conference"
	httpadapter "github.com/room-booking/internal/adapters/http"
	pgadapter "github.com/room-booking/internal/adapters/postgres"
	appauth "github.com/room-booking/internal/app/auth"
	appbookings "github.com/room-booking/internal/app/bookings"
	approoms "github.com/room-booking/internal/app/rooms"
	appschedules "github.com/room-booking/internal/app/schedules"
	appslots "github.com/room-booking/internal/app/slots"
	appusers "github.com/room-booking/internal/app/users"
)

const testJWTSecret = "test-secret"

func newTestServer(t *testing.T) (*httptest.Server, func()) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping integration test")
	}

	db, err := pgadapter.NewDB(dsn)
	require.NoError(t, err)

	require.NoError(t, runMigrations(db))

	_, err = db.Exec(`TRUNCATE users, bookings, slots, schedules, rooms RESTART IDENTITY CASCADE`)
	require.NoError(t, err)

	roomRepo := pgadapter.NewRoomRepo(db)
	scheduleRepo := pgadapter.NewScheduleRepo(db)
	slotRepo := pgadapter.NewSlotRepo(db)
	bookingRepo := pgadapter.NewBookingRepo(db)
	userRepo := pgadapter.NewUserRepo(db)

	authSvc := appauth.NewService(testJWTSecret)
	userSvc := appusers.NewService(userRepo, authSvc)
	roomSvc := approoms.NewService(roomRepo)
	scheduleSvc := appschedules.NewService(roomRepo, scheduleRepo)
	slotSvc := appslots.NewService(roomRepo, scheduleRepo, slotRepo)
	// Use mock conference service in integration tests — no failures, no latency.
	conferenceSvc := conferenceadapter.NewMockClient()
	conferenceSvc.FailureRate = 0
	conferenceSvc.Latency = 0
	bookingSvc := appbookings.NewService(bookingRepo, slotRepo, conferenceSvc)

	mux := http.NewServeMux()
	handler := httpadapter.NewHandler(authSvc, userSvc, roomSvc, scheduleSvc, slotSvc, bookingSvc)
	handler.RegisterRoutes(mux)

	srv := httptest.NewServer(mux)
	return srv, func() {
		srv.Close()
		_ = db.Close()
	}
}

func runMigrations(db *sql.DB) error {
	goose.SetBaseFS(nil)
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("set dialect: %w", err)
	}
	candidates := []string{
		"../../migrations",
		"../migrations",
		"migrations",
	}
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return goose.Up(db, path)
		}
	}
	return fmt.Errorf("migrations directory not found")
}

func post(t *testing.T, srv *httptest.Server, path string, body interface{}, token string) *http.Response {
	t.Helper()
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(t, err)
		bodyReader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(http.MethodPost, srv.URL+path, bodyReader)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

func get(t *testing.T, srv *httptest.Server, path string, token string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, srv.URL+path, nil)
	require.NoError(t, err)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

func decodeBody(t *testing.T, resp *http.Response, v interface{}) {
	t.Helper()
	b, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	resp.Body.Close()
	require.NoError(t, json.Unmarshal(b, v))
}

func getToken(t *testing.T, srv *httptest.Server, role string) string {
	t.Helper()
	resp := post(t, srv, "/dummyLogin", map[string]string{"role": role}, "")
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var body struct {
		Token string `json:"token"`
	}
	decodeBody(t, resp, &body)
	require.NotEmpty(t, body.Token)
	return body.Token
}

func assertStatusCode(t *testing.T, resp *http.Response, expected int) {
	t.Helper()
	if resp.StatusCode != expected {
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		t.Fatalf("expected status %d, got %d: %s", expected, resp.StatusCode, string(b))
	}
}

func sprintf(format string, args ...interface{}) string {
	return fmt.Sprintf(format, args...)
}
