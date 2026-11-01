package model

import (
	"time"

	"gorm.io/gorm"
)

// PinCode 卡密（由 APIGo 迁移）。
type PinCode struct {
	ID          string         `json:"id" gorm:"primaryKey;type:varchar(36)"`
	IsActive    bool           `json:"isActive" gorm:"column:is_active;not null;default:false;comment:'是否已激活'"`
	Duration    int64          `json:"duration" gorm:"column:duration;comment:'有效期（秒）'"`
	ExpiresAt   time.Time      `json:"expiresAt" gorm:"column:expires_at"`
	ActivatedAt time.Time      `json:"activatedAt" gorm:"column:activated_at"`
	CreatedAt   time.Time      `json:"createdAt" gorm:"column:created_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"column:deleted_at;index"`
}

func (m *PinCode) TableName() string {
	return "pin_codes"
}
