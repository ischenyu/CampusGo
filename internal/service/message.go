package service

import (
	"context"
	"errors"
	"strings"

	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/model"
	"github.com/ischenyu/campus-go/internal/repository"
)

type MessageService interface {
	Create(ctx context.Context, uid uint, req *v1.MessageCreateRequest) (uint, error)
	GetByCursor(ctx context.Context, uid uint, req *v1.GetMessagesRequest) (*v1.GetMessagesResponseData, error)
	Delete(ctx context.Context, uid uint, ids []uint) error
}

func NewMessageService(
	service *Service,
	messageRepository repository.MessageRepository,
) MessageService {
	return &messageService{
		Service:           service,
		messageRepository: messageRepository,
	}
}

type messageService struct {
	*Service
	messageRepository repository.MessageRepository
}

func (s *messageService) Create(ctx context.Context, uid uint, req *v1.MessageCreateRequest) (uint, error) {
	text := strings.TrimSpace(req.Text)
	if text == "" {
		return 0, errors.New("消息内容不能为空")
	}
	m := &model.Message{AdminUserID: uid, Text: text}
	if err := s.messageRepository.MessageCreate(ctx, m); err != nil {
		return 0, err
	}
	return m.ID, nil
}

func (s *messageService) GetByCursor(ctx context.Context, uid uint, req *v1.GetMessagesRequest) (*v1.GetMessagesResponseData, error) {
	list, hasNext, err := s.messageRepository.GetMessagesByCursor(ctx, uid, req.PageSize, req.Cursor)
	if err != nil {
		return nil, err
	}
	data := &v1.GetMessagesResponseData{
		List:    make([]v1.MessageDataItem, 0, len(list)),
		HasNext: hasNext,
	}
	for _, item := range list {
		data.List = append(data.List, v1.MessageDataItem{
			ID:        item.ID,
			Text:      item.Text,
			CreatedAt: item.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt: item.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return data, nil
}

func (s *messageService) Delete(ctx context.Context, uid uint, ids []uint) error {
	if len(ids) == 0 {
		return errors.New("请选择需要删除的消息")
	}
	return s.messageRepository.MessageDelete(ctx, uid, ids)
}
