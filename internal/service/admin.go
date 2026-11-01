package service

import (
	"context"
	"errors"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/duke-git/lancet/v2/convertor"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	v1 "github.com/ischenyu/campus-go/api/v1"
	"github.com/ischenyu/campus-go/internal/model"
	"github.com/ischenyu/campus-go/internal/repository"
	"github.com/ischenyu/campus-go/pkg/jwt"
	"github.com/ischenyu/campus-go/pkg/totp"
)

// LoginResult 登录结果：可能直接返回令牌，也可能要求两步验证。
type LoginResult struct {
	Token       string
	MFARequired bool
	MFAToken    string
}

// ErrMFAInvalid 动态验证码错误。
var ErrMFAInvalid = errors.New("动态验证码错误")

var phonePattern = regexp.MustCompile(`^[0-9+\-\s]{5,20}$`)

type AdminService interface {
	Login(ctx context.Context, req *v1.LoginRequest) (*LoginResult, error)
	GetAdminUsers(ctx context.Context, req *v1.GetAdminUsersRequest) (*v1.GetAdminUsersResponseData, error)
	GetAdminUser(ctx context.Context, uid uint) (*v1.GetAdminUserResponseData, error)
	AdminUserUpdate(ctx context.Context, req *v1.AdminUserUpdateRequest) error
	AdminUserCreate(ctx context.Context, req *v1.AdminUserCreateRequest) error
	AdminUserDelete(ctx context.Context, id uint) error
	ChangePassword(ctx context.Context, uid uint, req *v1.ChangePasswordRequest) error
	GetSecuritySettings(ctx context.Context, uid uint) (*v1.SecuritySettingsData, error)
	UpdateSecuritySettings(ctx context.Context, uid uint, req *v1.UpdateSecurityRequest) error
	SetupMFA(ctx context.Context, uid uint) (*v1.MFASetupData, error)
	EnableMFA(ctx context.Context, uid uint, req *v1.MFAEnableRequest) error
	DisableMFA(ctx context.Context, uid uint, req *v1.MFADisableRequest) error
	CompleteMFALogin(ctx context.Context, mfaToken string, code string) (string, error)

	GetUserPermissions(ctx context.Context, uid uint) (*v1.GetUserPermissionsData, error)
	GetRolePermissions(ctx context.Context, role string) (*v1.GetRolePermissionsData, error)
	UpdateRolePermission(ctx context.Context, req *v1.UpdateRolePermissionRequest) error

	GetAdminMenus(ctx context.Context) (*v1.GetMenuResponseData, error)
	GetMenus(ctx context.Context, uid uint) (*v1.GetMenuResponseData, error)
	MenuUpdate(ctx context.Context, req *v1.MenuUpdateRequest) error
	MenuCreate(ctx context.Context, req *v1.MenuCreateRequest) error
	MenuDelete(ctx context.Context, id uint) error

	GetRoles(ctx context.Context, req *v1.GetRoleListRequest) (*v1.GetRolesResponseData, error)
	RoleUpdate(ctx context.Context, req *v1.RoleUpdateRequest) error
	RoleCreate(ctx context.Context, req *v1.RoleCreateRequest) error
	RoleDelete(ctx context.Context, id uint) error

	GetApis(ctx context.Context, req *v1.GetApisRequest) (*v1.GetApisResponseData, error)
	ApiUpdate(ctx context.Context, req *v1.ApiUpdateRequest) error
	ApiCreate(ctx context.Context, req *v1.ApiCreateRequest) error
	ApiDelete(ctx context.Context, id uint) error
}

func NewAdminService(
	service *Service,
	adminRepository repository.AdminRepository,
	classRepository repository.ClassRepository,
) AdminService {
	return &adminService{
		Service:         service,
		adminRepository: adminRepository,
		classRepository: classRepository,
	}
}

type adminService struct {
	*Service
	adminRepository repository.AdminRepository
	classRepository repository.ClassRepository
}

func (s *adminService) GetAdminUser(ctx context.Context, uid uint) (*v1.GetAdminUserResponseData, error) {
	user, err := s.adminRepository.GetAdminUser(ctx, uid)
	if err != nil {
		return nil, err
	}
	roles, _ := s.adminRepository.GetUserRoles(ctx, uid)
	classIDs, classNames := s.userClassInfo(ctx, uid)

	return &v1.GetAdminUserResponseData{
		Email:      user.Email,
		ID:         user.ID,
		Username:   user.Username,
		Nickname:   user.Nickname,
		Phone:      user.Phone,
		Roles:      roles,
		ClassIDs:   classIDs,
		ClassNames: classNames,
		CreatedAt:  user.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:  user.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

func (s *adminService) Login(ctx context.Context, req *v1.LoginRequest) (*LoginResult, error) {
	user, err := s.adminRepository.GetAdminUserByUsername(ctx, req.Username)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, v1.ErrUnauthorized
		}
		return nil, v1.ErrInternalServerError
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return nil, err
	}

	// 已开启两步验证：未携带动态验证码时下发短期 mfaToken，前端完成验证码校验后再换取访问令牌。
	if user.MFAEnabled {
		if strings.TrimSpace(user.MFASecret) == "" {
			return nil, errors.New("两步验证配置异常，请联系管理员")
		}
		if strings.TrimSpace(req.MFACode) == "" {
			mfaToken, err := s.jwt.GenMFAToken(user.ID, time.Now().Add(5*time.Minute))
			if err != nil {
				return nil, err
			}
			return &LoginResult{MFARequired: true, MFAToken: mfaToken}, nil
		}
		if !totp.Validate(user.MFASecret, req.MFACode, time.Now()) {
			return nil, ErrMFAInvalid
		}
	}

	token, err := s.jwt.GenToken(user.ID, time.Now().Add(time.Hour*24*90))
	if err != nil {
		return nil, err
	}

	return &LoginResult{Token: token}, nil
}

// CompleteMFALogin 校验登录时下发的 mfaToken 与动态验证码，成功后签发正式访问令牌。
func (s *adminService) CompleteMFALogin(ctx context.Context, mfaToken, code string) (string, error) {
	claims, err := s.jwt.ParseToken(mfaToken)
	if err != nil || claims.Subject != jwt.MFAPendingSubject {
		return "", errors.New("安全验证已过期，请重新登录")
	}
	user, err := s.adminRepository.GetAdminUser(ctx, claims.UserId)
	if err != nil {
		return "", errors.New("用户不存在")
	}
	if !user.MFAEnabled || strings.TrimSpace(user.MFASecret) == "" {
		return "", errors.New("两步验证未开启")
	}
	if !totp.Validate(user.MFASecret, code, time.Now()) {
		return "", ErrMFAInvalid
	}
	return s.jwt.GenToken(user.ID, time.Now().Add(time.Hour*24*90))
}

// GetSecuritySettings 返回当前账号的密保设置（不返回答案哈希与 MFA 密钥）。
func (s *adminService) GetSecuritySettings(ctx context.Context, uid uint) (*v1.SecuritySettingsData, error) {
	user, err := s.adminRepository.GetAdminUser(ctx, uid)
	if err != nil {
		return nil, errors.New("用户不存在")
	}
	return &v1.SecuritySettingsData{
		SecurityPhone:     user.SecurityPhone,
		BackupEmail:       user.BackupEmail,
		SecurityQuestion:  user.SecurityQuestion,
		HasSecurityAnswer: strings.TrimSpace(user.SecurityAnswer) != "",
		MFAEnabled:        user.MFAEnabled,
	}, nil
}

// UpdateSecuritySettings 更新密保手机 / 备用邮箱 / 密保问题，需要当前密码确认。
func (s *adminService) UpdateSecuritySettings(ctx context.Context, uid uint, req *v1.UpdateSecurityRequest) error {
	user, err := s.adminRepository.GetAdminUser(ctx, uid)
	if err != nil {
		return errors.New("用户不存在")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return errors.New("当前密码不正确")
	}
	phone := strings.TrimSpace(req.SecurityPhone)
	if phone != "" && !phonePattern.MatchString(phone) {
		return errors.New("密保手机格式不正确")
	}
	email := strings.TrimSpace(req.BackupEmail)
	if email != "" {
		if _, err := mail.ParseAddress(email); err != nil {
			return errors.New("备用邮箱格式不正确")
		}
	}
	question := strings.TrimSpace(req.SecurityQuestion)
	if len([]rune(question)) > 200 {
		return errors.New("密保问题不能超过 200 个字符")
	}
	answer := strings.TrimSpace(req.SecurityAnswer)
	if len([]rune(answer)) > 100 {
		return errors.New("密保答案不能超过 100 个字符")
	}
	updates := map[string]interface{}{
		"security_phone":    phone,
		"backup_email":      email,
		"security_question": question,
	}
	if answer != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(answer), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		updates["security_answer"] = string(hash)
	} else if question == "" {
		updates["security_answer"] = ""
	}
	return s.adminRepository.UpdateAdminUserColumns(ctx, uid, updates)
}

// SetupMFA 生成 TOTP 密钥并暂存，待用户输入一次性验证码确认后启用。
func (s *adminService) SetupMFA(ctx context.Context, uid uint) (*v1.MFASetupData, error) {
	user, err := s.adminRepository.GetAdminUser(ctx, uid)
	if err != nil {
		return nil, errors.New("用户不存在")
	}
	if user.MFAEnabled {
		return nil, errors.New("两步验证已开启")
	}
	secret, err := totp.GenerateSecret()
	if err != nil {
		return nil, errors.New("密钥生成失败，请重试")
	}
	if err := s.adminRepository.UpdateAdminUserColumns(ctx, uid, map[string]interface{}{"mfa_secret": secret}); err != nil {
		return nil, err
	}
	return &v1.MFASetupData{
		Secret:     secret,
		OtpauthURL: totp.ProvisionURI("CampusGo", user.Username, secret),
	}, nil
}

// EnableMFA 校验动态验证码后启用两步验证。
func (s *adminService) EnableMFA(ctx context.Context, uid uint, req *v1.MFAEnableRequest) error {
	user, err := s.adminRepository.GetAdminUser(ctx, uid)
	if err != nil {
		return errors.New("用户不存在")
	}
	if user.MFAEnabled {
		return errors.New("两步验证已开启")
	}
	if strings.TrimSpace(user.MFASecret) == "" {
		return errors.New("请先生成两步验证密钥")
	}
	if !totp.Validate(user.MFASecret, req.Code, time.Now()) {
		return ErrMFAInvalid
	}
	return s.adminRepository.UpdateAdminUserColumns(ctx, uid, map[string]interface{}{"mfa_enabled": true})
}

// DisableMFA 校验密码（可选动态验证码）后关闭两步验证。
func (s *adminService) DisableMFA(ctx context.Context, uid uint, req *v1.MFADisableRequest) error {
	user, err := s.adminRepository.GetAdminUser(ctx, uid)
	if err != nil {
		return errors.New("用户不存在")
	}
	if !user.MFAEnabled {
		return errors.New("两步验证未开启")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return errors.New("当前密码不正确")
	}
	if strings.TrimSpace(req.Code) != "" && !totp.Validate(user.MFASecret, req.Code, time.Now()) {
		return ErrMFAInvalid
	}
	return s.adminRepository.UpdateAdminUserColumns(ctx, uid, map[string]interface{}{
		"mfa_enabled": false,
		"mfa_secret":  "",
	})
}

func (s *adminService) GetAdminUsers(ctx context.Context, req *v1.GetAdminUsersRequest) (*v1.GetAdminUsersResponseData, error) {
	list, total, err := s.adminRepository.GetAdminUsers(ctx, req)
	if err != nil {
		return nil, err
	}
	data := &v1.GetAdminUsersResponseData{
		List:  make([]v1.AdminUserDataItem, 0),
		Total: total,
	}
	classNameMap := make(map[uint]string)
	allClassIDs := make([]uint, 0)
	if classes, err := s.classRepository.GetAllClasses(ctx, repository.ClassScope{All: true}); err == nil {
		for _, item := range classes {
			classNameMap[item.ID] = item.Name
			allClassIDs = append(allClassIDs, item.ID)
		}
	}
	userClassMap, _ := s.classRepository.GetUserIDsByClassIDs(ctx, allClassIDs)
	for _, user := range list {
		roles, err := s.adminRepository.GetUserRoles(ctx, user.ID)
		if err != nil {
			s.logger.Error("GetUserRoles error", zap.Error(err))
			continue
		}
		classIDs := userClassMap[user.ID]
		if classIDs == nil {
			classIDs = make([]uint, 0)
		}
		classNames := make([]string, 0, len(classIDs))
		for _, classID := range classIDs {
			if name, ok := classNameMap[classID]; ok {
				classNames = append(classNames, name)
			}
		}
		data.List = append(data.List, v1.AdminUserDataItem{
			Email:      user.Email,
			ID:         user.ID,
			Nickname:   user.Nickname,
			Username:   user.Username,
			Phone:      user.Phone,
			Roles:      roles,
			ClassIDs:   classIDs,
			ClassNames: classNames,
			CreatedAt:  user.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:  user.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return data, nil
}

func (s *adminService) AdminUserUpdate(ctx context.Context, req *v1.AdminUserUpdateRequest) error {
	old, err := s.adminRepository.GetAdminUser(ctx, req.ID)
	if err != nil {
		return errors.New("用户不存在")
	}
	if existing, err := s.adminRepository.GetAdminUserByUsername(ctx, req.Username); err == nil && existing.ID != req.ID {
		return errors.New("用户名已存在")
	} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	if req.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		req.Password = string(hash)
	} else {
		req.Password = old.Password
	}
	// 仅在请求显式传入角色时才更新角色，避免「修改个人资料」这类请求把角色清空。
	if req.Roles != nil {
		if err := s.adminRepository.UpdateUserRoles(ctx, req.ID, req.Roles); err != nil {
			return err
		}
	}
	if req.ClassIDs != nil {
		if err := s.classRepository.UpdateAdminClasses(ctx, req.ID, *req.ClassIDs); err != nil {
			return err
		}
	}
	return s.adminRepository.AdminUserUpdate(ctx, &model.AdminUser{
		Model: gorm.Model{
			ID: req.ID,
		},
		Email:    req.Email,
		Nickname: req.Nickname,
		Phone:    req.Phone,
		Username: req.Username,
		Password: req.Password,
	})

}

func (s *adminService) AdminUserCreate(ctx context.Context, req *v1.AdminUserCreateRequest) error {
	if _, err := s.adminRepository.GetAdminUserByUsername(ctx, req.Username); err == nil {
		return errors.New("用户名已存在")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	req.Password = string(hash)
	err = s.adminRepository.AdminUserCreate(ctx, &model.AdminUser{
		Email:    req.Email,
		Nickname: req.Nickname,
		Phone:    req.Phone,
		Username: req.Username,
		Password: req.Password,
	})
	if err != nil {
		return err
	}
	user, err := s.adminRepository.GetAdminUserByUsername(ctx, req.Username)
	if err != nil {
		return err
	}
	err = s.adminRepository.UpdateUserRoles(ctx, user.ID, req.Roles)
	if err != nil {
		return err
	}
	return s.classRepository.UpdateAdminClasses(ctx, user.ID, req.ClassIDs)

}

func (s *adminService) AdminUserDelete(ctx context.Context, id uint) error {
	// 删除用户角色
	err := s.adminRepository.DeleteUserRoles(ctx, id)
	if err != nil {
		return err
	}
	if err := s.classRepository.UpdateAdminClasses(ctx, id, nil); err != nil {
		return err
	}
	return s.adminRepository.AdminUserDelete(ctx, id)
}

func (s *adminService) ChangePassword(ctx context.Context, uid uint, req *v1.ChangePasswordRequest) error {
	user, err := s.adminRepository.GetAdminUser(ctx, uid)
	if err != nil {
		return errors.New("用户不存在")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)); err != nil {
		return errors.New("原密码不正确")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.adminRepository.AdminUserUpdate(ctx, &model.AdminUser{
		Model:    gorm.Model{ID: uid},
		Password: string(hash),
	})
}

func (s *adminService) userClassInfo(ctx context.Context, uid uint) ([]uint, []string) {
	classIDs, err := s.classRepository.GetAdminClassIDs(ctx, uid)
	if err != nil {
		return make([]uint, 0), make([]string, 0)
	}
	if classIDs == nil {
		classIDs = make([]uint, 0)
	}
	names := make([]string, 0, len(classIDs))
	if len(classIDs) > 0 {
		classes, err := s.classRepository.GetAllClasses(ctx, repository.ClassScope{All: true})
		if err == nil {
			nameMap := make(map[uint]string, len(classes))
			for _, item := range classes {
				nameMap[item.ID] = item.Name
			}
			for _, id := range classIDs {
				if name, ok := nameMap[id]; ok {
					names = append(names, name)
				}
			}
		}
	}
	return classIDs, names
}

func (s *adminService) UpdateRolePermission(ctx context.Context, req *v1.UpdateRolePermissionRequest) error {
	permissions := map[string]struct{}{}
	for _, v := range req.List {
		perm := strings.Split(v, model.PermSep)
		if len(perm) == 2 {
			permissions[v] = struct{}{}
		}

	}
	return s.adminRepository.UpdateRolePermission(ctx, req.Role, permissions)
}

func (s *adminService) GetApis(ctx context.Context, req *v1.GetApisRequest) (*v1.GetApisResponseData, error) {
	list, total, err := s.adminRepository.GetApis(ctx, req)
	if err != nil {
		return nil, err
	}
	groups, err := s.adminRepository.GetApiGroups(ctx)
	if err != nil {
		return nil, err
	}
	data := &v1.GetApisResponseData{
		List:   make([]v1.ApiDataItem, 0),
		Total:  total,
		Groups: groups,
	}
	for _, api := range list {
		data.List = append(data.List, v1.ApiDataItem{
			CreatedAt: api.CreatedAt.Format("2006-01-02 15:04:05"),
			Group:     api.Group,
			ID:        api.ID,
			Method:    api.Method,
			Name:      api.Name,
			Path:      api.Path,
			UpdatedAt: api.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return data, nil
}

func (s *adminService) ApiUpdate(ctx context.Context, req *v1.ApiUpdateRequest) error {
	return s.adminRepository.ApiUpdate(ctx, &model.Api{
		Group:  req.Group,
		Method: req.Method,
		Name:   req.Name,
		Path:   req.Path,
		Model: gorm.Model{
			ID: req.ID,
		},
	})
}

func (s *adminService) ApiCreate(ctx context.Context, req *v1.ApiCreateRequest) error {
	return s.adminRepository.ApiCreate(ctx, &model.Api{
		Group:  req.Group,
		Method: req.Method,
		Name:   req.Name,
		Path:   req.Path,
	})
}

func (s *adminService) ApiDelete(ctx context.Context, id uint) error {
	return s.adminRepository.ApiDelete(ctx, id)
}

func (s *adminService) GetUserPermissions(ctx context.Context, uid uint) (*v1.GetUserPermissionsData, error) {
	data := &v1.GetUserPermissionsData{
		List: []string{},
	}
	list, err := s.adminRepository.GetUserPermissions(ctx, uid)
	if err != nil {
		return nil, err
	}
	for _, v := range list {
		if len(v) == 3 {
			data.List = append(data.List, strings.Join([]string{v[1], v[2]}, model.PermSep))
		}
	}
	return data, nil
}
func (s *adminService) GetRolePermissions(ctx context.Context, role string) (*v1.GetRolePermissionsData, error) {
	data := &v1.GetRolePermissionsData{
		List: []string{},
	}
	list, err := s.adminRepository.GetRolePermissions(ctx, role)
	if err != nil {
		return nil, err
	}
	for _, v := range list {
		if len(v) == 3 {
			data.List = append(data.List, strings.Join([]string{v[1], v[2]}, model.PermSep))
		}
	}
	return data, nil
}

func (s *adminService) MenuUpdate(ctx context.Context, req *v1.MenuUpdateRequest) error {
	return s.adminRepository.MenuUpdate(ctx, &model.Menu{
		Component:  req.Component,
		Icon:       req.Icon,
		KeepAlive:  req.KeepAlive,
		HideInMenu: req.HideInMenu,
		Locale:     req.Locale,
		Weight:     req.Weight,
		Name:       req.Name,
		ParentID:   req.ParentID,
		Path:       req.Path,
		Redirect:   req.Redirect,
		Title:      req.Title,
		URL:        req.URL,
		Model: gorm.Model{
			ID: req.ID,
		},
	})
}

func (s *adminService) MenuCreate(ctx context.Context, req *v1.MenuCreateRequest) error {
	return s.adminRepository.MenuCreate(ctx, &model.Menu{
		Component:  req.Component,
		Icon:       req.Icon,
		KeepAlive:  req.KeepAlive,
		HideInMenu: req.HideInMenu,
		Locale:     req.Locale,
		Weight:     req.Weight,
		Name:       req.Name,
		ParentID:   req.ParentID,
		Path:       req.Path,
		Redirect:   req.Redirect,
		Title:      req.Title,
		URL:        req.URL,
	})
}

func (s *adminService) MenuDelete(ctx context.Context, id uint) error {
	return s.adminRepository.MenuDelete(ctx, id)
}

func (s *adminService) GetMenus(ctx context.Context, uid uint) (*v1.GetMenuResponseData, error) {
	menuList, err := s.adminRepository.GetMenuList(ctx)
	if err != nil {
		s.logger.WithContext(ctx).Error("GetMenuList error", zap.Error(err))
		return nil, err
	}
	data := &v1.GetMenuResponseData{
		List: make([]v1.MenuDataItem, 0),
	}
	// 获取权限的菜单
	permissions, err := s.adminRepository.GetUserPermissions(ctx, uid)
	if err != nil {
		return nil, err
	}
	menuPermMap := map[string]struct{}{}
	for _, permission := range permissions {
		// 防呆设置，超管可以看到所有菜单
		if convertor.ToString(uid) == model.AdminUserID {
			menuPermMap[strings.TrimPrefix(permission[1], model.MenuResourcePrefix)] = struct{}{}
		} else {
			if len(permission) == 3 && strings.HasPrefix(permission[1], model.MenuResourcePrefix) {
				menuPermMap[strings.TrimPrefix(permission[1], model.MenuResourcePrefix)] = struct{}{}
			}
		}
	}

	for _, menu := range menuList {
		if _, ok := menuPermMap[menu.Path]; ok {
			data.List = append(data.List, v1.MenuDataItem{
				ID:         menu.ID,
				Name:       menu.Name,
				Title:      menu.Title,
				Path:       menu.Path,
				Component:  menu.Component,
				Redirect:   menu.Redirect,
				KeepAlive:  menu.KeepAlive,
				HideInMenu: menu.HideInMenu,
				Locale:     menu.Locale,
				Weight:     menu.Weight,
				Icon:       menu.Icon,
				ParentID:   menu.ParentID,
				UpdatedAt:  menu.UpdatedAt.Format("2006-01-02 15:04:05"),
				URL:        menu.URL,
			})
		}
	}
	return data, nil
}
func (s *adminService) GetAdminMenus(ctx context.Context) (*v1.GetMenuResponseData, error) {
	menuList, err := s.adminRepository.GetMenuList(ctx)
	if err != nil {
		s.logger.WithContext(ctx).Error("GetMenuList error", zap.Error(err))
		return nil, err
	}
	data := &v1.GetMenuResponseData{
		List: make([]v1.MenuDataItem, 0),
	}
	for _, menu := range menuList {
		data.List = append(data.List, v1.MenuDataItem{
			ID:         menu.ID,
			Name:       menu.Name,
			Title:      menu.Title,
			Path:       menu.Path,
			Component:  menu.Component,
			Redirect:   menu.Redirect,
			KeepAlive:  menu.KeepAlive,
			HideInMenu: menu.HideInMenu,
			Locale:     menu.Locale,
			Weight:     menu.Weight,
			Icon:       menu.Icon,
			ParentID:   menu.ParentID,
			UpdatedAt:  menu.UpdatedAt.Format("2006-01-02 15:04:05"),
			URL:        menu.URL,
		})
	}
	return data, nil
}

func (s *adminService) RoleUpdate(ctx context.Context, req *v1.RoleUpdateRequest) error {
	return s.adminRepository.RoleUpdate(ctx, &model.Role{
		Name: req.Name,
		Sid:  req.Sid,
		Model: gorm.Model{
			ID: req.ID,
		},
	})
}

func (s *adminService) RoleCreate(ctx context.Context, req *v1.RoleCreateRequest) error {
	_, err := s.adminRepository.GetRoleBySid(ctx, req.Sid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return s.adminRepository.RoleCreate(ctx, &model.Role{
				Name: req.Name,
				Sid:  req.Sid,
			})
		} else {
			return err
		}
	}
	return nil
}

func (s *adminService) RoleDelete(ctx context.Context, id uint) error {
	old, err := s.adminRepository.GetRole(ctx, id)
	if err != nil {
		return err
	}
	if err := s.adminRepository.CasbinRoleDelete(ctx, old.Sid); err != nil {
		return err
	}
	return s.adminRepository.RoleDelete(ctx, id)
}

func (s *adminService) GetRoles(ctx context.Context, req *v1.GetRoleListRequest) (*v1.GetRolesResponseData, error) {
	list, total, err := s.adminRepository.GetRoles(ctx, req)
	if err != nil {
		return nil, err
	}
	data := &v1.GetRolesResponseData{
		List:  make([]v1.RoleDataItem, 0),
		Total: total,
	}
	for _, role := range list {
		data.List = append(data.List, v1.RoleDataItem{
			ID:        role.ID,
			Name:      role.Name,
			Sid:       role.Sid,
			UpdatedAt: role.UpdatedAt.Format("2006-01-02 15:04:05"),
			CreatedAt: role.CreatedAt.Format("2006-01-02 15:04:05"),
		})

	}
	return data, nil
}
