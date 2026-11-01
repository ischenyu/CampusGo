package repository

import (
	"context"

	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/model"
)

type StudentRepository interface {
	GetStudents(ctx context.Context, req *v1.GetStudentsRequest, scope ClassScope) ([]model.Student, int64, error)
	GetAllStudents(ctx context.Context, scope ClassScope, classID, divisionID uint, keyword string) ([]model.Student, error)
	GetStudent(ctx context.Context, id uint) (model.Student, error)
	GetStudentByNo(ctx context.Context, classID uint, studentNo string) (model.Student, error)
	GetStudentByName(ctx context.Context, classID uint, name string) (model.Student, error)
	StudentCreate(ctx context.Context, m *model.Student) error
	StudentUpdate(ctx context.Context, m *model.Student) error
	StudentDelete(ctx context.Context, id uint) error
	CountStudents(ctx context.Context, scope ClassScope) (int64, error)
}

func NewStudentRepository(repository *Repository) StudentRepository {
	return &studentRepository{Repository: repository}
}

type studentRepository struct {
	*Repository
}

func (r *studentRepository) GetStudents(ctx context.Context, req *v1.GetStudentsRequest, scope ClassScope) ([]model.Student, int64, error) {
	var list []model.Student
	var total int64
	page, pageSize := normalizePage(req.Page, req.PageSize)

	q := scope.Apply(r.DB(ctx).Model(&model.Student{}), "students.class_id")
	if req.ClassID > 0 {
		q = q.Where("students.class_id = ?", req.ClassID)
	}
	if req.DivisionID > 0 {
		q = q.Where("students.class_id IN (SELECT id FROM classes WHERE division_id = ? AND deleted_at IS NULL)", req.DivisionID)
	}
	if req.Keyword != "" {
		kw := "%" + req.Keyword + "%"
		q = q.Where("students.name LIKE ? OR students.student_no LIKE ?", kw, kw)
	}
	if req.Gender != "" {
		q = q.Where("students.gender = ?", req.Gender)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Preload("Class").Order("students.class_id ASC, students.id ASC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *studentRepository) GetAllStudents(ctx context.Context, scope ClassScope, classID, divisionID uint, keyword string) ([]model.Student, error) {
	var list []model.Student
	q := scope.Apply(r.DB(ctx).Model(&model.Student{}), "students.class_id")
	if classID > 0 {
		q = q.Where("students.class_id = ?", classID)
	}
	if divisionID > 0 {
		q = q.Where("students.class_id IN (SELECT id FROM classes WHERE division_id = ? AND deleted_at IS NULL)", divisionID)
	}
	if keyword != "" {
		kw := "%" + keyword + "%"
		q = q.Where("students.name LIKE ? OR students.student_no LIKE ?", kw, kw)
	}
	return list, q.Preload("Class").Order("students.class_id ASC, students.id ASC").Find(&list).Error
}

func (r *studentRepository) GetStudent(ctx context.Context, id uint) (model.Student, error) {
	m := model.Student{}
	return m, r.DB(ctx).Preload("Class").Where("id = ?", id).First(&m).Error
}

func (r *studentRepository) GetStudentByNo(ctx context.Context, classID uint, studentNo string) (model.Student, error) {
	m := model.Student{}
	return m, r.DB(ctx).Where("class_id = ? AND student_no = ?", classID, studentNo).First(&m).Error
}

func (r *studentRepository) GetStudentByName(ctx context.Context, classID uint, name string) (model.Student, error) {
	m := model.Student{}
	return m, r.DB(ctx).Where("class_id = ? AND name = ?", classID, name).First(&m).Error
}

func (r *studentRepository) StudentCreate(ctx context.Context, m *model.Student) error {
	return r.DB(ctx).Create(m).Error
}

func (r *studentRepository) StudentUpdate(ctx context.Context, m *model.Student) error {
	return r.DB(ctx).Model(&model.Student{}).Where("id = ?", m.ID).Updates(map[string]interface{}{
		"class_id":   m.ClassID,
		"name":       m.Name,
		"student_no": m.StudentNo,
		"gender":     m.Gender,
	}).Error
}

func (r *studentRepository) StudentDelete(ctx context.Context, id uint) error {
	return r.DB(ctx).Where("id = ?", id).Delete(&model.Student{}).Error
}

func (r *studentRepository) CountStudents(ctx context.Context, scope ClassScope) (int64, error) {
	var total int64
	q := scope.Apply(r.DB(ctx).Model(&model.Student{}), "students.class_id")
	return total, q.Count(&total).Error
}
