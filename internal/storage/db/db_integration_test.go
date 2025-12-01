//go:build integration

package db

import (
	"context"
	"log"
	"os"
	"strings"
	"testing"
	"time"

	"service-courier/pkg/config"
)

var testDSN string

func TestMain(m *testing.M) {
	if err := os.Chdir("../../.."); err != nil {
		log.Printf("chdir to project root failed: %v", err)
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Printf("config.Load failed: %v", err)
		os.Exit(1)
	}

	testDSN = cfg.PGURL()

	code := m.Run()
	os.Exit(code)
}

func TestOpen_InvalidDSN(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err := Open(ctx, "!!!invalid-dsn!!!", 1)
	if err == nil {
		t.Fatal("expected error for invalid DSN, got nil")
	}
	if !strings.Contains(err.Error(), "parse dsn") {
		t.Fatalf("expected parse error, got %v", err)
	}
}

func TestOpen_Success(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	pool, err := Open(ctx, testDSN, 1)
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	defer pool.Close()

	var now time.Time
	if err := pool.QueryRow(ctx, `SELECT NOW()`).Scan(&now); err != nil {
		t.Fatalf("ping sanity query failed: %v", err)
	}
}

func TestOpen_UnreachableHost(t *testing.T) {
	dsn := "postgres://wrong:wrong@127.0.0.123:9999/qwerty?sslmode=disable"

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	pool, err := Open(ctx, dsn, 1)
	if err == nil {
		if pool != nil {
			pool.Close()
		}
		t.Fatal("expected error when connecting to unreachable host, got nil")
	}

	msg := err.Error()
	if !strings.Contains(msg, "ping db failed after retries") &&
		!strings.Contains(msg, "ping aborted") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestOpen_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := Open(ctx, testDSN, 1)
	if err == nil {
		t.Fatal("expected error due to context cancellation, got nil")
	}

	if !strings.Contains(err.Error(), "ping aborted") {
		t.Fatalf("unexpected error: %v", err)
	}
}
