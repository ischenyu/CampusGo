package model

import "gorm.io/gorm"

// Division 学部（分部）。班级可批量划分到不同学部，便于按学部筛选与管理。
type Division struct {
	gorm.Model
	Name   string `json:"name" gorm:"column:name;type:varchar(100);not null;uniqueIndex;comment:'学部名称'"`
	Code   string `json:"code" gorm:"column:code;type:varchar(50);comment:'学部编号'"`
	Remark string `json:"remark" gorm:"column:remark;type:varchar(255);comment:'备注'"`
	Sort   int    `json:"sort" gorm:"column:sort;default:0;comment:'排序，越小越靠前'"`
}

func (m *Division) TableName() string {
	return "divisions"
}
