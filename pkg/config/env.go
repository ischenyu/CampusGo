package config

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/viper"
)

const (
	vercelDefaultSQLiteDSN = "/tmp/campusgo/campusgo.db?_busy_timeout=5000"
	vercelDefaultLogFile   = "/tmp/campusgo/logs/server.log"
)

// IsVercel 判断当前进程是否运行在 Vercel 上。
// Vercel 在构建与运行时都会注入 VERCEL=1，同时提供 VERCEL_ENV / VERCEL_URL。
func IsVercel() bool {
	return os.Getenv("VERCEL") != "" ||
		os.Getenv("VERCEL_ENV") != "" ||
		os.Getenv("VERCEL_URL") != ""
}

// NewEnvConfig 完全基于环境变量构建配置，供 Vercel 等无配置文件的运行环境使用。
//
// 支持的主要环境变量见仓库根目录的 .env.example 与 README 的「部署到 Vercel」章节。
func NewEnvConfig() *viper.Viper {
	conf := viper.New()
	conf.Set("config.source", "env")

	// ---------- 基础环境 ----------
	appEnv := envString("APP_ENV")
	if appEnv == "" {
		switch strings.ToLower(envString("VERCEL_ENV")) {
		case "production":
			appEnv = "prod"
		case "preview", "development":
			appEnv = strings.ToLower(envString("VERCEL_ENV"))
		default:
			appEnv = "prod"
		}
	}
	if appEnv == "production" {
		appEnv = "prod"
	}
	conf.Set("env", appEnv)

	// ---------- HTTP ----------
	conf.Set("http.host", envStringDefault("0.0.0.0", "HTTP_HOST"))
	conf.Set("http.port", envInt(8000, "PORT", "HTTP_PORT"))

	// ---------- 安全 / 登录 ----------
	conf.Set("security.jwt.key", envString("JWT_SECRET", "JWT_KEY", "SECURITY_JWT_KEY"))
	conf.Set("security.api_sign.app_key", envString("API_SIGN_APP_KEY", "APP_KEY"))
	conf.Set("security.api_sign.app_security", envString("API_SIGN_APP_SECURITY", "APP_SECURITY"))
	conf.Set("security.captcha.enabled", envBool(true, "CAPTCHA_ENABLED"))
	conf.Set("security.captcha.expire", envInt(180, "CAPTCHA_EXPIRE"))
	conf.Set("security.limiter.enabled", envBool(false, "LIMITER_ENABLED"))
	conf.Set("security.limiter.rate", envFloat(20, "LIMITER_RATE"))

	// ---------- 数据库 ----------
	driver, dsn := resolveDatabase()
	conf.Set("data.db.user.driver", driver)
	conf.Set("data.db.user.dsn", dsn)
	conf.Set("data.db.user.debug", envBool(false, "DB_DEBUG", "DATABASE_DEBUG"))
	// Vercel 上每个实例都会建立连接池，默认值比本地小，避免耗尽数据库连接数。
	conf.Set("data.db.user.max_idle_conns", envInt(2, "DB_MAX_IDLE_CONNS"))
	conf.Set("data.db.user.max_open_conns", envInt(5, "DB_MAX_OPEN_CONNS"))
	conf.Set("data.db.user.conn_max_lifetime", envDuration(5*time.Minute, "DB_CONN_MAX_LIFETIME"))

	// ---------- 日志 ----------
	logFile := envString("LOG_FILE", "LOG_PATH")
	if logFile == "" {
		logFile = vercelDefaultLogFile
	}
	conf.Set("log.log_level", envStringDefault("info", "LOG_LEVEL"))
	conf.Set("log.encoding", envStringDefault("json", "LOG_ENCODING"))
	conf.Set("log.log_file_name", logFile)
	// /tmp 空间有限，Vercel 上使用更小的轮转阈值。
	conf.Set("log.max_backups", envInt(3, "LOG_MAX_BACKUPS"))
	conf.Set("log.max_age", envInt(3, "LOG_MAX_AGE"))
	conf.Set("log.max_size", envInt(100, "LOG_MAX_SIZE"))
	conf.Set("log.compress", envBool(true, "LOG_COMPRESS"))

	// ---------- 可选能力 ----------
	// Vercel 上默认不打包 GeoLite2 数据库；配置 GEOIP_MMDB_PATH 并随部署包含该文件后启用。
	conf.Set("data.geoip.mmdb_path", envString("GEOIP_MMDB_PATH", "MMDB_PATH"))
	conf.Set("data.s3.endpoint", envString("S3_ENDPOINT"))
	conf.Set("data.s3.access_point", envString("S3_ACCESS_POINT"))
	conf.Set("data.s3.access_key", envString("S3_ACCESS_KEY"))
	conf.Set("data.s3.secret_key", envString("S3_SECRET_KEY"))
	conf.Set("data.s3.bucket", envString("S3_BUCKET"))
	conf.Set("data.s3.region", envString("S3_REGION"))
	conf.Set("data.s3.disable_ssl", envBool(false, "S3_DISABLE_SSL"))
	conf.Set("data.redis.addr", envStringDefault("127.0.0.1:6379", "REDIS_ADDR"))
	conf.Set("data.redis.password", envString("REDIS_PASSWORD"))
	conf.Set("data.redis.db", envInt(0, "REDIS_DB"))
	conf.Set("data.redis.read_timeout", envDuration(200*time.Millisecond, "REDIS_READ_TIMEOUT"))
	conf.Set("data.redis.write_timeout", envDuration(200*time.Millisecond, "REDIS_WRITE_TIMEOUT"))

	// ---------- 启动行为 ----------
	// 启动时自动补齐表结构与默认数据（幂等）。首次部署必须开启；
	// 确认数据库已初始化后可设为 false 以加快冷启动。
	conf.Set("bootstrap.enabled", envBool(true, "BOOTSTRAP_ENABLED", "AUTO_MIGRATE"))

	return conf
}

// ValidateVercel 校验环境变量部署模式所需的关键配置，返回可读的错误信息。
// 触发条件：运行在 Vercel 上，或配置由环境变量提供（APP_CONF=env）。
func ValidateVercel(conf *viper.Viper) error {
	envDriven := IsVercel() || conf.GetString("config.source") == "env"
	if !envDriven {
		return nil
	}
	if strings.TrimSpace(conf.GetString("security.jwt.key")) == "" {
		return fmt.Errorf("环境变量部署模式需要设置 JWT_SECRET（用于签发登录令牌，请使用足够长的随机字符串）")
	}

	driver := strings.ToLower(strings.TrimSpace(conf.GetString("data.db.user.driver")))
	dsn := strings.TrimSpace(conf.GetString("data.db.user.dsn"))
	if driver != "sqlite" && dsn == "" {
		return fmt.Errorf("数据库 DSN 为空：请设置 DATABASE_URL / POSTGRES_URL / DB_DSN，或设置 DB_DRIVER=sqlite 使用临时数据库")
	}

	// Vercel 的运行目录不可持久化，生产环境必须使用外部数据库。
	production := conf.GetString("env") == "prod" || strings.EqualFold(strings.TrimSpace(os.Getenv("VERCEL_ENV")), "production")
	if production && !UsesPersistentDatabase(conf) && !envBool(false, "ALLOW_EPHEMERAL_DB") {
		return fmt.Errorf("生产环境需要持久化数据库：请设置 DATABASE_URL 或 POSTGRES_URL（推荐 Vercel Postgres / Neon）；仅用于演示时可设置 ALLOW_EPHEMERAL_DB=1 使用临时 SQLite（重启后数据丢失）")
	}
	return nil
}

// UsesPersistentDatabase 判断当前数据库连接是否落在持久化存储上。
func UsesPersistentDatabase(conf *viper.Viper) bool {
	switch strings.ToLower(strings.TrimSpace(conf.GetString("data.db.user.driver"))) {
	case "postgres", "mysql":
		return true
	default:
		return false
	}
}

func resolveDatabase() (driver, dsn string) {
	// 优先使用连接池地址，避免 Vercel 多实例耗尽数据库直连数。
	dsn = envString(
		"DB_DSN",
		"DATABASE_URL",
		"POSTGRES_URL",
		"POSTGRES_PRISMA_URL",
		"POSTGRES_URL_NON_POOLING",
	)
	driver = strings.ToLower(envString("DB_DRIVER", "DATABASE_DRIVER"))

	// 未直接提供 DSN 时，兼容 Vercel Postgres 拆分字段。
	if dsn == "" {
		if host := envString("POSTGRES_HOST"); host != "" {
			dsn = fmt.Sprintf(
				"host=%s port=%s user=%s password=%s dbname=%s sslmode=require",
				host,
				envStringDefault("5432", "POSTGRES_PORT"),
				envString("POSTGRES_USER"),
				envString("POSTGRES_PASSWORD"),
				envString("POSTGRES_DATABASE", "POSTGRES_DB"),
			)
			if driver == "" {
				driver = "postgres"
			}
		}
	}

	if driver == "" {
		driver = inferDatabaseDriver(dsn)
	}
	if dsn == "" {
		if driver == "" {
			driver = "sqlite"
		}
		if driver == "sqlite" {
			dsn = defaultSQLiteDSN()
		}
	}

	switch driver {
	case "sqlite":
		dsn = normalizeSQLiteDSN(dsn)
	case "mysql":
		dsn = normalizeMySQLDSN(dsn)
	case "postgres":
		dsn = normalizePostgresDSN(dsn)
	}
	return driver, dsn
}

func inferDatabaseDriver(dsn string) string {
	s := strings.ToLower(strings.TrimSpace(dsn))
	if s == "" {
		return ""
	}
	switch {
	case strings.HasPrefix(s, "postgres://"),
		strings.HasPrefix(s, "postgresql://"),
		strings.Contains(s, "host=") && strings.Contains(s, "dbname="):
		return "postgres"
	case strings.HasPrefix(s, "mysql://"),
		strings.Contains(s, "@tcp("):
		return "mysql"
	case strings.HasPrefix(s, "sqlite"),
		strings.HasSuffix(s, ".db"),
		strings.Contains(s, ".db?"),
		strings.HasSuffix(s, ".sqlite"),
		strings.Contains(s, ".sqlite?"),
		strings.HasPrefix(s, "file:"):
		return "sqlite"
	}
	// 未知形式的 DSN 按 Postgres 处理（Vercel Postgres / Neon 最常见）。
	return "postgres"
}

func defaultSQLiteDSN() string {
	if dir := envString("CAMPUSGO_DATA_DIR"); dir != "" {
		return filepath.Join(dir, "campusgo.db") + "?_busy_timeout=5000"
	}
	if IsVercel() {
		return vercelDefaultSQLiteDSN
	}
	return "storage/campusgo.db?_busy_timeout=5000"
}

// normalizePostgresDSN 清理 Prisma/Vercel 专用参数，避免 pgx 因不认识的参数拒绝连接。
func normalizePostgresDSN(dsn string) string {
	dsn = strings.TrimSpace(dsn)
	if !strings.HasPrefix(dsn, "postgres://") && !strings.HasPrefix(dsn, "postgresql://") {
		return dsn
	}
	u, err := url.Parse(dsn)
	if err != nil {
		return dsn
	}
	query := u.Query()
	for _, key := range []string{"pgbouncer", "connection_limit", "pool_timeout", "schema"} {
		query.Del(key)
	}
	u.RawQuery = query.Encode()
	return u.String()
}

func normalizeSQLiteDSN(dsn string) string {
	dsn = strings.TrimSpace(dsn)
	dsn = strings.TrimPrefix(dsn, "sqlite://")
	dsn = strings.TrimPrefix(dsn, "sqlite:")
	return dsn
}

// normalizeMySQLDSN 将 mysql://user:pass@host:port/db 形式转换为 go-sql-driver/mysql 需要的 DSN。
func normalizeMySQLDSN(dsn string) string {
	dsn = strings.TrimSpace(dsn)
	if !strings.HasPrefix(dsn, "mysql://") {
		return dsn
	}
	u, err := url.Parse(dsn)
	if err != nil {
		return dsn
	}
	user := ""
	if u.User != nil {
		user = u.User.Username()
		if password, ok := u.User.Password(); ok {
			user += ":" + password
		}
	}
	host := u.Host
	if host != "" && !strings.Contains(host, ":") {
		host += ":3306"
	}
	query := u.Query()
	if query.Get("parseTime") == "" {
		query.Set("parseTime", "true")
	}
	if query.Get("loc") == "" {
		query.Set("loc", "Local")
	}
	if query.Get("charset") == "" {
		query.Set("charset", "utf8mb4")
	}
	return fmt.Sprintf("%s@tcp(%s)%s?%s", user, host, u.Path, query.Encode())
}

// ---------- 环境变量读取辅助函数 ----------

func envString(keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			return value
		}
	}
	return ""
}

func envStringDefault(def string, keys ...string) string {
	if value := envString(keys...); value != "" {
		return value
	}
	return def
}

func envBool(def bool, keys ...string) bool {
	value := strings.ToLower(envString(keys...))
	switch value {
	case "":
		return def
	case "1", "true", "yes", "on", "y":
		return true
	case "0", "false", "no", "off", "n":
		return false
	default:
		fmt.Printf("ignore invalid boolean env %v=%q, use default %v\n", keys, value, def)
		return def
	}
}

func envInt(def int, keys ...string) int {
	value := envString(keys...)
	if value == "" {
		return def
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		fmt.Printf("ignore invalid integer env %v=%q, use default %d\n", keys, value, def)
		return def
	}
	return n
}

func envFloat(def float64, keys ...string) float64 {
	value := envString(keys...)
	if value == "" {
		return def
	}
	n, err := strconv.ParseFloat(value, 64)
	if err != nil {
		fmt.Printf("ignore invalid float env %v=%q, use default %v\n", keys, value, def)
		return def
	}
	return n
}

func envDuration(def time.Duration, keys ...string) time.Duration {
	value := envString(keys...)
	if value == "" {
		return def
	}
	if n, err := strconv.Atoi(value); err == nil {
		return time.Duration(n) * time.Second
	}
	d, err := time.ParseDuration(value)
	if err != nil {
		fmt.Printf("ignore invalid duration env %v=%q, use default %s\n", keys, value, def)
		return def
	}
	return d
}
