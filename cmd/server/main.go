// @title           Room Booking API
// @version         1.0
// @description     Сервис бронирования переговорок. Позволяет администраторам управлять переговорками и расписаниями, а пользователям — просматривать и бронировать слоты.
//
// @contact.name    Room Booking Support
//
// @host            localhost:8080
// @BasePath        /
//
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Введите JWT токен в формате: Bearer {token}. Токен можно получить через /dummyLogin, /login или /register.
package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	_ "github.com/room-booking/docs"
	conferenceadapter "github.com/room-booking/internal/adapters/conference"
	httpadapter "github.com/room-booking/internal/adapters/http"
	pgadapter "github.com/room-booking/internal/adapters/postgres"
	appauth "github.com/room-booking/internal/app/auth"
	appbookings "github.com/room-booking/internal/app/bookings"
	approoms "github.com/room-booking/internal/app/rooms"
	appschedules "github.com/room-booking/internal/app/schedules"
	appslots "github.com/room-booking/internal/app/slots"
	appusers "github.com/room-booking/internal/app/users"
	"github.com/room-booking/internal/migrationfs"
	"github.com/room-booking/internal/ports/out"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=localhost port=5432 user=booking password=booking dbname=booking sslmode=disable"
	}
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "super-secret-key"
	}

	db, err := pgadapter.NewDB(dsn)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer func() { _ = db.Close() }()

	if err := runMigrations(db); err != nil {
		log.Fatalf("migrations: %v", err)
	}

	// Repositories
	userRepo := pgadapter.NewUserRepo(db)
	roomRepo := pgadapter.NewRoomRepo(db)
	scheduleRepo := pgadapter.NewScheduleRepo(db)
	slotRepo := pgadapter.NewSlotRepo(db)
	bookingRepo := pgadapter.NewBookingRepo(db)

	// Conference service
	var conferenceSvc out.ConferenceService
	if confURL := os.Getenv("CONFERENCE_SERVICE_URL"); confURL != "" {
		log.Printf("Using real conference service at %s", confURL)
		conferenceSvc = conferenceadapter.NewClient(confURL)
	} else {
		log.Printf("CONFERENCE_SERVICE_URL not set, using mock conference service")
		conferenceSvc = conferenceadapter.NewMockClient()
	}

	// Services
	authSvc := appauth.NewService(jwtSecret)
	userSvc := appusers.NewService(userRepo, authSvc)
	roomSvc := approoms.NewService(roomRepo)
	scheduleSvc := appschedules.NewService(roomRepo, scheduleRepo)
	slotSvc := appslots.NewService(roomRepo, scheduleRepo, slotRepo)
	bookingSvc := appbookings.NewService(bookingRepo, slotRepo, conferenceSvc)

	// HTTP
	mux := http.NewServeMux()
	handler := httpadapter.NewHandler(authSvc, userSvc, roomSvc, scheduleSvc, slotSvc, bookingSvc)
	handler.RegisterRoutes(mux)

	// Swagger UI at /swagger/
	mux.Handle("/swagger/", httpSwagger.WrapHandler)

	addr := ":8080"
	log.Printf("Starting server on %s", addr)
	log.Printf("Swagger UI: http://localhost:8080/swagger/")
	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("server: %v", err)
	}
}

func runMigrations(db *sql.DB) error {
	goose.SetBaseFS(migrationfs.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("set dialect: %w", err)
	}
	if err := goose.Up(db, "files"); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}
	return nil
}
