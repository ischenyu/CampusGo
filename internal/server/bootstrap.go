package server

import (
	"context"
	"time"

	"github.com/casbin/casbin/v2"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"github.com/ischenyu/campus-go/pkg/log"
)

// RunBootstrap 在服务启动时同步表结构与缺失的默认菜单/接口/角色权限（幂等、非破坏性）。
// 这样即使部署时没有重新执行 cmd/migration，新增页面（如「学部管理」）也能自动出现在菜单中。
func RunBootstrap(ctx context.Context, db *gorm.DB, logger *log.Logger, e *casbin.SyncedEnforcer) error {
	start := time.Now()
	m := &MigrateServer{db: db, log: logger, e: e}
	if err := m.autoMigrate(ctx); err != nil {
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
