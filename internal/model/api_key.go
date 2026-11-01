package model

import (
	"time"

	"gorm.io/gorm"
)

// ApiKey 个人 API 密钥。仅保存密钥的 SHA-256 哈希，明文只在创建时返回一次。
type ApiKey struct {
	gorm.Model
	AdminUserID uint       `json:"adminUserId" gorm:"column:admin_user_id;index;not null;comment:'所属管理员ID'"`
	Name        string     `json:"name" gorm:"column:name;type:varchar(100);not null;comment:'密钥名称'"`
	KeyPrefix   string     `json:"keyPrefix" gorm:"column:key_prefix;type:varchar(24);not null;comment:'密钥前缀（用于展示）'"`
	KeyHash     string     `json:"-" gorm:"column:key_hash;type:varchar(64);not null;uniqueIndex;comment:'密钥 SHA-256'"`
	LastUsedAt  *time.Time `json:"lastUsedAt" gorm:"column:last_used_at;comment:'最近使用时间'"`
	ExpiresAt   *time.Time `json:"expiresAt" gorm:"column:expires_at;comment:'过期时间，为空表示永久'"`
}

func (m *ApiKey) TableName() string {
	return "api_keys"
}
