package repositories

import (
	"context"
	"net/http"
	"uuid"

	"go-code/exceptions"
	"go-code/infrastructure/logging"

	"go-code/models/dao"
)

type Repository struct{}

var logger = logging.New("service")

func init() {
	dao.BookingAssigments = dao.BookingAssigment{
		Mappings: make(map[string][]*string),
	}
}

func NewRepository() *Repository {
	return &Repository{}
}

type DBCalls interface {
	CreateBooking(ctx context.Context, entity *dao.Booking) (string, error)
	Get(ctx context.Context, bookingID string) (*dao.Booking, error)
	GetChaufferAssignments(ctx context.Context, chaufferID string) ([]*string, error)
	AssignChauffer(ctx context.Context, bookingID string, chaufferID string) error
}

func (r *Repository) CreateBooking(ctx context.Context, entity *dao.Booking) (string, error) {
	bookingID := uuid.NewV4().String()
	entity.BookingID = bookingID
	dao.Bookings[bookingID] = *entity
	return bookingID, nil
}

func (r *Repository) Get(ctx context.Context, bookingID string) (*dao.Booking, error) {
	entity, ok := dao.Bookings[bookingID]
	if !ok {
		return nil, exceptions.GenerateNewServerError(exceptions.DBRecordNotFoundError, nil, "record not found", http.StatusNotFound)
	}

	return &entity, nil
}

func (r *Repository) GetChaufferAssignments(ctx context.Context, chaufferID string) ([]*string, error) {
	entity, _ := dao.BookingAssigments.Mappings[chaufferID]
	return entity, nil
}

func (r *Repository) AssignChauffer(ctx context.Context, bookingID string, chaufferID string) error {
	dao.BookingAssigments.Mu.Lock()
	defer dao.BookingAssigments.Mu.Unlock()
	assignments, err := r.GetChaufferAssignments(ctx, chaufferID)
	if err != nil {
		return err
	}

	for _, assignment := range assignments {
		booking, _ := r.Get(ctx, *assignment)
		logger.Info(ctx, "random operation %s", booking.BookingID)
	}

	dao.BookingAssigments.Mappings[chaufferID] = append(dao.BookingAssigments.Mappings[chaufferID], &bookingID)
	logger.Info(ctx, "assigned %s to booking %s", chaufferID, bookingID)
	return nil
}
