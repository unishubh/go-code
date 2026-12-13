package repositories

import (
	"context"
	"net/http"
	"uuid"

	"go-code/exceptions"
	"go-code/models/dao"
)

type Repository struct{}

func NewRepository() *Repository {
	return &Repository{}
}

type DBCalls interface {
	CreateBooking(ctx context.Context, entity *dao.Booking) (string, error)
	Get(bookingID string) (*dao.Booking, error)
}

func (r *Repository) CreateBooking(ctx context.Context, entity *dao.Booking) (string, error) {
	bookingID := uuid.NewV4().String()

	dao.Bookings[bookingID] = *entity
	return bookingID, nil
}

func Get(ctx context.Context, bookingID string) (*dao.Booking, error) {
	entity, ok := dao.Bookings[bookingID]
	if !ok {
		return nil, exceptions.GenerateNewServerError(exceptions.DBRecordNotFoundError, nil, "record not found", http.StatusNotFound)
	}

	return &entity, nil
}
