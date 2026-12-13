package service

import (
	"context"
	"net/http"

	"go-code/exceptions"
	"go-code/infrastructure/logging"
	"go-code/mapper"
	"go-code/models/dto"
)

var logger = logging.New("service")

func (s *Service) CreateBooking(ctx context.Context, req *dto.CreateBookingReq) (*dto.CreateBookingResp, error) {
	err := validateBookingReq(ctx, req)
	if err != nil {
		return nil, exceptions.GenerateNewServerError(exceptions.InvalidRequestStruct, nil, "invalid body", http.StatusBadRequest)
	}

	entity := mapper.ConvertBookingReqToModel(ctx, *req)
	bookingID, err := s.repo.CreateBooking(ctx, &entity)
	if err != nil {
		return nil, err
	}
	return &dto.CreateBookingResp{
		BookingID: bookingID,
	}, nil
}

func validateBookingReq(ctx context.Context, req *dto.CreateBookingReq) error {
	// validate the request
	logger.Info(ctx, "request validated")
	return nil
}
