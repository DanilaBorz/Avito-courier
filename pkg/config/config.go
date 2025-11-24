package config

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

type Config struct {
	Port                  string
	DBHost                string
	DBPort                string
	DBName                string
	DBUser                string
	DBPass                string
	DBSSLMode             string
	DeliveryCheckInterval time.Duration
}

func Load() (Config, error) {
	if err := loadDotEnv(".env"); err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not load .env: %v\n", err)
	}

	flagPort := flag.String("port", "", "TCP port to listen on (e.g. 3000)")
	flag.Parse()

	envPort := strings.TrimSpace(os.Getenv("PORT"))
	port := envPort
	if *flagPort != "" {
		port = *flagPort
	}
	if port == "" {
		port = "8080"
	}
	if _, err := fmt.Sscanf(port, "%d", new(int)); err != nil {
		return Config{}, fmt.Errorf("invalid port %q: %w", port, err)
	}

	cfg := Config{
		Port:                  port,
		DBHost:                getenvFirst([]string{"DB_HOST", "POSTGRES_HOST"}, "localhost"),
		DBPort:                getenvFirst([]string{"DB_PORT", "POSTGRES_PORT"}, "5432"),
		DBName:                getenvFirst([]string{"DB_NAME", "POSTGRES_DB"}, "test_db"),
		DBUser:                getenvFirst([]string{"DB_USER", "POSTGRES_USER"}, ""),
		DBPass:                getenvFirst([]string{"DB_PASSWORD", "POSTGRES_PASSWORD"}, ""),
		DBSSLMode:             getenvFirst([]string{"DB_SSLMODE", "POSTGRES_SSLMODE"}, "disable"),
		DeliveryCheckInterval: readDeliveryCheckInterval(),
	}

	return cfg, nil
}

func getenvFirst(keys []string, def string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return def
}

func loadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key := strings.TrimSpace(k)
		val := strings.Trim(strings.TrimSpace(v), `"`)

		if _, exists := os.LookupEnv(key); !exists {
			if err := os.Setenv(key, val); err != nil {
				fmt.Fprintf(os.Stderr, "warning: could not set env %q: %v\n", key, err)
			}
		}
	}
	return sc.Err()
}

func readDeliveryCheckInterval() time.Duration {
	const deftime = 10 * time.Second

	rawtime := strings.TrimSpace(os.Getenv("DELIVERY_CHECK_INTERVAL"))
	if rawtime == "" {
		return deftime
	}

	envtime, err := time.ParseDuration(rawtime)
	if err != nil || envtime <= 0 {
		fmt.Fprintf(os.Stderr, "warning: invalid DELIVERY_CHECK_INTERVAL=%q, using default %s\n", rawtime, deftime)
		return deftime
	}

	return envtime
}

func (c Config) PGURL() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.DBUser, c.DBPass, c.DBHost, c.DBPort, c.DBName, c.DBSSLMode,
	)
}
