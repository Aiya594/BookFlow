package repositories

import (
	"context"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/models"
)

type ServiceRepo interface {
	CreateService(ctx context.Context, service *models.ServiceProvider) error

	GetServices(ctx context.Context, filter *models.ServiceFilter) ([]*models.ServiceProvider, error)
	//GetServices filters(?):
	//?q=massage
	//?type=beauty
	//?location=Astana
	//?provider_id=10
	//?min_price=1000&max_price=20000

	GetServiceByID(ctx context.Context, serviceID string) (*models.ServiceProvider, error)
	UpdateService(ctx context.Context, id int64, service *models.ServiceProvider) error //PATCH /services/{serviceId}
	Delete(ctx context.Context, id int64) error
}
