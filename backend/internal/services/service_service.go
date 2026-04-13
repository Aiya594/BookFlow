package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/models"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/repositories"
)

type ServiceSVC interface {
	Create(ctx context.Context, providerID int64, in CreateServiceInput) (*models.ServiceProvider, error)
	List(ctx context.Context, f *models.ServiceFilter) ([]*models.ServiceProvider, error)
	Get(ctx context.Context, id int64) (*models.ServiceProvider, error)
	Update(ctx context.Context, providerID int64, id int64, in UpdateServiceInput) (*models.ServiceProvider, error)
	Delete(ctx context.Context, providerID int64, id int64) error
}

type ServiceSvcImpl struct {
	repo      repositories.ServiceRepo
	booking   repositories.BookingRepo
	usersRepo repositories.UserRepo
	logger    *slog.Logger
}

func NewServiceSVC(repo repositories.ServiceRepo, logger *slog.Logger, userRepo repositories.UserRepo, bookingRepo repositories.BookingRepo) *ServiceSvcImpl {
	return &ServiceSvcImpl{repo: repo, logger: logger, usersRepo: userRepo, booking: bookingRepo}
}

type CreateServiceInput struct {
	Name        string  `json:"name"`
	Type        string  `json:"type"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Location    string  `json:"location"`
}

type UpdateServiceInput struct {
	Name        *string  `json:"name"`
	Type        *string  `json:"type"`
	Description *string  `json:"description"`
	Price       *float64 `json:"price"`
	Location    *string  `json:"location"`
}

func (s *ServiceSvcImpl) Create(ctx context.Context, providerID int64, in CreateServiceInput) (*models.ServiceProvider, error) {
	start := time.Now()
	log := s.logger.With(
		"layer", "svc",
		"op", "service.create",
		"provider_id", providerID,
		"name", in.Name,
		"type", in.Type,
	)

	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	if providerID <= 0 || in.Name == "" || in.Type == "" || in.Price < 0 || in.Description == "" {
		log.Info("invalid input", "price", in.Price, "duration", time.Since(start))
		return nil, ErrInvalidInput
	}

	if in.Price > 9000000 {
		log.Info("invalid input", "price", in.Price, "duration", time.Since(start))
		return nil, fmt.Errorf("price must be 0<price<9000000:%w", ErrInvalidInput)
	}

	user, err := s.usersRepo.GetByID(ctx, providerID)
	if err != nil {
		log.Error("get provider failed", "err", err, "duration", time.Since(start))
		return nil, fmt.Errorf("failed to get provider by id: %w", err)
	}

	services, err := s.repo.GetServicesByProviderID(ctx, providerID)
	if err != nil {
		log.Error("get services failed", "err", err, "duration", time.Since(start))
		return nil, fmt.Errorf("failed to get services by provider: %w", err)
	}

	for _, svc := range services {
		if strings.EqualFold(svc.Name, in.Name) {
			log.Error("failed to create service", "err", ErrDuplicateService, "duration", time.Since(start))
			return nil, fmt.Errorf("provider already have the same service: %w", ErrDuplicateService)
		}
	}

	if user.Role != models.Provider {
		log.Info("forbidden: not provider role", "user_role", string(user.Role), "duration", time.Since(start))
		return nil, fmt.Errorf("you are not allowed to create service: %w", ErrForbidden)
	}

	m := &models.ServiceProvider{
		ProviderID:  user.ID,
		Name:        in.Name,
		Type:        in.Type,
		Description: in.Description,
		Price:       in.Price,
		Location:    in.Location,
	}

	if err := s.repo.CreateService(ctx, m); err != nil {
		log.Error("repo create failed", "err", err.Error(), "duration", time.Since(start))
		return nil, err
	}

	log.Info("created", "service_id", m.ID, "duration", time.Since(start))
	return m, nil
}

func (s *ServiceSvcImpl) List(ctx context.Context, f *models.ServiceFilter) ([]*models.ServiceProvider, error) {
	start := time.Now()
	log := s.logger.With(
		"layer", "svc",
		"op", "service.list",
	)

	if f != nil {
		if f.Query != nil {
			log = log.With("q", *f.Query)
		}
		if f.Type != nil {
			log = log.With("type", *f.Type)
		}
		if f.Location != nil {
			log = log.With("location", *f.Location)
		}
		if f.ProviderID != nil {
			log = log.With("provider_id", *f.ProviderID)
		}
		if f.MinPrice != nil {
			log = log.With("min_price", *f.MinPrice)
		}
		if f.MaxPrice != nil {
			log = log.With("max_price", *f.MaxPrice)
		}
		log = log.With("limit", f.Limit, "offset", f.Offset)
	}

	items, err := s.repo.GetServices(ctx, f)
	if err != nil {
		log.Error("repo list failed", "err", err, "duration", time.Since(start))
		return nil, err
	}

	log.Info("ok", "count", len(items), "duration", time.Since(start))
	return items, nil
}

func (s *ServiceSvcImpl) Get(ctx context.Context, id int64) (*models.ServiceProvider, error) {
	start := time.Now()
	log := s.logger.With("layer", "svc", "op", "service.get", "service_id", id)

	if id <= 0 {
		log.Info("invalid input", "duration", time.Since(start))
		return nil, ErrInvalidInput
	}

	item, err := s.repo.GetServiceByID(ctx, id)
	if err != nil {
		log.Error("repo get failed", "err", err, "duration", time.Since(start))
		return nil, err
	}

	log.Info("ok", "duration", time.Since(start))
	return item, nil
}

func (s *ServiceSvcImpl) Update(ctx context.Context, providerID int64, id int64, in UpdateServiceInput) (*models.ServiceProvider, error) {
	start := time.Now()
	log := s.logger.With(
		"layer", "svc",
		"op", "service.update",
		"provider_id", providerID,
		"service_id", id,
	)

	if providerID <= 0 || id <= 0 {
		log.Info("invalid input", "duration", time.Since(start))
		return nil, ErrInvalidInput
	}

	current, err := s.repo.GetServiceByID(ctx, id)
	if err != nil {
		log.Error("repo get current failed", "err", err, "duration", time.Since(start))
		return nil, err
	}

	if current.ProviderID != providerID {
		log.Info("forbidden: not owner", "owner_provider_id", current.ProviderID, "duration", time.Since(start))
		return nil, ErrForbidden
	}

	// apply patch
	if in.Name != nil {
		current.Name = *in.Name
	}
	if in.Type != nil {
		current.Type = *in.Type
	}
	if in.Description != nil {
		current.Description = *in.Description
	}
	if in.Price != nil {
		current.Price = *in.Price
	}
	if in.Location != nil {
		current.Location = *in.Location
	}

	if current.Name == "" || current.Type == "" || current.Price < 0 || current.Description == "" {
		log.Info("invalid input after patch", "price", current.Price, "duration", time.Since(start))
		return nil, ErrInvalidInput
	}

	if current.Price > 9000000 {
		log.Info("invalid input", "price", current.Price, "duration", time.Since(start))
		return nil, fmt.Errorf("price must be 0<price<9000000:%w", ErrInvalidInput)
	}

	if err := s.repo.UpdateService(ctx, id, current); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			log.Info("not found during update", "duration", time.Since(start))
			return nil, err
		}
		log.Error("repo update failed", "err", err, "duration", time.Since(start))
		return nil, err
	}

	updated, err := s.repo.GetServiceByID(ctx, id)
	if err != nil {
		log.Error("repo read after update failed", "err", err, "duration", time.Since(start))
		return nil, err
	}

	log.Info("updated", "duration", time.Since(start))
	return updated, nil
}

func (s *ServiceSvcImpl) Delete(ctx context.Context, providerID int64, id int64) error {
	start := time.Now()
	log := s.logger.With(
		"layer", "svc",
		"op", "service.delete",
		"provider_id", providerID,
		"service_id", id,
	)

	if providerID <= 0 || id <= 0 {
		log.Info("invalid input", "duration", time.Since(start))
		return ErrInvalidInput
	}

	current, err := s.repo.GetServiceByID(ctx, id)
	if err != nil {
		log.Error("repo get current failed", "err", err, "duration", time.Since(start))
		return err
	}

	if current.ProviderID != providerID {
		log.Info("forbidden: not owner", "owner_provider_id", current.ProviderID, "duration", time.Since(start))
		return ErrForbidden
	}

	//check if the current service has any bookings, if it has then cannot delete service
	has, err := s.booking.HasActiveBookings(ctx, id)
	if err != nil {
		return err
	}

	if has {
		log.Error("active booking exists",
			"owner_provider_id", current.ProviderID,
			"duration", time.Since(start),
		)
		return ErrHaveBookings
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		log.Error("repo delete failed", "err", err, "duration", time.Since(start))
		return err
	}

	log.Info("deleted", "duration", time.Since(start))
	return nil
}
