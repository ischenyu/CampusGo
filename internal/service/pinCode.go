package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/model"
	"github.com/ischenyu/campus-go/internal/repository"
)

type PinCodeService interface {
	Create(ctx context.Context, num int, duration int64) ([]string, error)
	Activate(ctx context.Context, id string) error
	List(ctx context.Context, req *v1.GetPinCodesRequest) (*v1.GetPinCodesResponseData, error)
}

func NewPinCodeService(
	service *Service,
	pinCodeRepository repository.PinCodeRepository,
) PinCodeService {
	return &pinCodeService{
		Service:           service,
		pinCodeRepository: pinCodeRepository,
	}
}

type pinCodeService struct {
	*Service
	pinCodeRepository repository.PinCodeRepository
}

func (s *pinCodeService) Create(ctx context.Context, num int, duration int64) ([]string, error) {
	if num <= 0 || num > 1000 {
		return nil, errors.New("生成数量必须在 1 到 1000 之间")
	}
	if duration <= 0 {
		return nil, errors.New("有效期必须是正整数（秒）")
	}
	ids := make([]string, 0, num)
	now := time.Now()
	for i := 0; i < num; i++ {
		item := &model.PinCode{
			ID:        uuid.NewString(),
			IsActive:  false,
			Duration:  duration,
			ExpiresAt: now.Add(time.Duration(duration) * time.Second),
			CreatedAt: now,
		}
		if err := s.pinCodeRepository.PinCodeCreate(ctx, item); err != nil {
			return ids, err
		}
		ids = append(ids, item.ID)
	}
	return ids, nil
}

func (s *pinCodeService) Activate(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("卡密 ID 不能为空")
	}
	return s.pinCodeRepository.PinCodeActivate(ctx, id)
}

func (s *pinCodeService) List(ctx context.Context, req *v1.GetPinCodesRequest) (*v1.GetPinCodesResponseData, error) {
	list, total, err := s.pinCodeRepository.GetPinCodes(ctx, req)
	if err != nil {
		return nil, err
	}
	data := &v1.GetPinCodesResponseData{
		List:  make([]v1.PinCodeDataItem, 0, len(list)),
		Total: total,
	}
	for _, item := range list {
		data.List = append(data.List, v1.PinCodeDataItem{
			ID:          item.ID,
			IsActive:    item.IsActive,
			Duration:    item.Duration,
			ExpiresAt:   item.ExpiresAt.Format("2006-01-02 15:04:05"),
			ActivatedAt: item.ActivatedAt.Format("2006-01-02 15:04:05"),
			CreatedAt:   item.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return data, nil
}
