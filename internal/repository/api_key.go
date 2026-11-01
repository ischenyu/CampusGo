package repository

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"gorm.io/gorm"
	"github.com/ischenyu/campus-go/internal/model"
)

// HashApiKey 计算 API 密钥的 SHA-256 摘要，数据库中只保存摘要。
func HashApiKey(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

type ApiKeyRepository interface {
	GetApiKeysByUser(ctx context.Context, uid uint) ([]model.ApiKey, error)
	GetApiKeyByHash(ctx context.Context, hash string) (model.ApiKey, error)
	ApiKeyCreate(ctx context.Context, m *model.ApiKey) error
	ApiKeyDelete(ctx context.Context, uid uint, id uint) error
	TouchApiKey(ctx context.Context, id uint) error
}

func NewApiKeyRepository(repository *Repository) ApiKeyRepository {
	return &apiKeyRepository{Repository: repository}
}

type apiKeyRepository struct {
	*Repository
}

func (r *apiKeyRepository) GetApiKeysByUser(ctx context.Context, uid uint) ([]model.ApiKey, error) {
	list := make([]model.ApiKey, 0)
	return list, r.DB(ctx).Where("admin_user_id = ?", uid).
		Order("id DESC").Find(&list).Error
}

func (r *apiKeyRepository) GetApiKeyByHash(ctx context.Context, hash string) (model.ApiKey, error) {
	m := model.ApiKey{}
	return m, r.DB(ctx).Where("key_hash = ?", hash).First(&m).Error
}

func (r *apiKeyRepository) ApiKeyCreate(ctx context.Context, m *model.ApiKey) error {
	return r.DB(ctx).Create(m).Error
}

func (r *apiKeyRepository) ApiKeyDelete(ctx context.Context, uid uint, id uint) error {
	res := r.DB(ctx).Where("id = ? AND admin_user_id = ?", id, uid).Delete(&model.ApiKey{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *apiKeyRepository) TouchApiKey(ctx context.Context, id uint) error {
	now := time.Now()
	return r.DB(ctx).Model(&model.ApiKey{}).Where("id = ?", id).
		UpdateColumn("last_used_at", now).Error
}
