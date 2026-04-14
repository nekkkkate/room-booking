// @title           Room Booking Service
// @version         1.0
// @description     Сервис бронирования переговорок. Используйте /dummyLogin для получения JWT.
// @contact.name    Room Booking Support
// @host            localhost:8080
// @BasePath        /
// @schemes         http

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Введите токен в формате: Bearer {token}

package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	_ "room-booking/docs"
	"room-booking/internal/config"
	"room-booking/internal/handler"
	"room-booking/internal/repository"
	"room-booking/internal/service"
)

func main() {
	cfg := config.Load()

	logger, _ := zap.NewProduction()
	defer logger.Sync()

	if err := repository.RunMigrations(cfg.DBDSN); err != nil {
		logger.Fatal("failed to run migrations", zap.Error(err))
	}
	logger.Info("database migrations applied")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := repository.NewPool(ctx, cfg.DBDSN)
	if err != nil {
		logger.Fatal("failed to connect to postgres", zap.Error(err))
	}
	defer pool.Close()
	logger.Info("connected to postgres")

	userRepo := repository.NewUserRepository(pool)
	roomRepo := repository.NewRoomRepository(pool)
	schedRepo := repository.NewScheduleRepository(pool)
	slotRepo := repository.NewSlotRepository(pool)
	bookingRepo := repository.NewBookingRepository(pool)

	authSvc := service.NewAuthService(userRepo, cfg.JWTSecret)
	roomSvc := service.NewRoomService(roomRepo)
	schedSvc := service.NewScheduleService(schedRepo, roomRepo, cfg.SlotGenerationDays)
	slotSvc := service.NewSlotService(slotRepo, roomRepo)
	conferenceSvc := service.NewMockConferenceService()
	bookingSvc := service.NewBookingService(bookingRepo, slotRepo, conferenceSvc)

	generator := service.NewSlotGenerator(schedSvc, logger)
	generator.Start(ctx)

	authH := handler.NewAuthHandler(authSvc)
	roomH := handler.NewRoomHandler(roomSvc)
	schedH := handler.NewScheduleHandler(schedSvc)
	slotH := handler.NewSlotHandler(slotSvc)
	bookingH := handler.NewBookingHandler(bookingSvc)

	router := handler.NewRouter(authSvc, authH, roomH, schedH, slotH, bookingH)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.ServerPort),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("server starting", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server shutdown error", zap.Error(err))
	}
	logger.Info("server stopped")
}
