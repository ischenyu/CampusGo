package repository

import (
	"context"

	"gorm.io/gorm"
	"github.com/ischenyu/campus-go/internal/model"
)

type MessageRepository interface {
	GetMessagesByCursor(ctx context.Context, uid uint, size int, lastID uint) ([]model.Message, bool, error)
	MessageCreate(ctx context.Context, m *model.Message) error
	MessageDelete(ctx context.Context, uid uint, ids []uint) error
}

func NewMessageRepository(repository *Repository) MessageRepository {
	return &messageRepository{Repository: repository}
}

type messageRepository struct {
	*Repository
}

func (r *messageRepository) GetMessagesByCursor(ctx context.Context, uid uint, size int, lastID uint) ([]model.Message, bool, error) {
	if size <= 0 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	var list []model.Message
	q := r.DB(ctx).Model(&model.Message{}).Where("admin_user_id = ?", uid)
	if lastID > 0 {
		q = q.Where("id > ?", lastID)
	}
	if err := q.Order("id ASC").Limit(size + 1).Find(&list).Error; err != nil {
		return nil, false, err
	}
	hasNext := len(list) > size
	if hasNext {
		list = list[:size]
	}
	return list, hasNext, nil
}

func (r *messageRepository) MessageCreate(ctx context.Context, m *model.Message) error {
	return r.DB(ctx).Create(m).Error
}

func (r *messageRepository) MessageDelete(ctx context.Context, uid uint, ids []uint) error {
	if len(ids) == 0 {
		return gorm.ErrRecordNotFound
	}
	result := r.DB(ctx).Where("admin_user_id = ? AND id IN ?", uid, ids).Delete(&model.Message{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
