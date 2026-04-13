package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/config"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/handlers"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/metrics"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/middleware"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/repositories"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/router"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/seeds"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/services"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/workers"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)
	defer stop()

	_ = godotenv.Load(".env")
	// if err != nil {
	// 	log.Fatal("Error loading .env file", err)
	// }

	logger.Info("connecting to database")

	cfg := config.NewConfig()

	db, err := cfg.Connect(ctx)
	if err != nil {
		log.Fatal(err)
	}

	var now time.Time
	if err := db.QueryRow("SELECT now()").Scan(&now); err != nil {
		log.Fatalf("query failed: %v", err)
	}

	log.Printf("DB OK. now=%s", now.Format(time.RFC3339))

	logger.Info("Connected to database")

	//repositories
	userRepo := repositories.NewUserRepo(db, logger)
	serviceRepo := repositories.NewServiceRepo(db, logger)
	slotRepo := repositories.NewSlotRepo(db, logger)
	bookingRepo := repositories.NewBookingRepoPG(db, logger)

	if err := seeds.SeedStaticAdmin(ctx, db, userRepo, logger); err != nil {
		logger.Error("failed to seed static admin", "error", err)
	}

	// Initialize metrics gauges with current database values
	metrics.InitGauges(ctx, db, logger)

	// Background worker: periodically cancel expired pending bookings.
	workers.StartBookingCleanup(ctx, bookingRepo, cfg.BookingCleanupInterval, cfg.BookingPendingTTL, logger)

	//services
	// TODO: Email verification disabled - uncomment emailSender to re-enable
	// emailSender := &services.SMTPEmailSender{
	// 	Host: cfg.SMTPHost,
	// 	Port: cfg.SMTPPort,
	// 	User: cfg.SMTPUser,
	// 	Pass: cfg.SMTPPass,
	// 	From: cfg.SMTPFrom,
	// }
	authSvc := services.NewAuthSVCImpl(userRepo, logger, cfg.JwtSecret, nil, "AITU Final Project")
	serviceSvc := services.NewServiceSVC(serviceRepo, logger, userRepo, bookingRepo)
	slotSvc := services.NewSlotSVC(slotRepo, serviceRepo, logger)
	bookingSvc := services.NewBookingSvcImpl(bookingRepo, userRepo, slotSvc, logger)

	//handlers
	authHandler := handlers.NewAuthHandler(authSvc, logger, ctx)
	usersHandler := handlers.NewUserHandler(userRepo, logger)
	serviceHandler := handlers.NewServiceHandler(serviceSvc)
	slotHandler := handlers.NewSlotHandler(slotSvc)
	bookingHandler := handlers.NewBookingHandler(bookingSvc, logger)

	//router
	mux := router.Router(authHandler, usersHandler, serviceHandler, slotHandler, bookingHandler, cfg.JwtSecret, logger)

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: middleware.WithCORS(mux),
	}

	url := fmt.Sprintf("http://%s:%s/", cfg.Host, cfg.Port)
	go func() {
		logger.Info("starting server", "port", cfg.Port, "url", url)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "error", err)
		}
	}()

	<-ctx.Done()
	logger.Info("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		_ = server.Close()
	}

	logger.Info("server stopped")
}
