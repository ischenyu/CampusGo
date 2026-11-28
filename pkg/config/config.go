package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

// NewConfig 加载配置。
//
// 配置来源优先级：
//  1. APP_CONF=env：强制从环境变量读取（便于本地模拟 Vercel）；
//  2. APP_CONF=<文件路径>：显式指定的配置文件；
//  3. 检测到 Vercel 运行环境（VERCEL / VERCEL_ENV）：从环境变量读取；
//  4. 其他情况：读取 -conf 指定的 YAML 文件。
func NewConfig(p string) *viper.Viper {
	envConf := strings.TrimSpace(os.Getenv("APP_CONF"))

	var conf *viper.Viper
	switch {
	case strings.EqualFold(envConf, "env"):
		fmt.Println("load conf from environment variables (APP_CONF=env)")
		conf = NewEnvConfig()
	case envConf != "":
		if _, err := os.Stat(envConf); err != nil && (IsVercel() || hasDeploymentEnv()) {
			// Vercel 运行时可能没有上传 config/ 目录，此时回退到环境变量。
			fmt.Printf("config file %q not found, fall back to environment variables\n", envConf)
			conf = NewEnvConfig()
			break
		}
		fmt.Println("load conf file:", envConf)
		conf = getConfig(envConf)
	case IsVercel():
		// Vercel 的 Go 服务运行时只包含编译后的二进制，不包含 config/*.yml，
		// 因此默认从环境变量构建配置。
		fmt.Println("detected Vercel runtime, load conf from environment variables")
		conf = NewEnvConfig()
	default:
		if _, err := os.Stat(p); err != nil && (IsVercel() || hasDeploymentEnv()) {
			// 未显式提供 APP_CONF，且默认配置文件不存在时，允许仅通过环境变量部署。
			fmt.Printf("config file %q not found, fall back to environment variables\n", p)
			conf = NewEnvConfig()
			break
		}
		fmt.Println("load conf file:", p)
		conf = getConfig(p)
	}

	if conf.GetString("config.source") == "" {
		conf.Set("config.source", "file")
	}
	applyRuntimeOverrides(conf)
	return conf
}

// hasDeploymentEnv 判断是否提供了足以使用环境变量模式的部署配置。
// 用于在配置文件缺失时自动回退到环境变量（例如 Vercel 未暴露 VERCEL 变量的情况）。
func hasDeploymentEnv() bool {
	return envString("JWT_SECRET", "JWT_KEY", "SECURITY_JWT_KEY") != "" ||
		envString("DATABASE_URL", "DB_DSN", "POSTGRES_URL", "POSTGRES_URL_NON_POOLING", "POSTGRES_PRISMA_URL", "POSTGRES_HOST") != ""
}

func getConfig(path string) *viper.Viper {
	conf := viper.New()
	conf.SetConfigFile(path)
	err := conf.ReadInConfig()
	if err != nil {
		panic(err)
	}
	return conf
}

// applyRuntimeOverrides 应用与部署平台相关的运行时覆盖。
// PORT 是 Vercel 等平台注入的监听端口；HTTP_HOST 可覆盖监听地址。
func applyRuntimeOverrides(conf *viper.Viper) {
	if port := strings.TrimSpace(os.Getenv("PORT")); port != "" {
		if n, err := strconv.Atoi(port); err == nil && n > 0 && n <= 65535 {
			conf.Set("http.port", n)
		} else {
			fmt.Printf("ignore invalid PORT=%q\n", port)
		}
	}

	if !IsVercel() {
		return
	}

	// Vercel 的 Go 服务必须监听 0.0.0.0，不能使用 local.yml 中的 127.0.0.1。
	if host := strings.TrimSpace(os.Getenv("HTTP_HOST")); host != "" {
		conf.Set("http.host", host)
	} else {
		conf.Set("http.host", "0.0.0.0")
	}

	// 部署目录只读，日志需要写入 /tmp。
	if logFile := strings.TrimSpace(conf.GetString("log.log_file_name")); logFile != "" && !strings.HasPrefix(logFile, "/tmp/") {
		conf.Set("log.log_file_name", "/tmp/campusgo/logs/server.log")
	}

	// 若显式使用 YAML 配置且仍是 SQLite，把数据库文件也放到 /tmp，避免只读文件系统报错。
	// 生产环境仍应配置外部 PostgreSQL/MySQL（见 ValidateVercel）。
	if conf.GetString("data.db.user.driver") == "sqlite" {
		dsn := strings.TrimSpace(conf.GetString("data.db.user.dsn"))
		if dsn != "" && !strings.HasPrefix(dsn, "/tmp/") && !strings.HasPrefix(dsn, "file:/tmp/") {
			conf.Set("data.db.user.dsn", vercelDefaultSQLiteDSN)
		}
	}
}
