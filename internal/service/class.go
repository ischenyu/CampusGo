package service

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"
	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/model"
	"github.com/ischenyu/campus-go/internal/repository"
)

// ClassNameMaxLen 与 classes.name 字段长度保持一致。
const ClassNameMaxLen = 100

type ClassService interface {
	GetClasses(ctx context.Context, uid uint, req *v1.GetClassesRequest) (*v1.GetClassesResponseData, error)
	GetAllClasses(ctx context.Context, uid uint, divisionID uint) (*v1.GetClassesResponseData, error)
	ClassCreate(ctx context.Context, uid uint, req *v1.ClassCreateRequest) error
	ClassUpdate(ctx context.Context, uid uint, req *v1.ClassUpdateRequest) error
	ClassDelete(ctx context.Context, uid uint, id uint) error
	UpdateClassAdmins(ctx context.Context, uid uint, req *v1.ClassAdminsRequest) error
}

func NewClassService(
	service *Service,
	classRepository repository.ClassRepository,
	adminRepository repository.AdminRepository,
	divisionRepository repository.DivisionRepository,
) ClassService {
	return &classService{
		Service:            service,
		classRepository:    classRepository,
		adminRepository:    adminRepository,
		divisionRepository: divisionRepository,
	}
}

type classService struct {
	*Service
	classRepository    repository.ClassRepository
	adminRepository    repository.AdminRepository
	divisionRepository repository.DivisionRepository
}

func (s *classService) GetClasses(ctx context.Context, uid uint, req *v1.GetClassesRequest) (*v1.GetClassesResponseData, error) {
	scope, err := s.ResolveClassScope(ctx, uid)
	if err != nil {
		return nil, err
	}
	list, total, err := s.classRepository.GetClasses(ctx, req, scope)
	if err != nil {
		return nil, err
	}
	data := &v1.GetClassesResponseData{
		List:  make([]v1.ClassDataItem, 0, len(list)),
		Total: total,
	}
	classIDs := make([]uint, 0, len(list))
	for _, item := range list {
		classIDs = append(classIDs, item.ID)
	}
	counts, _ := s.classRepository.GetClassStudentCounts(ctx, classIDs)
	adminMap, _ := s.classRepository.GetClassAdminMap(ctx, classIDs)
	for _, item := range list {
		data.List = append(data.List, s.toClassDataItem(ctx, item, counts[item.ID], adminMap[item.ID]))
	}
	return data, nil
}

func (s *classService) GetAllClasses(ctx context.Context, uid uint, divisionID uint) (*v1.GetClassesResponseData, error) {
	scope, err := s.ResolveClassScope(ctx, uid)
	if err != nil {
		return nil, err
	}
	list, err := s.classRepository.GetAllClasses(ctx, scope)
	if err != nil {
		return nil, err
	}
	if divisionID > 0 {
		filtered := make([]model.Class, 0, len(list))
		for _, item := range list {
			if item.DivisionID == divisionID {
				filtered = append(filtered, item)
			}
		}
		list = filtered
	}
	data := &v1.GetClassesResponseData{
		List:  make([]v1.ClassDataItem, 0, len(list)),
		Total: int64(len(list)),
	}
	classIDs := make([]uint, 0, len(list))
	for _, item := range list {
		classIDs = append(classIDs, item.ID)
	}
	counts, _ := s.classRepository.GetClassStudentCounts(ctx, classIDs)
	adminMap, _ := s.classRepository.GetClassAdminMap(ctx, classIDs)
	for _, item := range list {
		data.List = append(data.List, s.toClassDataItem(ctx, item, counts[item.ID], adminMap[item.ID]))
	}
	return data, nil
}

func (s *classService) ClassCreate(ctx context.Context, uid uint, req *v1.ClassCreateRequest) error {
	if uid != SuperAdminID {
		return errors.New("仅超级管理员可以创建班级")
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return errors.New("班级名称不能为空")
	}
	if len([]rune(name)) > ClassNameMaxLen {
		return errors.New("班级名称不能超过 100 个字符")
	}
	if req.DivisionID > 0 {
		if _, err := s.divisionRepository.GetDivision(ctx, req.DivisionID); err != nil {
			return errors.New("学部不存在")
		}
	}
	if _, err := s.classRepository.GetClassByName(ctx, name); err == nil {
		return errors.New("班级名称已存在")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	// 若同名班级此前被删除（软删除），直接恢复该班级，而不是插入触发唯一索引冲突。
	if m, err := s.classRepository.GetClassByNameUnscoped(ctx, name); err == nil {
		if err := s.classRepository.RestoreClass(ctx, m.ID); err != nil {
			return errors.New("恢复已删除的同名班级失败，请重试")
		}
		code := strings.TrimSpace(req.Code)
		remark := strings.TrimSpace(req.Remark)
		if code != "" || remark != "" {
			_ = s.classRepository.ClassUpdate(ctx, &model.Class{
				Model:  gorm.Model{ID: m.ID},
				Name:   name,
				Code:   code,
				Remark: remark,
			})
		}
		return nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return s.classRepository.ClassCreate(ctx, &model.Class{
		DivisionID: req.DivisionID,
		Name:       name,
		Code:       strings.TrimSpace(req.Code),
		Remark:     strings.TrimSpace(req.Remark),
	})
}

func (s *classService) ClassUpdate(ctx context.Context, uid uint, req *v1.ClassUpdateRequest) error {
	if uid != SuperAdminID {
		return errors.New("仅超级管理员可以修改班级")
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return errors.New("班级名称不能为空")
	}
	if len([]rune(name)) > ClassNameMaxLen {
		return errors.New("班级名称不能超过 100 个字符")
	}
	if req.DivisionID > 0 {
		if _, err := s.divisionRepository.GetDivision(ctx, req.DivisionID); err != nil {
			return errors.New("学部不存在")
		}
	}
	old, err := s.classRepository.GetClass(ctx, req.ID)
	if err != nil {
		return err
	}
	if old.Name != name {
		if existing, err := s.classRepository.GetClassByName(ctx, name); err == nil && existing.ID != req.ID {
			return errors.New("班级名称已存在")
		} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if _, err := s.classRepository.GetClassByNameUnscoped(ctx, name); err == nil {
			return errors.New("存在同名且已删除的班级，请先恢复该班级或使用其他名称")
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
	}
	return s.classRepository.ClassUpdate(ctx, &model.Class{
		Model:      gorm.Model{ID: req.ID},
		DivisionID: req.DivisionID,
		Name:       name,
		Code:       strings.TrimSpace(req.Code),
		Remark:     strings.TrimSpace(req.Remark),
	})
}

func (s *classService) ClassDelete(ctx context.Context, uid uint, id uint) error {
	if uid != SuperAdminID {
		return errors.New("仅超级管理员可以删除班级")
	}
	if _, err := s.classRepository.GetClass(ctx, id); err != nil {
		return err
	}
	count, err := s.classRepository.CountStudentsByClass(ctx, id)
	if err != nil {
		return err
	}
	if count > 0 {
		return errors.New("该班级下仍有学生，无法删除")
	}
	if err := s.classRepository.UpdateClassAdmins(ctx, id, nil); err != nil {
		return err
	}
	return s.classRepository.ClassDelete(ctx, id)
}

func (s *classService) UpdateClassAdmins(ctx context.Context, uid uint, req *v1.ClassAdminsRequest) error {
	if uid != SuperAdminID {
		return errors.New("仅超级管理员可以分配班级管理员")
	}
	if _, err := s.classRepository.GetClass(ctx, req.ClassID); err != nil {
		return err
	}
	for _, adminID := range req.AdminUserIDs {
		if _, err := s.adminRepository.GetAdminUser(ctx, adminID); err != nil {
			return errors.New("管理员不存在")
		}
	}
	return s.classRepository.UpdateClassAdmins(ctx, req.ClassID, req.AdminUserIDs)
}

func (s *classService) adminNames(ctx context.Context, adminUserIDs []uint) []string {
	names := make([]string, 0, len(adminUserIDs))
	if len(adminUserIDs) == 0 {
		return names
	}
	users, err := s.adminRepository.GetAdminUsersByIDs(ctx, adminUserIDs)
	if err != nil {
		return names
	}
	nameMap := make(map[uint]string, len(users))
	for _, user := range users {
		if user.Nickname != "" {
			nameMap[user.ID] = user.Nickname
		} else {
			nameMap[user.ID] = user.Username
		}
	}
	for _, id := range adminUserIDs {
		if name, ok := nameMap[id]; ok {
			names = append(names, name)
		}
	}
	return names
}

func (s *classService) toClassDataItem(ctx context.Context, item model.Class, studentCount int64, adminUserIDs []uint) v1.ClassDataItem {
	if adminUserIDs == nil {
		adminUserIDs = make([]uint, 0)
	}
	divisionID := item.DivisionID
	divisionName := ""
	if item.Division != nil {
		divisionName = item.Division.Name
	}
	return v1.ClassDataItem{
		ID:             item.ID,
		DivisionID:     divisionID,
		DivisionName:   divisionName,
		Name:           item.Name,
		Code:           item.Code,
		Remark:         item.Remark,
		StudentCount:   studentCount,
		AdminUserIDs:   adminUserIDs,
		AdminUserNames: s.adminNames(ctx, adminUserIDs),
		CreatedAt:      item.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:      item.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}
