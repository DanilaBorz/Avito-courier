//go:build integration

package courier

import (
	"context"
	"errors"
	"log"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"service-courier/internal/apperr"
	"service-courier/internal/domain"
	"service-courier/internal/storage/db"
	"service-courier/pkg/config"
)

var testPool *pgxpool.Pool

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

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := db.Open(ctx, cfg.PGURL(), 1)
	if err != nil {
		log.Printf("db.Open failed: %v", err)
		os.Exit(1)
	}
	testPool = pool

	code := m.Run()

	ctxClean, cancelClean := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelClean()
	if _, err := testPool.Exec(ctxClean, `TRUNCATE TABLE delivery, couriers RESTART IDENTITY CASCADE`); err != nil {
		log.Printf("final truncate failed: %v", err)
	}

	pool.Close()
	os.Exit(code)
}

func truncateTables(t *testing.T) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := testPool.Exec(ctx, `TRUNCATE TABLE delivery, couriers RESTART IDENTITY CASCADE`)
	if err != nil {
		t.Fatalf("truncate tables: %v", err)
	}
}

func insertCourierRaw(t *testing.T, name, phone, status, transportType string) int64 {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	const q = `
INSERT INTO couriers (name, phone, status, transport_type)
VALUES ($1, $2, $3, $4)
RETURNING id
`
	var id int64
	if err := testPool.QueryRow(ctx, q, name, phone, status, transportType).Scan(&id); err != nil {
		t.Fatalf("insert courier: %v", err)
	}
	return id
}

func insertDeliveryRaw(t *testing.T, courierID int64, orderID string, assignedAt, deadline time.Time) int64 {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	const q = `
INSERT INTO delivery (courier_id, order_id, assigned_at, deadline)
VALUES ($1, $2, $3, $4)
RETURNING id
`
	var id int64
	if err := testPool.QueryRow(ctx, q, courierID, orderID, assignedAt, deadline).Scan(&id); err != nil {
		t.Fatalf("insert delivery: %v", err)
	}
	return id
}

func newBrokenRepo(t *testing.T) *Repository {
	t.Helper()

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, "postgres://baduser:badpass@127.0.0.1:1/bad?sslmode=disable")
	if err != nil {
		t.Fatalf("pgxpool.New: %v", err)
	}
	t.Cleanup(func() { pool.Close() })

	return NewRepository(pool)
}

func TestRepository_CreateCourier_Success(t *testing.T) {
	truncateTables(t)

	ctx := context.Background()
	repo := NewRepository(testPool)

	c := &domain.Courier{
		Name:          "Антон",
		Phone:         "+79990000011",
		Status:        "available",
		TransportType: domain.TransportScooter,
	}

	if err := repo.CreateCourier(ctx, c); err != nil {
		t.Fatalf("CreateCourier unexpected error: %v", err)
	}
	if c.ID == 0 {
		t.Fatalf("expected courier ID to be set, got 0")
	}

	var name, phone, status, transportType string
	err := testPool.QueryRow(ctx,
		`SELECT name, phone, status, transport_type FROM couriers WHERE id = $1`,
		c.ID,
	).Scan(&name, &phone, &status, &transportType)
	if err != nil {
		t.Fatalf("select courier: %v", err)
	}
	if name != c.Name || phone != c.Phone || status != c.Status || transportType != string(c.TransportType) {
		t.Fatalf("unexpected row in DB: name=%q phone=%q status=%q transport=%q",
			name, phone, status, transportType)
	}
}

func TestRepository_CreateCourier_DuplicatePhone_Conflict(t *testing.T) {
	truncateTables(t)

	ctx := context.Background()
	repo := NewRepository(testPool)

	first := &domain.Courier{
		Name:          "Первый",
		Phone:         "+79990000011",
		Status:        "available",
		TransportType: domain.TransportCar,
	}
	if err := repo.CreateCourier(ctx, first); err != nil {
		t.Fatalf("first CreateCourier failed: %v", err)
	}

	second := &domain.Courier{
		Name:          "Второй",
		Phone:         "+79990000011",
		Status:        "available",
		TransportType: domain.TransportScooter,
	}
	err := repo.CreateCourier(ctx, second)
	if !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("expected ErrConflict on duplicate phone, got %v", err)
	}
}

func TestRepository_GetCourier_Found(t *testing.T) {
	truncateTables(t)

	ctx := context.Background()
	repo := NewRepository(testPool)

	id := insertCourierRaw(t, "Антон", "+79990000011", "available", "scooter")

	got, err := repo.GetCourier(ctx, id)
	if err != nil {
		t.Fatalf("GetCourier unexpected error: %v", err)
	}
	if got.ID != id {
		t.Fatalf("expected ID %d, got %d", id, got.ID)
	}
	if got.Name != "Антон" || got.Phone != "+79990000011" {
		t.Fatalf("unexpected courier: %+v", got)
	}
}

func TestRepository_GetCourier_NotFound(t *testing.T) {
	truncateTables(t)

	ctx := context.Background()
	repo := NewRepository(testPool)

	_, err := repo.GetCourier(ctx, 123)
	if !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestRepository_ListCouriers_Empty(t *testing.T) {
	truncateTables(t)

	ctx := context.Background()
	repo := NewRepository(testPool)

	list, err := repo.ListCouriers(ctx)
	if err != nil {
		t.Fatalf("ListCouriers unexpected error: %v", err)
	}
	if len(list) != 0 {
		t.Fatalf("expected empty slice, got %d items", len(list))
	}
}

func TestRepository_ListCouriers_Order(t *testing.T) {
	truncateTables(t)

	ctx := context.Background()
	repo := NewRepository(testPool)

	id1 := insertCourierRaw(t, "A", "+70000000001", "available", "car")
	id2 := insertCourierRaw(t, "B", "+70000000002", "paused", "scooter")

	list, err := repo.ListCouriers(ctx)
	if err != nil {
		t.Fatalf("ListCouriers unexpected error: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 couriers, got %d", len(list))
	}
	if list[0].ID != id1 || list[1].ID != id2 {
		t.Fatalf("expected order [%d,%d], got [%d,%d]", id1, id2, list[0].ID, list[1].ID)
	}
}

func TestRepository_ListCouriers_DBError(t *testing.T) {
	repo := newBrokenRepo(t)

	_, err := repo.ListCouriers(context.Background())
	if err == nil {
		t.Fatal("expected error from ListCouriers on broken pool, got nil")
	}
}

func TestRepository_UpdateCourierPartial_Success(t *testing.T) {
	truncateTables(t)

	ctx := context.Background()
	repo := NewRepository(testPool)

	id := insertCourierRaw(t, "Старое имя", "+79990000011", "available", "on_foot")

	newName := "Новое имя"
	newStatus := "paused"
	newTransport := "scooter"

	updated, err := repo.UpdateCourierPartial(ctx, id, &newName, nil, &newStatus, &newTransport)
	if err != nil {
		t.Fatalf("UpdateCourierPartial unexpected error: %v", err)
	}
	if updated.ID != id {
		t.Fatalf("expected ID %d, got %d", id, updated.ID)
	}
	if updated.Name != newName || updated.Status != newStatus || string(updated.TransportType) != newTransport {
		t.Fatalf("unexpected updated courier: %+v", updated)
	}

	var name, status, transport string
	err = testPool.QueryRow(ctx,
		`SELECT name, status, transport_type FROM couriers WHERE id = $1`,
		id,
	).Scan(&name, &status, &transport)
	if err != nil {
		t.Fatalf("select courier after update: %v", err)
	}
	if name != newName || status != newStatus || transport != newTransport {
		t.Fatalf("unexpected row in DB: name=%q status=%q transport=%q", name, status, transport)
	}
}

func TestRepository_UpdateCourierPartial_NoFields_ValidationError(t *testing.T) {
	truncateTables(t)

	ctx := context.Background()
	repo := NewRepository(testPool)

	id := insertCourierRaw(t, "Имя", "+79990000011", "available", "car")

	_, err := repo.UpdateCourierPartial(ctx, id, nil, nil, nil, nil)
	if !errors.Is(err, apperr.ErrValidation) {
		t.Fatalf("expected ErrValidation when no fields to update, got %v", err)
	}
}

func TestRepository_UpdateCourierPartial_NotFound(t *testing.T) {
	truncateTables(t)

	ctx := context.Background()
	repo := NewRepository(testPool)

	name := "Новое имя"
	_, err := repo.UpdateCourierPartial(ctx, 9999, &name, nil, nil, nil)
	if !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestRepository_UpdateCourierPartial_ConflictPhone(t *testing.T) {
	truncateTables(t)

	ctx := context.Background()
	repo := NewRepository(testPool)

	id1 := insertCourierRaw(t, "A", "+70000000001", "available", "car")
	_ = insertCourierRaw(t, "B", "+70000000002", "available", "car")

	newPhone := "+70000000002"
	_, err := repo.UpdateCourierPartial(ctx, id1, nil, &newPhone, nil, nil)
	if !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("expected ErrConflict on duplicate phone, got %v", err)
	}
}

func TestRepository_FindLeastLoadedAvailable_NotFound(t *testing.T) {
	truncateTables(t)

	ctx := context.Background()
	repo := NewRepository(testPool)

	_ = insertCourierRaw(t, "Busy", "+70000000003", "busy", "car")

	_, err := repo.FindLeastLoadedAvailable(ctx, time.Now().UTC())
	if !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("expected ErrNotFound when no available couriers, got %v", err)
	}
}

func TestRepository_FindLeastLoadedAvailable_Success(t *testing.T) {
	truncateTables(t)

	ctx := context.Background()
	repo := NewRepository(testPool)

	now := time.Now().UTC()

	c1 := insertCourierRaw(t, "C1", "+70000000001", "available", "car")
	c2 := insertCourierRaw(t, "C2", "+70000000002", "available", "scooter")

	insertDeliveryRaw(t, c1, "order-c1-1", now.Add(-20*time.Minute), now.Add(-10*time.Minute))
	insertDeliveryRaw(t, c1, "order-c1-2", now.Add(-15*time.Minute), now.Add(-5*time.Minute))

	insertDeliveryRaw(t, c2, "order-c2-1", now.Add(-10*time.Minute), now.Add(-3*time.Minute))
	insertDeliveryRaw(t, c2, "order-c2-future", now, now.Add(30*time.Minute))

	got, err := repo.FindLeastLoadedAvailable(ctx, now)
	if err != nil {
		t.Fatalf("FindLeastLoadedAvailable unexpected error: %v", err)
	}
	if got.ID != c2 {
		t.Fatalf("expected courierID %d as least loaded, got %d", c2, got.ID)
	}
}
