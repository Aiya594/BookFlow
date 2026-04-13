package workers

import (
	"context"
	"log/slog"
	"time"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/repositories"
)

// StartBookingCleanup runs a background goroutine that periodically cancels
// expired pending bookings.
//
// This is a simple, explainable example of Concurrency/Background Processing:
// - goroutine + ticker
// - periodic async work against repo
// - stops on ctx.Done()
func StartBookingCleanup(ctx context.Context, repo repositories.BookingRepo, interval, pendingTTL time.Duration, logger *slog.Logger) {
	log := logger.With(
		"layer", "worker",
		"op", "booking.cleanup",
		"interval", interval.String(),
		"pending_ttl", pendingTTL.String(),
	)

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		log.Info("booking cleanup worker started")
		defer log.Info("booking cleanup worker stopped")

		for {
			select {
			case <-ticker.C:
				count, err := repo.CancelExpiredPending(ctx, pendingTTL)
				if err != nil {
					log.Error("cleanup tick failed", "err", err)
					continue
				}
				if count > 0 {
					log.Info("cleanup tick completed", "cancelled", count)
				}
			case <-ctx.Done():
				return
			}
		}
	}()
}
