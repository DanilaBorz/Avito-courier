package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Open(ctx context.Context, dsn string, maxConns int32) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse dsn: %w", err)
	}
	if maxConns > 0 {
		cfg.MaxConns = maxConns
	}

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("open pool: %w", err)
	}

	for i := 1; i <= 3; i++ {
		pingErr := pool.Ping(ctx)
		if pingErr == nil {
			return pool, nil
		}

		if ctx.Err() != nil {
			pool.Close()
			return nil, fmt.Errorf("ping aborted: %w", ctx.Err())
		}

		if i < 3 {
			time.Sleep(500 * time.Millisecond)
		} else {
			pool.Close()
			return nil, fmt.Errorf("ping db failed after retries: %w", pingErr)
		}
	}

	return pool, nil
}
