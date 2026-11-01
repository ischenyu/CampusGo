package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/model"
)

var ErrForbidden = errors.New("forbidden")

type DeductionRepository interface {
	GetDeductions(ctx context.Context, req *v1.GetDeductionsRequest, scope ClassScope) ([]model.DeductionRecord, int64, error)
	GetDeductionsForExport(ctx context.Context, req *v1.DeductionExportRequest, scope ClassScope) ([]model.DeductionRecord, error)
	GetDeduction(ctx context.Context, id uint) (model.DeductionRecord, error)
	DeductionCreate(ctx context.Context, rec *model.DeductionRecord) error
	DeductionBatchCreate(ctx context.Context, recs []model.DeductionRecord) error
	DeductionDelete(ctx context.Context, id uint, scope ClassScope) error
	CountByStudent(ctx context.Context, studentID uint) (int64, error)
	CountByClass(ctx context.Context, classID uint) (int64, error)
	GetStatistics(ctx context.Context, scope ClassScope, startDate, endDate string) (*v1.StatisticsData, error)
	GetPublicRecentDeductions(ctx context.Context, startTime time.Time, limit int) ([]model.DeductionRecord, int64, int64, error)
}

func NewDeductionRepository(repository *Repository) DeductionRepository {
	return &deductionRepository{Repository: repository}
}

type deductionRepository struct {
	*Repository
}

func (r *deductionRepository) buildDeductionQuery(ctx context.Context, scope ClassScope) *gorm.DB {
	q := scope.Apply(r.DB(ctx).Model(&model.DeductionRecord{}), "deduction_records.class_id")
	return q
}

func (r *deductionRepository) applyFilters(q *gorm.DB, classID, studentID uint, keyword, startDate, endDate string) *gorm.DB {
	if classID > 0 {
		q = q.Where("deduction_records.class_id = ?", classID)
	}
	if studentID > 0 {
		q = q.Where("deduction_records.student_id = ?", studentID)
	}
	if keyword != "" {
		kw := "%" + keyword + "%"
		q = q.Where("deduction_records.reason LIKE ? OR deduction_records.operator LIKE ? OR deduction_records.student_id IN (SELECT id FROM students WHERE name LIKE ? OR student_no LIKE ?)", kw, kw, kw, kw)
	}
	if startTime, ok := parseStartDate(startDate); ok {
		q = q.Where("deduction_records.created_at >= ?", startTime)
	}
	if endTime, ok := parseEndDate(endDate); ok {
		q = q.Where("deduction_records.created_at <= ?", endTime)
	}
	return q
}

func (r *deductionRepository) GetDeductions(ctx context.Context, req *v1.GetDeductionsRequest, scope ClassScope) ([]model.DeductionRecord, int64, error) {
	var list []model.DeductionRecord
	var total int64
	page, pageSize := normalizePage(req.Page, req.PageSize)
	q := r.applyFilters(r.buildDeductionQuery(ctx, scope), req.ClassID, req.StudentID, req.Keyword, req.StartDate, req.EndDate)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Preload("Student").Preload("Student.Class").
		Order("deduction_records.created_at DESC, deduction_records.id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *deductionRepository) GetDeductionsForExport(ctx context.Context, req *v1.DeductionExportRequest, scope ClassScope) ([]model.DeductionRecord, error) {
	var list []model.DeductionRecord
	q := r.applyFilters(r.buildDeductionQuery(ctx, scope), req.ClassID, req.StudentID, req.Keyword, req.StartDate, req.EndDate)
	if err := q.Preload("Student").Preload("Student.Class").
		Order("deduction_records.created_at DESC, deduction_records.id DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *deductionRepository) GetDeduction(ctx context.Context, id uint) (model.DeductionRecord, error) {
	m := model.DeductionRecord{}
	return m, r.DB(ctx).Preload("Student").Preload("Student.Class").Where("id = ?", id).First(&m).Error
}

func (r *deductionRepository) DeductionCreate(ctx context.Context, rec *model.DeductionRecord) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(rec).Error; err != nil {
			return err
		}
		return tx.Model(&model.Student{}).Where("id = ?", rec.StudentID).
			UpdateColumn("total_deduction", gorm.Expr("total_deduction + ?", rec.Points)).Error
	})
}

func (r *deductionRepository) DeductionBatchCreate(ctx context.Context, recs []model.DeductionRecord) error {
	if len(recs) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&recs).Error; err != nil {
			return err
		}
		totals := make(map[uint]int)
		for _, item := range recs {
			totals[item.StudentID] += item.Points
		}
		for studentID, points := range totals {
			if err := tx.Model(&model.Student{}).Where("id = ?", studentID).
				UpdateColumn("total_deduction", gorm.Expr("total_deduction + ?", points)).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *deductionRepository) DeductionDelete(ctx context.Context, id uint, scope ClassScope) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		rec := model.DeductionRecord{}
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
		if err := tx.Delete(&model.DeductionRecord{}, id).Error; err != nil {
			return err
		}
		student := model.Student{}
		if err := tx.Where("id = ?", rec.StudentID).First(&student).Error; err != nil {
			return err
		}
		total := student.TotalDeduction - rec.Points
		if total < 0 {
			total = 0
		}
		return tx.Model(&model.Student{}).Where("id = ?", student.ID).UpdateColumn("total_deduction", total).Error
	})
}

func (r *deductionRepository) CountByStudent(ctx context.Context, studentID uint) (int64, error) {
	var total int64
	err := r.DB(ctx).Model(&model.DeductionRecord{}).Where("student_id = ?", studentID).Count(&total).Error
	return total, err
}

func (r *deductionRepository) CountByClass(ctx context.Context, classID uint) (int64, error) {
	var total int64
	err := r.DB(ctx).Model(&model.DeductionRecord{}).Where("class_id = ?", classID).Count(&total).Error
	return total, err
}

// GetPublicRecentDeductions 公开查询：最近一段时间内的扣分记录（无需登录）。
func (r *deductionRepository) GetPublicRecentDeductions(ctx context.Context, startTime time.Time, limit int) ([]model.DeductionRecord, int64, int64, error) {
	var list []model.DeductionRecord
	q := r.DB(ctx).Model(&model.DeductionRecord{}).Where("deduction_records.created_at >= ?", startTime)
	var totals struct {
		Records int64
		Points  int64
	}
	if err := q.Select("COUNT(*) AS records, COALESCE(SUM(deduction_records.points), 0) AS points").Scan(&totals).Error; err != nil {
		return nil, 0, 0, err
	}
	if err := r.DB(ctx).Model(&model.DeductionRecord{}).
		Where("deduction_records.created_at >= ?", startTime).
		Preload("Student").Preload("Student.Class").
		Order("deduction_records.created_at DESC, deduction_records.id DESC").
		Limit(limit).Find(&list).Error; err != nil {
		return nil, 0, 0, err
	}
	return list, totals.Records, totals.Points, nil
}

type topStudentRow struct {
	Name      string
	StudentNo string
	ClassName string
	Points    int
}

type trendRow struct {
	Date   string
	Count  int64
	Points int64
}

type classStatRow struct {
	ClassID     uint
	ClassName   string
	RecordCount int64
	Points      int64
}

func (r *deductionRepository) GetStatistics(ctx context.Context, scope ClassScope, startDate, endDate string) (*v1.StatisticsData, error) {
	data := &v1.StatisticsData{
		TopStudents: make([]v1.TopStudentItem, 0),
		Trend:       make([]v1.TrendItem, 0),
		ClassStats:  make([]v1.ClassStatItem, 0),
	}

	var totalStudents int64
	studentQ := scope.Apply(r.DB(ctx).Model(&model.Student{}), "students.class_id")
	if err := studentQ.Count(&totalStudents).Error; err != nil {
		return nil, err
	}
	data.TotalStudents = totalStudents

	base := r.applyFilters(r.buildDeductionQuery(ctx, scope), 0, 0, "", startDate, endDate)
	var totals struct {
		Records int64
		Points  int64
	}
	if err := base.Select("COUNT(*) AS records, COALESCE(SUM(deduction_records.points), 0) AS points").Scan(&totals).Error; err != nil {
		return nil, err
	}
	data.TotalRecords = totals.Records
	data.TotalPoints = totals.Points

	topQ := r.applyFilters(r.buildDeductionQuery(ctx, scope), 0, 0, "", startDate, endDate).
		Select("students.name AS name, students.student_no AS student_no, classes.name AS class_name, SUM(deduction_records.points) AS points").
		Joins("JOIN students ON students.id = deduction_records.student_id").
		Joins("LEFT JOIN classes ON classes.id = deduction_records.class_id").
		Group("students.id, students.name, students.student_no, classes.name").
		Order("SUM(deduction_records.points) DESC").
		Limit(10)
	var topRows []topStudentRow
	if err := topQ.Scan(&topRows).Error; err != nil {
		return nil, err
	}
	for _, row := range topRows {
		data.TopStudents = append(data.TopStudents, v1.TopStudentItem{
			Name: row.Name, StudentNo: row.StudentNo, ClassName: row.ClassName, Points: row.Points,
		})
	}

	trendQ := r.applyFilters(r.buildDeductionQuery(ctx, scope), 0, 0, "", startDate, endDate).
		Select("DATE(deduction_records.created_at) AS date, COUNT(*) AS count, SUM(deduction_records.points) AS points").
		Group("DATE(deduction_records.created_at)").
		Order("date DESC").
		Limit(30)
	var trendRows []trendRow
	if err := trendQ.Scan(&trendRows).Error; err != nil {
		return nil, err
	}
	for i := len(trendRows) - 1; i >= 0; i-- {
		row := trendRows[i]
		data.Trend = append(data.Trend, v1.TrendItem{Date: normalizeDate(row.Date), Count: row.Count, Points: row.Points})
	}

	classQ := r.applyFilters(r.buildDeductionQuery(ctx, scope), 0, 0, "", startDate, endDate).
		Select("deduction_records.class_id AS class_id, classes.name AS class_name, COUNT(*) AS record_count, SUM(deduction_records.points) AS points").
		Joins("LEFT JOIN classes ON classes.id = deduction_records.class_id").
		Group("deduction_records.class_id, classes.name").
		Order("SUM(deduction_records.points) DESC")
	var classRows []classStatRow
	if err := classQ.Scan(&classRows).Error; err != nil {
		return nil, err
	}
	classIDs := make([]uint, 0, len(classRows))
	for _, row := range classRows {
		classIDs = append(classIDs, row.ClassID)
	}
	studentCounts := make(map[uint]int64)
	if len(classIDs) > 0 {
		type countRow struct {
			ClassID uint
			Count   int64
		}
		var countRows []countRow
		if err := r.DB(ctx).Model(&model.Student{}).
			Select("class_id, COUNT(*) AS count").
			Where("class_id IN ?", classIDs).
			Group("class_id").Scan(&countRows).Error; err != nil {
			return nil, err
		}
		for _, item := range countRows {
			studentCounts[item.ClassID] = item.Count
		}
	}
	for _, row := range classRows {
		data.ClassStats = append(data.ClassStats, v1.ClassStatItem{
			ClassID: row.ClassID, ClassName: row.ClassName,
			StudentCount: studentCounts[row.ClassID], RecordCount: row.RecordCount, Points: row.Points,
		})
	}
	return data, nil
}

func normalizeDate(value string) string {
	if len(value) >= 10 && value[4] == '-' && value[7] == '-' {
		return value[:10]
	}
	if t, err := time.Parse(time.RFC3339, value); err == nil {
		return t.Format("2006-01-02")
	}
	return value
}

func parseStartDate(value string) (time.Time, bool) {
	if value == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{"2006-01-02", time.RFC3339} {
		if t, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func parseEndDate(value string) (time.Time, bool) {
	if value == "" {
		return time.Time{}, false
	}
	if t, err := time.ParseInLocation("2006-01-02", value, time.Local); err == nil {
		return t.Add(24*time.Hour - time.Nanosecond), true
	}
	if t, err := time.ParseInLocation(time.RFC3339, value, time.Local); err == nil {
		return t, true
	}
	return time.Time{}, false
}
