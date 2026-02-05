package services

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/models"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/repositories"
)

type SlotSVC interface {
	Create(ctx context.Context, providerID int64, serviceID int64, in CreateSlotInput) (*models.Slot, error)
	ListPublic(ctx context.Context, serviceID int64) ([]*models.Slot, error)
	GetById(ctx context.Context, serviceID int64, slot int64) (*models.Slot, error)
	Update(ctx context.Context, providerID int64, serviceID int64, slotID int64, in UpdateSlotInput) (*models.Slot, error)
	Delete(ctx context.Context, providerID int64, serviceID int64, slotID int64) error
}

type SlotSvcImpl struct {
	slots    repositories.SlotsRepo
	services repositories.ServiceRepo
	logger   *slog.Logger
}

func NewSlotSVC(slots repositories.SlotsRepo, services repositories.ServiceRepo, logger *slog.Logger) *SlotSvcImpl {
	return &SlotSvcImpl{slots: slots, services: services, logger: logger}
}

type CreateSlotInput struct {
	StartTime time.Time `json:"start_time"` // RFC3339
	EndTime   time.Time `json:"end_time"`   // RFC3339
}

type UpdateSlotInput struct {
	StartTime   *time.Time `json:"start_time"`
	EndTime     *time.Time `json:"end_time"`
	IsAvailable *bool      `json:"is_available"`
}

func (s *SlotSvcImpl) Create(ctx context.Context, providerID, serviceID int64, in CreateSlotInput) (*models.Slot, error) {
	start := time.Now()
	log := s.logger.With(
		"layer", "svc",
		"op", "slot.create",
		"provider_id", providerID,
		"service_id", serviceID,
		"start_time", in.StartTime,
		"end_time", in.EndTime,
	)

	if providerID <= 0 || serviceID <= 0 {
		log.Info("invalid input", "duration", time.Since(start))
		return nil, ErrInvalidInput
	}
	if in.StartTime.IsZero() || in.EndTime.IsZero() || !in.EndTime.After(in.StartTime) {
		log.Info("invalid time range", "duration", time.Since(start))
		return nil, fmt.Errorf("entered time cannot be zero and end time must be after start time: %w", ErrInvalidInput)
	}

	now := time.Now()
	if in.StartTime.Before(now) {
		log.Info("invalid time: start in past", "now", now, "duration", time.Since(start))
		return nil, fmt.Errorf("the past tense cannot be used: %w", ErrInvalidInput)
	}

	srv, err := s.services.GetServiceByID(ctx, serviceID)
	if err != nil {
		log.Error("get service failed", "err", err, "duration", time.Since(start))
		return nil, err
	}
	if srv.ProviderID != providerID {
		log.Info("forbidden: not service owner", "owner_provider_id", srv.ProviderID, "duration", time.Since(start))
		return nil, ErrForbidden
	}

	m := &models.Slot{
		ServiceID:   serviceID,
		Date:        in.StartTime,
		StartTime:   in.StartTime,
		EndTime:     in.EndTime,
		IsAvailable: true,
	}

	if err := s.slots.Create(ctx, serviceID, m); err != nil {
		log.Error("repo create slot failed", "err", err, "duration", time.Since(start))
		return nil, err
	}

	log.Info("created", "slot_id", m.ID, "duration", time.Since(start))
	return m, nil
}

func (s *SlotSvcImpl) GetById(ctx context.Context, serviceID int64, slotID int64) (*models.Slot, error) {
	start := time.Now()
	log := s.logger.With("layer", "svc", "op", "slot.get_by_id", "service_id", serviceID, "slot_id", slotID)

	if serviceID <= 0 || slotID <= 0 {
		log.Info("invalid input", "duration", time.Since(start))
		return nil, ErrInvalidInput
	}

	item, err := s.slots.GetSlotByID(ctx, serviceID, slotID)
	if err != nil {
		log.Error("repo get slot failed", "err", err, "duration", time.Since(start))
		return nil, err
	}

	log.Info("ok", "duration", time.Since(start))
	return item, nil
}

// public list: only available=true
func (s *SlotSvcImpl) ListPublic(ctx context.Context, serviceID int64) ([]*models.Slot, error) {
	start := time.Now()
	log := s.logger.With("layer", "svc", "op", "slot.list_public", "service_id", serviceID)

	if serviceID <= 0 {
		log.Info("invalid input", "duration", time.Since(start))
		return nil, ErrInvalidInput
	}

	if _, err := s.services.GetServiceByID(ctx, serviceID); err != nil {
		log.Error("get service failed", "err", err, "duration", time.Since(start))
		return nil, err
	}

	list, err := s.slots.GetSlots(ctx, serviceID)
	if err != nil {
		log.Error("repo list slots failed", "err", err, "duration", time.Since(start))
		return nil, err
	}

	log.Info("ok", "count", len(list), "duration", time.Since(start))
	return list, nil
}

func (s *SlotSvcImpl) Update(ctx context.Context, providerID, serviceID, slotID int64, in UpdateSlotInput) (*models.Slot, error) {
	start := time.Now()
	log := s.logger.With(
		"layer", "svc",
		"op", "slot.update",
		"provider_id", providerID,
		"service_id", serviceID,
		"slot_id", slotID,
	)

	if providerID <= 0 || serviceID <= 0 || slotID <= 0 {
		log.Info("invalid input", "duration", time.Since(start))
		return nil, ErrInvalidInput
	}

	srv, err := s.services.GetServiceByID(ctx, serviceID)
	if err != nil {
		log.Error("get service failed", "err", err, "duration", time.Since(start))
		return nil, err
	}
	if srv.ProviderID != providerID {
		log.Info("forbidden: not service owner", "owner_provider_id", srv.ProviderID, "duration", time.Since(start))
		return nil, ErrForbidden
	}

	current, err := s.slots.GetSlotByID(ctx, serviceID, slotID)
	if err != nil {
		log.Error("repo get slot failed", "err", err, "duration", time.Since(start))
		return nil, err
	}

	// apply patch
	if in.StartTime != nil {
		current.StartTime = *in.StartTime
		current.Date = *in.StartTime
	}
	if in.EndTime != nil {
		current.EndTime = *in.EndTime
	}
	if in.IsAvailable != nil {
		current.IsAvailable = *in.IsAvailable
	}

	if current.StartTime.IsZero() || current.EndTime.IsZero() || !current.EndTime.After(current.StartTime) {
		log.Info("invalid time range after patch", "duration", time.Since(start))
		return nil, ErrInvalidInput
	}

	now := time.Now()
	if current.StartTime.Before(now) {
		log.Info("invalid time: start in past", "now", now, "start_time", current.StartTime, "duration", time.Since(start))
		return nil, fmt.Errorf("the past tense cannot be used: %w", ErrInvalidInput)
	}

	if err := s.slots.Update(ctx, slotID, current); err != nil {
		log.Error("repo update failed", "err", err, "duration", time.Since(start))
		return nil, err
	}

	updated, err := s.slots.GetSlotByID(ctx, serviceID, slotID)
	if err != nil {
		log.Error("repo read after update failed", "err", err, "duration", time.Since(start))
		return nil, err
	}

	log.Info("updated", "is_available", updated.IsAvailable, "start_time", updated.StartTime, "end_time", updated.EndTime, "duration", time.Since(start))
	return updated, nil
}

func (s *SlotSvcImpl) Delete(ctx context.Context, providerID, serviceID, slotID int64) error {
	start := time.Now()
	log := s.logger.With(
		"layer", "svc",
		"op", "slot.delete",
		"provider_id", providerID,
		"service_id", serviceID,
		"slot_id", slotID,
	)

	srv, err := s.services.GetServiceByID(ctx, serviceID)
	if err != nil {
		log.Error("get service failed", "err", err, "duration", time.Since(start))
		return err
	}

	if srv.ProviderID != providerID {
		log.Info("forbidden: not service owner", "owner_provider_id", srv.ProviderID, "duration", time.Since(start))
		return ErrForbidden
	}

	if _, err := s.slots.GetSlotByID(ctx, serviceID, slotID); err != nil {
		log.Error("repo get slot failed", "err", err, "duration", time.Since(start))
		return err
	}

	if err := s.slots.Delete(ctx, slotID); err != nil {
		log.Error("repo delete failed", "err", err, "duration", time.Since(start))
		return err
	}

	log.Info("deleted", "duration", time.Since(start))
	return nil
}
