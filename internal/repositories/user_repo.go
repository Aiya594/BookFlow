package repositories

import (
	"context"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/models"
)

type UserRepo interface {
	Create(ctx context.Context, user *models.User) error

	GetByID(ctx context.Context, id int64) (*models.User, error)

	GetByEmail(ctx context.Context, email string) (*models.User, error)

	Update(ctx context.Context, user *models.User) error
}
