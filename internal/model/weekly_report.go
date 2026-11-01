package model

import "gorm.io/gorm"

// WeeklyReport 每周自动生成的学生情况报告（晚自习出勤 + 扣分统计）。
type WeeklyReport struct {
	gorm.Model
	Title       string `json:"title" gorm:"column:title;type:varchar(120);not null;comment:'报告标题'"`
	PeriodStart string `json:"periodStart" gorm:"column:period_start;type:varchar(10);index;not null;comment:'统计开始日期 YYYY-MM-DD'"`
	PeriodEnd   string `json:"periodEnd" gorm:"column:period_end;type:varchar(10);not null;comment:'统计结束日期 YYYY-MM-DD'"`
	Content     string `json:"content" gorm:"column:content;type:text;comment:'文本报告'"`
	Summary     string `json:"summary" gorm:"column:summary;type:text;comment:'结构化统计 JSON'"`
}

func (m *WeeklyReport) TableName() string {
	return "weekly_reports"
}
