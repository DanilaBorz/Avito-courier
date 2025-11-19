package courier

import (
	"context"
	"errors"
	"fmt"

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

func (r *Repository) GetCourier(ctx context.Context, id int64) (domain.Courier, error) {
	const q = `
SELECT id, name, phone, status, created_at, updated_at
FROM couriers
WHERE id = $1
`
	var c domain.Courier
	err := r.pool.QueryRow(ctx, q, id).
		Scan(&c.ID, &c.Name, &c.Phone, &c.Status, &c.CreatedAt, &c.UpdatedAt)
	if err == nil {
		return c, nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Courier{}, apperr.ErrNotFound
	}
	return domain.Courier{}, fmt.Errorf("courier repo: get by id=%d: %w", id, err)
}

func (r *Repository) ListCouriers(ctx context.Context) ([]domain.Courier, error) {
	const q = `
SELECT id, name, phone, status, created_at, updated_at
FROM couriers
ORDER BY id
`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("courier repo: list query: %w", err)
	}
	defer rows.Close()

	var res []domain.Courier
	for rows.Next() {
		var c domain.Courier
		if err := rows.Scan(&c.ID, &c.Name, &c.Phone, &c.Status, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, fmt.Errorf("courier repo: list scan row: %w", err)
		}
		res = append(res, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("courier repo: list rows err: %w", err)
	}
	return res, nil
}

func (r *Repository) CreateCourier(ctx context.Context, c *domain.Courier) error {
	const q = `
INSERT INTO couriers (name, phone, status)
VALUES ($1, $2, $3)
RETURNING id, created_at, updated_at;
`
	err := r.pool.QueryRow(ctx, q, c.Name, c.Phone, c.Status).
		Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
		return apperr.ErrConflict
	}
	return fmt.Errorf("courier repo: create: %w", err)
}

func (r *Repository) UpdateCourierPartial(
	ctx context.Context,
	id int64,
	name *string,
	phone *string,
	status *string,
) (*domain.Courier, error) {
	if name == nil && phone == nil && status == nil {
		return nil, apperr.ErrValidation
	}

	const q = `
UPDATE couriers
SET
	name       = COALESCE(NULLIF($2, ''), name),
	phone      = COALESCE(NULLIF($3, ''), phone),
	status     = COALESCE(NULLIF($4, ''), status),
	updated_at = now()
WHERE id = $1
RETURNING id, name, phone, status, created_at, updated_at
`

	var c domain.Courier
	err := r.pool.QueryRow(ctx, q, id, name, phone, status).
		Scan(&c.ID, &c.Name, &c.Phone, &c.Status, &c.CreatedAt, &c.UpdatedAt)
	if err == nil {
		return &c, nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperr.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
		return nil, apperr.ErrConflict
	}
	return nil, fmt.Errorf("courier repo: update id=%d: %w", id, err)
}
