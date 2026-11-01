package wire

import (
	"context"

	"github.com/spf13/viper"
	"github.com/ischenyu/campus-go/internal/repository"
	"github.com/ischenyu/campus-go/internal/server"
	"github.com/ischenyu/campus-go/pkg/log"
)

// NewBootstrap 服务启动前同步数据库表结构与缺失的默认菜单/接口/权限。
// 与 cmd/migration 使用同一套幂等逻辑，不会覆盖已有数据。
func NewBootstrap(conf *viper.Viper, logger *log.Logger) error {
	db := repository.NewDB(conf, logger)
	if sqlDB, err := db.DB(); err == nil {
		defer sqlDB.Close()
	}
	e := repository.NewCasbinEnforcer(conf, logger, db)
	return server.RunBootstrap(context.Background(), db, logger, e)
}
