package config

import (
	"strings"
	"testing"
)

var envKeys = []string{
	"VERCEL", "VERCEL_ENV", "VERCEL_URL", "APP_ENV", "APP_CONF", "PORT", "HTTP_HOST",
	"JWT_SECRET", "JWT_KEY", "SECURITY_JWT_KEY",
	"DATABASE_URL", "POSTGRES_URL", "POSTGRES_URL_NON_POOLING", "POSTGRES_PRISMA_URL",
	"POSTGRES_HOST", "POSTGRES_PORT", "POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_DATABASE", "POSTGRES_DB",
	"DB_DSN", "DB_DRIVER", "DATABASE_DRIVER", "DB_DEBUG", "DATABASE_DEBUG",
	"DB_MAX_IDLE_CONNS", "DB_MAX_OPEN_CONNS", "DB_CONN_MAX_LIFETIME",
	"CAMPUSGO_DATA_DIR", "ALLOW_EPHEMERAL_DB", "ADMIN_PASSWORD", "CAMPUSGO_DEFAULT_PASSWORD",
	"CAPTCHA_ENABLED", "CAPTCHA_EXPIRE", "BOOTSTRAP_ENABLED", "AUTO_MIGRATE",
	"LOG_FILE", "LOG_PATH", "LOG_LEVEL", "LOG_ENCODING",
}

func clearEnv(t *testing.T) {
	t.Helper()
	for _, key := range envKeys {
		t.Setenv(key, "")
	}
}

func TestNewEnvConfigOnVercel(t *testing.T) {
	clearEnv(t)
	t.Setenv("VERCEL", "1")
	t.Setenv("VERCEL_ENV", "production")
	t.Setenv("PORT", "4321")
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("DATABASE_URL", "postgres://user:pass@db.example.com:5432/campusgo?sslmode=require")

	conf := NewEnvConfig()

	if got := conf.GetString("env"); got != "prod" {
		t.Fatalf("env = %q, want prod", got)
	}
	if got := conf.GetString("http.host"); got != "0.0.0.0" {
		t.Fatalf("http.host = %q, want 0.0.0.0", got)
	}
	if got := conf.GetInt("http.port"); got != 4321 {
		t.Fatalf("http.port = %d, want 4321", got)
	}
	if got := conf.GetString("security.jwt.key"); got != "test-secret" {
		t.Fatalf("security.jwt.key = %q", got)
	}
	if got := conf.GetString("data.db.user.driver"); got != "postgres" {
		t.Fatalf("db driver = %q, want postgres", got)
	}
	if got := conf.GetString("data.db.user.dsn"); got != "postgres://user:pass@db.example.com:5432/campusgo?sslmode=require" {
		t.Fatalf("db dsn = %q", got)
	}
	if conf.GetBool("data.db.user.debug") {
		t.Fatal("db debug should be disabled on Vercel")
	}
	if got := conf.GetInt("data.db.user.max_open_conns"); got != 5 {
		t.Fatalf("max_open_conns = %d, want 5", got)
	}
	if got := conf.GetString("log.log_file_name"); got != vercelDefaultLogFile {
		t.Fatalf("log file = %q, want %q", got, vercelDefaultLogFile)
	}
	if err := ValidateVercel(conf); err != nil {
		t.Fatalf("ValidateVercel() = %v, want nil", err)
	}
}

func TestValidateVercelRequiresJWTSecret(t *testing.T) {
	clearEnv(t)
	t.Setenv("VERCEL", "1")
	t.Setenv("VERCEL_ENV", "production")
	t.Setenv("DATABASE_URL", "postgres://user:pass@db.example.com:5432/campusgo")

	conf := NewEnvConfig()
	err := ValidateVercel(conf)
	if err == nil || !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Fatalf("ValidateVercel() = %v, want JWT_SECRET error", err)
	}
}

func TestValidateVercelRequiresPersistentDBInProduction(t *testing.T) {
	clearEnv(t)
	t.Setenv("VERCEL", "1")
	t.Setenv("VERCEL_ENV", "production")
	t.Setenv("JWT_SECRET", "test-secret")

	conf := NewEnvConfig()
	if got := conf.GetString("data.db.user.driver"); got != "sqlite" {
		t.Fatalf("db driver = %q, want sqlite fallback", got)
	}
	err := ValidateVercel(conf)
	if err == nil || !strings.Contains(err.Error(), "持久化数据库") {
		t.Fatalf("ValidateVercel() = %v, want persistent database error", err)
	}

	// 预览环境允许临时 SQLite。
	t.Setenv("VERCEL_ENV", "preview")
	if err := ValidateVercel(NewEnvConfig()); err != nil {
		t.Fatalf("preview ValidateVercel() = %v, want nil", err)
	}

	// 显式允许演示模式。
	t.Setenv("VERCEL_ENV", "production")
	t.Setenv("ALLOW_EPHEMERAL_DB", "1")
	if err := ValidateVercel(NewEnvConfig()); err != nil {
		t.Fatalf("ALLOW_EPHEMERAL_DB ValidateVercel() = %v, want nil", err)
	}
}

func TestInferDatabaseDriver(t *testing.T) {
	cases := []struct {
		dsn  string
		want string
	}{
		{"postgres://u:p@host:5432/db", "postgres"},
		{"postgresql://u:p@host:5432/db", "postgres"},
		{"host=localhost user=gorm dbname=gorm port=5432", "postgres"},
		{"mysql://u:p@host:3306/db", "mysql"},
		{"u:p@tcp(127.0.0.1:3306)/db", "mysql"},
		{"storage/nunu-test.db?_busy_timeout=5000", "sqlite"},
		{"/tmp/campusgo/campusgo.db", "sqlite"},
		{"sqlite:///tmp/campusgo/campusgo.db", "sqlite"},
		{"", ""},
	}
	for _, c := range cases {
		if got := inferDatabaseDriver(c.dsn); got != c.want {
			t.Errorf("inferDatabaseDriver(%q) = %q, want %q", c.dsn, got, c.want)
		}
	}
}

func TestNormalizeMySQLDSN(t *testing.T) {
	got := normalizeMySQLDSN("mysql://user:pass@db.example.com:3306/campusgo")
	for _, want := range []string{"user:pass@tcp(db.example.com:3306)/campusgo?", "parseTime=true", "charset=utf8mb4"} {
		if !strings.Contains(got, want) {
			t.Fatalf("normalizeMySQLDSN() = %q, missing %q", got, want)
		}
	}
}

func TestNormalizePostgresDSN(t *testing.T) {
	got := normalizePostgresDSN("postgres://user:pass@db.example.com:5432/campusgo?sslmode=require&pgbouncer=true&connection_limit=1&schema=public")
	for _, unwanted := range []string{"pgbouncer=", "connection_limit=", "schema="} {
		if strings.Contains(got, unwanted) {
			t.Fatalf("normalizePostgresDSN() = %q, should not contain %q", got, unwanted)
		}
	}
	if !strings.Contains(got, "sslmode=require") {
		t.Fatalf("normalizePostgresDSN() = %q, should keep sslmode", got)
	}
}

func TestNewConfigUsesEnvOnVercel(t *testing.T) {
	clearEnv(t)
	t.Setenv("VERCEL", "1")
	t.Setenv("VERCEL_ENV", "production")
	t.Setenv("PORT", "9090")
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("DATABASE_URL", "postgres://user:pass@db.example.com:5432/campusgo")

	conf := NewConfig("config/local.yml")
	if got := conf.GetInt("http.port"); got != 9090 {
		t.Fatalf("http.port = %d, want 9090", got)
	}
	if got := conf.GetString("data.db.user.driver"); got != "postgres" {
		t.Fatalf("db driver = %q, want postgres", got)
	}
}

func TestNewConfigFallsBackToEnvWhenFileMissing(t *testing.T) {
	clearEnv(t)
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("DATABASE_URL", "postgres://user:pass@db.example.com:5432/campusgo")

	conf := NewConfig("config/definitely-not-exists.yml")
	if got := conf.GetString("config.source"); got != "env" {
		t.Fatalf("config.source = %q, want env", got)
	}
	if got := conf.GetString("data.db.user.driver"); got != "postgres" {
		t.Fatalf("db driver = %q, want postgres", got)
	}
}

func TestNewConfigEnvSentinel(t *testing.T) {
	clearEnv(t)
	t.Setenv("APP_CONF", "env")
	t.Setenv("PORT", "9191")
	t.Setenv("JWT_SECRET", "test-secret")

	conf := NewConfig("config/local.yml")
	if got := conf.GetInt("http.port"); got != 9191 {
		t.Fatalf("http.port = %d, want 9191", got)
	}
	if got := conf.GetString("security.jwt.key"); got != "test-secret" {
		t.Fatalf("security.jwt.key = %q", got)
	}
}
