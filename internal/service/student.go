package service

import (
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"strings"

	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/model"
	"github.com/ischenyu/campus-go/internal/repository"
)

const (
	ImportModeUpsert = "upsert"
	ImportModeAppend = "append"
)

type StudentService interface {
	GetStudents(ctx context.Context, uid uint, req *v1.GetStudentsRequest) (*v1.GetStudentsResponseData, error)
	StudentCreate(ctx context.Context, uid uint, req *v1.StudentCreateRequest) error
	StudentUpdate(ctx context.Context, uid uint, req *v1.StudentUpdateRequest) error
	StudentDelete(ctx context.Context, uid uint, id uint) error
	BatchDeleteStudents(ctx context.Context, uid uint, ids []uint) (*v1.BatchDeleteResult, error)
	ImportStudents(ctx context.Context, uid uint, classID uint, mode string, file *multipart.FileHeader) (*v1.StudentImportResult, error)
	ImportTemplate(ctx context.Context) ([]byte, error)
	ExportStudents(ctx context.Context, uid uint, classID, divisionID uint, keyword string) ([]byte, error)
}

func NewStudentService(
	service *Service,
	studentRepository repository.StudentRepository,
	classRepository repository.ClassRepository,
	deductionRepository repository.DeductionRepository,
) StudentService {
	return &studentService{
		Service:             service,
		studentRepository:   studentRepository,
		classRepository:     classRepository,
		deductionRepository: deductionRepository,
	}
}

type studentService struct {
	*Service
	studentRepository   repository.StudentRepository
	classRepository     repository.ClassRepository
	deductionRepository repository.DeductionRepository
}

func (s *studentService) GetStudents(ctx context.Context, uid uint, req *v1.GetStudentsRequest) (*v1.GetStudentsResponseData, error) {
	scope, err := s.ResolveClassScope(ctx, uid)
	if err != nil {
		return nil, err
	}
	if req.ClassID > 0 && !InScope(scope, req.ClassID) {
		return nil, errors.New("无权访问该班级")
	}
	list, total, err := s.studentRepository.GetStudents(ctx, req, scope)
	if err != nil {
		return nil, err
	}
	data := &v1.GetStudentsResponseData{
		List:  make([]v1.StudentDataItem, 0, len(list)),
		Total: total,
	}
	for _, item := range list {
		data.List = append(data.List, toStudentDataItem(item))
	}
	return data, nil
}

func (s *studentService) StudentCreate(ctx context.Context, uid uint, req *v1.StudentCreateRequest) error {
	scope, err := s.ResolveClassScope(ctx, uid)
	if err != nil {
		return err
	}
	if !InScope(scope, req.ClassID) {
		return errors.New("无权操作该班级")
	}
	if _, err := s.classRepository.GetClass(ctx, req.ClassID); err != nil {
		return errors.New("班级不存在")
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return errors.New("学生姓名不能为空")
	}
	studentNo := strings.TrimSpace(req.StudentNo)
	if studentNo != "" {
		if _, err := s.studentRepository.GetStudentByNo(ctx, req.ClassID, studentNo); err == nil {
			return errors.New("该班级下学号已存在")
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
	}
	return s.studentRepository.StudentCreate(ctx, &model.Student{
		ClassID:   req.ClassID,
		Name:      name,
		StudentNo: studentNo,
		Gender:    normalizeGender(req.Gender),
	})
}

func (s *studentService) StudentUpdate(ctx context.Context, uid uint, req *v1.StudentUpdateRequest) error {
	scope, err := s.ResolveClassScope(ctx, uid)
	if err != nil {
		return err
	}
	old, err := s.studentRepository.GetStudent(ctx, req.ID)
	if err != nil {
		return err
	}
	if !InScope(scope, old.ClassID) {
		return errors.New("无权操作该学生")
	}
	classID := req.ClassID
	if classID == 0 {
		classID = old.ClassID
	}
	if !InScope(scope, classID) {
		return errors.New("无权操作目标班级")
	}
	if _, err := s.classRepository.GetClass(ctx, classID); err != nil {
		return errors.New("班级不存在")
	}
	if classID != old.ClassID {
		count, err := s.deductionRepository.CountByStudent(ctx, req.ID)
		if err != nil {
			return err
		}
		if count > 0 {
			return errors.New("该学生存在扣分记录，无法调整班级，请先处理相关记录")
		}
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return errors.New("学生姓名不能为空")
	}
	studentNo := strings.TrimSpace(req.StudentNo)
	if studentNo != "" {
		if existing, err := s.studentRepository.GetStudentByNo(ctx, classID, studentNo); err == nil && existing.ID != req.ID {
			return errors.New("该班级下学号已存在")
		} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
	}
	return s.studentRepository.StudentUpdate(ctx, &model.Student{
		Model:     gorm.Model{ID: req.ID},
		ClassID:   classID,
		Name:      name,
		StudentNo: studentNo,
		Gender:    normalizeGender(req.Gender),
	})
}

func (s *studentService) StudentDelete(ctx context.Context, uid uint, id uint) error {
	scope, err := s.ResolveClassScope(ctx, uid)
	if err != nil {
		return err
	}
	student, err := s.studentRepository.GetStudent(ctx, id)
	if err != nil {
		return err
	}
	if !InScope(scope, student.ClassID) {
		return errors.New("无权操作该学生")
	}
	count, err := s.deductionRepository.CountByStudent(ctx, id)
	if err != nil {
		return err
	}
	if count > 0 {
		return errors.New("该学生存在扣分记录，请先删除相关记录")
	}
	return s.studentRepository.StudentDelete(ctx, id)
}

// BatchDeleteStudents 批量删除学生：逐条校验数据范围与扣分记录，删除成功的计入 deleted，失败原因写入 errors。
func (s *studentService) BatchDeleteStudents(ctx context.Context, uid uint, ids []uint) (*v1.BatchDeleteResult, error) {
	if len(ids) == 0 {
		return nil, errors.New("请选择要删除的学生")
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
		student, err := s.studentRepository.GetStudent(ctx, id)
		if err != nil {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("学生#%d 不存在或已被删除", id))
			continue
		}
		if !InScope(scope, student.ClassID) {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("学生“%s”无权操作", student.Name))
			continue
		}
		count, err := s.deductionRepository.CountByStudent(ctx, id)
		if err != nil {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("学生“%s”删除失败", student.Name))
			continue
		}
		if count > 0 {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("学生“%s”存在扣分记录，请先删除扣分记录", student.Name))
			continue
		}
		if err := s.studentRepository.StudentDelete(ctx, id); err != nil {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("学生“%s”删除失败", student.Name))
			continue
		}
		result.Deleted++
	}
	return result, nil
}

func (s *studentService) ImportStudents(ctx context.Context, uid uint, classID uint, mode string, file *multipart.FileHeader) (*v1.StudentImportResult, error) {
	if file == nil {
		return nil, errors.New("请上传 Excel 文件")
	}
	if mode == "" {
		mode = ImportModeUpsert
	}
	if mode != ImportModeUpsert && mode != ImportModeAppend {
		return nil, errors.New("导入模式仅支持 upsert 或 append")
	}
	scope, err := s.ResolveClassScope(ctx, uid)
	if err != nil {
		return nil, err
	}
	if classID > 0 {
		if !InScope(scope, classID) {
			return nil, errors.New("无权操作该班级")
		}
		if _, err := s.classRepository.GetClass(ctx, classID); err != nil {
			return nil, errors.New("班级不存在")
		}
	}

	src, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()
	f, err := excelize.OpenReader(src)
	if err != nil {
		return nil, errors.New("无法解析 Excel 文件，请上传 .xlsx 文件")
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, errors.New("Excel 文件为空")
	}
	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, err
	}
	if len(rows) < 2 {
		return nil, errors.New("Excel 文件没有可导入的数据行")
	}

	colIndex := parseImportHeaders(rows[0])
	if nameIdx, ok := colIndex["name"]; !ok || nameIdx < 0 {
		return nil, errors.New("Excel 缺少“姓名”列")
	}
	if classID == 0 {
		if _, ok := colIndex["class"]; !ok {
			return nil, errors.New("Excel 缺少“班级”列，或在请求中指定 classId")
		}
	}

	result := &v1.StudentImportResult{Errors: make([]string, 0)}
	classCache := make(map[string]model.Class)
	for rowIdx, row := range rows[1:] {
		lineNo := rowIdx + 2
		name := strings.TrimSpace(cellValue(row, colIndex["name"]))
		if name == "" {
			result.Skipped++
			continue
		}

		targetClassID := classID
		if targetClassID == 0 {
			className := strings.TrimSpace(cellValue(row, colIndex["class"]))
			if className == "" {
				addImportError(result, fmt.Sprintf("第 %d 行：缺少班级", lineNo))
				continue
			}
			cls, ok := classCache[className]
			if !ok {
				if len([]rune(className)) > ClassNameMaxLen {
					addImportError(result, fmt.Sprintf("第 %d 行：班级名称“%s”超过 100 个字符", lineNo, className))
					continue
				}
				cls, err = s.classRepository.GetClassByName(ctx, className)
				if err != nil {
					if !errors.Is(err, gorm.ErrRecordNotFound) {
						addImportError(result, fmt.Sprintf("第 %d 行：查询班级失败：%v", lineNo, err))
						continue
					}
					if uid != SuperAdminID {
						addImportError(result, fmt.Sprintf("第 %d 行：班级“%s”不存在或无权访问", lineNo, className))
						continue
					}
					// EnsureClassByName 会自动创建班级；若同名班级曾被删除，则会恢复它，避免唯一索引冲突。
					cls, err = s.classRepository.EnsureClassByName(ctx, className)
					if err != nil {
						addImportError(result, fmt.Sprintf("第 %d 行：创建班级失败：%v", lineNo, err))
						continue
					}
				}
				classCache[className] = cls
			}
			targetClassID = cls.ID
		}
		if !InScope(scope, targetClassID) {
			addImportError(result, fmt.Sprintf("第 %d 行：无权操作班级“%s”", lineNo, classNameOf(classCache, targetClassID)))
			continue
		}

		studentNo := strings.TrimSpace(cellValue(row, colIndex["studentNo"]))
		gender := normalizeGender(strings.TrimSpace(cellValue(row, colIndex["gender"])))

		var existing model.Student
		found := false
		if studentNo != "" {
			if m, err := s.studentRepository.GetStudentByNo(ctx, targetClassID, studentNo); err == nil {
				existing = m
				found = true
			}
		}
		if !found {
			if m, err := s.studentRepository.GetStudentByName(ctx, targetClassID, name); err == nil {
				existing = m
				found = true
			}
		}

		if found {
			if mode == ImportModeAppend {
				result.Skipped++
				continue
			}
			if studentNo == "" {
				studentNo = existing.StudentNo
			}
			if gender == "" {
				gender = existing.Gender
			}
			if err := s.studentRepository.StudentUpdate(ctx, &model.Student{
				Model:     gorm.Model{ID: existing.ID},
				ClassID:   targetClassID,
				Name:      name,
				StudentNo: studentNo,
				Gender:    gender,
			}); err != nil {
				addImportError(result, fmt.Sprintf("第 %d 行：更新失败", lineNo))
				continue
			}
			result.Updated++
			continue
		}

		if err := s.studentRepository.StudentCreate(ctx, &model.Student{
			ClassID:   targetClassID,
			Name:      name,
			StudentNo: studentNo,
			Gender:    gender,
		}); err != nil {
			addImportError(result, fmt.Sprintf("第 %d 行：新增失败", lineNo))
			continue
		}
		result.Inserted++
	}
	return result, nil
}

func (s *studentService) ImportTemplate(ctx context.Context) ([]byte, error) {
	f := newExcelFile("学生导入")
	headers := []string{"班级", "姓名", "学号", "性别"}
	writeExcelHeader(f, "学生导入", headers)
	example := []string{"高一(1)班", "示例学生", "20250099", "男"}
	for i, value := range example {
		cell, _ := excelize.CoordinatesToCellName(i+1, 2)
		_ = f.SetCellValue("学生导入", cell, value)
	}
	setExcelWidths(f, "学生导入", []float64{20, 16, 20, 10})

	_, _ = f.NewSheet("填写说明")
	noteRows := [][]string{
		{"字段", "说明"},
		{"班级", "必填（除非请求指定 classId）。班级不存在时，超级管理员导入会自动创建班级。"},
		{"姓名", "必填。"},
		{"学号", "选填，同一班级内建议唯一。"},
		{"性别", "选填，男/女/其他。"},
		{"导入模式", "upsert：按学号（或姓名）匹配并更新；append：已存在的学生跳过。"},
	}
	for i, row := range noteRows {
		for j, value := range row {
			cell, _ := excelize.CoordinatesToCellName(j+1, i+1)
			_ = f.SetCellValue("填写说明", cell, value)
		}
	}
	setExcelWidths(f, "填写说明", []float64{16, 70})
	return excelToBytes(f)
}

func (s *studentService) ExportStudents(ctx context.Context, uid uint, classID, divisionID uint, keyword string) ([]byte, error) {
	scope, err := s.ResolveClassScope(ctx, uid)
	if err != nil {
		return nil, err
	}
	if classID > 0 && !InScope(scope, classID) {
		return nil, errors.New("无权访问该班级")
	}
	list, err := s.studentRepository.GetAllStudents(ctx, scope, classID, divisionID, keyword)
	if err != nil {
		return nil, err
	}
	f := newExcelFile("学生列表")
	headers := []string{"序号", "班级", "学号", "姓名", "性别", "累计扣分"}
	writeExcelHeader(f, "学生列表", headers)
	for i, item := range list {
		row := i + 2
		className := ""
		if item.Class != nil {
			className = item.Class.Name
		}
		values := []interface{}{i + 1, className, item.StudentNo, item.Name, item.Gender, item.TotalDeduction}
		for j, value := range values {
			cell, _ := excelize.CoordinatesToCellName(j+1, row)
			_ = f.SetCellValue("学生列表", cell, value)
		}
	}
	setExcelWidths(f, "学生列表", []float64{8, 20, 18, 16, 10, 12})
	return excelToBytes(f)
}

func toStudentDataItem(item model.Student) v1.StudentDataItem {
	className := ""
	if item.Class != nil {
		className = item.Class.Name
	}
	return v1.StudentDataItem{
		ID:             item.ID,
		ClassID:        item.ClassID,
		ClassName:      className,
		Name:           item.Name,
		StudentNo:      item.StudentNo,
		Gender:         item.Gender,
		TotalDeduction: item.TotalDeduction,
		CreatedAt:      item.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:      item.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

func normalizeGender(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "男", "male", "m":
		return "男"
	case "女", "female", "f":
		return "女"
	case "其他", "other":
		return "其他"
	default:
		return strings.TrimSpace(value)
	}
}

func parseImportHeaders(headers []string) map[string]int {
	result := map[string]int{"name": -1, "studentNo": -1, "gender": -1, "class": -1}
	for i, header := range headers {
		key := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(header, " ", "")))
		key = strings.TrimPrefix(key, "\ufeff")
		key = strings.TrimSuffix(key, "*")
		switch key {
		case "姓名", "name", "学生姓名":
			result["name"] = i
		case "学号", "studentno", "student_no", "编号", "考号":
			result["studentNo"] = i
		case "性别", "gender", "sex":
			result["gender"] = i
		case "班级", "class", "classname", "班级名称":
			result["class"] = i
		}
	}
	return result
}

func cellValue(row []string, index int) string {
	if index < 0 || index >= len(row) {
		return ""
	}
	return row[index]
}

func addImportError(result *v1.StudentImportResult, message string) {
	if len(result.Errors) < 100 {
		result.Errors = append(result.Errors, message)
	}
}

func classNameOf(cache map[string]model.Class, classID uint) string {
	for name, cls := range cache {
		if cls.ID == classID {
			return name
		}
	}
	return fmt.Sprintf("%d", classID)
}
