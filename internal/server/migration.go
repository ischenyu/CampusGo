package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/casbin/casbin/v2"
	v1 "github.com/ischenyu/CampusGo/api/v1"
	"github.com/ischenyu/CampusGo/internal/model"
	"github.com/ischenyu/CampusGo/pkg/config"
	"github.com/ischenyu/CampusGo/pkg/log"
	"github.com/ischenyu/CampusGo/pkg/sid"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type MigrateServer struct {
	db  *gorm.DB
	log *log.Logger
	sid *sid.Sid
	e   *casbin.SyncedEnforcer
}

func NewMigrateServer(
	db *gorm.DB,
	log *log.Logger,
	sid *sid.Sid,
	e *casbin.SyncedEnforcer,
) *MigrateServer {
	return &MigrateServer{
		e:   e,
		db:  db,
		log: log,
		sid: sid,
	}
}
func (m *MigrateServer) Start(ctx context.Context) error {
	if err := m.migrate(ctx); err != nil {
		m.log.Error("AutoMigrate failed", zap.Error(err))
		os.Exit(1)
	}
	m.log.Info("AutoMigrate success")
	os.Exit(0)
	return nil
}

// migrate 迁移只做「补表/补列/补初始化配置」，不会删除或覆盖已有的用户、学生、菜单、权限等数据。
// 任何一步失败都会立即退出（退出码 1），避免迁移失败后进程挂起。
func (m *MigrateServer) migrate(ctx context.Context) error {
	if err := m.autoMigrate(ctx); err != nil {
		return err
	}
	if err := m.cleanupDeprecatedMenus(ctx); err != nil {
		return err
	}
	if err := m.ensureAdminUser(ctx); err != nil {
		return err
	}
	if err := m.ensureMenuData(ctx); err != nil {
		return err
	}
	if err := m.ensureApisData(ctx); err != nil {
		return err
	}
	if err := m.ensureRBAC(ctx); err != nil {
		return err
	}
	m.resetPostgresSequences()
	return nil
}

// autoMigrate 补表/补列并回填历史字段，重复执行安全。
func (m *MigrateServer) autoMigrate(ctx context.Context) error {
	if err := m.db.AutoMigrate(
		&model.AdminUser{},
		&model.Menu{},
		&model.Role{},
		&model.Api{},
		&model.Division{},
		&model.Class{},
		&model.Student{},
		&model.DeductionRecord{},
		&model.StudyAttendance{},
		&model.ApiKey{},
		&model.WeeklyReport{},
		&model.AdminUserClass{},
		&model.Message{},
		&model.PinCode{},
		&model.Starter{},
	); err != nil {
		return err
	}
	// 兼容历史数据：为旧班级补齐 division_id，为旧查课记录补齐类型名称
	if err := m.db.Exec("UPDATE classes SET division_id = 0 WHERE division_id IS NULL").Error; err != nil {
		m.log.Warn("backfill classes.division_id failed", zap.Error(err))
	}
	if err := m.db.Exec("UPDATE study_attendances SET mode_name = '晚自习' WHERE (mode = 'evening' OR mode = '') AND (mode_name IS NULL OR mode_name = '')").Error; err != nil {
		m.log.Warn("backfill study_attendances.mode_name failed", zap.Error(err))
	}
	// 旧版本在 PostgreSQL 上给 classes.division_id 建过外键，导致未分配学部（0）的班级无法写入；启动时自动清理。
	if m.db.Dialector.Name() == "postgres" {
		if err := m.db.Exec("ALTER TABLE classes DROP CONSTRAINT IF EXISTS fk_classes_division").Error; err != nil {
			m.log.Warn("drop legacy fk_classes_division failed", zap.Error(err))
		}
	}
	return nil
}
func (m *MigrateServer) Stop(ctx context.Context) error {
	m.log.Info("AutoMigrate stop")
	return nil
}

// resetPostgresSequences 修复 PostgreSQL 下显式指定 ID 初始化数据后自增序列未推进的问题，
// 否则后续插入会触发主键冲突（admin_users_pkey 等）。
func (m *MigrateServer) resetPostgresSequences() {
	if m.db.Dialector.Name() != "postgres" {
		return
	}
	tables := []string{
		"admin_users",
		"menu",
		"roles",
		"api",
		"classes",
		"students",
		"deduction_records",
		"study_attendances",
		"divisions",
		"api_keys",
		"weekly_reports",
		"admin_user_classes",
		"messages",
		"starters",
	}
	for _, table := range tables {
		var sequence sql.NullString
		if err := m.db.Raw("SELECT pg_get_serial_sequence(?, 'id')", table).Scan(&sequence).Error; err != nil {
			m.log.Warn("query postgres sequence failed", zap.String("table", table), zap.Error(err))
			continue
		}
		if !sequence.Valid || sequence.String == "" {
			continue
		}
		stmt := fmt.Sprintf(
			"SELECT setval('%s'::regclass, COALESCE((SELECT MAX(id) FROM %s), 0) + 1, false)",
			sequence.String, table,
		)
		if err := m.db.Exec(stmt).Error; err != nil {
			m.log.Warn("reset postgres sequence failed", zap.String("table", table), zap.Error(err))
			continue
		}
		m.log.Info("reset postgres sequence success", zap.String("table", table), zap.String("sequence", sequence.String))
	}
}

// ensureAdminUser 仅在账号不存在时创建默认账号，不会覆盖已有用户的密码或资料。
func (m *MigrateServer) ensureAdminUser(ctx context.Context) error {
	password := defaultSeedPassword()
	var hashedPassword []byte
	defaults := []model.AdminUser{
		{Model: gorm.Model{ID: 1}, Username: "admin", Nickname: "Admin"},
		{Model: gorm.Model{ID: 2}, Username: "user", Nickname: "运营人员"},
	}
	for i := range defaults {
		var count int64
		if err := m.db.Model(&model.AdminUser{}).Where("username = ?", defaults[i].Username).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		// 仅在确实需要创建账号时才做 bcrypt，避免每次冷启动重复计算。
		if hashedPassword == nil {
			hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			if err != nil {
				return err
			}
			hashedPassword = hashed
		}
		defaults[i].Password = string(hashedPassword)
		if err := m.db.Create(&defaults[i]).Error; err != nil {
			return err
		}
		m.log.Info("create default admin user", zap.String("username", defaults[i].Username))
		if defaults[i].Username == "admin" && password == "123456" && config.IsVercel() {
			m.log.Warn("default admin password is 123456, set ADMIN_PASSWORD before first deploy or change it immediately after login")
		}
	}
	return nil
}

// defaultSeedPassword 允许通过环境变量指定首次部署时的默认账号密码。
func defaultSeedPassword() string {
	for _, key := range []string{"ADMIN_PASSWORD", "CAMPUSGO_DEFAULT_PASSWORD"} {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			return value
		}
	}
	return "123456"
}

func (m *MigrateServer) ensureRBAC(ctx context.Context) error {
	// 只补齐缺失的角色与默认权限，不清空策略、不覆盖用户已调整的权限。
	roles := []model.Role{
		{Sid: model.AdminRole, Name: "超级管理员"},
		{Sid: "1000", Name: "运营人员"},
		{Sid: "1001", Name: "访客"},
		{Sid: "2000", Name: "班级管理员"},
	}
	for _, role := range roles {
		var count int64
		if err := m.db.Model(&model.Role{}).Where("sid = ?", role.Sid).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		if err := m.db.Create(&role).Error; err != nil {
			return err
		}
	}
	_, err := m.e.AddRoleForUser(model.AdminUserID, model.AdminRole)
	if err != nil {
		m.log.Error("m.e.AddRoleForUser error", zap.Error(err))
		return err
	}
	// 以数据库中现有的菜单/接口为准补全超管权限（AddPermissionForUser 幂等）。
	menuList := make([]model.Menu, 0)
	if err := m.db.Find(&menuList).Error; err != nil {
		m.log.Error("m.db.Find(&menuList).Error error", zap.Error(err))
		return err
	}
	for _, item := range menuList {
		m.addPermissionForRole(model.AdminRole, model.MenuResourcePrefix+item.Path, "read")
	}
	apiList := make([]model.Api, 0)
	if err := m.db.Find(&apiList).Error; err != nil {
		m.log.Error("m.db.Find(&apiList).Error error", zap.Error(err))
		return err
	}
	for _, api := range apiList {
		m.addPermissionForRole(model.AdminRole, model.ApiResourcePrefix+api.Path, api.Method)
	}

	// 添加运营人员权限
	_, err = m.e.AddRoleForUser("2", "1000")
	if err != nil {
		m.log.Error("m.e.AddRoleForUser error", zap.Error(err))
		return err
	}
	m.addPermissionForRole("1000", model.MenuResourcePrefix+"/dashboard", "read")
	m.addPermissionForRole("1000", model.MenuResourcePrefix+"/dashboard/analysis", "read")
	m.addPermissionForRole("1000", model.MenuResourcePrefix+"/account/settings", "read")
	m.addPermissionForRole("1000", model.MenuResourcePrefix+"/account/center", "read")
	m.addPermissionForRole("1000", model.MenuResourcePrefix+"/account", "read")
	m.addPermissionForRole("1000", model.ApiResourcePrefix+"/v1/menus", http.MethodGet)
	m.addPermissionForRole("1000", model.ApiResourcePrefix+"/v1/admin/user", http.MethodGet)
	m.addPermissionForRole("1000", model.ApiResourcePrefix+"/v1/admin/password", http.MethodPut)
	m.addPermissionForRole("1000", model.ApiResourcePrefix+"/v1/admin/security", http.MethodGet)
	m.addPermissionForRole("1000", model.ApiResourcePrefix+"/v1/admin/security", http.MethodPut)
	m.addPermissionForRole("1000", model.ApiResourcePrefix+"/v1/admin/mfa/setup", http.MethodPost)
	m.addPermissionForRole("1000", model.ApiResourcePrefix+"/v1/admin/mfa/enable", http.MethodPost)
	m.addPermissionForRole("1000", model.ApiResourcePrefix+"/v1/admin/mfa/disable", http.MethodPost)
	// 个人主页展示真实数据所需的只读接口
	m.addPermissionForRole("1000", model.ApiResourcePrefix+"/v1/student/classes/all", http.MethodGet)
	m.addPermissionForRole("1000", model.ApiResourcePrefix+"/v1/student/deductions", http.MethodGet)
	m.addPermissionForRole("1000", model.ApiResourcePrefix+"/v1/student/statistics", http.MethodGet)
	m.addPermissionForRole("1000", model.ApiResourcePrefix+"/v1/student/attendance/classes", http.MethodGet)
	m.addPermissionForRole("1000", model.ApiResourcePrefix+"/v1/student/attendance", http.MethodGet)
	m.addPermissionForRole("1000", model.ApiResourcePrefix+"/v1/student/attendance/summary", http.MethodGet)
	m.addPermissionForRole("1000", model.MenuResourcePrefix+"/account/api-keys", "read")
	m.addPermissionForRole("1000", model.ApiResourcePrefix+"/v1/admin/api-keys", http.MethodGet)
	m.addPermissionForRole("1000", model.ApiResourcePrefix+"/v1/admin/api-key", http.MethodPost)
	m.addPermissionForRole("1000", model.ApiResourcePrefix+"/v1/admin/api-key", http.MethodDelete)

	// 班级管理员角色：可访问学生管理、查课模式与个人主页，数据范围限制在其被分配的班级内
	studentMenus := []string{
		"/student", "/student/students", "/student/deductions", "/student/class", "/student/statistics",
		"/student/attendance", "/student/attendance-records",
		"/account", "/account/center", "/account/settings", "/account/api-keys",
	}
	for _, path := range studentMenus {
		m.addPermissionForRole("2000", model.MenuResourcePrefix+path, "read")
	}
	studentApis := [][2]string{
		{"/v1/menus", http.MethodGet},
		{"/v1/admin/user", http.MethodGet},
		{"/v1/admin/password", http.MethodPut},
		{"/v1/admin/security", http.MethodGet},
		{"/v1/admin/security", http.MethodPut},
		{"/v1/admin/mfa/setup", http.MethodPost},
		{"/v1/admin/mfa/enable", http.MethodPost},
		{"/v1/admin/mfa/disable", http.MethodPost},
		{"/v1/student/classes", http.MethodGet},
		{"/v1/student/divisions", http.MethodGet},
		{"/v1/student/classes/all", http.MethodGet},
		{"/v1/student/students", http.MethodGet},
		{"/v1/student/students", http.MethodDelete},
		{"/v1/student/student", http.MethodPost},
		{"/v1/student/student", http.MethodPut},
		{"/v1/student/student", http.MethodDelete},
		{"/v1/student/student/import", http.MethodPost},
		{"/v1/student/student/import/template", http.MethodGet},
		{"/v1/student/student/export", http.MethodGet},
		{"/v1/student/deductions", http.MethodGet},
		{"/v1/student/deductions", http.MethodDelete},
		{"/v1/student/deduction", http.MethodPost},
		{"/v1/student/deduction/batch", http.MethodPost},
		{"/v1/student/deduction", http.MethodDelete},
		{"/v1/student/deduction/export", http.MethodGet},
		{"/v1/student/statistics", http.MethodGet},
		{"/v1/student/attendance/classes", http.MethodGet},
		{"/v1/student/attendance/batch", http.MethodPost},
		{"/v1/student/attendance", http.MethodGet},
		{"/v1/student/attendance", http.MethodDelete},
		{"/v1/student/attendance/summary", http.MethodGet},
		{"/v1/student/attendance/export", http.MethodGet},
		{"/v1/admin/api-keys", http.MethodGet},
		{"/v1/admin/api-key", http.MethodPost},
		{"/v1/admin/api-key", http.MethodDelete},
		{"/v1/message", http.MethodGet},
		{"/v1/message", http.MethodPost},
		{"/v1/message", http.MethodDelete},
	}
	for _, item := range studentApis {
		m.addPermissionForRole("2000", model.ApiResourcePrefix+item[0], item[1])
	}

	return nil
}
func (m *MigrateServer) addPermissionForRole(role, resource, action string) {
	_, err := m.e.AddPermissionForUser(role, resource, action)
	if err != nil {
		m.log.Sugar().Info("为角色 %s 添加权限 %s:%s 失败: %v", role, resource, action, err)
		return
	}
	fmt.Printf("为角色 %s 添加权限: %s %s\n", role, resource, action)
}
func (m *MigrateServer) ensureApisData(ctx context.Context) error {
	initialApis := []model.Api{

		{Group: "基础API", Name: "获取用户菜单列表", Path: "/v1/menus", Method: http.MethodGet},
		{Group: "基础API", Name: "获取管理员信息", Path: "/v1/admin/user", Method: http.MethodGet},
		{Group: "基础API", Name: "修改当前用户密码", Path: "/v1/admin/password", Method: http.MethodPut},
		{Group: "用户模块", Name: "获取账号安全设置", Path: "/v1/admin/security", Method: http.MethodGet},
		{Group: "用户模块", Name: "更新账号安全设置", Path: "/v1/admin/security", Method: http.MethodPut},
		{Group: "用户模块", Name: "生成两步验证密钥", Path: "/v1/admin/mfa/setup", Method: http.MethodPost},
		{Group: "用户模块", Name: "开启两步验证", Path: "/v1/admin/mfa/enable", Method: http.MethodPost},
		{Group: "用户模块", Name: "关闭两步验证", Path: "/v1/admin/mfa/disable", Method: http.MethodPost},

		{Group: "菜单管理", Name: "获取管理菜单", Path: "/v1/admin/menus", Method: http.MethodGet},
		{Group: "菜单管理", Name: "创建菜单", Path: "/v1/admin/menu", Method: http.MethodPost},
		{Group: "菜单管理", Name: "更新菜单", Path: "/v1/admin/menu", Method: http.MethodPut},
		{Group: "菜单管理", Name: "删除菜单", Path: "/v1/admin/menu", Method: http.MethodDelete},

		{Group: "权限模块", Name: "获取用户权限", Path: "/v1/admin/user/permissions", Method: http.MethodGet},
		{Group: "权限模块", Name: "获取角色权限", Path: "/v1/admin/role/permissions", Method: http.MethodGet},
		{Group: "权限模块", Name: "更新角色权限", Path: "/v1/admin/role/permission", Method: http.MethodPut},
		{Group: "权限模块", Name: "获取角色列表", Path: "/v1/admin/roles", Method: http.MethodGet},
		{Group: "权限模块", Name: "创建角色", Path: "/v1/admin/role", Method: http.MethodPost},
		{Group: "权限模块", Name: "更新角色", Path: "/v1/admin/role", Method: http.MethodPut},
		{Group: "权限模块", Name: "删除角色", Path: "/v1/admin/role", Method: http.MethodDelete},

		{Group: "权限模块", Name: "获取管理员列表", Path: "/v1/admin/users", Method: http.MethodGet},
		{Group: "权限模块", Name: "更新管理员信息", Path: "/v1/admin/user", Method: http.MethodPut},
		{Group: "权限模块", Name: "创建管理员账号", Path: "/v1/admin/user", Method: http.MethodPost},
		{Group: "权限模块", Name: "删除管理员", Path: "/v1/admin/user", Method: http.MethodDelete},

		{Group: "权限模块", Name: "获取API列表", Path: "/v1/admin/apis", Method: http.MethodGet},
		{Group: "权限模块", Name: "创建API", Path: "/v1/admin/api", Method: http.MethodPost},
		{Group: "权限模块", Name: "更新API", Path: "/v1/admin/api", Method: http.MethodPut},
		{Group: "权限模块", Name: "删除API", Path: "/v1/admin/api", Method: http.MethodDelete},

		{Group: "学生管理", Name: "获取学部列表", Path: "/v1/student/divisions", Method: http.MethodGet},
		{Group: "学生管理", Name: "创建学部", Path: "/v1/student/division", Method: http.MethodPost},
		{Group: "学生管理", Name: "更新学部", Path: "/v1/student/division", Method: http.MethodPut},
		{Group: "学生管理", Name: "删除学部", Path: "/v1/student/division", Method: http.MethodDelete},
		{Group: "学生管理", Name: "批量分配班级到学部", Path: "/v1/student/division/classes", Method: http.MethodPut},
		{Group: "学生管理", Name: "获取班级列表", Path: "/v1/student/classes", Method: http.MethodGet},
		{Group: "学生管理", Name: "获取全部班级", Path: "/v1/student/classes/all", Method: http.MethodGet},
		{Group: "学生管理", Name: "创建班级", Path: "/v1/student/class", Method: http.MethodPost},
		{Group: "学生管理", Name: "更新班级", Path: "/v1/student/class", Method: http.MethodPut},
		{Group: "学生管理", Name: "删除班级", Path: "/v1/student/class", Method: http.MethodDelete},
		{Group: "学生管理", Name: "分配班级管理员", Path: "/v1/student/class/admins", Method: http.MethodPut},
		{Group: "学生管理", Name: "获取学生列表", Path: "/v1/student/students", Method: http.MethodGet},
		{Group: "学生管理", Name: "批量删除学生", Path: "/v1/student/students", Method: http.MethodDelete},
		{Group: "学生管理", Name: "创建学生", Path: "/v1/student/student", Method: http.MethodPost},
		{Group: "学生管理", Name: "更新学生", Path: "/v1/student/student", Method: http.MethodPut},
		{Group: "学生管理", Name: "删除学生", Path: "/v1/student/student", Method: http.MethodDelete},
		{Group: "学生管理", Name: "导入学生信息", Path: "/v1/student/student/import", Method: http.MethodPost},
		{Group: "学生管理", Name: "下载导入模板", Path: "/v1/student/student/import/template", Method: http.MethodGet},
		{Group: "学生管理", Name: "导出学生列表", Path: "/v1/student/student/export", Method: http.MethodGet},
		{Group: "学生管理", Name: "获取扣分记录", Path: "/v1/student/deductions", Method: http.MethodGet},
		{Group: "学生管理", Name: "批量删除扣分记录", Path: "/v1/student/deductions", Method: http.MethodDelete},
		{Group: "学生管理", Name: "新增扣分记录", Path: "/v1/student/deduction", Method: http.MethodPost},
		{Group: "学生管理", Name: "批量扣分", Path: "/v1/student/deduction/batch", Method: http.MethodPost},
		{Group: "学生管理", Name: "删除扣分记录", Path: "/v1/student/deduction", Method: http.MethodDelete},
		{Group: "学生管理", Name: "导出扣分记录", Path: "/v1/student/deduction/export", Method: http.MethodGet},
		{Group: "学生管理", Name: "获取扣分统计", Path: "/v1/student/statistics", Method: http.MethodGet},

		{Group: "学生管理", Name: "获取晚自习查课班级", Path: "/v1/student/attendance/classes", Method: http.MethodGet},
		{Group: "学生管理", Name: "提交晚自习查课", Path: "/v1/student/attendance/batch", Method: http.MethodPost},
		{Group: "学生管理", Name: "获取晚自习查课记录", Path: "/v1/student/attendance", Method: http.MethodGet},
		{Group: "学生管理", Name: "批量删除晚自习查课记录", Path: "/v1/student/attendance", Method: http.MethodDelete},
		{Group: "学生管理", Name: "导出查课记录报表", Path: "/v1/student/attendance/export", Method: http.MethodGet},
		{Group: "学生管理", Name: "获取晚自习查课汇总", Path: "/v1/student/attendance/summary", Method: http.MethodGet},

		{Group: "用户模块", Name: "获取我的API密钥", Path: "/v1/admin/api-keys", Method: http.MethodGet},
		{Group: "用户模块", Name: "创建我的API密钥", Path: "/v1/admin/api-key", Method: http.MethodPost},
		{Group: "用户模块", Name: "删除我的API密钥", Path: "/v1/admin/api-key", Method: http.MethodDelete},

		{Group: "学生管理", Name: "获取学生周报列表", Path: "/v1/admin/weekly-reports", Method: http.MethodGet},
		{Group: "学生管理", Name: "获取学生周报详情", Path: "/v1/admin/weekly-report", Method: http.MethodGet},
		{Group: "学生管理", Name: "生成学生周报", Path: "/v1/admin/weekly-report/generate", Method: http.MethodPost},
		{Group: "学生管理", Name: "删除学生周报", Path: "/v1/admin/weekly-report", Method: http.MethodDelete},

		{Group: "系统工具", Name: "获取消息列表", Path: "/v1/message", Method: http.MethodGet},
		{Group: "系统工具", Name: "新增消息", Path: "/v1/message", Method: http.MethodPost},
		{Group: "系统工具", Name: "删除消息", Path: "/v1/message", Method: http.MethodDelete},
		{Group: "系统工具", Name: "批量生成卡密", Path: "/v1/pinCode/add", Method: http.MethodPost},
		{Group: "系统工具", Name: "获取卡密列表", Path: "/v1/pinCode/list", Method: http.MethodGet},
		{Group: "系统工具", Name: "新建客户端记录", Path: "/v1/client/new", Method: http.MethodPost},
		{Group: "系统工具", Name: "获取系统信息", Path: "/v1/tools/system-info", Method: http.MethodGet},
	}

	var existing []model.Api
	if err := m.db.Find(&existing).Error; err != nil {
		return err
	}
	seen := make(map[string]struct{}, len(existing))
	for _, item := range existing {
		seen[item.Path+"|"+item.Method] = struct{}{}
	}
	missing := make([]model.Api, 0)
	for _, item := range initialApis {
		key := item.Path + "|" + item.Method
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		missing = append(missing, item)
	}
	if len(missing) == 0 {
		return nil
	}
	return m.db.Create(&missing).Error
}

// deprecatedMenuPaths 已下线的模板演示页面菜单，迁移/启动时会清理（含角色菜单权限）。
var deprecatedMenuPaths = []string{
	"/form", "/form/basic-form", "/form/step-form", "/form/advanced-form",
	"/link", "/link/iframe", "/link/antdv", "https://www.baidu.com",
	"/menu", "/menu/menu1", "/menu/menu2", "/menu/menu3", "/menu/menu3/menu1", "/menu/menu3/menu2",
	"/menu/menu4", "/menu/menu4/menu1", "/menu/menu4/menu2",
	"/exception", "/exception/403", "/exception/404", "/exception/500",
	"/result", "/result/success", "/result/fail",
	"/list", "/list/card-list", "/list/table-list", "/list/crud-table", "/list/basic-list",
	"/list/search-list", "/list/search-list/articles", "/list/search-list/projects", "/list/search-list/applications",
	"/profile", "/profile/basic", "/profile/advanced",
	"/dashboard/monitor", "/dashboard/workplace",
}

var deprecatedMenuSet = func() map[string]bool {
	set := make(map[string]bool, len(deprecatedMenuPaths))
	for _, path := range deprecatedMenuPaths {
		set[path] = true
	}
	return set
}()

// cleanupDeprecatedMenus 删除已下线的演示菜单及对应角色菜单权限，重复执行安全。
func (m *MigrateServer) cleanupDeprecatedMenus(ctx context.Context) error {
	if err := m.db.Where("path IN ?", deprecatedMenuPaths).Delete(&model.Menu{}).Error; err != nil {
		return err
	}
	for _, path := range deprecatedMenuPaths {
		if _, err := m.e.RemoveFilteredPolicy(1, model.MenuResourcePrefix+path, "read"); err != nil {
			m.log.Warn("remove deprecated menu policy failed", zap.String("path", path), zap.Error(err))
		}
	}
	return nil
}

// ensureMenuData 只插入缺失的默认菜单，已存在的菜单保持原样（不覆盖用户修改），且不再插入已下线的演示菜单。
func (m *MigrateServer) ensureMenuData(ctx context.Context) error {
	menuList := make([]v1.MenuDataItem, 0)
	err := json.Unmarshal([]byte(menuData), &menuList)
	if err != nil {
		m.log.Error("json.Unmarshal error", zap.Error(err))
		return err
	}
	var existing []model.Menu
	if err := m.db.Find(&existing).Error; err != nil {
		return err
	}
	ids := make(map[uint]struct{}, len(existing))
	paths := make(map[string]struct{}, len(existing))
	for _, item := range existing {
		ids[item.ID] = struct{}{}
		paths[item.Path] = struct{}{}
	}
	menuListDb := make([]model.Menu, 0)
	for _, item := range menuList {
		if deprecatedMenuSet[item.Path] {
			continue
		}
		if _, ok := paths[item.Path]; ok {
			continue
		}
		// 默认 ID 已被其它菜单占用时，退化为自增 ID 插入，避免新菜单丢失。
		menuID := item.ID
		if menuID != 0 {
			if _, ok := ids[uint(menuID)]; ok {
				menuID = 0
			}
		}
		if menuID != 0 {
			ids[uint(menuID)] = struct{}{}
		}
		paths[item.Path] = struct{}{}
		menuListDb = append(menuListDb, model.Menu{
			Model: gorm.Model{
				ID: menuID,
			},
			ParentID:   item.ParentID,
			Path:       item.Path,
			Title:      item.Title,
			Name:       item.Name,
			Component:  item.Component,
			Locale:     item.Locale,
			Weight:     item.Weight,
			Icon:       item.Icon,
			Redirect:   item.Redirect,
			URL:        item.URL,
			KeepAlive:  item.KeepAlive,
			HideInMenu: item.HideInMenu,
		})
	}
	if len(menuListDb) == 0 {
		return nil
	}
	return m.db.Create(&menuListDb).Error
}

var menuData = `[
 {
    "id": 18,
    "parentId": 15,
    "path": "/access/admin",
    "title": "管理员账号",
    "name": "accessAdmin",
    "component": "/access/admin",
    "locale": "menu.access.admin"
  },
  {
    "id": 2,
    "parentId": 0,
    "title": "数据总览",
    "icon": "DashboardOutlined",
    "component": "/dashboard/analysis",
    "path": "/dashboard/analysis",
    "name": "DashboardAnalysis",
    "keepAlive": true,
    "locale": "menu.dashboard.analysis",
    "weight": 2
  },
  {
    "id": 1,
    "parentId": 0,
    "title": "仪表盘",
    "icon": "DashboardOutlined",
    "component": "RouteView",
    "redirect": "/dashboard/analysis",
    "path": "/dashboard",
    "name": "Dashboard",
    "locale": "menu.dashboard"
  },
  {
    "id": 3,
    "parentId": 0,
    "title": "表单页",
    "icon": "FormOutlined",
    "component": "RouteView",
    "redirect": "/form/basic",
    "path": "/form",
    "name": "Form",
    "locale": "menu.form"
  },
  {
    "id": 5,
    "parentId": 0,
    "title": "链接",
    "icon": "LinkOutlined",
    "component": "RouteView",
    "redirect": "/link/iframe",
    "path": "/link",
    "name": "Link",
    "locale": "menu.link"
  },
  {
    "id": 6,
    "parentId": 5,
    "title": "AntDesign",
    "url": "https://ant.design/",
    "component": "Iframe",
    "path": "/link/iframe",
    "name": "LinkIframe",
    "keepAlive": true,
    "locale": "menu.link.iframe"
  },
  {
    "id": 7,
    "parentId": 5,
    "title": "AntDesignVue",
    "url": "https://antdv.com/",
    "component": "Iframe",
    "path": "/link/antdv",
    "name": "LinkAntdv",
    "keepAlive": true,
    "locale": "menu.link.antdv"
  },
  {
    "id": 8,
    "parentId": 5,
    "path": "https://www.baidu.com",
    "name": "LinkExternal",
    "title": "跳转百度",
    "locale": "menu.link.external"
  },
  {
    "id": 9,
    "parentId": 0,
    "title": "菜单",
    "icon": "BarsOutlined",
    "component": "RouteView",
    "path": "/menu",
    "redirect": "/menu/menu1",
    "name": "Menu",
    "locale": "menu.menu"
  },
  {
    "id": 10,
    "parentId": 9,
    "title": "菜单1",
    "component": "/menu/menu1",
    "path": "/menu/menu1",
    "name": "MenuMenu11",
    "keepAlive": true,
    "locale": "menu.menu.menu1"
  },
  {
    "id": 11,
    "parentId": 9,
    "title": "菜单2",
    "component": "/menu/menu2",
    "path": "/menu/menu2",
    "keepAlive": true,
    "locale": "menu.menu.menu2"
  },
  {
    "id": 12,
    "parentId": 9,
    "path": "/menu/menu3",
    "redirect": "/menu/menu3/menu1",
    "title": "菜单1-1",
    "component": "RouteView",
    "locale": "menu.menu.menu3"
  },
  {
    "id": 13,
    "parentId": 12,
    "path": "/menu/menu3/menu1",
    "component": "/menu/menu-1-1/menu1",
    "title": "菜单1-1-1",
    "keepAlive": true,
    "locale": "menu.menu3.menu1"
  },
  {
    "id": 14,
    "parentId": 12,
    "path": "/menu/menu3/menu2",
    "component": "/menu/menu-1-1/menu2",
    "title": "菜单1-1-2",
    "keepAlive": true,
    "locale": "menu.menu3.menu2"
  },
  {
    "id": 15,
    "path": "/access",
    "component": "RouteView",
    "redirect": "/access/common",
    "title": "权限模块",
    "name": "Access",
    "parentId": 0,
    "icon": "ClusterOutlined",
    "locale": "menu.access",
    "weight": 1
  },
  {
    "id": 51,
    "parentId": 15,
    "path": "/access/role",	
    "title": "角色管理",
    "name": "AccessRoles",
    "component": "/access/role",
    "locale": "menu.access.roles"
  },
{
    "id": 52,
    "parentId": 15,
    "path": "/access/menu",	
    "title": "菜单管理",
    "name": "AccessMenu",
    "component": "/access/menu",
    "locale": "menu.access.menus"
  },
{
    "id": 53,
    "parentId": 15,
    "path": "/access/api",	
    "title": "API管理",
    "name": "AccessAPI",
    "component": "/access/api",
    "locale": "menu.access.api"
  },
  {
    "id": 19,
    "parentId": 0,
    "title": "异常页",
    "icon": "WarningOutlined",
    "component": "RouteView",
    "redirect": "/exception/403",
    "path": "/exception",
    "name": "Exception",
    "locale": "menu.exception"
  },
  {
    "id": 20,
    "parentId": 19,
    "path": "/exception/403",
    "title": "403",
    "name": "403",
    "component": "/exception/403",
    "locale": "menu.exception.not-permission"
  },
  {
    "id": 21,
    "parentId": 19,
    "path": "/exception/404",
    "title": "404",
    "name": "404",
    "component": "/exception/404",
    "locale": "menu.exception.not-find"
  },
  {
    "id": 22,
    "parentId": 19,
    "path": "/exception/500",
    "title": "500",
    "name": "500",
    "component": "/exception/500",
    "locale": "menu.exception.server-error"
  },
  {
    "id": 23,
    "parentId": 0,
    "title": "结果页",
    "icon": "CheckCircleOutlined",
    "component": "RouteView",
    "redirect": "/result/success",
    "path": "/result",
    "name": "Result",
    "locale": "menu.result"
  },
  {
    "id": 24,
    "parentId": 23,
    "path": "/result/success",
    "title": "成功页",
    "name": "ResultSuccess",
    "component": "/result/success",
    "locale": "menu.result.success"
  },
  {
    "id": 25,
    "parentId": 23,
    "path": "/result/fail",
    "title": "失败页",
    "name": "ResultFail",
    "component": "/result/fail",
    "locale": "menu.result.fail"
  },
  {
    "id": 26,
    "parentId": 0,
    "title": "列表页",
    "icon": "TableOutlined",
    "component": "RouteView",
    "redirect": "/list/card-list",
    "path": "/list",
    "name": "List",
    "locale": "menu.list"
  },
  {
    "id": 27,
    "parentId": 26,
    "path": "/list/card-list",
    "title": "卡片列表",
    "name": "ListCard",
    "component": "/list/card-list",
    "locale": "menu.list.card-list"
  },
  {
    "id": 28,
    "parentId": 0,
    "title": "详情页",
    "icon": "ProfileOutlined",
    "component": "RouteView",
    "redirect": "/profile/basic",
    "path": "/profile",
    "name": "Profile",
    "locale": "menu.profile"
  },
  {
    "id": 29,
    "parentId": 28,
    "path": "/profile/basic",
    "title": "基础详情页",
    "name": "ProfileBasic",
    "component": "/profile/basic/index",
    "locale": "menu.profile.basic"
  },
  {
    "id": 30,
    "parentId": 26,
    "path": "/list/search-list",
    "title": "搜索列表",
    "name": "SearchList",
    "component": "/list/search-list",
    "locale": "menu.list.search-list"
  },
  {
    "id": 31,
    "parentId": 30,
    "path": "/list/search-list/articles",
    "title": "搜索列表（文章）",
    "name": "SearchListArticles",
    "component": "/list/search-list/articles",
    "locale": "menu.list.search-list.articles"
  },
  {
    "id": 32,
    "parentId": 30,
    "path": "/list/search-list/projects",
    "title": "搜索列表（项目）",
    "name": "SearchListProjects",
    "component": "/list/search-list/projects",
    "locale": "menu.list.search-list.projects"
  },
  {
    "id": 33,
    "parentId": 30,
    "path": "/list/search-list/applications",
    "title": "搜索列表（应用）",
    "name": "SearchListApplications",
    "component": "/list/search-list/applications",
    "locale": "menu.list.search-list.applications"
  },
  {
    "id": 34,
    "parentId": 26,
    "path": "/list/basic-list",
    "title": "标准列表",
    "name": "BasicCard",
    "component": "/list/basic-list",
    "locale": "menu.list.basic-list"
  },
  {
    "id": 35,
    "parentId": 28,
    "path": "/profile/advanced",
    "title": "高级详细页",
    "name": "ProfileAdvanced",
    "component": "/profile/advanced/index",
    "locale": "menu.profile.advanced"
  },
  {
    "id": 4,
    "parentId": 3,
    "title": "基础表单",
    "component": "/form/basic-form/index",
    "path": "/form/basic-form",
    "name": "FormBasic",
    "keepAlive": false,
    "locale": "menu.form.basic-form"
  },
  {
    "id": 36,
    "parentId": 0,
    "title": "个人页",
    "icon": "UserOutlined",
    "component": "RouteView",
    "redirect": "/account/center",
    "path": "/account",
    "name": "Account",
    "locale": "menu.account"
  },
  {
    "id": 37,
    "parentId": 36,
    "path": "/account/center",
    "title": "个人中心",
    "name": "AccountCenter",
    "component": "/account/center",
    "locale": "menu.account.center"
  },
  {
    "id": 38,
    "parentId": 36,
    "path": "/account/settings",
    "title": "个人设置",
    "name": "AccountSettings",
    "component": "/account/settings",
    "locale": "menu.account.settings"
  },
  {
    "id": 39,
    "parentId": 3,
    "title": "分步表单",
    "component": "/form/step-form/index",
    "path": "/form/step-form",
    "name": "FormStep",
    "keepAlive": false,
    "locale": "menu.form.step-form"
  },
  {
    "id": 40,
    "parentId": 3,
    "title": "高级表单",
    "component": "/form/advanced-form/index",
    "path": "/form/advanced-form",
    "name": "FormAdvanced",
    "keepAlive": false,
    "locale": "menu.form.advanced-form"
  },
  {
    "id": 41,
    "parentId": 26,
    "path": "/list/table-list",
    "title": "查询表格",
    "name": "ConsultTable",
    "component": "/list/table-list",
    "locale": "menu.list.consult-table"
  },
  {
    "id": 42,
    "parentId": 1,
    "title": "监控页",
    "component": "/dashboard/monitor",
    "path": "/dashboard/monitor",
    "name": "DashboardMonitor",
    "keepAlive": true,
    "locale": "menu.dashboard.monitor"
  },
  {
    "id": 43,
    "parentId": 1,
    "title": "工作台",
    "component": "/dashboard/workplace",
    "path": "/dashboard/workplace",
    "name": "DashboardWorkplace",
    "keepAlive": true,
    "locale": "menu.dashboard.workplace"
  },
  {
    "id": 44,
    "parentId": 26,
    "path": "/list/crud-table",
    "title": "增删改查表格",
    "name": "CrudTable",
    "component": "/list/crud-table",
    "locale": "menu.list.crud-table"
  },
  {
    "id": 45,
    "parentId": 9,
    "path": "/menu/menu4",
    "redirect": "/menu/menu4/menu1",
    "title": "菜单2-1",
    "component": "RouteView",
    "locale": "menu.menu.menu4"
  },
  {
    "id": 46,
    "parentId": 45,
    "path": "/menu/menu4/menu1",
    "component": "/menu/menu-2-1/menu1",
    "title": "菜单2-1-1",
    "keepAlive": true,
    "locale": "menu.menu4.menu1"
  },
  {
    "id": 47,
    "parentId": 45,
    "path": "/menu/menu4/menu2",
    "component": "/menu/menu-2-1/menu2",
    "title": "菜单2-1-2",
    "keepAlive": true,
    "locale": "menu.menu4.menu2"
  },
  {
    "id": 60,
    "parentId": 0,
    "title": "学生管理",
    "icon": "TeamOutlined",
    "component": "RouteView",
    "redirect": "/student/students",
    "path": "/student",
    "name": "Student",
    "weight": 3
  },
  {
    "id": 61,
    "parentId": 60,
    "path": "/student/students",
    "title": "学生列表",
    "name": "StudentList",
    "component": "/student/student"
  },
  {
    "id": 62,
    "parentId": 60,
    "path": "/student/deductions",
    "title": "扣分记录",
    "name": "StudentDeductions",
    "component": "/student/deduction"
  },
  {
    "id": 63,
    "parentId": 60,
    "path": "/student/class",
    "title": "班级管理",
    "name": "StudentClass",
    "component": "/student/class"
  },
  {
    "id": 64,
    "parentId": 60,
    "path": "/student/statistics",
    "title": "统计报表",
    "name": "StudentStatistics",
    "component": "/student/statistics"
  },
  {
    "id": 69,
    "parentId": 60,
    "path": "/student/attendance",
    "title": "查课模式",
    "name": "StudentAttendance",
    "component": "/student/attendance",
    "keepAlive": true
  },
  {
    "id": 70,
    "parentId": 60,
    "path": "/student/attendance-records",
    "title": "查课记录",
    "name": "StudentAttendanceRecords",
    "component": "/student/attendance-records"
  },
  {
    "id": 71,
    "parentId": 60,
    "path": "/student/weekly-reports",
    "title": "学生周报",
    "name": "StudentWeeklyReports",
    "component": "/student/weekly-reports"
  },
  {
    "id": 72,
    "parentId": 36,
    "path": "/account/api-keys",
    "title": "API 密钥",
    "name": "AccountApiKeys",
    "component": "/account/api-keys"
  },
  {
    "id": 73,
    "parentId": 60,
    "path": "/student/divisions",
    "title": "学部管理",
    "name": "StudentDivisions",
    "component": "/student/divisions"
  },
  {
    "id": 65,
    "parentId": 0,
    "title": "系统工具",
    "icon": "ToolOutlined",
    "component": "RouteView",
    "redirect": "/tools/system",
    "path": "/tools",
    "name": "Tools"
  },
  {
    "id": 66,
    "parentId": 65,
    "path": "/tools/system",
    "title": "系统信息",
    "name": "ToolsSystem",
    "component": "/tools/system"
  },
  {
    "id": 67,
    "parentId": 65,
    "path": "/tools/message",
    "title": "消息管理",
    "name": "ToolsMessage",
    "component": "/tools/message"
  },
  {
    "id": 68,
    "parentId": 65,
    "path": "/tools/pincode",
    "title": "卡密管理",
    "name": "ToolsPinCode",
    "component": "/tools/pincode"
  }
]`
