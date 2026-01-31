package services

import (
	"context"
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
}

func NewSlotSVC(slots repositories.SlotsRepo, services repositories.ServiceRepo) *SlotSvcImpl {
	return &SlotSvcImpl{slots: slots, services: services}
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
	if providerID <= 0 || serviceID <= 0 {
		return nil, ErrInvalidInput
	}
	if in.StartTime.IsZero() || in.EndTime.IsZero() || !in.EndTime.After(in.StartTime) {
		return nil, ErrInvalidInput
	}

	srv, err := s.services.GetServiceByID(ctx, serviceID)
	if err != nil {
		return nil, err
	}
	if srv.ProviderID != providerID {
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
		return nil, err
	}
	return m, nil
}

func (s *SlotSvcImpl) GetById(ctx context.Context, serviceID int64, slot int64) (*models.Slot, error) {
	return s.slots.GetSlotByID(ctx, serviceID, slot)
}

// public list: only available=true
func (s *SlotSvcImpl) ListPublic(ctx context.Context, serviceID int64) ([]*models.Slot, error) {
	if serviceID <= 0 {
		return nil, ErrInvalidInput
	}
	if _, err := s.services.GetServiceByID(ctx, serviceID); err != nil {
		return nil, err
	}
	return s.slots.GetSlots(ctx, serviceID)
}

func (s *SlotSvcImpl) Update(ctx context.Context, providerID, serviceID, slotID int64, in UpdateSlotInput) (*models.Slot, error) {
	if providerID <= 0 || serviceID <= 0 || slotID <= 0 {
		return nil, ErrInvalidInput
	}

	srv, err := s.services.GetServiceByID(ctx, serviceID)
	if err != nil {
		return nil, err
	}
	if srv.ProviderID != providerID {
		return nil, ErrForbidden
	}

	current, err := s.slots.GetSlotByID(ctx, serviceID, slotID)
	if err != nil {
		return nil, err
	}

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
		return nil, ErrInvalidInput
	}

	if err := s.slots.Update(ctx, slotID, current); err != nil {
		return nil, err
	}

	return s.slots.GetSlotByID(ctx, serviceID, slotID)
}

func (s *SlotSvcImpl) Delete(ctx context.Context, providerID, serviceID, slotID int64) error {
	if providerID <= 0 || serviceID <= 0 || slotID <= 0 {
		return ErrInvalidInput
	}

	srv, err := s.services.GetServiceByID(ctx, serviceID)
	if err != nil {
		return err
	}
	if srv.ProviderID != providerID {
		return ErrForbidden
	}

	if _, err := s.slots.GetSlotByID(ctx, serviceID, slotID); err != nil {
		return err
	}

	return s.slots.Delete(ctx, slotID)
}
