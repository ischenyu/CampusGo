package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/model"
	"github.com/ischenyu/campus-go/internal/repository"
)

type DeductionService interface {
	GetDeductions(ctx context.Context, uid uint, req *v1.GetDeductionsRequest) (*v1.GetDeductionsResponseData, error)
	DeductionCreate(ctx context.Context, uid uint, req *v1.DeductionCreateRequest) (*v1.DeductionDataItem, error)
	DeductionBatchCreate(ctx context.Context, uid uint, req *v1.DeductionBatchRequest) ([]v1.DeductionDataItem, error)
	DeductionDelete(ctx context.Context, uid uint, id uint) error
	BatchDeleteDeductions(ctx context.Context, uid uint, ids []uint) (*v1.BatchDeleteResult, error)
	ExportDeductions(ctx context.Context, uid uint, req *v1.DeductionExportRequest) ([]byte, error)
	GetStatistics(ctx context.Context, uid uint, startDate, endDate string) (*v1.StatisticsData, error)
	GetPublicRecentDeductions(ctx context.Context, days int) (*v1.PublicDeductionData, error)
}

func NewDeductionService(
	service *Service,
	deductionRepository repository.DeductionRepository,
	studentRepository repository.StudentRepository,
	adminRepository repository.AdminRepository,
) DeductionService {
	return &deductionService{
		Service:             service,
		deductionRepository: deductionRepository,
		studentRepository:   studentRepository,
		adminRepository:     adminRepository,
	}
}

type deductionService struct {
	*Service
	deductionRepository repository.DeductionRepository
	studentRepository   repository.StudentRepository
	adminRepository     repository.AdminRepository
}

func (s *deductionService) GetDeductions(ctx context.Context, uid uint, req *v1.GetDeductionsRequest) (*v1.GetDeductionsResponseData, error) {
	scope, err := s.ResolveClassScope(ctx, uid)
	if err != nil {
		return nil, err
	}
	if req.ClassID > 0 && !InScope(scope, req.ClassID) {
		return nil, errors.New("无权访问该班级")
	}
	list, total, err := s.deductionRepository.GetDeductions(ctx, req, scope)
	if err != nil {
		return nil, err
	}
	data := &v1.GetDeductionsResponseData{
		List:  make([]v1.DeductionDataItem, 0, len(list)),
		Total: total,
	}
	for _, item := range list {
		data.List = append(data.List, toDeductionDataItem(item))
	}
	return data, nil
}

func (s *deductionService) DeductionCreate(ctx context.Context, uid uint, req *v1.DeductionCreateRequest) (*v1.DeductionDataItem, error) {
	scope, err := s.ResolveClassScope(ctx, uid)
	if err != nil {
		return nil, err
	}
	student, err := s.studentRepository.GetStudent(ctx, req.StudentID)
	if err != nil {
		return nil, errors.New("学生不存在")
	}
	if !InScope(scope, student.ClassID) {
		return nil, errors.New("无权操作该学生")
	}
	if req.Points <= 0 {
		return nil, errors.New("扣分数值必须大于 0")
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		return nil, errors.New("扣分原因不能为空")
	}
	rec := &model.DeductionRecord{
		StudentID:  student.ID,
		ClassID:    student.ClassID,
		Points:     req.Points,
		Reason:     reason,
		Operator:   s.operatorName(ctx, uid),
		OperatorID: uid,
	}
	if err := s.deductionRepository.DeductionCreate(ctx, rec); err != nil {
		return nil, err
	}
	item := toDeductionDataItemFromRecord(*rec, &student)
	return &item, nil
}

func (s *deductionService) DeductionBatchCreate(ctx context.Context, uid uint, req *v1.DeductionBatchRequest) ([]v1.DeductionDataItem, error) {
	scope, err := s.ResolveClassScope(ctx, uid)
	if err != nil {
		return nil, err
	}

	type batchItem struct {
		studentID uint
		points    int
		reason    string
	}
	items := make([]batchItem, 0)
	if len(req.Items) > 0 {
		for _, item := range req.Items {
			reason := strings.TrimSpace(item.Reason)
			if item.Points <= 0 || reason == "" {
				return nil, errors.New("批量扣分的扣分数值和原因不能为空")
			}
			items = append(items, batchItem{studentID: item.StudentID, points: item.Points, reason: reason})
		}
	} else {
		reason := strings.TrimSpace(req.Reason)
		if len(req.StudentIDs) == 0 {
			return nil, errors.New("请选择需要扣分的学生")
		}
		if req.Points <= 0 || reason == "" {
			return nil, errors.New("扣分数值和原因不能为空")
		}
		seen := make(map[uint]struct{})
		for _, studentID := range req.StudentIDs {
			if _, ok := seen[studentID]; ok {
				continue
			}
			seen[studentID] = struct{}{}
			items = append(items, batchItem{studentID: studentID, points: req.Points, reason: reason})
		}
	}
	if len(items) == 0 {
		return nil, errors.New("请选择需要扣分的学生")
	}
	if len(items) > 500 {
		return nil, errors.New("单次批量扣分最多支持 500 名学生")
	}

	operator := s.operatorName(ctx, uid)
	records := make([]model.DeductionRecord, 0, len(items))
	studentMap := make(map[uint]*model.Student)
	for _, item := range items {
		student, err := s.studentRepository.GetStudent(ctx, item.studentID)
		if err != nil {
			return nil, fmt.Errorf("学生 %d 不存在", item.studentID)
		}
		if !InScope(scope, student.ClassID) {
			return nil, fmt.Errorf("无权操作学生“%s”", student.Name)
		}
		studentMap[student.ID] = &student
		records = append(records, model.DeductionRecord{
			StudentID:  student.ID,
			ClassID:    student.ClassID,
			Points:     item.points,
			Reason:     item.reason,
			Operator:   operator,
			OperatorID: uid,
		})
	}
	if err := s.deductionRepository.DeductionBatchCreate(ctx, records); err != nil {
		return nil, err
	}
	result := make([]v1.DeductionDataItem, 0, len(records))
	for i := range records {
		result = append(result, toDeductionDataItemFromRecord(records[i], studentMap[records[i].StudentID]))
	}
	return result, nil
}

func (s *deductionService) DeductionDelete(ctx context.Context, uid uint, id uint) error {
	scope, err := s.ResolveClassScope(ctx, uid)
	if err != nil {
		return err
	}
	err = s.deductionRepository.DeductionDelete(ctx, id, scope)
	if errors.Is(err, repository.ErrForbidden) {
		return errors.New("无权删除该扣分记录")
	}
	return err
}

// BatchDeleteDeductions 批量删除扣分记录，并同步减少学生累计扣分。
func (s *deductionService) BatchDeleteDeductions(ctx context.Context, uid uint, ids []uint) (*v1.BatchDeleteResult, error) {
	if len(ids) == 0 {
		return nil, errors.New("请选择要删除的扣分记录")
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
		if err := s.deductionRepository.DeductionDelete(ctx, id, scope); err != nil {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("记录#%d 删除失败", id))
			continue
		}
		result.Deleted++
	}
	return result, nil
}

func (s *deductionService) ExportDeductions(ctx context.Context, uid uint, req *v1.DeductionExportRequest) ([]byte, error) {
	scope, err := s.ResolveClassScope(ctx, uid)
	if err != nil {
		return nil, err
	}
	if req.ClassID > 0 && !InScope(scope, req.ClassID) {
		return nil, errors.New("无权访问该班级")
	}
	list, err := s.deductionRepository.GetDeductionsForExport(ctx, req, scope)
	if err != nil {
		return nil, err
	}
	f := newExcelFile("扣分记录")
	headers := []string{"序号", "班级", "学号", "学生姓名", "扣分数值", "扣分原因", "操作人员", "扣分时间"}
	writeExcelHeader(f, "扣分记录", headers)
	for i, item := range list {
		className, studentName, studentNo := "", "", ""
		if item.Student != nil {
			studentName = item.Student.Name
			studentNo = item.Student.StudentNo
			if item.Student.Class != nil {
				className = item.Student.Class.Name
			}
		}
		values := []interface{}{
			i + 1, className, studentNo, studentName, item.Points, item.Reason,
			item.Operator, item.CreatedAt.Format("2006-01-02 15:04:05"),
		}
		for j, value := range values {
			cell, _ := excelize.CoordinatesToCellName(j+1, i+2)
			_ = f.SetCellValue("扣分记录", cell, value)
		}
	}
	setExcelWidths(f, "扣分记录", []float64{8, 20, 18, 16, 10, 36, 14, 22})
	return excelToBytes(f)
}

func (s *deductionService) GetStatistics(ctx context.Context, uid uint, startDate, endDate string) (*v1.StatisticsData, error) {
	scope, err := s.ResolveClassScope(ctx, uid)
	if err != nil {
		return nil, err
	}
	return s.deductionRepository.GetStatistics(ctx, scope, startDate, endDate)
}

// GetPublicRecentDeductions 公开查询最近 N 天的扣分记录（无需登录，最多 30 天）。
func (s *deductionService) GetPublicRecentDeductions(ctx context.Context, days int) (*v1.PublicDeductionData, error) {
	if days <= 0 {
		days = 7
	}
	if days > 30 {
		days = 30
	}
	now := time.Now()
	start := now.AddDate(0, 0, -(days - 1))
	start = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, time.Local)
	list, totalRecords, totalPoints, err := s.deductionRepository.GetPublicRecentDeductions(ctx, start, 500)
	if err != nil {
		return nil, err
	}
	data := &v1.PublicDeductionData{
		Days:         days,
		StartDate:    start.Format("2006-01-02"),
		EndDate:      now.Format("2006-01-02"),
		TotalRecords: totalRecords,
		TotalPoints:  totalPoints,
		List:         make([]v1.PublicDeductionItem, 0, len(list)),
	}
	for _, item := range list {
		className, studentName := "", ""
		if item.Student != nil {
			studentName = item.Student.Name
			if item.Student.Class != nil {
				className = item.Student.Class.Name
			}
		}
		data.List = append(data.List, v1.PublicDeductionItem{
			ID:          item.ID,
			ClassName:   className,
			StudentName: studentName,
			Points:      item.Points,
			Reason:      item.Reason,
			CreatedAt:   item.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return data, nil
}

func (s *deductionService) operatorName(ctx context.Context, uid uint) string {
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

func toDeductionDataItem(item model.DeductionRecord) v1.DeductionDataItem {
	return toDeductionDataItemFromRecord(item, item.Student)
}

func toDeductionDataItemFromRecord(item model.DeductionRecord, student *model.Student) v1.DeductionDataItem {
	studentName, studentNo, className := "", "", ""
	if student != nil {
		studentName = student.Name
		studentNo = student.StudentNo
		if student.Class != nil {
			className = student.Class.Name
		}
	}
	return v1.DeductionDataItem{
		ID:          item.ID,
		StudentID:   item.StudentID,
		StudentName: studentName,
		StudentNo:   studentNo,
		ClassID:     item.ClassID,
		ClassName:   className,
		Points:      item.Points,
		Reason:      item.Reason,
		Operator:    item.Operator,
		OperatorID:  item.OperatorID,
		CreatedAt:   item.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}
