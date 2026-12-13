package mapper

import (
	"context"

	"go-code/models/dao"
	"go-code/models/dto"
)

func ConvertBookingReqToModel(ctx context.Context, req dto.CreateBookingReq) (entity dao.Booking) {
	entity = dao.Booking{
		CustomerID:  req.CustomerID,
		PickupPoint: convertLocationRequestToModel(ctx, req.PickupPoint),
		DropPoint:   convertLocationRequestToModel(ctx, req.DropPoint),
		Duration:    req.Duration,
		PickupTime:  req.PickupTime,
	}

	return entity
}

func convertLocationRequestToModel(ctx context.Context, req dto.Location) dao.Location {
	return dao.Location{
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
	}
}
