package repositories

import (
	"context"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/models"
)

type BookingRepo interface {
	Create(ctx context.Context, booking *models.Booking) error      //POST /bookings
	GetById(ctx context.Context, id int64) (*models.Booking, error) //Get //bookings/id

	GetAllForClient(ctx context.Context, clientID int64) ([]*models.Booking, error)     //GET /bookings/me
	GetAllForProvider(ctx context.Context, providerID int64) ([]*models.Booking, error) //GET /provider/bookings

	UpdateBooking(ctx context.Context, booking *models.Booking) error //PUT /bookings/id
	UpdateStatus(ctx context.Context, id int64, status models.BookStatus) error
}
