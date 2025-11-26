package config

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func withFlagSet(fn func()) {
	old := flag.CommandLine
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ContinueOnError)
	defer func() { flag.CommandLine = old }()
	fn()
}

func withEnv(key, value string, fn func()) {
	old, had := os.LookupEnv(key)
	if value == "" {
		_ = os.Unsetenv(key)
	} else {
		_ = os.Setenv(key, value)
	}
	defer func() {
		if had {
			_ = os.Setenv(key, old)
		} else {
			_ = os.Unsetenv(key)
		}
	}()
	fn()
}

func withEnvs(envs map[string]string, fn func()) {
	type prev struct {
		val string
		had bool
	}

	prevs := make(map[string]prev, len(envs))

	for k, v := range envs {
		val, had := os.LookupEnv(k)
		prevs[k] = prev{val: val, had: had}

		if v == "" {
			_ = os.Unsetenv(k)
		} else {
			_ = os.Setenv(k, v)
		}
	}

	defer func() {
		for k, p := range prevs {
			if p.had {
				_ = os.Setenv(k, p.val)
			} else {
				_ = os.Unsetenv(k)
			}
		}
	}()

	fn()
}

func Test_getenvFirst(t *testing.T) {
	withEnv("TEST_ENV1", "", func() {
		withEnv("TEST_ENV2", "", func() {
			got := getenvFirst([]string{"TEST_ENV1", "TEST_ENV2"}, "default")
			if got != "default" {
				t.Fatalf("expected default, got %q", got)
			}
		})
	})

	withEnv("TEST_ENV1", "", func() {
		withEnv("TEST_ENV2", " value2 ", func() {
			got := getenvFirst([]string{"TEST_ENV1", "TEST_ENV2"}, "default")
			if got != "value2" {
				t.Fatalf("expected trimmed value2, got %q", got)
			}
		})
	})
}

func Test_readDeliveryCheckInterval_DefaultWhenUnset(t *testing.T) {
	withEnv("DELIVERY_CHECK_INTERVAL", "", func() {
		d := readDeliveryCheckInterval()
		if d != 10*time.Second {
			t.Fatalf("expected default 10s, got %s", d)
		}
	})
}

func Test_readDeliveryCheckInterval_ValidValue(t *testing.T) {
	withEnv("DELIVERY_CHECK_INTERVAL", "2s", func() {
		d := readDeliveryCheckInterval()
		if d != 2*time.Second {
			t.Fatalf("expected 2s, got %s", d)
		}
	})
}

func Test_readDeliveryCheckInterval_InvalidOrNonPositiveUsesDefault(t *testing.T) {
	tests := []string{"abc", "0s", "-1s"}
	for _, val := range tests {
		val := val
		t.Run(val, func(t *testing.T) {
			withEnv("DELIVERY_CHECK_INTERVAL", val, func() {
				d := readDeliveryCheckInterval()
				if d != 10*time.Second {
					t.Fatalf("for %q expected default 10s, got %s", val, d)
				}
			})
		})
	}
}

func Test_loadDotEnv_SetsEnvIfNotExists(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env.test")

	content := "KEY1=value1\n" +
		" # comment\n" +
		"KEY2 = \" value2 \"\n" +
		"INVALID_LINE\n"

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp env: %v", err)
	}

	_ = os.Unsetenv("KEY1")
	_ = os.Unsetenv("KEY2")

	if err := loadDotEnv(path); err != nil {
		t.Fatalf("loadDotEnv returned error: %v", err)
	}

	if got := os.Getenv("KEY1"); got != "value1" {
		t.Fatalf("KEY1: expected %q, got %q", "value1", got)
	}
	if got := os.Getenv("KEY2"); got != " value2 " {
		t.Fatalf("KEY2: expected %q, got %q", " value2 ", got)
	}
}

func Test_Load_InvalidPortFromEnv(t *testing.T) {
	withFlagSet(func() {
		withEnvs(map[string]string{
			"PORT": "not-a-number",
		}, func() {
			os.Args = []string{"test"}
			_, err := Load()
			if err == nil {
				t.Fatal("expected error for invalid PORT, got nil")
			}
		})
	})
}

func TestConfig_PGURL(t *testing.T) {
	cfg := Config{
		DBHost:    "dbhost",
		DBPort:    "5432",
		DBName:    "dbname",
		DBUser:    "user",
		DBPass:    "pass",
		DBSSLMode: "disable",
	}

	got := cfg.PGURL()
	want := "postgres://user:pass@dbhost:5432/dbname?sslmode=disable"
	if got != want {
		t.Fatalf("PGURL: expected %q, got %q", want, got)
	}
}

func Test_Load_DefaultPortAndDBDefaults(t *testing.T) {
	withFlagSet(func() {
		withEnvs(map[string]string{
			"PORT": "",

			"DB_HOST":           "",
			"POSTGRES_HOST":     "",
			"DB_PORT":           "",
			"POSTGRES_PORT":     "",
			"DB_NAME":           "",
			"POSTGRES_DB":       "",
			"DB_USER":           "",
			"POSTGRES_USER":     "",
			"DB_PASSWORD":       "",
			"POSTGRES_PASSWORD": "",
			"DB_SSLMODE":        "",
			"POSTGRES_SSLMODE":  "",
		}, func() {
			os.Args = []string{"test"}

			cfg, err := Load()
			if err != nil {
				t.Fatalf("Load returned error: %v", err)
			}

			if cfg.Port != "8080" {
				t.Fatalf("expected default port 8080, got %q", cfg.Port)
			}
			if cfg.DBHost != "localhost" ||
				cfg.DBPort != "5432" ||
				cfg.DBName != "test_db" ||
				cfg.DBUser != "" ||
				cfg.DBPass != "" ||
				cfg.DBSSLMode != "disable" {
				t.Fatalf("unexpected DB defaults: %+v", cfg)
			}
		})
	})
}

func Test_Load_PortFlagOverridesEnv(t *testing.T) {
	withFlagSet(func() {
		withEnvs(map[string]string{
			"PORT": "1234",
		}, func() {
			os.Args = []string{"test", "-port", "9000"}

			cfg, err := Load()
			if err != nil {
				t.Fatalf("Load returned error: %v", err)
			}

			if cfg.Port != "9000" {
				t.Fatalf("expected port from flag 9000, got %q", cfg.Port)
			}
		})
	})
}

func Test_loadDotEnv_SetenvErrorLogsWarning(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env.bad")

	line := []byte{'B', 'A', 'D', 0, 'K', 'E', 'Y', '=', 'v', 'a', 'l', '\n'}
	if err := os.WriteFile(path, line, 0o600); err != nil {
		t.Fatalf("write temp env: %v", err)
	}

	if err := loadDotEnv(path); err != nil {
		t.Fatalf("loadDotEnv returned error: %v", err)
	}
}
