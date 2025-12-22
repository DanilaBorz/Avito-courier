package config

import (
	"flag"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestConfig_PGURL(t *testing.T) {
	cfg := Config{
		DBHost:    "db.example.com",
		DBPort:    "15432",
		DBName:    "mydb",
		DBUser:    "user",
		DBPass:    "pass",
		DBSSLMode: "require",
	}

	url := cfg.PGURL()

	require.Equal(
		t,
		"postgres://user:pass@db.example.com:15432/mydb?sslmode=require",
		url,
	)
}

func TestCopyIfEmpty(t *testing.T) {
	t.Setenv("SOURCE_VAR", "  value-from-source  ")
	t.Setenv("TARGET_VAR", "")

	copyIfEmpty("TARGET_VAR", "SOURCE_VAR")

	require.Equal(t, "value-from-source", os.Getenv("TARGET_VAR"))

	t.Setenv("SOURCE_VAR2", "new-value")
	t.Setenv("TARGET_VAR2", "existing")

	copyIfEmpty("TARGET_VAR2", "SOURCE_VAR2")

	require.Equal(t, "existing", os.Getenv("TARGET_VAR2"))
}

func TestNormalizeDBEnvAliases(t *testing.T) {
	t.Setenv("POSTGRES_HOST", "pg-host")
	t.Setenv("POSTGRES_PORT", "15432")
	t.Setenv("POSTGRES_DB", "pgdb")
	t.Setenv("POSTGRES_USER", "pguser")
	t.Setenv("POSTGRES_PASSWORD", "pgpass")
	t.Setenv("POSTGRES_SSLMODE", "require")

	normalizeDBEnvAliases()

	require.Equal(t, "pg-host", os.Getenv("DB_HOST"))
	require.Equal(t, "15432", os.Getenv("DB_PORT"))
	require.Equal(t, "pgdb", os.Getenv("DB_NAME"))
	require.Equal(t, "pguser", os.Getenv("DB_USER"))
	require.Equal(t, "pgpass", os.Getenv("DB_PASSWORD"))
	require.Equal(t, "require", os.Getenv("DB_SSLMODE"))

	t.Setenv("DB_HOST", "direct-host")
	t.Setenv("POSTGRES_HOST", "should-not-overwrite")

	normalizeDBEnvAliases()

	require.Equal(t, "direct-host", os.Getenv("DB_HOST"))
}

func TestLoadDotEnv_Success(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")

	content := `
# comment
EMPTY_LINE=

FOO=bar
BAR = baz
QUOTED="with spaces"
# уже существующие не должны перезаписываться
EXISTING=from-env
BAD_LINE_NO_EQ
`

	require.NoError(t, os.WriteFile(envPath, []byte(content), 0o644))

	t.Setenv("EXISTING", "from-env")

	err := loadDotEnv(envPath)
	require.NoError(t, err)

	require.Equal(t, "bar", os.Getenv("FOO"))
	require.Equal(t, "baz", os.Getenv("BAR"))
	require.Equal(t, "with spaces", os.Getenv("QUOTED"))
	require.Equal(t, "from-env", os.Getenv("EXISTING"))
}

func TestLoadDotEnv_FileNotFound(t *testing.T) {
	err := loadDotEnv("this-file-does-not-exist.env")
	require.Error(t, err)
}

func resetFlags() {
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ContinueOnError)
	flag.CommandLine.SetOutput(io.Discard)
}

func TestLoad_OK_WithAliases(t *testing.T) {
	resetFlags()
	os.Args = []string{"test"}

	t.Setenv("POSTGRES_HOST", "pg-host")
	t.Setenv("POSTGRES_PORT", "15432")
	t.Setenv("POSTGRES_DB", "pgdb")
	t.Setenv("POSTGRES_USER", "pguser")
	t.Setenv("POSTGRES_PASSWORD", "pgpass")
	t.Setenv("POSTGRES_SSLMODE", "require")

	cfg, err := Load()
	require.NoError(t, err)

	require.Equal(t, "8080", cfg.Port)
	require.Equal(t, "localhost:50051", cfg.OrderServiceGRPCAddr)
	require.Equal(t, "pg-host", cfg.DBHost)
	require.Equal(t, "15432", cfg.DBPort)
	require.Equal(t, "pgdb", cfg.DBName)
	require.Equal(t, "pguser", cfg.DBUser)
	require.Equal(t, "pgpass", cfg.DBPass)
	require.Equal(t, "require", cfg.DBSSLMode)
	require.Equal(t, 10*time.Second, cfg.DeliveryCheckInterval)
}

func TestLoad_FlagPortOverridesEnv(t *testing.T) {
	resetFlags()
	os.Args = []string{"test", "-port=9001"}

	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_NAME", "test_db")
	t.Setenv("DB_USER", "user")
	t.Setenv("DB_PASSWORD", "pass")
	t.Setenv("DB_SSLMODE", "disable")
	t.Setenv("PORT", "8080")

	cfg, err := Load()
	require.NoError(t, err)

	require.Equal(t, "9001", cfg.Port)
}

func TestLoad_InvalidPort(t *testing.T) {
	resetFlags()
	os.Args = []string{"test"}

	t.Setenv("PORT", "not-a-number")

	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_NAME", "test_db")
	t.Setenv("DB_USER", "user")
	t.Setenv("DB_PASSWORD", "pass")
	t.Setenv("DB_SSLMODE", "disable")

	cfg, err := Load()
	require.Error(t, err)
	require.Contains(t, err.Error(), "invalid port")
	require.Equal(t, Config{}, cfg)
}

func TestLoad_ReadEnvError(t *testing.T) {
	resetFlags()
	os.Args = []string{"test"}

	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_NAME", "test_db")
	t.Setenv("DB_USER", "user")
	t.Setenv("DB_PASSWORD", "pass")
	t.Setenv("DB_SSLMODE", "disable")

	t.Setenv("DELIVERY_CHECK_INTERVAL", "not-a-duration")

	cfg, err := Load()
	require.Error(t, err)
	require.Contains(t, err.Error(), "read env config")
	require.Equal(t, Config{}, cfg)
}

func TestLoadDotEnv_EmptyKeyWarning(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")

	content := `=value`

	require.NoError(t, os.WriteFile(envPath, []byte(content), 0o644))

	err := loadDotEnv(envPath)
	require.NoError(t, err)
}

func TestLoad_ValidationFailed(t *testing.T) {
	resetFlags()
	os.Args = []string{"test"}

	t.Setenv("KAFKA_TOPIC", "") 

	cfg, err := Load()

	require.Error(t, err)
	require.Contains(t, err.Error(), "config validation :")
	require.Equal(t, Config{}, cfg)
}
