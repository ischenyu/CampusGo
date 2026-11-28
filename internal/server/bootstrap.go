package server

import (
	"context"
	"time"

	"github.com/casbin/casbin/v2"
	"github.com/ischenyu/CampusGo/pkg/log"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// RunBootstrap 在服务启动时同步表结构与缺失的默认菜单/接口/角色权限（幂等、非破坏性）。
// 这样即使部署时没有重新执行 cmd/migration，新增页面（如「学部管理」）也能自动出现在菜单中。
func RunBootstrap(ctx context.Context, db *gorm.DB, logger *log.Logger, e *casbin.SyncedEnforcer) error {
	start := time.Now()
	m := &MigrateServer{db: db, log: logger, e: e}
	if err := m.autoMigrate(ctx); err != nil {
		return err
	}
	// 首次部署（尤其是 Vercel 无独立迁移步骤）时创建默认 admin/user 账号。
	// 仅在账号不存在时创建，不会覆盖已有密码或资料。
	if err := m.ensureAdminUser(ctx); err != nil {
		return err
	}
	if err := m.cleanupDeprecatedMenus(ctx); err != nil {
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
	logger.Info("bootstrap sync success", zap.Duration("cost", time.Since(start)))
	return nil
}
