package repository

import (
	"context"
	"errors"
	"time"

	"github.com/ischenyu/campus-go/internal/model"
)

type StarterRepository interface {
	StarterCreate(ctx context.Context, m *model.Starter) error
	StarterClose(ctx context.Context, requestID string) error
}

func NewStarterRepository(repository *Repository) StarterRepository {
	return &starterRepository{Repository: repository}
}

type starterRepository struct {
	*Repository
}

func (r *starterRepository) StarterCreate(ctx context.Context, m *model.Starter) error {
	return r.DB(ctx).Create(m).Error
}

func (r *starterRepository) StarterClose(ctx context.Context, requestID string) error {
	result := r.DB(ctx).Model(&model.Starter{}).
		Where("request_id = ? AND is_closed = ?", requestID, false).
		Updates(map[string]interface{}{"end_time": time.Now(), "is_closed": true})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("记录不存在或已关闭")
	}
	return nil
}
