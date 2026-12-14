package service

import (
	"context"
	"time"

	"go-code/models"
	"go-code/models/dto"
	"go-code/models/job"
	"go-code/repositories"
)

type BookingService interface {
	HealthCheck(ctx context.Context) (*models.HealthStatus, error)
	PerformBusinessLogic(ctx context.Context) (*models.PingResponse, error)
	CreateBooking(ctx context.Context, req *dto.CreateBookingReq) (*dto.CreateBookingResp, error)
	GetBooking(ctx context.Context, req *dto.GetBookingReq) (*dto.GetBookingResp, error)
	AssignChauffer(ctx context.Context, req *dto.AssignChaufferReq) error
}

type Service struct {
	repo         repositories.DBCalls
	appName      string
	jobSubmitter AsyncJobSubmitter
}

type AsyncJobSubmitter interface {
	AddTask(ctx context.Context, work job.Job) error
}

func NewService(repo repositories.DBCalls, appName string, jobSubmitter AsyncJobSubmitter) *Service {
	if appName == "" {
		appName = "go-code"
	}
	return &Service{
		repo:         repo,
		appName:      appName,
		jobSubmitter: jobSubmitter,
	}
}

func (s *Service) HealthCheck(ctx context.Context) (*models.HealthStatus, error) {
	dbStatus := "not_configured"
	return &models.HealthStatus{
		Status:    "healthy",
		Service:   s.appName,
		Database:  dbStatus,
		Timestamp: time.Now().UTC(),
	}, nil
}

func (s *Service) PerformBusinessLogic(ctx context.Context) (*models.PingResponse, error) {
	msg := "pong"
	return &models.PingResponse{
		Message: msg,
	}, nil
}
