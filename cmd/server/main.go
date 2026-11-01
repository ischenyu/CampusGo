package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/ischenyu/campus-go/pkg/log"

	"go.uber.org/zap"
	"github.com/ischenyu/campus-go/cmd/server/wire"
	"github.com/ischenyu/campus-go/pkg/config"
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
	// 启动前同步表结构与默认菜单/接口/权限（幂等、不覆盖数据），确保新增页面（如学部管理）部署后自动可用。
	if err := wire.NewBootstrap(conf, logger); err != nil {
		logger.Error("bootstrap sync failed", zap.Error(err))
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
