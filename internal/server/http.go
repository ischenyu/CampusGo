package server

import (
	nethttp "net/http"
	"strings"

	"github.com/casbin/casbin/v2"
	"github.com/didip/tollbooth/v7"
	"github.com/didip/tollbooth_gin"
	"github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"
	"github.com/ischenyu/CampusGo/docs"
	"github.com/ischenyu/CampusGo/internal/handler"
	"github.com/ischenyu/CampusGo/internal/middleware"
	"github.com/ischenyu/CampusGo/internal/repository"
	"github.com/ischenyu/CampusGo/pkg/jwt"
	"github.com/ischenyu/CampusGo/pkg/log"
	"github.com/ischenyu/CampusGo/pkg/server/http"
	"github.com/ischenyu/CampusGo/web"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/spf13/viper"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func NewHTTPServer(
	logger *log.Logger,
	conf *viper.Viper,
	jwt *jwt.JWT,
	e *casbin.SyncedEnforcer,
	adminHandler *handler.AdminHandler,
	captchaHandler *handler.CaptchaHandler,
	apiKeyHandler *handler.ApiKeyHandler,
	weeklyReportHandler *handler.WeeklyReportHandler,
	apiKeyRepository repository.ApiKeyRepository,
	userHandler *handler.UserHandler,
	classHandler *handler.ClassHandler,
	divisionHandler *handler.DivisionHandler,
	studentHandler *handler.StudentHandler,
	deductionHandler *handler.DeductionHandler,
	attendanceHandler *handler.AttendanceHandler,
	messageHandler *handler.MessageHandler,
	pinCodeHandler *handler.PinCodeHandler,
	starterHandler *handler.StarterHandler,
	toolsHandler *handler.ToolsHandler,
	healthHandler *handler.HealthHandler,
) *http.Server {
	if conf.GetString("env") == "prod" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}
	s := http.NewServer(
		gin.Default(),
		logger,
		http.WithServerHost(conf.GetString("http.host")),
		http.WithServerPort(conf.GetInt("http.port")),
	)
	// HTML 入口禁止缓存，避免浏览器长期使用旧的前端包（JS/CSS 文件名带哈希，可正常缓存）
	s.Use(func(c *gin.Context) {
		path := c.Request.URL.Path
		if path == "/" || path == "/index.html" || strings.HasSuffix(path, ".html") || strings.HasSuffix(path, "/_app.config.js") {
			c.Header("Cache-Control", "no-store, no-cache, must-revalidate")
			c.Header("Pragma", "no-cache")
			c.Header("Expires", "0")
		}
		c.Next()
	})
	// 设置前端静态资源
	s.Use(static.Serve("/", static.EmbedFolder(web.Assets(), "dist")))
	s.NoRoute(func(c *gin.Context) {
		c.Header("Cache-Control", "no-store, no-cache, must-revalidate")
		c.Header("Pragma", "no-cache")
		c.Header("Expires", "0")
		indexPageData, err := web.Assets().ReadFile("dist/index.html")
		if err != nil {
			c.String(nethttp.StatusNotFound, "404 page not found")
			return
		}
		c.Data(nethttp.StatusOK, "text/html; charset=utf-8", indexPageData)
	})
	// swagger doc
	docs.SwaggerInfo.BasePath = "/"
	s.GET("/swagger/*any", ginSwagger.WrapHandler(
		swaggerfiles.Handler,
		ginSwagger.DefaultModelsExpandDepth(-1),
		ginSwagger.PersistAuthorization(true),
	))
	// 健康检查与 Prometheus 指标
	s.GET("/healthCheck", healthHandler.Check)
	s.HEAD("/healthCheck", healthHandler.Check)
	s.GET("/metrics", gin.WrapH(promhttp.Handler()))

	s.Use(
		middleware.CORSMiddleware(),
		middleware.ResponseLogMiddleware(logger),
		middleware.RequestLogMiddleware(logger),
	)
	// 可选限流（默认关闭）
	if conf.GetBool("security.limiter.enabled") {
		rate := conf.GetFloat64("security.limiter.rate")
		if rate <= 0 {
			rate = 20
		}
		limiter := tollbooth.NewLimiter(rate, nil)
		limiter.SetMessage("请求过于频繁，请稍后再试")
		limiter.SetMessageContentType("application/json; charset=utf-8")
		s.Use(tollbooth_gin.LimitHandler(limiter))
	}

	v1 := s.Group("/v1")
	{
		// 无需登录的接口
		noAuthRouter := v1.Group("/")
		{
			noAuthRouter.POST("/login", adminHandler.Login)
			noAuthRouter.POST("/login/mfa", adminHandler.LoginMFA)
			noAuthRouter.GET("/captcha", captchaHandler.GetCaptcha)
			noAuthRouter.GET("/public/deductions", deductionHandler.GetPublicRecentDeductions)
			// 由 APIGo 迁移的公开接口
			noAuthRouter.POST("/pinCode/active", pinCodeHandler.PinCodeActivate)
			noAuthRouter.POST("/client/close", starterHandler.ClientClose)
			noAuthRouter.GET("/tools/ip", toolsHandler.CheckIP)
			noAuthRouter.GET("/tools/random-image", toolsHandler.RandomImage)
		}

		// 需要登录 + RBAC 的接口
		strictAuthRouter := v1.Group("/").Use(middleware.StrictAuth(jwt, logger, apiKeyRepository), middleware.AuthMiddleware(e))
		{
			strictAuthRouter.GET("/users", userHandler.GetUsers)

			// 个人 API 密钥
			strictAuthRouter.GET("/admin/api-keys", apiKeyHandler.GetApiKeys)
			strictAuthRouter.POST("/admin/api-key", apiKeyHandler.ApiKeyCreate)
			strictAuthRouter.DELETE("/admin/api-key", apiKeyHandler.ApiKeyDelete)

			// 学生周报（每周任务自动生成，超管可手动生成/查看）
			strictAuthRouter.GET("/admin/weekly-reports", weeklyReportHandler.GetWeeklyReports)
			strictAuthRouter.GET("/admin/weekly-report", weeklyReportHandler.GetWeeklyReport)
			strictAuthRouter.POST("/admin/weekly-report/generate", weeklyReportHandler.GenerateWeeklyReport)
			strictAuthRouter.DELETE("/admin/weekly-report", weeklyReportHandler.DeleteWeeklyReport)

			strictAuthRouter.GET("/menus", adminHandler.GetMenus)
			strictAuthRouter.GET("/admin/menus", adminHandler.GetAdminMenus)
			strictAuthRouter.POST("/admin/menu", adminHandler.MenuCreate)
			strictAuthRouter.PUT("/admin/menu", adminHandler.MenuUpdate)
			strictAuthRouter.DELETE("/admin/menu", adminHandler.MenuDelete)

			strictAuthRouter.GET("/admin/users", adminHandler.GetAdminUsers)
			strictAuthRouter.GET("/admin/user", adminHandler.GetAdminUser)
			strictAuthRouter.PUT("/admin/user", adminHandler.AdminUserUpdate)
			strictAuthRouter.POST("/admin/user", adminHandler.AdminUserCreate)
			strictAuthRouter.DELETE("/admin/user", adminHandler.AdminUserDelete)
			strictAuthRouter.PUT("/admin/password", adminHandler.ChangePassword)
			strictAuthRouter.GET("/admin/security", adminHandler.GetSecuritySettings)
			strictAuthRouter.PUT("/admin/security", adminHandler.UpdateSecuritySettings)
			strictAuthRouter.POST("/admin/mfa/setup", adminHandler.MFASetup)
			strictAuthRouter.POST("/admin/mfa/enable", adminHandler.MFAEnable)
			strictAuthRouter.POST("/admin/mfa/disable", adminHandler.MFADisable)
			strictAuthRouter.GET("/admin/user/permissions", adminHandler.GetUserPermissions)
			strictAuthRouter.GET("/admin/role/permissions", adminHandler.GetRolePermissions)
			strictAuthRouter.PUT("/admin/role/permission", adminHandler.UpdateRolePermission)
			strictAuthRouter.GET("/admin/roles", adminHandler.GetRoles)
			strictAuthRouter.POST("/admin/role", adminHandler.RoleCreate)
			strictAuthRouter.PUT("/admin/role", adminHandler.RoleUpdate)
			strictAuthRouter.DELETE("/admin/role", adminHandler.RoleDelete)

			strictAuthRouter.GET("/admin/apis", adminHandler.GetApis)
			strictAuthRouter.POST("/admin/api", adminHandler.ApiCreate)
			strictAuthRouter.PUT("/admin/api", adminHandler.ApiUpdate)
			strictAuthRouter.DELETE("/admin/api", adminHandler.ApiDelete)

			// 学生管理（多班级）
			strictAuthRouter.GET("/student/classes", classHandler.GetClasses)
			strictAuthRouter.GET("/student/classes/all", classHandler.GetAllClasses)
			strictAuthRouter.POST("/student/class", classHandler.ClassCreate)
			strictAuthRouter.PUT("/student/class", classHandler.ClassUpdate)
			strictAuthRouter.DELETE("/student/class", classHandler.ClassDelete)
			strictAuthRouter.PUT("/student/class/admins", classHandler.UpdateClassAdmins)

			// 学部管理
			strictAuthRouter.GET("/student/divisions", divisionHandler.GetDivisions)
			strictAuthRouter.POST("/student/division", divisionHandler.DivisionCreate)
			strictAuthRouter.PUT("/student/division", divisionHandler.DivisionUpdate)
			strictAuthRouter.DELETE("/student/division", divisionHandler.DivisionDelete)
			strictAuthRouter.PUT("/student/division/classes", divisionHandler.AssignClasses)

			strictAuthRouter.GET("/student/students", studentHandler.GetStudents)
			strictAuthRouter.DELETE("/student/students", studentHandler.BatchDeleteStudents)
			strictAuthRouter.POST("/student/student", studentHandler.StudentCreate)
			strictAuthRouter.PUT("/student/student", studentHandler.StudentUpdate)
			strictAuthRouter.DELETE("/student/student", studentHandler.StudentDelete)
			strictAuthRouter.POST("/student/student/import", studentHandler.ImportStudents)
			strictAuthRouter.GET("/student/student/import/template", studentHandler.ImportTemplate)
			strictAuthRouter.GET("/student/student/export", studentHandler.ExportStudents)

			strictAuthRouter.GET("/student/deductions", deductionHandler.GetDeductions)
			strictAuthRouter.DELETE("/student/deductions", deductionHandler.BatchDeleteDeductions)
			strictAuthRouter.POST("/student/deduction", deductionHandler.DeductionCreate)
			strictAuthRouter.POST("/student/deduction/batch", deductionHandler.DeductionBatchCreate)
			strictAuthRouter.DELETE("/student/deduction", deductionHandler.DeductionDelete)
			strictAuthRouter.GET("/student/deduction/export", deductionHandler.ExportDeductions)
			strictAuthRouter.GET("/student/statistics", deductionHandler.GetStatistics)

			// 查课模式（晚自习）
			strictAuthRouter.GET("/student/attendance/classes", attendanceHandler.GetAttendanceClasses)
			strictAuthRouter.POST("/student/attendance/batch", attendanceHandler.SubmitAttendance)
			strictAuthRouter.GET("/student/attendance", attendanceHandler.GetAttendances)
			strictAuthRouter.DELETE("/student/attendance", attendanceHandler.BatchDeleteAttendances)
			strictAuthRouter.GET("/student/attendance/summary", attendanceHandler.GetAttendanceSummary)
			strictAuthRouter.GET("/student/attendance/export", attendanceHandler.ExportAttendances)

			// 由 APIGo 迁移的功能
			strictAuthRouter.POST("/message", messageHandler.MessageCreate)
			strictAuthRouter.GET("/message", messageHandler.GetMessages)
			strictAuthRouter.DELETE("/message", messageHandler.MessageDelete)

			strictAuthRouter.POST("/pinCode/add", pinCodeHandler.PinCodeCreate)
			strictAuthRouter.GET("/pinCode/list", pinCodeHandler.GetPinCodes)

			strictAuthRouter.POST("/client/new", starterHandler.ClientNew)
			strictAuthRouter.GET("/tools/system-info", toolsHandler.SystemInfo)
		}
	}
	return s
}
