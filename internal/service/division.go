package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"
	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/model"
	"github.com/ischenyu/campus-go/internal/repository"
)

type DivisionService interface {
	GetDivisions(ctx context.Context, uid uint) (*v1.GetDivisionsResponseData, error)
	DivisionCreate(ctx context.Context, uid uint, req *v1.DivisionCreateRequest) error
	DivisionUpdate(ctx context.Context, uid uint, req *v1.DivisionUpdateRequest) error
	DivisionDelete(ctx context.Context, uid uint, id uint) error
	AssignClasses(ctx context.Context, uid uint, req *v1.DivisionAssignClassesRequest) error
}

func NewDivisionService(
	service *Service,
	divisionRepository repository.DivisionRepository,
	classRepository repository.ClassRepository,
) DivisionService {
	return &divisionService{
		Service:            service,
		divisionRepository: divisionRepository,
		classRepository:    classRepository,
	}
}

type divisionService struct {
	*Service
	divisionRepository repository.DivisionRepository
	classRepository    repository.ClassRepository
}

func (s *divisionService) GetDivisions(ctx context.Context, uid uint) (*v1.GetDivisionsResponseData, error) {
	scope, err := s.ResolveClassScope(ctx, uid)
	if err != nil {
		return nil, err
	}
	divisions, err := s.divisionRepository.GetDivisions(ctx)
	if err != nil {
		return nil, err
	}
	classes, err := s.classRepository.GetAllClasses(ctx, scope)
	if err != nil {
		return nil, err
	}
	classIDs := make([]uint, 0, len(classes))
	divisionClassIDs := make(map[uint][]uint)
	divisionClassNames := make(map[uint][]string)
	for _, cls := range classes {
		classIDs = append(classIDs, cls.ID)
		if cls.DivisionID > 0 {
			divisionClassIDs[cls.DivisionID] = append(divisionClassIDs[cls.DivisionID], cls.ID)
			divisionClassNames[cls.DivisionID] = append(divisionClassNames[cls.DivisionID], cls.Name)
		}
	}
	studentCounts, _ := s.classRepository.GetClassStudentCounts(ctx, classIDs)
	divisionStudentCounts := make(map[uint]int64)
	for divisionID, ids := range divisionClassIDs {
		for _, classID := range ids {
			divisionStudentCounts[divisionID] += studentCounts[classID]
		}
	}

	data := &v1.GetDivisionsResponseData{List: make([]v1.DivisionDataItem, 0, len(divisions))}
	for _, item := range divisions {
		// 非超级管理员只显示其可见班级所在的学部
		if !scope.All && len(divisionClassIDs[item.ID]) == 0 {
			continue
		}
		classIDsOfDivision := divisionClassIDs[item.ID]
		classNamesOfDivision := divisionClassNames[item.ID]
		if classIDsOfDivision == nil {
			classIDsOfDivision = make([]uint, 0)
		}
		if classNamesOfDivision == nil {
			classNamesOfDivision = make([]string, 0)
		}
		data.List = append(data.List, v1.DivisionDataItem{
			ID:           item.ID,
			Name:         item.Name,
			Code:         item.Code,
			Remark:       item.Remark,
			Sort:         item.Sort,
			ClassCount:   int64(len(classIDsOfDivision)),
			StudentCount: divisionStudentCounts[item.ID],
			ClassIDs:     classIDsOfDivision,
			ClassNames:   classNamesOfDivision,
			CreatedAt:    item.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:    item.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return data, nil
}

func (s *divisionService) DivisionCreate(ctx context.Context, uid uint, req *v1.DivisionCreateRequest) error {
	if uid != SuperAdminID {
		return errors.New("仅超级管理员可以创建学部")
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return errors.New("学部名称不能为空")
	}
	if len([]rune(name)) > 100 {
		return errors.New("学部名称不能超过 100 个字符")
	}
	if _, err := s.divisionRepository.GetDivisionByName(ctx, name); err == nil {
		return errors.New("学部名称已存在")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return s.divisionRepository.DivisionCreate(ctx, &model.Division{
		Name:   name,
		Code:   strings.TrimSpace(req.Code),
		Remark: strings.TrimSpace(req.Remark),
		Sort:   req.Sort,
	})
}

func (s *divisionService) DivisionUpdate(ctx context.Context, uid uint, req *v1.DivisionUpdateRequest) error {
	if uid != SuperAdminID {
		return errors.New("仅超级管理员可以修改学部")
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return errors.New("学部名称不能为空")
	}
	old, err := s.divisionRepository.GetDivision(ctx, req.ID)
	if err != nil {
		return errors.New("学部不存在")
	}
	if old.Name != name {
		if existing, err := s.divisionRepository.GetDivisionByName(ctx, name); err == nil && existing.ID != req.ID {
			return errors.New("学部名称已存在")
		} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
	}
	return s.divisionRepository.DivisionUpdate(ctx, &model.Division{
		Model:  gorm.Model{ID: req.ID},
		Name:   name,
		Code:   strings.TrimSpace(req.Code),
		Remark: strings.TrimSpace(req.Remark),
		Sort:   req.Sort,
	})
}

func (s *divisionService) DivisionDelete(ctx context.Context, uid uint, id uint) error {
	if uid != SuperAdminID {
		return errors.New("仅超级管理员可以删除学部")
	}
	if _, err := s.divisionRepository.GetDivision(ctx, id); err != nil {
		return errors.New("学部不存在")
	}
	count, err := s.divisionRepository.CountClassesByDivision(ctx, id)
	if err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("该学部下仍有 %d 个班级，请先将班级移出学部", count)
	}
	return s.divisionRepository.DivisionDelete(ctx, id)
}

// AssignClasses 批量把班级划入学部；DivisionID 为 0 表示移出学部（未分配）。
func (s *divisionService) AssignClasses(ctx context.Context, uid uint, req *v1.DivisionAssignClassesRequest) error {
	if uid != SuperAdminID {
		return errors.New("仅超级管理员可以分配班级到学部")
	}
	if len(req.ClassIDs) == 0 {
		return errors.New("请选择要分配的班级")
	}
	if req.DivisionID > 0 {
		if _, err := s.divisionRepository.GetDivision(ctx, req.DivisionID); err != nil {
			return errors.New("学部不存在")
		}
	}
	classes, err := s.classRepository.GetAllClasses(ctx, repository.ClassScope{All: true})
	if err != nil {
		return err
	}
	valid := make(map[uint]struct{}, len(classes))
	for _, cls := range classes {
		valid[cls.ID] = struct{}{}
	}
	for _, classID := range req.ClassIDs {
		if _, ok := valid[classID]; !ok {
			return errors.New("存在不存在的班级，请刷新后重试")
		}
	}
	return s.divisionRepository.AssignClassesDivision(ctx, req.DivisionID, req.ClassIDs)
}
