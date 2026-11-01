package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/model"
	"github.com/ischenyu/campus-go/internal/repository"
)

const (
	apiKeyPlainPrefix   = "nunu_"
	apiKeyPrefixDisplay = 12
	apiKeyMaxDays       = 3650
)

type ApiKeyService interface {
	GetApiKeys(ctx context.Context, uid uint) (*v1.GetApiKeysResponseData, error)
	CreateApiKey(ctx context.Context, uid uint, req *v1.ApiKeyCreateRequest) (*v1.ApiKeyCreateResponseData, error)
	DeleteApiKey(ctx context.Context, uid uint, id uint) error
}

func NewApiKeyService(
	service *Service,
	apiKeyRepository repository.ApiKeyRepository,
) ApiKeyService {
	return &apiKeyService{
		Service:          service,
		apiKeyRepository: apiKeyRepository,
	}
}

type apiKeyService struct {
	*Service
	apiKeyRepository repository.ApiKeyRepository
}

func (s *apiKeyService) GetApiKeys(ctx context.Context, uid uint) (*v1.GetApiKeysResponseData, error) {
	list, err := s.apiKeyRepository.GetApiKeysByUser(ctx, uid)
	if err != nil {
		return nil, err
	}
	data := &v1.GetApiKeysResponseData{List: make([]v1.ApiKeyDataItem, 0, len(list))}
	for _, item := range list {
		data.List = append(data.List, toApiKeyDataItem(item, time.Now()))
	}
	return data, nil
}

func (s *apiKeyService) CreateApiKey(ctx context.Context, uid uint, req *v1.ApiKeyCreateRequest) (*v1.ApiKeyCreateResponseData, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errors.New("请输入密钥名称")
	}
	if len([]rune(name)) > 50 {
		return nil, errors.New("密钥名称不能超过 50 个字符")
	}
	if req.ExpiresInDays < 0 || req.ExpiresInDays > apiKeyMaxDays {
		return nil, errors.New("有效期不合法")
	}
	raw, err := generateApiKey()
	if err != nil {
		return nil, errors.New("密钥生成失败，请重试")
	}
	rec := model.ApiKey{
		AdminUserID: uid,
		Name:        name,
		KeyPrefix:   raw[:apiKeyPrefixDisplay],
		KeyHash:     repository.HashApiKey(raw),
	}
	if req.ExpiresInDays > 0 {
		expiresAt := time.Now().AddDate(0, 0, req.ExpiresInDays)
		rec.ExpiresAt = &expiresAt
	}
	if err := s.apiKeyRepository.ApiKeyCreate(ctx, &rec); err != nil {
		return nil, err
	}
	return &v1.ApiKeyCreateResponseData{
		ApiKeyDataItem: toApiKeyDataItem(rec, time.Now()),
		Key:            raw,
	}, nil
}

func (s *apiKeyService) DeleteApiKey(ctx context.Context, uid uint, id uint) error {
	if id == 0 {
		return errors.New("密钥不存在")
	}
	if err := s.apiKeyRepository.ApiKeyDelete(ctx, uid, id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("密钥不存在或已被删除")
		}
		return err
	}
	return nil
}

// generateApiKey 生成 "nunu_" + 64 位十六进制随机字符串。
func generateApiKey() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return apiKeyPlainPrefix + hex.EncodeToString(buf), nil
}

func toApiKeyDataItem(item model.ApiKey, now time.Time) v1.ApiKeyDataItem {
	status := "active"
	expiresAt := ""
	if item.ExpiresAt != nil {
		expiresAt = item.ExpiresAt.Format("2006-01-02 15:04:05")
		if item.ExpiresAt.Before(now) {
			status = "expired"
		}
	}
	lastUsedAt := ""
	if item.LastUsedAt != nil {
		lastUsedAt = item.LastUsedAt.Format("2006-01-02 15:04:05")
	}
	return v1.ApiKeyDataItem{
		ID:         item.ID,
		Name:       item.Name,
		Prefix:     item.KeyPrefix + "…",
		Status:     status,
		LastUsedAt: lastUsedAt,
		ExpiresAt:  expiresAt,
		CreatedAt:  item.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}
