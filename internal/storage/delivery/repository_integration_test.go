//go:build integration

package delivery

import (
	"context"
	"errors"
	"log"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"service-courier/internal/apperr"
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

func insertCourier(t *testing.T, name, phone, status, transportType string) int64 {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var id int64
	err := testPool.QueryRow(ctx, `
		INSERT INTO couriers (name, phone, status, transport_type)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`, name, phone, status, transportType).Scan(&id)
	if err != nil {
		t.Fatalf("insert courier: %v", err)
	}
	return id
}

func insertDelivery(t *testing.T, courierID int64, orderID string, assignedAt, deadline time.Time) int64 {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var id int64
	err := testPool.QueryRow(ctx, `
		INSERT INTO delivery (courier_id, order_id, assigned_at, deadline)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`, courierID, orderID, assignedAt, deadline).Scan(&id)
	if err != nil {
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

func TestRepository_CreateDeliveryAndMarkBusy_Success(t *testing.T) {
	truncateTables(t)

	ctx := context.Background()
	repo := NewRepository(testPool)

	courierID := insertCourier(t, "Anton", "+79990000011", "available", "scooter")
	orderID := "order-int-1"
	deadline := time.Now().UTC().Add(15 * time.Minute)

	d, err := repo.CreateDeliveryAndMarkBusy(ctx, courierID, orderID, deadline)
	if err != nil {
		t.Fatalf("CreateDeliveryAndMarkBusy unexpected error: %v", err)
	}
	if d.OrderID != orderID {
		t.Fatalf("expected orderID %q, got %q", orderID, d.OrderID)
	}
	if d.CourierID != courierID {
		t.Fatalf("expected courierID %d, got %d", courierID, d.CourierID)
	}

	var status string
	err = testPool.QueryRow(ctx, `SELECT status FROM couriers WHERE id = $1`, courierID).Scan(&status)
	if err != nil {
		t.Fatalf("select courier status: %v", err)
	}
	if status != "busy" {
		t.Fatalf("expected courier status 'busy', got %q", status)
	}

	var gotOrder string
	err = testPool.QueryRow(ctx, `SELECT order_id FROM delivery WHERE id = $1`, d.ID).Scan(&gotOrder)
	if err != nil {
		t.Fatalf("select delivery: %v", err)
	}
	if gotOrder != orderID {
		t.Fatalf("delivery in DB has order_id %q, want %q", gotOrder, orderID)
	}
}

func TestRepository_CreateDeliveryAndMarkBusy_CourierAlreadyBusy(t *testing.T) {
	truncateTables(t)

	ctx := context.Background()
	repo := NewRepository(testPool)

	courierID := insertCourier(t, "Anton", "+79990000011", "busy", "scooter")

	_, err := repo.CreateDeliveryAndMarkBusy(ctx, courierID, "order-int-2", time.Now().UTC())
	if !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("expected ErrConflict when courier is not available, got %v", err)
	}
}

func TestRepository_CreateDeliveryAndMarkBusy_DuplicateOrderID(t *testing.T) {
	truncateTables(t)

	ctx := context.Background()
	repo := NewRepository(testPool)

	existingCourierID := insertCourier(t, "Existing", "+79990000022", "available", "car")
	_ = insertDelivery(
		t,
		existingCourierID,
		"order-dup",
		time.Now().UTC(),
		time.Now().UTC().Add(10*time.Minute),
	)

	courierID := insertCourier(t, "Anton", "+79990000011", "available", "scooter")

	_, err := repo.CreateDeliveryAndMarkBusy(ctx, courierID, "order-dup", time.Now().UTC())
	if !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("expected ErrConflict on duplicate order_id, got %v", err)
	}
}

func TestRepository_GetByOrderID_Found(t *testing.T) {
	truncateTables(t)

	ctx := context.Background()
	repo := NewRepository(testPool)

	courierID := insertCourier(t, "Anton", "+79990000011", "available", "car")
	deadline := time.Now().UTC().Add(5 * time.Minute)
	_ = insertDelivery(t, courierID, "order-get-1", time.Now().UTC(), deadline)

	d, err := repo.GetByOrderID(ctx, "order-get-1")
	if err != nil {
		t.Fatalf("GetByOrderID unexpected error: %v", err)
	}
	if d.OrderID != "order-get-1" {
		t.Fatalf("expected orderID 'order-get-1', got %q", d.OrderID)
	}
	if d.CourierID != courierID {
		t.Fatalf("expected courierID %d, got %d", courierID, d.CourierID)
	}
}

func TestRepository_GetByOrderID_NotFound(t *testing.T) {
	truncateTables(t)

	ctx := context.Background()
	repo := NewRepository(testPool)

	_, err := repo.GetByOrderID(ctx, "no-such-order")
	if !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestRepository_DeleteDeliveryAndMarkAvailable_Success(t *testing.T) {
	truncateTables(t)

	ctx := context.Background()
	repo := NewRepository(testPool)

	courierID := insertCourier(t, "Anton", "+79990000011", "busy", "scooter")
	_ = insertDelivery(t, courierID, "order-del-1", time.Now().UTC(), time.Now().UTC().Add(10*time.Minute))

	gotCourierID, err := repo.DeleteDeliveryAndMarkAvailable(ctx, "order-del-1")
	if err != nil {
		t.Fatalf("DeleteDeliveryAndMarkAvailable unexpected error: %v", err)
	}
	if gotCourierID != courierID {
		t.Fatalf("expected courierID %d, got %d", courierID, gotCourierID)
	}

	var status string
	err = testPool.QueryRow(ctx, `SELECT status FROM couriers WHERE id = $1`, courierID).Scan(&status)
	if err != nil {
		t.Fatalf("select courier status: %v", err)
	}
	if status != "available" {
		t.Fatalf("expected courier status 'available', got %q", status)
	}

	var count int
	err = testPool.QueryRow(ctx, `SELECT COUNT(*) FROM delivery WHERE order_id = $1`, "order-del-1").Scan(&count)
	if err != nil {
		t.Fatalf("count delivery: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected delivery to be deleted, found %d rows", count)
	}
}

func TestRepository_DeleteDeliveryAndMarkAvailable_NotFound(t *testing.T) {
	truncateTables(t)

	ctx := context.Background()
	repo := NewRepository(testPool)

	_, err := repo.DeleteDeliveryAndMarkAvailable(ctx, "no-such-order")
	if !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestRepository_FindLeastLoadedAvailable_NoAvailableCouriers(t *testing.T) {
	truncateTables(t)

	ctx := context.Background()
	repo := NewRepository(testPool)

	_ = insertCourier(t, "Anton", "+79990000011", "busy", "car")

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

	courierID := insertCourier(t, "Anton", "+79990000011", "available", "scooter")
	_ = insertDelivery(t, courierID, "order-find-1", now, now.Add(5*time.Minute))

	c, err := repo.FindLeastLoadedAvailable(ctx, now)
	if err != nil {
		t.Fatalf("FindLeastLoadedAvailable unexpected error: %v", err)
	}
	if c.ID != courierID {
		t.Fatalf("expected courierID %d, got %d", courierID, c.ID)
	}
}

func TestRepository_ReleaseOverdueCouriers(t *testing.T) {
	truncateTables(t)

	ctx := context.Background()
	repo := NewRepository(testPool)

	now := time.Now().UTC()

	courier1 := insertCourier(t, "C1", "+70000000001", "busy", "car")
	_ = insertDelivery(t, courier1, "order-old", now.Add(-30*time.Minute), now.Add(-10*time.Minute))

	courier2 := insertCourier(t, "C2", "+70000000002", "busy", "scooter")
	_ = insertDelivery(t, courier2, "order-future", now, now.Add(30*time.Minute))

	courier3 := insertCourier(t, "C3", "+70000000003", "available", "on_foot")
	_ = insertDelivery(t, courier3, "order-any", now.Add(-30*time.Minute), now.Add(-10*time.Minute))

	affected, err := repo.ReleaseOverdueCouriers(ctx, now)
	if err != nil {
		t.Fatalf("ReleaseOverdueCouriers unexpected error: %v", err)
	}
	if affected != 1 {
		t.Fatalf("expected 1 courier to be released, got %d", affected)
	}

	var status1, status2, status3 string
	if err := testPool.QueryRow(ctx, `SELECT status FROM couriers WHERE id = $1`, courier1).Scan(&status1); err != nil {
		t.Fatalf("select status1: %v", err)
	}
	if err := testPool.QueryRow(ctx, `SELECT status FROM couriers WHERE id = $1`, courier2).Scan(&status2); err != nil {
		t.Fatalf("select status2: %v", err)
	}
	if err := testPool.QueryRow(ctx, `SELECT status FROM couriers WHERE id = $1`, courier3).Scan(&status3); err != nil {
		t.Fatalf("select status3: %v", err)
	}

	if status1 != "available" {
		t.Fatalf("courier1: expected 'available', got %q", status1)
	}
	if status2 != "busy" {
		t.Fatalf("courier2: expected 'busy', got %q", status2)
	}
	if status3 != "available" {
		t.Fatalf("courier3: expected 'available', got %q", status3)
	}
}

func TestRepository_GetByOrderID_DBError(t *testing.T) {
	repo := newBrokenRepo(t)

	_, err := repo.GetByOrderID(context.Background(), "some-order")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestRepository_ReleaseOverdueCouriers_DBError(t *testing.T) {
	repo := newBrokenRepo(t)

	_, err := repo.ReleaseOverdueCouriers(context.Background(), time.Now())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestRepository_CreateDeliveryAndMarkBusy_BeginTxError(t *testing.T) {
	repo := newBrokenRepo(t)

	_, err := repo.CreateDeliveryAndMarkBusy(context.Background(), 1, "ord", time.Now())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestRepository_DeleteDeliveryAndMarkAvailable_BeginTxError(t *testing.T) {
	repo := newBrokenRepo(t)

	_, err := repo.DeleteDeliveryAndMarkAvailable(context.Background(), "ord")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestRepository_CompleteDeliveryAndMarkAvailable_Success(t *testing.T) {
	truncateTables(t)

	ctx := context.Background()
	repo := NewRepository(testPool)

	courierID := insertCourier(t, "Finisher", "+79998887766", "busy", "bicycle")
	orderID := "order-complete-1"
	_ = insertDelivery(t, courierID, orderID, time.Now().UTC(), time.Now().UTC().Add(1*time.Hour))

	completedAt := time.Now().UTC()
	gotCourierID, err := repo.CompleteDeliveryAndMarkAvailable(ctx, orderID, completedAt)
	if err != nil {
		t.Fatalf("CompleteDeliveryAndMarkAvailable unexpected error: %v", err)
	}

	if gotCourierID != courierID {
		t.Fatalf("expected courierID %d, got %d", courierID, gotCourierID)
	}

	var status string
	err = testPool.QueryRow(ctx, `SELECT status FROM couriers WHERE id = $1`, courierID).Scan(&status)
	if err != nil {
		t.Fatalf("select courier status: %v", err)
	}
	if status != "available" {
		t.Fatalf("expected courier status 'available', got %q", status)
	}

}

func TestRepository_CompleteDeliveryAndMarkAvailable_NotFound(t *testing.T) {
	truncateTables(t)

	ctx := context.Background()
	repo := NewRepository(testPool)

	_, err := repo.CompleteDeliveryAndMarkAvailable(ctx, "non-existent-order", time.Now())
	if !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestRepository_CompleteDeliveryAndMarkAvailable_BeginTxError(t *testing.T) {
	repo := newBrokenRepo(t)

	_, err := repo.CompleteDeliveryAndMarkAvailable(context.Background(), "order-err", time.Now())
	if err == nil {
		t.Fatal("expected error due to broken db connection, got nil")
	}
}
