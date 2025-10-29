// Package config загружает конфигурацию приложения.
package config

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Port string
}

func Load() (Config, error) {
	_ = loadDotEnv(".env")
	envPort := strings.TrimSpace(os.Getenv("PORT"))
	flagPort := flag.String("port", "", "TCP port to listen on")
	flag.Parse()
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
	return Config{Port: port}, nil
}

func loadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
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
			_ = os.Setenv(key, val)
		}
	}
	return sc.Err()
}
