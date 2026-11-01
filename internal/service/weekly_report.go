package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"
	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/model"
	"github.com/ischenyu/campus-go/internal/repository"
	"github.com/ischenyu/campus-go/pkg/natural"
)

type WeeklyReportService interface {
	Generate(ctx context.Context, uid uint, weekStart string, force bool) (*v1.WeeklyReportData, error)
	GetWeeklyReports(ctx context.Context, uid uint, req *v1.GetWeeklyReportsRequest) (*v1.GetWeeklyReportsResponseData, error)
	GetWeeklyReport(ctx context.Context, uid uint, id uint) (*v1.WeeklyReportData, error)
	DeleteWeeklyReport(ctx context.Context, uid uint, id uint) error
}

func NewWeeklyReportService(
	service *Service,
	weeklyReportRepository repository.WeeklyReportRepository,
	attendanceRepository repository.AttendanceRepository,
	deductionRepository repository.DeductionRepository,
	classRepository repository.ClassRepository,
) WeeklyReportService {
	return &weeklyReportService{
		Service:                service,
		weeklyReportRepository: weeklyReportRepository,
		attendanceRepository:   attendanceRepository,
		deductionRepository:    deductionRepository,
		classRepository:        classRepository,
	}
}

type weeklyReportService struct {
	*Service
	weeklyReportRepository repository.WeeklyReportRepository
	attendanceRepository   repository.AttendanceRepository
	deductionRepository    repository.DeductionRepository
	classRepository        repository.ClassRepository
}

// Generate 生成指定周（默认上周）的学生周报，force=false 时已存在则直接复用。
func (s *weeklyReportService) Generate(ctx context.Context, uid uint, weekStart string, force bool) (*v1.WeeklyReportData, error) {
	if uid != SuperAdminID {
		return nil, errors.New("仅超级管理员可以生成学生周报")
	}
	start, end, err := resolveWeekRange(weekStart, time.Now())
	if err != nil {
		return nil, err
	}
	startStr := start.Format("2006-01-02")
	endStr := end.Format("2006-01-02")

	if !force {
		if existing, err := s.weeklyReportRepository.GetWeeklyReportByPeriod(ctx, startStr); err == nil {
			return toWeeklyReportData(existing), nil
		}
	}

	scope := repository.ClassScope{All: true}
	classes, err := s.classRepository.GetAllClasses(ctx, scope)
	if err != nil {
		return nil, err
	}
	classIDs := make([]uint, 0, len(classes))
	for _, item := range classes {
		classIDs = append(classIDs, item.ID)
	}
	studentCounts, _ := s.classRepository.GetClassStudentCounts(ctx, classIDs)
	var studentTotal int64
	for _, count := range studentCounts {
		studentTotal += count
	}

	summary := v1.WeeklyReportSummary{
		ClassCount:   int64(len(classes)),
		StudentCount: studentTotal,
		Attendance: v1.WeeklyAttendanceSummary{
			Classes: make([]v1.WeeklyClassAttendanceItem, 0),
		},
		Deductions: v1.WeeklyDeductionSummary{
			TopStudents: make([]v1.TopStudentItem, 0),
			ClassStats:  make([]v1.ClassStatItem, 0),
		},
	}

	attendanceRecords, err := s.attendanceRepository.GetAttendancesByDateRange(ctx, scope, startStr, endStr)
	if err != nil {
		return nil, err
	}
	classAttendance := make(map[uint]*v1.WeeklyClassAttendanceItem)
	for _, rec := range attendanceRecords {
		item, ok := classAttendance[rec.ClassID]
		if !ok {
			item = &v1.WeeklyClassAttendanceItem{ClassID: rec.ClassID, ClassName: rec.ClassName}
			classAttendance[rec.ClassID] = item
		}
		item.Present += int64(rec.PresentCount)
		item.Absent += int64(rec.AbsentCount)
		item.Records++
		summary.Attendance.Records++
		summary.Attendance.Present += int64(rec.PresentCount)
		summary.Attendance.Absent += int64(rec.AbsentCount)
	}
	classList := make([]v1.WeeklyClassAttendanceItem, 0, len(classAttendance))
	for _, item := range classAttendance {
		classList = append(classList, *item)
	}
	sort.SliceStable(classList, func(i, j int) bool {
		if c := natural.Compare(classList[i].ClassName, classList[j].ClassName); c != 0 {
			return c < 0
		}
		return classList[i].ClassID < classList[j].ClassID
	})
	summary.Attendance.Classes = classList

	deductionStats, err := s.deductionRepository.GetStatistics(ctx, scope, startStr, endStr)
	if err != nil {
		return nil, err
	}
	if deductionStats != nil {
		summary.Deductions.Records = deductionStats.TotalRecords
		summary.Deductions.Points = deductionStats.TotalPoints
		summary.Deductions.TopStudents = deductionStats.TopStudents
		summary.Deductions.ClassStats = deductionStats.ClassStats
	}

	summaryJSON, err := json.Marshal(summary)
	if err != nil {
		return nil, err
	}
	title := fmt.Sprintf("%s 至 %s 学生情况周报", startStr, endStr)
	rec := &model.WeeklyReport{
		Title:       title,
		PeriodStart: startStr,
		PeriodEnd:   endStr,
		Content:     buildWeeklyReportContent(title, start, end, summary),
		Summary:     string(summaryJSON),
	}
	if err := s.weeklyReportRepository.SaveWeeklyReport(ctx, rec); err != nil {
		return nil, err
	}
	return toWeeklyReportData(*rec), nil
}

func (s *weeklyReportService) GetWeeklyReports(ctx context.Context, uid uint, req *v1.GetWeeklyReportsRequest) (*v1.GetWeeklyReportsResponseData, error) {
	if uid != SuperAdminID {
		return nil, errors.New("仅超级管理员可以查看学生周报")
	}
	list, total, err := s.weeklyReportRepository.GetWeeklyReports(ctx, req)
	if err != nil {
		return nil, err
	}
	data := &v1.GetWeeklyReportsResponseData{
		List:  make([]v1.WeeklyReportData, 0, len(list)),
		Total: total,
	}
	for _, item := range list {
		data.List = append(data.List, *toWeeklyReportData(item))
	}
	return data, nil
}

func (s *weeklyReportService) GetWeeklyReport(ctx context.Context, uid uint, id uint) (*v1.WeeklyReportData, error) {
	if uid != SuperAdminID {
		return nil, errors.New("仅超级管理员可以查看学生周报")
	}
	item, err := s.weeklyReportRepository.GetWeeklyReport(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("周报不存在")
		}
		return nil, err
	}
	return toWeeklyReportData(item), nil
}

func (s *weeklyReportService) DeleteWeeklyReport(ctx context.Context, uid uint, id uint) error {
	if uid != SuperAdminID {
		return errors.New("仅超级管理员可以删除学生周报")
	}
	if err := s.weeklyReportRepository.DeleteWeeklyReport(ctx, id); err != nil {
		return err
	}
	return nil
}

// resolveWeekRange 解析周报区间：weekStart 为空时取「上周一至上周日」，否则对齐到该日期所在周的周一。
func resolveWeekRange(weekStart string, now time.Time) (time.Time, time.Time, error) {
	weekStart = strings.TrimSpace(weekStart)
	var monday time.Time
	if weekStart == "" {
		local := now.In(time.Local)
		weekday := int(local.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		thisMonday := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.Local).
			AddDate(0, 0, -(weekday - 1))
		monday = thisMonday.AddDate(0, 0, -7)
	} else {
		parsed, err := time.ParseInLocation("2006-01-02", weekStart, time.Local)
		if err != nil {
			return time.Time{}, time.Time{}, errors.New("周报日期格式错误，应为 YYYY-MM-DD")
		}
		weekday := int(parsed.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		monday = parsed.AddDate(0, 0, -(weekday - 1))
	}
	return monday, monday.AddDate(0, 0, 6), nil
}

func buildWeeklyReportContent(title string, start, end time.Time, summary v1.WeeklyReportSummary) string {
	var b strings.Builder
	b.WriteString(title)
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("统计周期：%s 至 %s\n\n", formatDateCN(start), formatDateCN(end)))

	b.WriteString("一、晚自习出勤\n")
	b.WriteString(fmt.Sprintf("覆盖班级：%d 个；录入记录：%d 条\n", len(summary.Attendance.Classes), summary.Attendance.Records))
	b.WriteString(fmt.Sprintf("实到合计：%d 人；缺勤合计：%d 人\n", summary.Attendance.Present, summary.Attendance.Absent))
	if len(summary.Attendance.Classes) == 0 {
		b.WriteString("本周暂无晚自习查课记录。\n")
	} else {
		b.WriteString("班级明细：\n")
		for _, item := range summary.Attendance.Classes {
			b.WriteString(fmt.Sprintf("- %s：实到 %d 人，缺勤 %d 人（%d 条记录）\n",
				item.ClassName, item.Present, item.Absent, item.Records))
		}
	}

	b.WriteString("\n二、扣分情况\n")
	b.WriteString(fmt.Sprintf("扣分记录：%d 条；累计扣分：%d 分\n", summary.Deductions.Records, summary.Deductions.Points))
	if len(summary.Deductions.ClassStats) > 0 {
		b.WriteString("班级扣分：\n")
		for _, item := range summary.Deductions.ClassStats {
			b.WriteString(fmt.Sprintf("- %s：%d 条，%d 分\n", item.ClassName, item.RecordCount, item.Points))
		}
	}
	if len(summary.Deductions.TopStudents) > 0 {
		b.WriteString("扣分较多学生：\n")
		limit := len(summary.Deductions.TopStudents)
		if limit > 5 {
			limit = 5
		}
		for i := 0; i < limit; i++ {
			item := summary.Deductions.TopStudents[i]
			b.WriteString(fmt.Sprintf("%d. %s（%s）：%d 分\n", i+1, item.Name, item.ClassName, item.Points))
		}
	}

	b.WriteString("\n三、数据概览\n")
	b.WriteString(fmt.Sprintf("在校学生：%d 人；班级：%d 个\n", summary.StudentCount, summary.ClassCount))
	return b.String()
}

func formatDateCN(t time.Time) string {
	weekday := [...]string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}[int(t.Weekday())]
	return fmt.Sprintf("%d年%d月%d日（%s）", t.Year(), int(t.Month()), t.Day(), weekday)
}

func toWeeklyReportData(item model.WeeklyReport) *v1.WeeklyReportData {
	summary := v1.WeeklyReportSummary{
		Attendance: v1.WeeklyAttendanceSummary{Classes: make([]v1.WeeklyClassAttendanceItem, 0)},
		Deductions: v1.WeeklyDeductionSummary{TopStudents: make([]v1.TopStudentItem, 0), ClassStats: make([]v1.ClassStatItem, 0)},
	}
	if strings.TrimSpace(item.Summary) != "" {
		_ = json.Unmarshal([]byte(item.Summary), &summary)
	}
	if summary.Attendance.Classes == nil {
		summary.Attendance.Classes = make([]v1.WeeklyClassAttendanceItem, 0)
	}
	if summary.Deductions.TopStudents == nil {
		summary.Deductions.TopStudents = make([]v1.TopStudentItem, 0)
	}
	if summary.Deductions.ClassStats == nil {
		summary.Deductions.ClassStats = make([]v1.ClassStatItem, 0)
	}
	return &v1.WeeklyReportData{
		ID:          item.ID,
		Title:       item.Title,
		PeriodStart: item.PeriodStart,
		PeriodEnd:   item.PeriodEnd,
		Content:     item.Content,
		Summary:     summary,
		CreatedAt:   item.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   item.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}
