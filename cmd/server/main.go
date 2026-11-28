package main

import (
	"context"
	"flag"
	"fmt"
	// 内嵌时区数据库，保证 Vercel 等精简容器在设置 TZ=Asia/Shanghai 时可用。
	_ "time/tzdata"

	"github.com/ischenyu/CampusGo/cmd/server/wire"
	"github.com/ischenyu/CampusGo/pkg/config"
	"github.com/ischenyu/CampusGo/pkg/log"
	"go.uber.org/zap"
)

// @title           CampusGo API
// @version         1.0.0
// @description     CampusGo 校园管理后台 API
// @termsOfService  http://swagger.io/terms/
// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io
// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html
// @host      localhost:8000
// @securityDefinitions.apiKey Bearer
// @in header
// @name Authorization
// @externalDocs.description  OpenAPI
// @externalDocs.url          https://swagger.io/resources/open-api/
func main() {
	var envConf = flag.String("conf", "config/local.yml", "config path, eg: -conf ./config/local.yml")
	flag.Parse()
	conf := config.NewConfig(*envConf)

	logger := log.NewLog(conf)
	if err := config.ValidateVercel(conf); err != nil {
		logger.Fatal("invalid deployment configuration", zap.Error(err))
	}
	if conf.GetString("config.source") == "env" {
		logger.Info("configuration loaded from environment",
			zap.Bool("vercel", config.IsVercel()),
			zap.String("env", conf.GetString("env")),
			zap.String("db_driver", conf.GetString("data.db.user.driver")),
			zap.Int("port", conf.GetInt("http.port")),
		)
	}
	// 启动前同步表结构与默认菜单/接口/权限（幂等、不覆盖数据），确保新增页面（如学部管理）部署后自动可用。
	// 首次 Vercel 部署依赖这里建表并创建默认管理员；确认初始化完成后可用 BOOTSTRAP_ENABLED=false 关闭。
	if !conf.IsSet("bootstrap.enabled") || conf.GetBool("bootstrap.enabled") {
		if err := wire.NewBootstrap(conf, logger); err != nil {
			logger.Error("bootstrap sync failed", zap.Error(err))
		}
	} else {
		logger.Info("bootstrap sync skipped (bootstrap.enabled=false)")
	}

	app, cleanup, err := wire.NewWire(conf, logger)
	defer cleanup()
	if err != nil {
		panic(err)
	}
	logger.Info("server start", zap.String("host", fmt.Sprintf("http://%s:%d", conf.GetString("http.host"), conf.GetInt("http.port"))))
	logger.Info("docs addr", zap.String("addr", fmt.Sprintf("http://%s:%d/swagger/index.html", conf.GetString("http.host"), conf.GetInt("http.port"))))
	if err = app.Run(context.Background()); err != nil {
		panic(err)
	}
}
