package service

import (
	"context"
	"time"

	"go-code/models"
	"go-code/models/dto"
	"go-code/repositories"
)

type BookingService interface {
	HealthCheck(ctx context.Context) (*models.HealthStatus, error)
	PerformBusinessLogic(ctx context.Context) (*models.PingResponse, error)
	CreateBooking(ctx context.Context, req *dto.CreateBookingReq) (*dto.CreateBookingResp, error)
}

type Service struct {
	repo    repositories.Repository
	appName string
}

func NewService(repo repositories.Repository, appName string) *Service {
	if appName == "" {
		appName = "go-code"
	}
	return &Service{
		repo:    repo,
		appName: appName,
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
