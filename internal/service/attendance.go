package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/model"
	"github.com/ischenyu/campus-go/internal/repository"
	"github.com/ischenyu/campus-go/pkg/natural"
)

type AttendanceService interface {
	GetAttendanceClasses(ctx context.Context, uid uint, date, mode, modeName string) (*v1.GetAttendanceClassesResponseData, error)
	SubmitAttendance(ctx context.Context, uid uint, req *v1.AttendanceSubmitRequest) (*v1.AttendanceSubmitResponseData, error)
	GetAttendances(ctx context.Context, uid uint, req *v1.GetAttendancesRequest) (*v1.GetAttendancesResponseData, error)
	GetAttendanceSummary(ctx context.Context, uid uint, date string) (*v1.AttendanceSummaryData, error)
	BatchDeleteAttendances(ctx context.Context, uid uint, ids []uint) (*v1.BatchDeleteResult, error)
	ExportAttendances(ctx context.Context, uid uint, req *v1.AttendanceExportRequest) ([]byte, error)
}

func NewAttendanceService(
	service *Service,
	attendanceRepository repository.AttendanceRepository,
	classRepository repository.ClassRepository,
	adminRepository repository.AdminRepository,
) AttendanceService {
	return &attendanceService{
		Service:              service,
		attendanceRepository: attendanceRepository,
		classRepository:      classRepository,
		adminRepository:      adminRepository,
	}
}

type attendanceService struct {
	*Service
	attendanceRepository repository.AttendanceRepository
	classRepository      repository.ClassRepository
	adminRepository      repository.AdminRepository
}

// GetAttendanceClasses 返回当前用户可录入晚自习的班级，并附带当天已录入的数据。
func (s *attendanceService) GetAttendanceClasses(ctx context.Context, uid uint, date, mode, modeName string) (*v1.GetAttendanceClassesResponseData, error) {
	scope, err := s.ResolveClassScope(ctx, uid)
	if err != nil {
		return nil, err
	}
	date, err = normalizeAttendanceDate(date)
	if err != nil {
		return nil, err
	}
	mode, modeName, err = normalizeAttendanceMode(mode, modeName)
	if err != nil {
		return nil, err
	}
	classes, err := s.classRepository.GetAllClasses(ctx, scope)
	if err != nil {
		return nil, err
	}
	classIDs := make([]uint, 0, len(classes))
	for _, item := range classes {
		classIDs = append(classIDs, item.ID)
	}
	counts, _ := s.classRepository.GetClassStudentCounts(ctx, classIDs)
	records, _ := s.attendanceRepository.GetAttendancesByDate(ctx, scope, date, mode, modeName)
	recordMap := make(map[uint]model.StudyAttendance, len(records))
	for _, rec := range records {
		recordMap[rec.ClassID] = rec
	}
	data := &v1.GetAttendanceClassesResponseData{
		Date: date,
		Mode: mode,
		List: make([]v1.AttendanceClassItem, 0, len(classes)),
	}
	for _, cls := range classes {
		divisionName := ""
		if cls.Division != nil {
			divisionName = cls.Division.Name
		}
		item := v1.AttendanceClassItem{
			ID:           cls.ID,
			DivisionID:   cls.DivisionID,
			DivisionName: divisionName,
			Name:         cls.Name,
			Code:         cls.Code,
			StudentCount: counts[cls.ID],
		}
		if rec, ok := recordMap[cls.ID]; ok {
			item.Recorded = true
			item.PresentCount = rec.PresentCount
			item.AbsentCount = rec.AbsentCount
			item.Status = rec.Status
			item.Remark = rec.Remark
		}
		data.List = append(data.List, item)
	}
	return data, nil
}

// SubmitAttendance 保存一次晚自习查课结果，同一班级同一天重复录入会覆盖旧记录。
func (s *attendanceService) SubmitAttendance(ctx context.Context, uid uint, req *v1.AttendanceSubmitRequest) (*v1.AttendanceSubmitResponseData, error) {
	scope, err := s.ResolveClassScope(ctx, uid)
	if err != nil {
		return nil, err
	}
	date, err := normalizeAttendanceDate(req.Date)
	if err != nil {
		return nil, err
	}
	mode, modeName, err := normalizeAttendanceMode(req.Mode, req.ModeName)
	if err != nil {
		return nil, err
	}
	if len(req.Items) == 0 {
		return nil, errors.New("请至少录入一个班级")
	}

	classIDs := make([]uint, 0, len(req.Items))
	seen := make(map[uint]struct{}, len(req.Items))
	classes := make(map[uint]model.Class, len(req.Items))
	for _, item := range req.Items {
		if item.ClassID == 0 {
			return nil, errors.New("班级不存在")
		}
		if _, ok := seen[item.ClassID]; ok {
			return nil, errors.New("存在重复录入的班级")
		}
		seen[item.ClassID] = struct{}{}
		cls, err := s.classRepository.GetClass(ctx, item.ClassID)
		if err != nil {
			return nil, errors.New("班级不存在")
		}
		if !InScope(scope, item.ClassID) {
			return nil, errors.New("无权操作该班级")
		}
		classes[item.ClassID] = cls
		classIDs = append(classIDs, item.ClassID)
	}
	counts, _ := s.classRepository.GetClassStudentCounts(ctx, classIDs)
	operator := s.operatorName(ctx, uid)

	records := make([]model.StudyAttendance, 0, len(req.Items))
	for _, item := range req.Items {
		if item.PresentCount < 0 {
			return nil, errors.New("实到人数不能小于 0")
		}
		cls := classes[item.ClassID]
		total := int(counts[item.ClassID])
		absent := total - item.PresentCount
		if absent < 0 {
			absent = 0
		}
		status := strings.TrimSpace(item.Status)
		if len([]rune(status)) > 100 {
			return nil, errors.New("班级状况不能超过 100 个字符")
		}
		records = append(records, model.StudyAttendance{
			ClassID:      cls.ID,
			ClassName:    cls.Name,
			StudyDate:    date,
			Mode:         mode,
			ModeName:     modeName,
			PresentCount: item.PresentCount,
			TotalCount:   total,
			AbsentCount:  absent,
			Status:       status,
			Remark:       strings.TrimSpace(item.Remark),
			Operator:     operator,
			OperatorID:   uid,
		})
	}
	if err := s.attendanceRepository.SaveAttendanceBatch(ctx, records); err != nil {
		return nil, err
	}

	sort.SliceStable(records, func(i, j int) bool {
		if c := natural.Compare(records[i].ClassName, records[j].ClassName); c != 0 {
			return c < 0
		}
		return records[i].ClassID < records[j].ClassID
	})
	data := &v1.AttendanceSubmitResponseData{
		Date:  date,
		Mode:  mode,
		Total: len(records),
		List:  make([]v1.AttendanceRecordItem, 0, len(records)),
	}
	for _, rec := range records {
		data.List = append(data.List, toAttendanceRecordItem(rec))
	}
	data.Report = buildAttendanceReport(date, records)
	return data, nil
}

func (s *attendanceService) GetAttendances(ctx context.Context, uid uint, req *v1.GetAttendancesRequest) (*v1.GetAttendancesResponseData, error) {
	scope, err := s.ResolveClassScope(ctx, uid)
	if err != nil {
		return nil, err
	}
	if req.ClassID > 0 && !InScope(scope, req.ClassID) {
		return nil, errors.New("无权访问该班级")
	}
	req.Mode = strings.TrimSpace(req.Mode)
	if req.Mode != "" && req.Mode != model.AttendanceModeEvening && req.Mode != model.AttendanceModeCustom {
		return nil, errors.New("暂不支持的查课类型")
	}
	if strings.TrimSpace(req.Date) != "" {
		date, err := normalizeAttendanceDate(req.Date)
		if err != nil {
			return nil, err
		}
		req.Date = date
	}
	list, total, err := s.attendanceRepository.GetAttendances(ctx, req, scope)
	if err != nil {
		return nil, err
	}
	data := &v1.GetAttendancesResponseData{
		List:  make([]v1.AttendanceRecordItem, 0, len(list)),
		Total: total,
		Date:  req.Date,
	}
	// 列表按日期倒序，同一天按班级数字顺序排列，方便查看。
	sortedList := make([]model.StudyAttendance, len(list))
	copy(sortedList, list)
	sort.SliceStable(sortedList, func(i, j int) bool {
		if sortedList[i].StudyDate != sortedList[j].StudyDate {
			return sortedList[i].StudyDate > sortedList[j].StudyDate
		}
		if c := natural.Compare(sortedList[i].ClassName, sortedList[j].ClassName); c != 0 {
			return c < 0
		}
		return sortedList[i].ID < sortedList[j].ID
	})
	for _, item := range sortedList {
		data.List = append(data.List, toAttendanceRecordItem(item))
	}
	if req.Date != "" {
		dateRecords, err := s.attendanceRepository.GetAttendancesByDate(ctx, scope, req.Date, req.Mode, "")
		if err == nil {
			data.Report = buildAttendanceReport(req.Date, dateRecords)
		}
	}
	return data, nil
}

// GetAttendanceSummary 汇总当前用户可见范围内的晚自习查课数据（个人主页使用）。
func (s *attendanceService) GetAttendanceSummary(ctx context.Context, uid uint, date string) (*v1.AttendanceSummaryData, error) {
	scope, err := s.ResolveClassScope(ctx, uid)
	if err != nil {
		return nil, err
	}
	date, err = normalizeAttendanceDate(date)
	if err != nil {
		return nil, err
	}
	classes, err := s.classRepository.GetAllClasses(ctx, scope)
	if err != nil {
		return nil, err
	}
	classIDs := make([]uint, 0, len(classes))
	for _, item := range classes {
		classIDs = append(classIDs, item.ID)
	}
	counts, _ := s.classRepository.GetClassStudentCounts(ctx, classIDs)
	var studentCount int64
	for _, count := range counts {
		studentCount += count
	}
	todayRecords, _ := s.attendanceRepository.GetAttendancesByDate(ctx, scope, date, "", "")
	var todayPresent, todayAbsent int64
	for _, item := range todayRecords {
		todayPresent += int64(item.PresentCount)
		todayAbsent += int64(item.AbsentCount)
	}
	totalRecords, totalPresent, _ := s.attendanceRepository.CountAttendances(ctx, scope)
	recent, _, _ := s.attendanceRepository.GetAttendances(ctx, &v1.GetAttendancesRequest{Page: 1, PageSize: 5}, scope)

	data := &v1.AttendanceSummaryData{
		Date:          date,
		Mode:          model.AttendanceModeEvening,
		ClassCount:    int64(len(classes)),
		StudentCount:  studentCount,
		TodayRecorded: int64(len(todayRecords)),
		TodayPresent:  todayPresent,
		TodayAbsent:   todayAbsent,
		TotalRecords:  totalRecords,
		TotalPresent:  totalPresent,
		Recent:        make([]v1.AttendanceRecordItem, 0, len(recent)),
	}
	for _, item := range recent {
		data.Recent = append(data.Recent, toAttendanceRecordItem(item))
	}
	if len(recent) > 0 {
		data.LastRecordedAt = recent[0].CreatedAt.Format("2006-01-02 15:04:05")
	}
	return data, nil
}

// BatchDeleteAttendances 批量删除晚自习查课记录。
func (s *attendanceService) BatchDeleteAttendances(ctx context.Context, uid uint, ids []uint) (*v1.BatchDeleteResult, error) {
	if len(ids) == 0 {
		return nil, errors.New("请选择要删除的查课记录")
	}
	if len(ids) > MaxBatchDeleteSize {
		return nil, fmt.Errorf("一次最多删除 %d 条记录", MaxBatchDeleteSize)
	}
	scope, err := s.ResolveClassScope(ctx, uid)
	if err != nil {
		return nil, err
	}
	result := &v1.BatchDeleteResult{Errors: make([]string, 0)}
	seen := make(map[uint]struct{}, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		if err := s.attendanceRepository.AttendanceDelete(ctx, id, scope); err != nil {
			result.Failed++
			if errors.Is(err, repository.ErrForbidden) {
				result.Errors = append(result.Errors, fmt.Sprintf("记录#%d 无权操作", id))
			} else if errors.Is(err, gorm.ErrRecordNotFound) {
				result.Errors = append(result.Errors, fmt.Sprintf("记录#%d 不存在或已被删除", id))
			} else {
				result.Errors = append(result.Errors, fmt.Sprintf("记录#%d 删除失败", id))
			}
			continue
		}
		result.Deleted++
	}
	return result, nil
}

func (s *attendanceService) operatorName(ctx context.Context, uid uint) string {
	if user, err := s.adminRepository.GetAdminUser(ctx, uid); err == nil {
		if strings.TrimSpace(user.Nickname) != "" {
			return user.Nickname
		}
		if strings.TrimSpace(user.Username) != "" {
			return user.Username
		}
	}
	return fmt.Sprintf("用户#%d", uid)
}

// normalizeAttendanceMode 统一查课类型：晚自习固定名称为「晚自习」，自定义必须填写名称。
func normalizeAttendanceMode(mode, modeName string) (string, string, error) {
	mode = strings.TrimSpace(mode)
	name := strings.TrimSpace(modeName)
	if mode == "" {
		mode = model.AttendanceModeEvening
	}
	if mode != model.AttendanceModeEvening && mode != model.AttendanceModeCustom {
		return "", "", errors.New("暂不支持的查课类型")
	}
	if mode == model.AttendanceModeEvening {
		return mode, model.AttendanceModeEveningName, nil
	}
	if name == "" {
		return "", "", errors.New("请填写自定义查课名称")
	}
	if len([]rune(name)) > 50 {
		return "", "", errors.New("自定义查课名称不能超过 50 个字符")
	}
	return mode, name, nil
}

func attendanceModeName(rec model.StudyAttendance) string {
	name := strings.TrimSpace(rec.ModeName)
	if name != "" {
		return name
	}
	if rec.Mode == model.AttendanceModeCustom {
		return "自定义查课"
	}
	return model.AttendanceModeEveningName
}

func normalizeAttendanceDate(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Now().Format("2006-01-02"), nil
	}
	for _, layout := range []string{"2006-01-02", time.RFC3339} {
		if t, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return t.Format("2006-01-02"), nil
		}
	}
	return "", errors.New("日期格式错误，应为 YYYY-MM-DD")
}

func attendanceDateLabel(date string) string {
	t, err := time.ParseInLocation("2006-01-02", date, time.Local)
	if err != nil {
		return date
	}
	return fmt.Sprintf("%d月%d日", t.Month(), t.Day())
}

// buildAttendanceReport 生成可直接粘贴到群里的报告，例如：
// 12月3日晚自习情况：高一(1)班：38人；高一(2)班：40人；
// 12月3日上午第二节课查课情况：高一(1)班：38人（正常）；
// 同一天存在多种查课类型时，每个类型单独一行。
func buildAttendanceReport(date string, records []model.StudyAttendance) string {
	groups := make(map[string][]model.StudyAttendance)
	for _, rec := range records {
		name := attendanceModeName(rec)
		groups[name] = append(groups[name], rec)
	}
	names := make([]string, 0, len(groups))
	for name := range groups {
		names = append(names, name)
	}
	sort.SliceStable(names, func(i, j int) bool {
		if names[i] == model.AttendanceModeEveningName {
			return names[j] != model.AttendanceModeEveningName
		}
		if names[j] == model.AttendanceModeEveningName {
			return false
		}
		return natural.Compare(names[i], names[j]) < 0
	})
	lines := make([]string, 0, len(names))
	for _, name := range names {
		list := groups[name]
		sort.SliceStable(list, func(i, j int) bool {
			if c := natural.Compare(list[i].ClassName, list[j].ClassName); c != 0 {
				return c < 0
			}
			return list[i].ClassID < list[j].ClassID
		})
		parts := make([]string, 0, len(list))
		for _, rec := range list {
			part := fmt.Sprintf("%s：%d人", rec.ClassName, rec.PresentCount)
			if status := strings.TrimSpace(rec.Status); status != "" {
				part = fmt.Sprintf("%s（%s）", part, status)
			}
			parts = append(parts, part+"；")
		}
		title := fmt.Sprintf("%s%s情况：", attendanceDateLabel(date), name)
		if name != model.AttendanceModeEveningName {
			title = fmt.Sprintf("%s%s查课情况：", attendanceDateLabel(date), name)
		}
		lines = append(lines, title+strings.Join(parts, ""))
	}
	return strings.Join(lines, "\n")
}

func toAttendanceRecordItem(item model.StudyAttendance) v1.AttendanceRecordItem {
	return v1.AttendanceRecordItem{
		ID:           item.ID,
		ClassID:      item.ClassID,
		ClassName:    item.ClassName,
		StudyDate:    item.StudyDate,
		Mode:         item.Mode,
		ModeName:     attendanceModeName(item),
		PresentCount: item.PresentCount,
		TotalCount:   item.TotalCount,
		AbsentCount:  item.AbsentCount,
		Status:       item.Status,
		Remark:       item.Remark,
		Operator:     item.Operator,
		OperatorID:   item.OperatorID,
		CreatedAt:    item.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}

// ExportAttendances 导出查课报表（明细 + 按日期/类型汇总）。
func (s *attendanceService) ExportAttendances(ctx context.Context, uid uint, req *v1.AttendanceExportRequest) ([]byte, error) {
	scope, err := s.ResolveClassScope(ctx, uid)
	if err != nil {
		return nil, err
	}
	if req.ClassID > 0 && !InScope(scope, req.ClassID) {
		return nil, errors.New("无权访问该班级")
	}
	mode := strings.TrimSpace(req.Mode)
	if mode != "" && mode != model.AttendanceModeEvening && mode != model.AttendanceModeCustom {
		return nil, errors.New("暂不支持的查课类型")
	}
	date := strings.TrimSpace(req.Date)
	if date != "" {
		if date, err = normalizeAttendanceDate(date); err != nil {
			return nil, err
		}
	}
	list, err := s.attendanceRepository.GetAttendancesForExport(ctx, &v1.GetAttendancesRequest{
		ClassID:    req.ClassID,
		DivisionID: req.DivisionID,
		Mode:       mode,
		Date:       date,
		StartDate:  req.StartDate,
		EndDate:    req.EndDate,
	}, scope)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].StudyDate != list[j].StudyDate {
			return list[i].StudyDate < list[j].StudyDate
		}
		if c := natural.Compare(attendanceModeName(list[i]), attendanceModeName(list[j])); c != 0 {
			return c < 0
		}
		if c := natural.Compare(list[i].ClassName, list[j].ClassName); c != 0 {
			return c < 0
		}
		return list[i].ClassID < list[j].ClassID
	})

	f := newExcelFile("查课明细")
	headers := []string{"序号", "日期", "查课类型", "班级", "应到", "实到", "缺勤", "班级状况", "备注", "记录人", "录入时间"}
	writeExcelHeader(f, "查课明细", headers)
	for i, rec := range list {
		row := i + 2
		values := []interface{}{
			i + 1,
			rec.StudyDate,
			attendanceModeName(rec),
			rec.ClassName,
			rec.TotalCount,
			rec.PresentCount,
			rec.AbsentCount,
			rec.Status,
			rec.Remark,
			rec.Operator,
			rec.CreatedAt.Format("2006-01-02 15:04:05"),
		}
		for j, value := range values {
			cell, _ := excelize.CoordinatesToCellName(j+1, row)
			_ = f.SetCellValue("查课明细", cell, value)
		}
	}
	setExcelWidths(f, "查课明细", []float64{6, 12, 16, 16, 8, 8, 8, 14, 20, 12, 20})

	_, _ = f.NewSheet("汇总")
	summaryHeaders := []string{"日期", "查课类型", "记录数", "实到合计", "缺勤合计"}
	writeExcelHeader(f, "汇总", summaryHeaders)
	type summaryKey struct {
		date string
		mode string
	}
	summaryMap := make(map[summaryKey][3]int64)
	for _, rec := range list {
		key := summaryKey{date: rec.StudyDate, mode: attendanceModeName(rec)}
		value := summaryMap[key]
		value[0]++
		value[1] += int64(rec.PresentCount)
		value[2] += int64(rec.AbsentCount)
		summaryMap[key] = value
	}
	keys := make([]summaryKey, 0, len(summaryMap))
	for key := range summaryMap {
		keys = append(keys, key)
	}
	sort.SliceStable(keys, func(i, j int) bool {
		if keys[i].date != keys[j].date {
			return keys[i].date < keys[j].date
		}
		return natural.Compare(keys[i].mode, keys[j].mode) < 0
	})
	for i, key := range keys {
		row := i + 2
		value := summaryMap[key]
		values := []interface{}{key.date, key.mode, value[0], value[1], value[2]}
		for j, v := range values {
			cell, _ := excelize.CoordinatesToCellName(j+1, row)
			_ = f.SetCellValue("汇总", cell, v)
		}
	}
	setExcelWidths(f, "汇总", []float64{14, 20, 10, 12, 12})
	return excelToBytes(f)
}
