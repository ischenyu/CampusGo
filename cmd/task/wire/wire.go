//go:build wireinject
// +build wireinject

package wire

import (
	"github.com/google/wire"
	"github.com/spf13/viper"
	"github.com/ischenyu/CampusGo/internal/repository"
	"github.com/ischenyu/CampusGo/internal/server"
	"github.com/ischenyu/CampusGo/internal/service"
	"github.com/ischenyu/CampusGo/internal/task"
	"github.com/ischenyu/CampusGo/pkg/app"
	"github.com/ischenyu/CampusGo/pkg/jwt"
	"github.com/ischenyu/CampusGo/pkg/log"
	"github.com/ischenyu/CampusGo/pkg/sid"
)

var repositorySet = wire.NewSet(
	repository.NewDB,
	//repository.NewRedis,
	repository.NewRepository,
	repository.NewTransaction,
	repository.NewUserRepository,
	repository.NewCasbinEnforcer,
	repository.NewClassRepository,
	repository.NewAttendanceRepository,
	repository.NewDeductionRepository,
	repository.NewWeeklyReportRepository,
)

var serviceSet = wire.NewSet(
	service.NewService,
	service.NewWeeklyReportService,
)

var taskSet = wire.NewSet(
	task.NewTask,
	task.NewWeeklyReportTask,
)
var serverSet = wire.NewSet(
	server.NewTaskServer,
)

// build App
func newApp(
	task *server.TaskServer,
) *app.App {
	return app.NewApp(
		app.WithServer(task),
		app.WithName("campusgo-task"),
	)
}

func NewWire(*viper.Viper, *log.Logger) (*app.App, func(), error) {
	panic(wire.Build(
		repositorySet,
		serviceSet,
		taskSet,
		serverSet,
		newApp,
		sid.NewSid,
		jwt.NewJwt,
	))
}
