package config

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Port                  string        `env:"PORT" env-default:"8080" validate:"required"`
	PprofEnabled          bool          `env:"PPROF_ENABLED" env-default:"false"`
	PprofAddr             string        `env:"PPROF_ADDR" env-default:"localhost:6060"`
	OrderServiceGRPCAddr  string        `env:"ORDER_SERVICE_GRPC_ADDR" env-default:"localhost:50051" validate:"required"`
	KafkaBrokers          string        `env:"KAFKA_BROKERS" env-default:"localhost:9093" validate:"required"`
	KafkaTopic            string        `env:"KAFKA_TOPIC" env-default:"order.status.changed" validate:"required"`
	KafkaGroupID          string        `env:"KAFKA_GROUP_ID" env-default:"service-courier" validate:"required"`
	DBHost                string        `env:"DB_HOST" env-default:"localhost" validate:"required"`
	DBPort                string        `env:"DB_PORT" env-default:"5432" validate:"required"`
	DBName                string        `env:"DB_NAME" env-default:"test_db" validate:"required"`
	DBUser                string        `env:"DB_USER"`
	DBPass                string        `env:"DB_PASSWORD"`
	DBSSLMode             string        `env:"DB_SSLMODE" env-default:"disable" validate:"required"`
	DeliveryCheckInterval time.Duration `env:"DELIVERY_CHECK_INTERVAL" env-default:"10s" validate:"required"`
	RateLimitRPS          float64       `env:"RATE_LIMIT_RPS" env-default:"5"`
	RateLimitBurst        int           `env:"RATE_LIMIT_BURST" env-default:"5"`
	GatewayMaxRetries     int           `env:"GATEWAY_MAX_RETRIES" env-default:"3"`
	GatewayRetryBaseDelay time.Duration `env:"GATEWAY_RETRY_BASE_DELAY" env-default:"100ms"`
}

func Load() (Config, error) {
	if err := loadDotEnv(".env"); err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not load .env: %v\n", err)
	}

	flagPort := flag.String("port", "", "TCP port to listen on (e.g. 3000)")
	flag.Parse()

	normalizeDBEnvAliases()

	var cfg Config
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return Config{}, fmt.Errorf("read env config: %w", err)
	}

	if *flagPort != "" {
		cfg.Port = strings.TrimSpace(*flagPort)
	}

	if _, err := fmt.Sscanf(cfg.Port, "%d", new(int)); err != nil {
		return Config{}, fmt.Errorf("invalid port %q: %w", cfg.Port, err)
	}

	validate := validator.New()
	if err := validate.Struct(&cfg); err != nil {
		return Config{}, fmt.Errorf("config validation : %w", err)
	}

	return cfg, nil
}

func normalizeDBEnvAliases() {
	copyIfEmpty("DB_HOST", "POSTGRES_HOST")
	copyIfEmpty("DB_PORT", "POSTGRES_PORT")
	copyIfEmpty("DB_NAME", "POSTGRES_DB")
	copyIfEmpty("DB_USER", "POSTGRES_USER")
	copyIfEmpty("DB_PASSWORD", "POSTGRES_PASSWORD")
	copyIfEmpty("DB_SSLMODE", "POSTGRES_SSLMODE")
}

func copyIfEmpty(target, source string) {
	if os.Getenv(target) == "" {
		if v := strings.TrimSpace(os.Getenv(source)); v != "" {
			_ = os.Setenv(target, v)
		}
	}
}

func loadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}

	defer func() {
		_ = f.Close()
	}()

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

func (c Config) PGURL() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.DBUser, c.DBPass, c.DBHost, c.DBPort, c.DBName, c.DBSSLMode,
	)
}
