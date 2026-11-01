package model

import "time"

// Starter 客户端启动记录（由 APIGo 迁移）。
type Starter struct {
	ID        uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	RequestID string    `json:"requestId" gorm:"column:request_id;type:varchar(36);index"`
	AppInfo   string    `json:"appInfo" gorm:"column:app_info;type:text"`
	StartTime time.Time `json:"startTime" gorm:"column:start_time"`
	EndTime   time.Time `json:"endTime" gorm:"column:end_time"`
	IsClosed  bool      `json:"isClosed" gorm:"column:is_closed;default:false"`
	CreatedAt time.Time `json:"createdAt" gorm:"column:created_at"`
}

func (m *Starter) TableName() string {
	return "starters"
}
