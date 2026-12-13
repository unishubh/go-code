package service

import (
	"context"
	"go-code/models"
	"go-code/repositories"
	"time"
)

type PingService interface {
	HealthCheck(ctx context.Context) (*models.HealthStatus, error)
	PerformBusinessLogic(ctx context.Context) (*models.PingResponse, error)
}

type Service struct {
	repo    repositories.DbCalls
	appName string
}

func NewService(repo repositories.DbCalls, appName string) *Service {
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
	if s.repo != nil {
		if err := s.repo.Ping(ctx); err != nil {
			dbStatus = "unavailable"
		} else {
			dbStatus = "connected"
		}
	}
	return &models.HealthStatus{
		Status:    "healthy",
		Service:   s.appName,
		Database:  dbStatus,
		Timestamp: time.Now().UTC(),
	}, nil
}

func (s *Service) PerformBusinessLogic(ctx context.Context) (*models.PingResponse, error) {
	msg := "pong"
	if s.repo != nil {
		msg = s.repo.GetDummyData()
	}
	return &models.PingResponse{
		Message: msg,
	}, nil
}
