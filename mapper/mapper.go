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

func ConvertBookingModelToEntity(ctx context.Context, data *dao.Booking) *dto.GetBookingResp {
	return &dto.GetBookingResp{
		CustomerID:  data.CustomerID,
		PickupPoint: dto.Location(data.PickupPoint),
		DropPoint:   dto.Location(data.DropPoint),
		Duration:    data.Duration,
		PickupTime:  data.PickupTime,
		BookingID:   data.BookingID,
	}
}
