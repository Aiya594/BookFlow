package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/metrics"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/models"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/repositories"
)

type BookingSVC interface {
	Create(ctx context.Context, clientID int64, serviceID int64, slotID int64) (*models.Booking, error)
	GetMy(ctx context.Context, clientID int64) ([]*models.Booking, error)

	GetForProvider(ctx context.Context, providerID int64) ([]*models.Booking, error)
	CreateForClientByEmail(ctx context.Context, providerID int64, serviceID int64, slotID int64, clientEmail string) (*models.Booking, error)
	UpdateStatus(ctx context.Context, providerID int64, bookingID int64, status models.BookStatus) error

	ConfirmBooking(ctx context.Context, clientID, bookingID int64) (*models.Booking, error)
}

type BookingSvcImpl struct {
	repo   repositories.BookingRepo
	users  repositories.UserRepo
	slots  SlotSVC
	logger *slog.Logger
}

func NewBookingSvcImpl(repo repositories.BookingRepo, users repositories.UserRepo, slots SlotSVC, logger *slog.Logger) *BookingSvcImpl {
	return &BookingSvcImpl{repo: repo, users: users, slots: slots, logger: logger}
}

func (b *BookingSvcImpl) Create(ctx context.Context, clientID, serviceID, slotID int64) (*models.Booking, error) {
	start := time.Now()
	log := b.logger.With("layer", "svc", "op", "booking.create", "client_id", clientID, "service_id", serviceID, "slot_id", slotID)

	slot, err := b.slots.GetById(ctx, serviceID, slotID)
	if err != nil {
		log.Error("get slot failed", "err", err, "duration", time.Since(start))
		return nil, err
	}
	if slot.ServiceID != serviceID {
		log.Info("slot mismatch", "slot_service_id", slot.ServiceID, "duration", time.Since(start))
		return nil, ErrSlotMismatch
	}
	if !slot.IsAvailable {
		log.Info("slot not available", "duration", time.Since(start))
		return nil, ErrSlotNotAvailable
	}

	booking := &models.Booking{
		ServiceID: serviceID,
		SlotID:    slotID,
		UserID:    clientID,
		Status:    models.Pending,
	}

	if err := b.repo.Create(ctx, booking); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			log.Info("not found during create", "err", err, "duration", time.Since(start))
			return nil, repositories.ErrNotFound
		}
		log.Error("repo create failed", "err", err, "duration", time.Since(start))
		return nil, err
	}

	// Increment metrics
	metrics.TotalBookings.Inc()
	metrics.ActiveBookings.Inc()

	log.Info("created", "booking_id", booking.ID, "duration", time.Since(start))
	return booking, nil
}

func (b *BookingSvcImpl) GetMy(ctx context.Context, clientID int64) ([]*models.Booking, error) {
	start := time.Now()
	log := b.logger.With("layer", "svc", "op", "booking.get_my", "client_id", clientID)

	list, err := b.repo.GetAllForClient(ctx, clientID)
	if err != nil {
		log.Error("repo get all failed", "err", err, "duration", time.Since(start))
		return nil, err
	}

	log.Info("ok", "count", len(list), "duration", time.Since(start))
	return list, nil
}

func (b *BookingSvcImpl) GetForProvider(ctx context.Context, providerID int64) ([]*models.Booking, error) {
	start := time.Now()
	log := b.logger.With("layer", "svc", "op", "booking.get_for_provider", "provider_id", providerID)

	list, err := b.repo.GetAllForProvider(ctx, providerID)
	if err != nil {
		log.Error("repo get all failed", "err", err, "duration", time.Since(start))
		return nil, err
	}

	log.Info("ok", "count", len(list), "duration", time.Since(start))
	return list, nil
}

func (b *BookingSvcImpl) UpdateStatus(ctx context.Context, providerID, bookingID int64, status models.BookStatus) error {
	start := time.Now()
	log := b.logger.With("layer", "svc", "op", "booking.update_status", "provider_id", providerID, "booking_id", bookingID, "new_status", string(status))

	if status != models.Confirmed && status != models.Cancelled {
		log.Info("invalid status input", "duration", time.Since(start))
		return ErrInvalidInput
	}

	owns, err := b.repo.ProviderOwnsBooking(ctx, providerID, bookingID)
	if err != nil {
		log.Error("ownership check failed", "err", err, "duration", time.Since(start))
		return err
	}
	if !owns {
		log.Info("forbidden: provider does not own booking", "duration", time.Since(start))
		return ErrForbidden
	}

	booking, err := b.repo.GetById(ctx, bookingID)
	if err != nil {
		log.Error("get booking failed", "err", err, "duration", time.Since(start))
		return err
	}
	if !isValidTransition(booking.Status, status) {
		log.Info("invalid transition", "cur_status", string(booking.Status), "duration", time.Since(start))
		return ErrInvalidTransition
	}

	if err := b.repo.UpdateStatus(ctx, bookingID, status); err != nil {
		log.Error("repo update status failed", "err", err, "duration", time.Since(start))
		return err
	}

	// Update metrics
	if status == models.Cancelled {
		metrics.ActiveBookings.Dec()
	}

	log.Info("updated", "old_status", string(booking.Status), "duration", time.Since(start))
	return nil
}

func (b *BookingSvcImpl) CreateForClientByEmail(ctx context.Context, providerID, serviceID, slotID int64, clientEmail string) (*models.Booking, error) {
	start := time.Now()
	log := b.logger.With(
		"layer", "svc",
		"op", "booking.create_for_client",
		"provider_id", providerID,
		"service_id", serviceID,
		"slot_id", slotID,
		"client_email", clientEmail,
	)

	if clientEmail == "" {
		log.Info("invalid input: empty email", "duration", time.Since(start))
		return nil, ErrInvalidInput
	}

	client, err := b.users.GetByEmail(ctx, clientEmail)
	if err != nil {
		log.Error("get client by email failed", "err", err, "duration", time.Since(start))
		return nil, err
	}

	owns, err := b.repo.ProviderOwnsServiceSlot(ctx, providerID, serviceID, slotID)
	if err != nil {
		log.Error("ownership check failed", "err", err, "duration", time.Since(start))
		return nil, err
	}
	if !owns {
		log.Info("forbidden: provider does not own service/slot", "duration", time.Since(start))
		return nil, ErrForbidden
	}

	booking := &models.Booking{
		ServiceID: serviceID,
		SlotID:    slotID,
		UserID:    client.ID,
		Status:    models.Confirmed,
	}

	if err := b.repo.Create(ctx, booking); err != nil {
		log.Error("repo create failed", "err", err, "duration", time.Since(start))
		return nil, err
	}

	log.Info("created", "booking_id", booking.ID, "client_id", client.ID, "duration", time.Since(start))
	return booking, nil
}

func (b *BookingSvcImpl) ConfirmBooking(ctx context.Context, clientID, bookingID int64) (*models.Booking, error) {
	start := time.Now()
	log := b.logger.With(
		"layer", "svc",
		"op", "booking.confirm_booking",
		"client_id", clientID,
		"booking_id", bookingID,
	)

	booking, err := b.repo.GetById(ctx, bookingID)
	if err != nil {
		log.Error("get booking failed", "err", err)
		return nil, err
	}

	// only owner can confirm
	if booking.UserID != clientID {
		return nil, ErrForbidden
	}

	// cannot confirm if already cancelled
	if booking.Status == models.Cancelled {
		return nil, fmt.Errorf("booking is canceled: %w", ErrInvalidTransition)
	}

	// idempotent: already confirmed -> ok
	if booking.Status == models.Confirmed {
		return booking, nil
	}

	if err := b.repo.UpdateStatus(ctx, bookingID, models.Confirmed); err != nil {
		log.Error("update status failed", "err", err)
		return nil, err
	}

	// refresh
	updated, err := b.repo.GetById(ctx, bookingID)
	if err != nil {
		return nil, err
	}

	log.Info("confirmed", "duration", time.Since(start))
	return updated, nil

}

func isValidTransition(cur, next models.BookStatus) bool {
	switch cur {
	case models.Pending:
		return next == models.Confirmed || next == models.Cancelled
	case models.Confirmed:
		return next == models.Cancelled
	case models.Cancelled:
		return false
	default:
		return false
	}
}
