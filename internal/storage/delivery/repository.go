package delivery

import (
	"context"
	"errors"
	"fmt"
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

func (r *Repository) GetByOrderID(ctx context.Context, orderID string) (domain.Delivery, error) {
	const q = `
SELECT id, courier_id, order_id, assigned_at, deadline
FROM delivery
WHERE order_id = $1
`
	var d domain.Delivery
	err := r.pool.QueryRow(ctx, q, orderID).Scan(&d.ID, &d.CourierID, &d.OrderID, &d.AssignedAt, &d.Deadline)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Delivery{}, apperr.ErrNotFound
		}
		return domain.Delivery{}, fmt.Errorf("delivery repo: get by order: %w", err)
	}
	return d, nil
}

func (r *Repository) CreateDeliveryAndMarkBusy(ctx context.Context, courierID int64, orderID string, deadline time.Time) (domain.Delivery, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Delivery{}, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const lockQ = `
UPDATE couriers
SET status = 'busy'
WHERE id = $1 AND status = 'available'
RETURNING id
`
	var lockedID int64
	if err := tx.QueryRow(ctx, lockQ, courierID).Scan(&lockedID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Delivery{}, apperr.ErrConflict
		}
		return domain.Delivery{}, fmt.Errorf("lock courier: %w", err)
	}

	const insQ = `
INSERT INTO delivery (courier_id, order_id, deadline)
VALUES ($1, $2, $3)
RETURNING id, courier_id, order_id, assigned_at, deadline
`
	var d domain.Delivery
	if err := tx.QueryRow(ctx, insQ, courierID, orderID, deadline).
		Scan(&d.ID, &d.CourierID, &d.OrderID, &d.AssignedAt, &d.Deadline); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return domain.Delivery{}, apperr.ErrConflict
		}
		return domain.Delivery{}, fmt.Errorf("insert delivery: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Delivery{}, fmt.Errorf("commit: %w", err)
	}
	return d, nil
}

func (r *Repository) DeleteDeliveryAndMarkAvailable(ctx context.Context, orderID string) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const selQ = `SELECT courier_id FROM delivery WHERE order_id = $1`
	var courierID int64
	if err := tx.QueryRow(ctx, selQ, orderID).Scan(&courierID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, apperr.ErrNotFound
		}
		return 0, fmt.Errorf("select delivery: %w", err)
	}

	const delQ = `DELETE FROM delivery WHERE order_id = $1`
	if _, err := tx.Exec(ctx, delQ, orderID); err != nil {
		return 0, fmt.Errorf("delete delivery: %w", err)
	}

	const updQ = `
UPDATE couriers
SET status = 'available'
WHERE id = $1
`
	if _, err := tx.Exec(ctx, updQ, courierID); err != nil {
		return 0, fmt.Errorf("update courier status: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	return courierID, nil
}

func (r *Repository) CompleteDeliveryAndMarkAvailable(ctx context.Context, orderID string, completedAt time.Time) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const selQ = `
SELECT courier_id
FROM delivery
WHERE order_id = $1
FOR UPDATE
`
	var courierID int64
	if err := tx.QueryRow(ctx, selQ, orderID).Scan(&courierID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, apperr.ErrNotFound
		}
		return 0, fmt.Errorf("select delivery: %w", err)
	}

	const updQ = `
UPDATE couriers
SET status = 'available',
    updated_at = now()
WHERE id = $1
`
	if _, err := tx.Exec(ctx, updQ, courierID); err != nil {
		return 0, fmt.Errorf("update courier status: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	return courierID, nil
}

func (r *Repository) FindLeastLoadedAvailable(ctx context.Context, now time.Time) (domain.Courier, error) {
	const q = `
SELECT
	c.id,
	c.name,
	c.phone,
	c.status,
	c.transport_type,
	c.created_at,
	c.updated_at
FROM couriers c
WHERE c.status = 'available'
ORDER BY
	(
		SELECT COUNT(*)
		FROM delivery d
		WHERE d.courier_id = c.id
		  AND d.deadline < $1
	) ASC,
	c.id ASC
LIMIT 1
FOR UPDATE SKIP LOCKED
`

	var c domain.Courier
	err := r.pool.QueryRow(ctx, q, now).
		Scan(&c.ID, &c.Name, &c.Phone, &c.Status, &c.TransportType, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Courier{}, apperr.ErrNotFound
		}
		return domain.Courier{}, fmt.Errorf("courier repo: find least loaded available: %w", err)
	}
	return c, nil
}

func (r *Repository) ReleaseOverdueCouriers(ctx context.Context, now time.Time) (int64, error) {
	const q = `
UPDATE couriers c
SET status = 'available',
    updated_at = now()
FROM delivery d
WHERE d.courier_id = c.id
  AND c.status = 'busy'
  AND d.deadline < $1
`
	tag, err := r.pool.Exec(ctx, q, now)
	if err != nil {
		return 0, fmt.Errorf("release overdue couriers: %w", err)
	}
	return tag.RowsAffected(), nil
}
