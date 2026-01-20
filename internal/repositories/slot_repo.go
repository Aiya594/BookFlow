package repositories

import (
	"context"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/models"
)

type SlotsRepo interface {
	Create(ctx context.Context, serviceID int64, slot *models.Slot) error //POST /services/{serviceId}/slots
	Update(ctx context.Context, id int64, slot *models.Slot) error        //PATCH /slots/{slotId}
	GetSlots(ctx context.Context, serviceID int64) ([]*models.Slot, error)
	GetSlotByID(ctx context.Context, serviceID int64, slotID int64) (*models.Slot, error)
	Delete(ctx context.Context, id int64) error
}
