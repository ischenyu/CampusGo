package repository

import (
	"context"
	"errors"
	"time"

	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/model"
)

type PinCodeRepository interface {
	GetPinCodes(ctx context.Context, req *v1.GetPinCodesRequest) ([]model.PinCode, int64, error)
	PinCodeCreate(ctx context.Context, m *model.PinCode) error
	PinCodeActivate(ctx context.Context, id string) error
}

func NewPinCodeRepository(repository *Repository) PinCodeRepository {
	return &pinCodeRepository{Repository: repository}
}

type pinCodeRepository struct {
	*Repository
}

func (r *pinCodeRepository) GetPinCodes(ctx context.Context, req *v1.GetPinCodesRequest) ([]model.PinCode, int64, error) {
	var list []model.PinCode
	var total int64
	page, pageSize := normalizePage(req.Page, req.PageSize)
	q := r.DB(ctx).Model(&model.PinCode{})
	if req.IsActive != nil {
		q = q.Where("is_active = ?", *req.IsActive)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *pinCodeRepository) PinCodeCreate(ctx context.Context, m *model.PinCode) error {
	return r.DB(ctx).Create(m).Error
}

func (r *pinCodeRepository) PinCodeActivate(ctx context.Context, id string) error {
	result := r.DB(ctx).Model(&model.PinCode{}).
		Where("id = ? AND is_active = ? AND expires_at > ?", id, false, time.Now()).
		Updates(map[string]interface{}{"is_active": true, "activated_at": time.Now()})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("卡密不存在、已激活或已过期")
	}
	return nil
}
