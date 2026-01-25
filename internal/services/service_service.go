package services

import (
	"context"
	"errors"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/models"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/repositories"
)

var ErrForbidden = errors.New("forbidden")

type ServiceSVC interface {
	Create(ctx context.Context, providerID int64, in CreateServiceInput) (*models.ServiceProvider, error)
	List(ctx context.Context, f *models.ServiceFilter) ([]*models.ServiceProvider, error)
	Get(ctx context.Context, id int64) (*models.ServiceProvider, error)
	Update(ctx context.Context, providerID int64, id int64, in UpdateServiceInput) (*models.ServiceProvider, error)
	Delete(ctx context.Context, providerID int64, id int64) error
}

type ServiceSvcImpl struct {
	repo repositories.ServiceRepo
}

func NewServiceSVC(repo repositories.ServiceRepo) *ServiceSvcImpl {
	return &ServiceSvcImpl{repo: repo}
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
	if providerID <= 0 || in.Name == "" || in.Type == "" || in.Price < 0 {
		return nil, ErrInvalidInput
	}

	m := &models.ServiceProvider{
		ProviderID:  providerID,
		Name:        in.Name,
		Type:        in.Type,
		Description: in.Description,
		Price:       in.Price,
		Location:    in.Location,
	}

	if err := s.repo.CreateService(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *ServiceSvcImpl) List(ctx context.Context, f *models.ServiceFilter) ([]*models.ServiceProvider, error) {
	return s.repo.GetServices(ctx, f)
}

func (s *ServiceSvcImpl) Get(ctx context.Context, id int64) (*models.ServiceProvider, error) {
	if id <= 0 {
		return nil, ErrInvalidInput
	}
	return s.repo.GetServiceByID(ctx, id)
}

func (s *ServiceSvcImpl) Update(ctx context.Context, providerID int64, id int64, in UpdateServiceInput) (*models.ServiceProvider, error) {
	if providerID <= 0 || id <= 0 {
		return nil, ErrInvalidInput
	}

	current, err := s.repo.GetServiceByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if current.ProviderID != providerID {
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

	if current.Name == "" || current.Type == "" || current.Price < 0 {
		return nil, ErrInvalidInput
	}

	if err := s.repo.UpdateService(ctx, id, current); err != nil {
		return nil, err
	}

	return s.repo.GetServiceByID(ctx, id)
}

func (s *ServiceSvcImpl) Delete(ctx context.Context, providerID int64, id int64) error {
	if providerID <= 0 || id <= 0 {
		return ErrInvalidInput
	}

	current, err := s.repo.GetServiceByID(ctx, id)
	if err != nil {
		return err
	}
	if current.ProviderID != providerID {
		return ErrForbidden
	}

	return s.repo.Delete(ctx, id)
}
