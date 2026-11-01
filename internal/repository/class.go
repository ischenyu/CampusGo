package repository

import (
	"context"
	"errors"
	"sort"

	"gorm.io/gorm"
	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/model"
	"github.com/ischenyu/campus-go/pkg/natural"
)

// ClassScope 描述当前用户可见的班级范围。
// All=true 表示不限制（超级管理员）；否则仅能访问 IDs 中的班级，IDs 为空表示无任何权限。
type ClassScope struct {
	All bool
	IDs []uint
}

func (s ClassScope) Apply(q *gorm.DB, column string) *gorm.DB {
	if s.All {
		return q
	}
	if len(s.IDs) == 0 {
		return q.Where("1 = 0")
	}
	return q.Where(column+" IN ?", s.IDs)
}

type ClassRepository interface {
	GetClasses(ctx context.Context, req *v1.GetClassesRequest, scope ClassScope) ([]model.Class, int64, error)
	GetAllClasses(ctx context.Context, scope ClassScope) ([]model.Class, error)
	GetClass(ctx context.Context, id uint) (model.Class, error)
	GetClassByName(ctx context.Context, name string) (model.Class, error)
	GetClassByNameUnscoped(ctx context.Context, name string) (model.Class, error)
	EnsureClassByName(ctx context.Context, name string) (model.Class, error)
	RestoreClass(ctx context.Context, id uint) error
	ClassCreate(ctx context.Context, m *model.Class) error
	ClassUpdate(ctx context.Context, m *model.Class) error
	ClassDelete(ctx context.Context, id uint) error
	CountStudentsByClass(ctx context.Context, classID uint) (int64, error)
	GetClassStudentCounts(ctx context.Context, classIDs []uint) (map[uint]int64, error)
	GetClassAdminIDs(ctx context.Context, classID uint) ([]uint, error)
	GetClassAdminMap(ctx context.Context, classIDs []uint) (map[uint][]uint, error)
	UpdateClassAdmins(ctx context.Context, classID uint, adminIDs []uint) error
	GetAdminClassIDs(ctx context.Context, uid uint) ([]uint, error)
	GetUserIDsByClassIDs(ctx context.Context, classIDs []uint) (map[uint][]uint, error)
	UpdateAdminClasses(ctx context.Context, uid uint, classIDs []uint) error
}

func NewClassRepository(repository *Repository) ClassRepository {
	return &classRepository{Repository: repository}
}

type classRepository struct {
	*Repository
}

func (r *classRepository) GetClasses(ctx context.Context, req *v1.GetClassesRequest, scope ClassScope) ([]model.Class, int64, error) {
	page, pageSize := normalizePage(req.Page, req.PageSize)
	q := scope.Apply(r.DB(ctx).Model(&model.Class{}), "classes.id")
	if req.DivisionID > 0 {
		q = q.Where("classes.division_id = ?", req.DivisionID)
	}
	if req.Keyword != "" {
		kw := "%" + req.Keyword + "%"
		q = q.Where("classes.name LIKE ? OR classes.code LIKE ? OR classes.remark LIKE ?", kw, kw, kw)
	}
	// 班级数量有限，先按自然顺序排序再分页，保证跨页顺序正确（如 高三(2)班 在 高三(10)班 之前）。
	var list []model.Class
	if err := q.Find(&list).Error; err != nil {
		return nil, 0, err
	}
	r.attachDivisions(ctx, list)
	sortClassesNaturally(list)
	total := int64(len(list))
	start := (page - 1) * pageSize
	if start > len(list) {
		start = len(list)
	}
	end := start + pageSize
	if end > len(list) {
		end = len(list)
	}
	return list[start:end], total, nil
}

func (r *classRepository) GetAllClasses(ctx context.Context, scope ClassScope) ([]model.Class, error) {
	var list []model.Class
	q := scope.Apply(r.DB(ctx).Model(&model.Class{}), "classes.id")
	if err := q.Find(&list).Error; err != nil {
		return nil, err
	}
	r.attachDivisions(ctx, list)
	sortClassesNaturally(list)
	return list, nil
}

// sortClassesNaturally 按班级名称中的数字自然排序（高三(2)班 排在 高三(10)班 之前）。
func sortClassesNaturally(list []model.Class) {
	sort.SliceStable(list, func(i, j int) bool {
		if c := natural.Compare(list[i].Name, list[j].Name); c != 0 {
			return c < 0
		}
		return list[i].ID < list[j].ID
	})
}

func (r *classRepository) GetClass(ctx context.Context, id uint) (model.Class, error) {
	m := model.Class{}
	if err := r.DB(ctx).Where("id = ?", id).First(&m).Error; err != nil {
		return m, err
	}
	list := []model.Class{m}
	r.attachDivisions(ctx, list)
	return list[0], nil
}

// attachDivisions 手动为班级补充学部信息（不使用外键关联，避免 PostgreSQL 旧库迁移受 division_id=0 影响）。
func (r *classRepository) attachDivisions(ctx context.Context, list []model.Class) {
	ids := make([]uint, 0)
	seen := make(map[uint]struct{})
	for _, item := range list {
		if item.DivisionID > 0 {
			if _, ok := seen[item.DivisionID]; !ok {
				seen[item.DivisionID] = struct{}{}
				ids = append(ids, item.DivisionID)
			}
		}
	}
	if len(ids) == 0 {
		return
	}
	var divisions []model.Division
	if err := r.DB(ctx).Where("id IN ?", ids).Find(&divisions).Error; err != nil {
		return
	}
	divisionMap := make(map[uint]*model.Division, len(divisions))
	for i := range divisions {
		divisionMap[divisions[i].ID] = &divisions[i]
	}
	for i := range list {
		if division, ok := divisionMap[list[i].DivisionID]; ok {
			list[i].Division = division
		}
	}
}

func (r *classRepository) GetClassByName(ctx context.Context, name string) (model.Class, error) {
	m := model.Class{}
	return m, r.DB(ctx).Where("name = ?", name).First(&m).Error
}

// GetClassByNameUnscoped 会包含已软删除的班级，用于处理「删除班级后同名班级无法再次创建」的问题。
func (r *classRepository) GetClassByNameUnscoped(ctx context.Context, name string) (model.Class, error) {
	m := model.Class{}
	return m, r.DB(ctx).Unscoped().Where("name = ?", name).First(&m).Error
}

// EnsureClassByName 获取班级，不存在则创建；若同名班级此前被软删除，则直接恢复该班级。
func (r *classRepository) EnsureClassByName(ctx context.Context, name string) (model.Class, error) {
	if m, err := r.GetClassByName(ctx, name); err == nil {
		return m, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Class{}, err
	}
	if m, err := r.GetClassByNameUnscoped(ctx, name); err == nil {
		if err := r.RestoreClass(ctx, m.ID); err != nil {
			return model.Class{}, err
		}
		m.DeletedAt = gorm.DeletedAt{}
		return m, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Class{}, err
	}
	m := model.Class{Name: name}
	if err := r.ClassCreate(ctx, &m); err != nil {
		return model.Class{}, err
	}
	return m, nil
}

// RestoreClass 恢复被软删除的班级。
func (r *classRepository) RestoreClass(ctx context.Context, id uint) error {
	return r.DB(ctx).Unscoped().Model(&model.Class{}).Where("id = ?", id).Update("deleted_at", nil).Error
}

func (r *classRepository) ClassCreate(ctx context.Context, m *model.Class) error {
	return r.DB(ctx).Create(m).Error
}

func (r *classRepository) ClassUpdate(ctx context.Context, m *model.Class) error {
	return r.DB(ctx).Model(&model.Class{}).Where("id = ?", m.ID).Updates(map[string]interface{}{
		"name":        m.Name,
		"code":        m.Code,
		"remark":      m.Remark,
		"division_id": m.DivisionID,
	}).Error
}

func (r *classRepository) ClassDelete(ctx context.Context, id uint) error {
	return r.DB(ctx).Where("id = ?", id).Delete(&model.Class{}).Error
}

func (r *classRepository) CountStudentsByClass(ctx context.Context, classID uint) (int64, error) {
	var total int64
	err := r.DB(ctx).Model(&model.Student{}).Where("class_id = ?", classID).Count(&total).Error
	return total, err
}

func (r *classRepository) GetClassStudentCounts(ctx context.Context, classIDs []uint) (map[uint]int64, error) {
	result := make(map[uint]int64)
	if len(classIDs) == 0 {
		return result, nil
	}
	type row struct {
		ClassID uint
		Count   int64
	}
	var rows []row
	err := r.DB(ctx).Model(&model.Student{}).
		Select("class_id, COUNT(*) AS count").
		Where("class_id IN ?", classIDs).
		Group("class_id").
		Scan(&rows).Error
	for _, item := range rows {
		result[item.ClassID] = item.Count
	}
	return result, err
}

func (r *classRepository) GetClassAdminIDs(ctx context.Context, classID uint) ([]uint, error) {
	ids := make([]uint, 0)
	err := r.DB(ctx).Model(&model.AdminUserClass{}).Where("class_id = ?", classID).Pluck("admin_user_id", &ids).Error
	return ids, err
}

func (r *classRepository) GetClassAdminMap(ctx context.Context, classIDs []uint) (map[uint][]uint, error) {
	result := make(map[uint][]uint)
	if len(classIDs) == 0 {
		return result, nil
	}
	var rows []model.AdminUserClass
	if err := r.DB(ctx).Where("class_id IN ?", classIDs).Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, item := range rows {
		result[item.ClassID] = append(result[item.ClassID], item.AdminUserID)
	}
	return result, nil
}

func (r *classRepository) UpdateClassAdmins(ctx context.Context, classID uint, adminIDs []uint) error {
	return r.DB(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("class_id = ?", classID).Delete(&model.AdminUserClass{}).Error; err != nil {
			return err
		}
		if len(adminIDs) == 0 {
			return nil
		}
		rows := make([]model.AdminUserClass, 0, len(adminIDs))
		for _, uid := range adminIDs {
			rows = append(rows, model.AdminUserClass{AdminUserID: uid, ClassID: classID})
		}
		return tx.Create(&rows).Error
	})
}

func (r *classRepository) GetAdminClassIDs(ctx context.Context, uid uint) ([]uint, error) {
	ids := make([]uint, 0)
	err := r.DB(ctx).Model(&model.AdminUserClass{}).Where("admin_user_id = ?", uid).Pluck("class_id", &ids).Error
	return ids, err
}

func (r *classRepository) GetUserIDsByClassIDs(ctx context.Context, classIDs []uint) (map[uint][]uint, error) {
	result := make(map[uint][]uint)
	if len(classIDs) == 0 {
		return result, nil
	}
	var rows []model.AdminUserClass
	if err := r.DB(ctx).Where("class_id IN ?", classIDs).Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, item := range rows {
		result[item.AdminUserID] = append(result[item.AdminUserID], item.ClassID)
	}
	return result, nil
}

func (r *classRepository) UpdateAdminClasses(ctx context.Context, uid uint, classIDs []uint) error {
	return r.DB(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("admin_user_id = ?", uid).Delete(&model.AdminUserClass{}).Error; err != nil {
			return err
		}
		if len(classIDs) == 0 {
			return nil
		}
		rows := make([]model.AdminUserClass, 0, len(classIDs))
		for _, classID := range classIDs {
			rows = append(rows, model.AdminUserClass{AdminUserID: uid, ClassID: classID})
		}
		return tx.Create(&rows).Error
	})
}

func normalizePage(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 200 {
		pageSize = 200
	}
	return page, pageSize
}
