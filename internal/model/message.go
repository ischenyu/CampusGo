package model

import "gorm.io/gorm"

// Message 管理员消息（由 APIGo 的号码消息迁移而来，归属当前管理员）。
type Message struct {
	gorm.Model
	AdminUserID uint   `json:"adminUserId" gorm:"column:admin_user_id;index;not null;comment:'管理员ID'"`
	Text        string `json:"text" gorm:"column:text;type:text;not null;comment:'消息内容'"`
}

func (m *Message) TableName() string {
	return "messages"
}
