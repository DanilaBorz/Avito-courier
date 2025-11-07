// Package storage comm
package storage

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"service-courier/internal/apperr"
	"service-courier/internal/domain"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func Open(ctx context.Context, dsn string, maxConns int32) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse dsn: %w", err)
	}
	if maxConns > 0 {
		cfg.MaxConns = maxConns
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("open pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping db: %w", err)
	}
	return pool, nil
}

func (r *Repository) GetCourier(ctx context.Context, id int64) (domain.Courier, error) {
	const q = `
SELECT id, name, phone, status, created_at, updated_at
FROM couriers
WHERE id = $1
`
	var c domain.Courier
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&c.ID, &c.Name, &c.Phone, &c.Status, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Courier{}, apperr.ErrNotFound
		}
		return domain.Courier{}, err
	}
	return c, nil
}

func (r *Repository) ListCouriers(ctx context.Context) ([]domain.Courier, error) {
	const q = `
SELECT id, name, phone, status, created_at, updated_at
FROM couriers
ORDER BY id
`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []domain.Courier
	for rows.Next() {
		var c domain.Courier
		if err := rows.Scan(&c.ID, &c.Name, &c.Phone, &c.Status, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		res = append(res, c)
	}
	return res, rows.Err()
}

func (r *Repository) CreateCourier(ctx context.Context, c *domain.Courier) error {
	const query = `
INSERT INTO couriers (name, phone, status)
VALUES ($1, $2, $3)
RETURNING id, created_at, updated_at;
`
	err := r.pool.QueryRow(ctx, query, c.Name, c.Phone, c.Status).
		Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return apperr.ErrConflict
		}
		return err
	}
	return nil
}

func (r *Repository) UpdateCourierPartial(
	ctx context.Context,
	id int64,
	name *string,
	phone *string,
	status *string,
) (*domain.Courier, error) {

	sets := make([]string, 0, 3)
	args := make([]any, 0, 4)
	i := 1

	if name != nil {
		sets = append(sets, fmt.Sprintf("name = $%d", i))
		args = append(args, *name)
		i++
	}
	if phone != nil {
		sets = append(sets, fmt.Sprintf("phone = $%d", i))
		args = append(args, *phone)
		i++
	}
	if status != nil {
		sets = append(sets, fmt.Sprintf("status = $%d", i))
		args = append(args, *status)
		i++
	}

	if len(sets) == 0 {
		return nil, fmt.Errorf("no fields to update")
	}

	args = append(args, id)

	q := fmt.Sprintf(`
UPDATE couriers
SET %s
WHERE id = $%d
RETURNING id, name, phone, status, created_at, updated_at
`, strings.Join(sets, ", "), i)

	var c domain.Courier
	row := r.pool.QueryRow(ctx, q, args...)
	if err := row.Scan(&c.ID, &c.Name, &c.Phone, &c.Status, &c.CreatedAt, &c.UpdatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperr.ErrNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return nil, apperr.ErrConflict
		}
		return nil, err
	}
	return &c, nil
}
