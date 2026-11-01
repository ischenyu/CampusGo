package repository

import (
	"context"

	"gorm.io/gorm"
	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/model"
)

type AttendanceRepository interface {
	GetAttendancesByDate(ctx context.Context, scope ClassScope, date, mode, modeName string) ([]model.StudyAttendance, error)
	GetAttendancesByDateRange(ctx context.Context, scope ClassScope, startDate, endDate string) ([]model.StudyAttendance, error)
	GetAttendances(ctx context.Context, req *v1.GetAttendancesRequest, scope ClassScope) ([]model.StudyAttendance, int64, error)
	GetAttendancesForExport(ctx context.Context, req *v1.GetAttendancesRequest, scope ClassScope) ([]model.StudyAttendance, error)
	AttendanceDelete(ctx context.Context, id uint, scope ClassScope) error
	SaveAttendanceBatch(ctx context.Context, records []model.StudyAttendance) error
	CountAttendances(ctx context.Context, scope ClassScope) (int64, int64, error)
}

func NewAttendanceRepository(repository *Repository) AttendanceRepository {
	return &attendanceRepository{Repository: repository}
}

type attendanceRepository struct {
	*Repository
}

func (r *attendanceRepository) buildQuery(ctx context.Context, scope ClassScope) *gorm.DB {
	return scope.Apply(r.DB(ctx).Model(&model.StudyAttendance{}), "study_attendances.class_id")
}

func (r *attendanceRepository) GetAttendancesByDate(ctx context.Context, scope ClassScope, date, mode, modeName string) ([]model.StudyAttendance, error) {
	list := make([]model.StudyAttendance, 0)
	q := r.buildQuery(ctx, scope).Where("study_attendances.study_date = ?", date)
	if mode != "" {
		q = q.Where("study_attendances.mode = ?", mode)
	}
	if modeName != "" {
		q = q.Where("study_attendances.mode_name = ?", modeName)
	}
	return list, q.Order("study_attendances.class_id ASC").Find(&list).Error
}

func (r *attendanceRepository) GetAttendancesByDateRange(ctx context.Context, scope ClassScope, startDate, endDate string) ([]model.StudyAttendance, error) {
	list := make([]model.StudyAttendance, 0)
	q := r.buildQuery(ctx, scope).
		Where("study_attendances.study_date >= ? AND study_attendances.study_date <= ?", startDate, endDate)
	return list, q.Order("study_attendances.study_date ASC, study_attendances.class_id ASC").Find(&list).Error
}

func (r *attendanceRepository) GetAttendances(ctx context.Context, req *v1.GetAttendancesRequest, scope ClassScope) ([]model.StudyAttendance, int64, error) {
	var list []model.StudyAttendance
	var total int64
	page, pageSize := normalizePage(req.Page, req.PageSize)
	q := r.buildQuery(ctx, scope)
	if req.ClassID > 0 {
		q = q.Where("study_attendances.class_id = ?", req.ClassID)
	}
	if req.DivisionID > 0 {
		q = q.Where("study_attendances.class_id IN (SELECT id FROM classes WHERE division_id = ? AND deleted_at IS NULL)", req.DivisionID)
	}
	if req.Mode != "" {
		q = q.Where("study_attendances.mode = ?", req.Mode)
	}
	if req.Date != "" {
		q = q.Where("study_attendances.study_date = ?", req.Date)
	}
	if startTime, ok := parseStartDate(req.StartDate); ok {
		q = q.Where("study_attendances.created_at >= ?", startTime)
	}
	if endTime, ok := parseEndDate(req.EndDate); ok {
		q = q.Where("study_attendances.created_at <= ?", endTime)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order("study_attendances.study_date DESC, study_attendances.id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// GetAttendancesForExport 导出报表：返回符合筛选条件的全部记录（不分页）。
func (r *attendanceRepository) GetAttendancesForExport(ctx context.Context, req *v1.GetAttendancesRequest, scope ClassScope) ([]model.StudyAttendance, error) {
	var list []model.StudyAttendance
	q := r.exportQuery(ctx, req, scope)
	return list, q.Order("study_attendances.study_date ASC, study_attendances.mode_name ASC, study_attendances.class_id ASC").Find(&list).Error
}

func (r *attendanceRepository) exportQuery(ctx context.Context, req *v1.GetAttendancesRequest, scope ClassScope) *gorm.DB {
	q := r.buildQuery(ctx, scope)
	if req.ClassID > 0 {
		q = q.Where("study_attendances.class_id = ?", req.ClassID)
	}
	if req.DivisionID > 0 {
		q = q.Where("study_attendances.class_id IN (SELECT id FROM classes WHERE division_id = ? AND deleted_at IS NULL)", req.DivisionID)
	}
	if req.Mode != "" {
		q = q.Where("study_attendances.mode = ?", req.Mode)
	}
	if req.Date != "" {
		q = q.Where("study_attendances.study_date = ?", req.Date)
	}
	if startTime, ok := parseStartDate(req.StartDate); ok {
		q = q.Where("study_attendances.created_at >= ?", startTime)
	}
	if endTime, ok := parseEndDate(req.EndDate); ok {
		q = q.Where("study_attendances.created_at <= ?", endTime)
	}
	return q
}

func (r *attendanceRepository) AttendanceDelete(ctx context.Context, id uint, scope ClassScope) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		rec := model.StudyAttendance{}
		if err := tx.Where("id = ?", id).First(&rec).Error; err != nil {
			return err
		}
		if !scope.All {
			allowed := false
			for _, classID := range scope.IDs {
				if classID == rec.ClassID {
					allowed = true
					break
				}
			}
			if !allowed {
				return ErrForbidden
			}
		}
		return tx.Delete(&model.StudyAttendance{}, id).Error
	})
}

// SaveAttendanceBatch 覆盖式保存：同一班级同一天的旧记录先删除，再写入新记录。
func (r *attendanceRepository) SaveAttendanceBatch(ctx context.Context, records []model.StudyAttendance) error {
	if len(records) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i := range records {
			if err := tx.Where("class_id = ? AND study_date = ? AND mode_name = ?", records[i].ClassID, records[i].StudyDate, records[i].ModeName).
				Delete(&model.StudyAttendance{}).Error; err != nil {
				return err
			}
			if err := tx.Create(&records[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *attendanceRepository) CountAttendances(ctx context.Context, scope ClassScope) (int64, int64, error) {
	var total int64
	var present int64
	if err := r.buildQuery(ctx, scope).Count(&total).Error; err != nil {
		return 0, 0, err
	}
	if err := r.buildQuery(ctx, scope).
		Select("COALESCE(SUM(study_attendances.present_count), 0)").
		Scan(&present).Error; err != nil {
		return 0, 0, err
	}
	return total, present, nil
}
