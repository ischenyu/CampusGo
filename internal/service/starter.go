package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/ischenyu/campus-go/internal/model"
	"github.com/ischenyu/campus-go/internal/repository"
)

type StarterService interface {
	NewRecord(ctx context.Context, appInfo string) (string, error)
	CloseRecord(ctx context.Context, requestID string) error
}

func NewStarterService(
	service *Service,
	starterRepository repository.StarterRepository,
) StarterService {
	return &starterService{
		Service:           service,
		starterRepository: starterRepository,
	}
}

type starterService struct {
	*Service
	starterRepository repository.StarterRepository
}

func (s *starterService) NewRecord(ctx context.Context, appInfo string) (string, error) {
	if appInfo == "" {
		return "", errors.New("appInfo 不能为空")
	}
	requestID := uuid.NewString()
	now := time.Now()
	if err := s.starterRepository.StarterCreate(ctx, &model.Starter{
		RequestID: requestID,
		AppInfo:   appInfo,
		StartTime: now,
		CreatedAt: now,
	}); err != nil {
		return "", err
	}
	return requestID, nil
}

func (s *starterService) CloseRecord(ctx context.Context, requestID string) error {
	return s.starterRepository.StarterClose(ctx, requestID)
}
