package service

import (
	"context"

	"github.com/ischenyu/campus-go/internal/repository"
)

type HealthService interface {
	Check(ctx context.Context) error
}

func NewHealthService(repository *repository.Repository) HealthService {
	return &healthService{repository: repository}
}

type healthService struct {
	repository *repository.Repository
}

func (s *healthService) Check(ctx context.Context) error {
	sqlDB, err := s.repository.DB(ctx).DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}
