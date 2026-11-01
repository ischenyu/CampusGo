package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"
	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/model"
)

type WeeklyReportRepository interface {
	GetWeeklyReports(ctx context.Context, req *v1.GetWeeklyReportsRequest) ([]model.WeeklyReport, int64, error)
	GetWeeklyReport(ctx context.Context, id uint) (model.WeeklyReport, error)
	GetWeeklyReportByPeriod(ctx context.Context, periodStart string) (model.WeeklyReport, error)
	SaveWeeklyReport(ctx context.Context, m *model.WeeklyReport) error
	DeleteWeeklyReport(ctx context.Context, id uint) error
}

func NewWeeklyReportRepository(repository *Repository) WeeklyReportRepository {
	return &weeklyReportRepository{Repository: repository}
}

type weeklyReportRepository struct {
	*Repository
}

func (r *weeklyReportRepository) GetWeeklyReports(ctx context.Context, req *v1.GetWeeklyReportsRequest) ([]model.WeeklyReport, int64, error) {
	var list []model.WeeklyReport
	var total int64
	page, pageSize := normalizePage(req.Page, req.PageSize)
	q := r.DB(ctx).Model(&model.WeeklyReport{})
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order("period_start DESC, id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *weeklyReportRepository) GetWeeklyReport(ctx context.Context, id uint) (model.WeeklyReport, error) {
	m := model.WeeklyReport{}
	return m, r.DB(ctx).Where("id = ?", id).First(&m).Error
}

func (r *weeklyReportRepository) GetWeeklyReportByPeriod(ctx context.Context, periodStart string) (model.WeeklyReport, error) {
	m := model.WeeklyReport{}
	return m, r.DB(ctx).Where("period_start = ?", periodStart).First(&m).Error
}

// SaveWeeklyReport 同一周期已存在时覆盖更新，保证任务重复执行不会产生重复数据。
func (r *weeklyReportRepository) SaveWeeklyReport(ctx context.Context, m *model.WeeklyReport) error {
	var existing model.WeeklyReport
	err := r.DB(ctx).Where("period_start = ?", m.PeriodStart).First(&existing).Error
	if err == nil {
		m.Model = existing.Model
		return r.DB(ctx).Model(&model.WeeklyReport{}).Where("id = ?", existing.ID).Updates(map[string]interface{}{
			"title":        m.Title,
			"period_start": m.PeriodStart,
			"period_end":   m.PeriodEnd,
			"content":      m.Content,
			"summary":      m.Summary,
		}).Error
	}
	if isRecordNotFound(err) {
		return r.DB(ctx).Create(m).Error
	}
	return err
}

func isRecordNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
func (r *weeklyReportRepository) DeleteWeeklyReport(ctx context.Context, id uint) error {
	return r.DB(ctx).Where("id = ?", id).Delete(&model.WeeklyReport{}).Error
}
