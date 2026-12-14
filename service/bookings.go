package service

import (
	"context"
	"net/http"
	"time"

	"go-code/exceptions"
	"go-code/infrastructure/logging"
	"go-code/mapper"
	"go-code/models/dto"
	"go-code/models/job"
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
	job := job.Job{
		JobType: job.AssignChauffer,
		JobID:   bookingID,
		JobData: bookingID,
	}

	err = s.jobSubmitter.AddTask(ctx, job)
	if err != nil {
		logger.Info(ctx, "queue at capacity")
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

func (s *Service) GetBooking(ctx context.Context, req *dto.GetBookingReq) (*dto.GetBookingResp, error) {
	if req == nil || req.BookingID == "" {
		return nil, exceptions.GenerateNewServerError(exceptions.InvalidRequestStruct, nil, "invalid body", http.StatusBadRequest)
	}

	booking, err := s.repo.Get(ctx, req.BookingID)
	if err != nil {
		return nil, err
	}

	bookingEntity := mapper.ConvertBookingModelToEntity(ctx, booking)
	return bookingEntity, nil
}

func (s *Service) AssignChauffer(ctx context.Context, req *dto.AssignChaufferReq) error {
	time.Sleep(2 * time.Second)
	bookingID := req.BookingID
	chaufferID := req.ChaufferID
	logger.Info(ctx, "%s, %s", bookingID, chaufferID)
	if bookingID == "" || chaufferID == "" {
		return exceptions.GenerateNewServerError(exceptions.InvalidRequestStruct, nil, "invalid request", http.StatusBadRequest)
	}

	return s.repo.AssignChauffer(ctx, bookingID, chaufferID)

	// chaufferSchedule, ok := dao.BookingAssigments.
}
