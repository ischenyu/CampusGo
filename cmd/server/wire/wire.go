//go:build wireinject
// +build wireinject

package wire

import (
	"github.com/google/wire"
	"github.com/spf13/viper"
	"github.com/ischenyu/CampusGo/internal/handler"
	"github.com/ischenyu/CampusGo/internal/job"
	"github.com/ischenyu/CampusGo/internal/repository"
	"github.com/ischenyu/CampusGo/internal/server"
	"github.com/ischenyu/CampusGo/internal/service"
	"github.com/ischenyu/CampusGo/internal/task"
	"github.com/ischenyu/CampusGo/pkg/app"
	"github.com/ischenyu/CampusGo/pkg/jwt"
	"github.com/ischenyu/CampusGo/pkg/log"
	"github.com/ischenyu/CampusGo/pkg/server/http"
	"github.com/ischenyu/CampusGo/pkg/sid"
)

var repositorySet = wire.NewSet(
	repository.NewDB,
	//repository.NewRedis,
	repository.NewRepository,
	repository.NewTransaction,
	repository.NewUserRepository,
	repository.NewCasbinEnforcer,
	repository.NewAdminRepository,
	repository.NewClassRepository,
	repository.NewDivisionRepository,
	repository.NewStudentRepository,
	repository.NewDeductionRepository,
	repository.NewAttendanceRepository,
	repository.NewApiKeyRepository,
	repository.NewWeeklyReportRepository,
	repository.NewMessageRepository,
	repository.NewPinCodeRepository,
	repository.NewStarterRepository,
)

var serviceSet = wire.NewSet(
	service.NewService,
	service.NewUserService,
	service.NewAdminService,
	service.NewClassService,
	service.NewDivisionService,
	service.NewStudentService,
	service.NewDeductionService,
	service.NewAttendanceService,
	service.NewCaptchaService,
	service.NewApiKeyService,
	service.NewWeeklyReportService,
	service.NewMessageService,
	service.NewPinCodeService,
	service.NewStarterService,
	service.NewGeoIPService,
	service.NewS3Service,
	service.NewSystemService,
	service.NewHealthService,
)

var handlerSet = wire.NewSet(
	handler.NewHandler,
	handler.NewUserHandler,
	handler.NewAdminHandler,
	handler.NewClassHandler,
	handler.NewDivisionHandler,
	handler.NewStudentHandler,
	handler.NewDeductionHandler,
	handler.NewAttendanceHandler,
	handler.NewCaptchaHandler,
	handler.NewApiKeyHandler,
	handler.NewWeeklyReportHandler,
	handler.NewMessageHandler,
	handler.NewPinCodeHandler,
	handler.NewStarterHandler,
	handler.NewToolsHandler,
	handler.NewHealthHandler,
)

var jobSet = wire.NewSet(
	job.NewJob,
	job.NewUserJob,
)

var taskSet = wire.NewSet(
	task.NewTask,
	task.NewWeeklyReportTask,
)

var serverSet = wire.NewSet(
	server.NewHTTPServer,
	server.NewJobServer,
	server.NewTaskServer,
)

// build App
func newApp(
	httpServer *http.Server,
	jobServer *server.JobServer,
	taskServer *server.TaskServer,
) *app.App {
	return app.NewApp(
		app.WithServer(httpServer, jobServer, taskServer),
		app.WithName("campusgo"),
	)
}

func NewWire(*viper.Viper, *log.Logger) (*app.App, func(), error) {
	panic(wire.Build(
		repositorySet,
		serviceSet,
		handlerSet,
		jobSet,
		taskSet,
		serverSet,
		sid.NewSid,
		jwt.NewJwt,
		newApp,
	))
}
