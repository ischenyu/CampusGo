package repository

import (
	"context"
	"errors"
	"sort"

	"gorm.io/gorm"
	"github.com/ischenyu/campus-go/internal/model"
	"github.com/ischenyu/campus-go/pkg/natural"
)

type DivisionRepository interface {
	GetDivisions(ctx context.Context) ([]model.Division, error)
	GetDivision(ctx context.Context, id uint) (model.Division, error)
	GetDivisionByName(ctx context.Context, name string) (model.Division, error)
	DivisionCreate(ctx context.Context, m *model.Division) error
	DivisionUpdate(ctx context.Context, m *model.Division) error
	DivisionDelete(ctx context.Context, id uint) error
	AssignClassesDivision(ctx context.Context, divisionID uint, classIDs []uint) error
	CountClassesByDivision(ctx context.Context, divisionID uint) (int64, error)
}

func NewDivisionRepository(repository *Repository) DivisionRepository {
	return &divisionRepository{Repository: repository}
}

type divisionRepository struct {
	*Repository
}

func (r *divisionRepository) GetDivisions(ctx context.Context) ([]model.Division, error) {
	var list []model.Division
	if err := r.DB(ctx).Find(&list).Error; err != nil {
		return nil, err
	}
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].Sort != list[j].Sort {
			return list[i].Sort < list[j].Sort
		}
		if c := natural.Compare(list[i].Name, list[j].Name); c != 0 {
			return c < 0
		}
		return list[i].ID < list[j].ID
	})
	return list, nil
}

func (r *divisionRepository) GetDivision(ctx context.Context, id uint) (model.Division, error) {
	m := model.Division{}
	return m, r.DB(ctx).Where("id = ?", id).First(&m).Error
}

func (r *divisionRepository) GetDivisionByName(ctx context.Context, name string) (model.Division, error) {
	m := model.Division{}
	return m, r.DB(ctx).Where("name = ?", name).First(&m).Error
}

func (r *divisionRepository) DivisionCreate(ctx context.Context, m *model.Division) error {
	return r.DB(ctx).Create(m).Error
}

func (r *divisionRepository) DivisionUpdate(ctx context.Context, m *model.Division) error {
	return r.DB(ctx).Model(&model.Division{}).Where("id = ?", m.ID).Updates(map[string]interface{}{
		"name":   m.Name,
		"code":   m.Code,
		"remark": m.Remark,
		"sort":   m.Sort,
	}).Error
}

func (r *divisionRepository) DivisionDelete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("division_id = ?", id).Delete(&model.Class{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", id).Delete(&model.Division{}).Error
	})
}

// AssignClassesDivision 批量把班级划入学部，divisionID 为 0 时表示移出学部（未分配）。
func (r *divisionRepository) AssignClassesDivision(ctx context.Context, divisionID uint, classIDs []uint) error {
	if len(classIDs) == 0 {
		return nil
	}
	return r.DB(ctx).Model(&model.Class{}).Where("id IN ?", classIDs).
		UpdateColumn("division_id", divisionID).Error
}

func (r *divisionRepository) CountClassesByDivision(ctx context.Context, divisionID uint) (int64, error) {
	var total int64
	err := r.DB(ctx).Model(&model.Class{}).Where("division_id = ?", divisionID).Count(&total).Error
	return total, err
}

// ErrDivisionHasClasses 学部下仍有班级时的删除错误。
var ErrDivisionHasClasses = errors.New("学部下仍有班级")
