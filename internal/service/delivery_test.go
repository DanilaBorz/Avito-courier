package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"service-courier/internal/apperr"
	"service-courier/internal/domain"
)

type deliveryRepoMock struct {
	createDeliveryAndMarkBusyFunc  func(ctx context.Context, courierID int64, orderID string, deadline time.Time) (domain.Delivery, error)
	deleteDeliveryAndMarkAvailable func(ctx context.Context, orderID string) (int64, error)
	getByOrderIDFunc               func(ctx context.Context, orderID string) (domain.Delivery, error)
	releaseOverdueCouriersFunc     func(ctx context.Context, now time.Time) (int64, error)
}

func (m *deliveryRepoMock) CreateDeliveryAndMarkBusy(ctx context.Context, courierID int64, orderID string, deadline time.Time) (domain.Delivery, error) {
	if m.createDeliveryAndMarkBusyFunc == nil {
		return domain.Delivery{}, errors.New("createDeliveryAndMarkBusyFunc not set")
	}
	return m.createDeliveryAndMarkBusyFunc(ctx, courierID, orderID, deadline)
}

func (m *deliveryRepoMock) DeleteDeliveryAndMarkAvailable(ctx context.Context, orderID string) (int64, error) {
	if m.deleteDeliveryAndMarkAvailable == nil {
		return 0, errors.New("deleteDeliveryAndMarkAvailable not set")
	}
	return m.deleteDeliveryAndMarkAvailable(ctx, orderID)
}

func (m *deliveryRepoMock) GetByOrderID(ctx context.Context, orderID string) (domain.Delivery, error) {
	if m.getByOrderIDFunc == nil {
		return domain.Delivery{}, errors.New("getByOrderIDFunc not set")
	}
	return m.getByOrderIDFunc(ctx, orderID)
}

func (m *deliveryRepoMock) ReleaseOverdueCouriers(ctx context.Context, now time.Time) (int64, error) {
	if m.releaseOverdueCouriersFunc == nil {
		return 0, errors.New("releaseOverdueCouriersFunc not set")
	}
	return m.releaseOverdueCouriersFunc(ctx, now)
}

type availableCourierFinderMock struct {
	findFunc func(ctx context.Context, now time.Time) (domain.Courier, error)
}

func (m *availableCourierFinderMock) FindLeastLoadedAvailable(ctx context.Context, now time.Time) (domain.Courier, error) {
	if m.findFunc == nil {
		return domain.Courier{}, errors.New("findFunc not set")
	}
	return m.findFunc(ctx, now)
}

type deliveryFactoryMock struct {
	createFunc func(orderID string, courier domain.Courier, now time.Time) (domain.Delivery, error)
}

func (m *deliveryFactoryMock) Create(orderID string, courier domain.Courier, now time.Time) (domain.Delivery, error) {
	if m.createFunc == nil {
		return domain.Delivery{}, errors.New("createFunc not set")
	}
	return m.createFunc(orderID, courier, now)
}

func TestDeliveryService_Assign_EmptyOrderID(t *testing.T) {
	t.Parallel()

	svc := NewDeliveryService(
		&availableCourierFinderMock{},
		&deliveryRepoMock{},
		&deliveryFactoryMock{},
	)

	_, _, err := svc.Assign(context.Background(), "", time.Now())
	if !errors.Is(err, apperr.ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
}

func TestDeliveryService_Assign_NoAvailableCourier_Conflict(t *testing.T) {
	t.Parallel()

	couriers := &availableCourierFinderMock{
		findFunc: func(ctx context.Context, now time.Time) (domain.Courier, error) {
			return domain.Courier{}, apperr.ErrNotFound
		},
	}
	svc := NewDeliveryService(
		couriers,
		&deliveryRepoMock{},
		&deliveryFactoryMock{},
	)

	_, _, err := svc.Assign(context.Background(), "order-1", time.Now())
	if !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("expected ErrConflict when no available courier, got %v", err)
	}
}

func TestDeliveryService_Assign_FindCourierErrorWrapped(t *testing.T) {
	t.Parallel()

	couriers := &availableCourierFinderMock{
		findFunc: func(ctx context.Context, now time.Time) (domain.Courier, error) {
			return domain.Courier{}, errors.New("db failure")
		},
	}
	svc := NewDeliveryService(
		couriers,
		&deliveryRepoMock{},
		&deliveryFactoryMock{},
	)

	_, _, err := svc.Assign(context.Background(), "order-1", time.Now())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if errors.Is(err, apperr.ErrConflict) || errors.Is(err, apperr.ErrValidation) {
		t.Fatalf("unexpected typed error, got %v", err)
	}
}

func TestDeliveryService_Assign_FactoryValidationError(t *testing.T) {
	t.Parallel()

	courier := domain.Courier{ID: 10}

	couriers := &availableCourierFinderMock{
		findFunc: func(ctx context.Context, now time.Time) (domain.Courier, error) {
			return courier, nil
		},
	}
	factory := &deliveryFactoryMock{
		createFunc: func(orderID string, c domain.Courier, now time.Time) (domain.Delivery, error) {
			return domain.Delivery{}, apperr.ErrValidation
		},
	}

	svc := NewDeliveryService(
		couriers,
		&deliveryRepoMock{},
		factory,
	)

	_, _, err := svc.Assign(context.Background(), "order-1", time.Now())
	if !errors.Is(err, apperr.ErrValidation) {
		t.Fatalf("expected ErrValidation from factory, got %v", err)
	}
}

func TestDeliveryService_Assign_FactoryGenericErrorWrapped(t *testing.T) {
	t.Parallel()

	courier := domain.Courier{ID: 10}

	couriers := &availableCourierFinderMock{
		findFunc: func(ctx context.Context, now time.Time) (domain.Courier, error) {
			return courier, nil
		},
	}
	factory := &deliveryFactoryMock{
		createFunc: func(orderID string, c domain.Courier, now time.Time) (domain.Delivery, error) {
			return domain.Delivery{}, errors.New("time calc fail")
		},
	}

	svc := NewDeliveryService(
		couriers,
		&deliveryRepoMock{},
		factory,
	)

	_, _, err := svc.Assign(context.Background(), "order-1", time.Now())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if errors.Is(err, apperr.ErrValidation) {
		t.Fatalf("expected generic error wrap, got ErrValidation")
	}
}

func TestDeliveryService_Assign_RepoConflict(t *testing.T) {
	t.Parallel()

	courier := domain.Courier{ID: 10}

	couriers := &availableCourierFinderMock{
		findFunc: func(ctx context.Context, now time.Time) (domain.Courier, error) {
			return courier, nil
		},
	}
	factory := &deliveryFactoryMock{
		createFunc: func(orderID string, c domain.Courier, now time.Time) (domain.Delivery, error) {
			return domain.Delivery{
				OrderID:   orderID,
				CourierID: c.ID,
				Deadline:  now.Add(5 * time.Minute),
			}, nil
		},
	}
	repo := &deliveryRepoMock{
		createDeliveryAndMarkBusyFunc: func(ctx context.Context, courierID int64, orderID string, deadline time.Time) (domain.Delivery, error) {
			return domain.Delivery{}, apperr.ErrConflict
		},
	}

	svc := NewDeliveryService(
		couriers,
		repo,
		factory,
	)

	_, _, err := svc.Assign(context.Background(), "order-1", time.Now())
	if !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("expected ErrConflict from repo, got %v", err)
	}
}

func TestDeliveryService_Assign_RepoGenericErrorWrapped(t *testing.T) {
	t.Parallel()

	now := time.Now()

	courier := domain.Courier{ID: 10}

	couriers := &availableCourierFinderMock{
		findFunc: func(ctx context.Context, n time.Time) (domain.Courier, error) {
			return courier, nil
		},
	}
	factory := &deliveryFactoryMock{
		createFunc: func(orderID string, c domain.Courier, n time.Time) (domain.Delivery, error) {
			return domain.Delivery{
				OrderID:   orderID,
				CourierID: c.ID,
				Deadline:  now.Add(5 * time.Minute),
			}, nil
		},
	}
	repo := &deliveryRepoMock{
		createDeliveryAndMarkBusyFunc: func(ctx context.Context, courierID int64, orderID string, deadline time.Time) (domain.Delivery, error) {
			return domain.Delivery{}, errors.New("insert failed")
		},
	}

	svc := NewDeliveryService(
		couriers,
		repo,
		factory,
	)

	_, _, err := svc.Assign(context.Background(), "order-1", now)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if errors.Is(err, apperr.ErrConflict) || errors.Is(err, apperr.ErrValidation) {
		t.Fatalf("expected generic error wrap, got typed error %v", err)
	}
}

func TestDeliveryService_Assign_Success(t *testing.T) {
	t.Parallel()

	now := time.Now()

	courier := domain.Courier{
		ID:            10,
		Name:          "Courier",
		Status:        "available",
		TransportType: domain.TransportCar,
	}
	builtDelivery := domain.Delivery{
		ID:        1,
		OrderID:   "order-1",
		CourierID: courier.ID,
		Deadline:  now.Add(5 * time.Minute),
	}

	couriers := &availableCourierFinderMock{
		findFunc: func(ctx context.Context, n time.Time) (domain.Courier, error) {
			return courier, nil
		},
	}
	factory := &deliveryFactoryMock{
		createFunc: func(orderID string, c domain.Courier, n time.Time) (domain.Delivery, error) {
			if orderID != "order-1" {
				t.Fatalf("unexpected orderID in factory: %q", orderID)
			}
			if c.ID != courier.ID {
				t.Fatalf("unexpected courier in factory: %+v", c)
			}
			return builtDelivery, nil
		},
	}
	repo := &deliveryRepoMock{
		createDeliveryAndMarkBusyFunc: func(ctx context.Context, courierID int64, orderID string, deadline time.Time) (domain.Delivery, error) {
			if courierID != courier.ID {
				t.Fatalf("unexpected courierID in repo: %d", courierID)
			}
			if orderID != builtDelivery.OrderID {
				t.Fatalf("unexpected orderID in repo: %q", orderID)
			}
			if !deadline.Equal(builtDelivery.Deadline) {
				t.Fatalf("unexpected deadline in repo: %v != %v", deadline, builtDelivery.Deadline)
			}
			return builtDelivery, nil
		},
	}

	svc := NewDeliveryService(
		couriers,
		repo,
		factory,
	)

	gotDelivery, gotCourier, err := svc.Assign(context.Background(), "order-1", now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotCourier.ID != courier.ID {
		t.Fatalf("unexpected courier: %+v", gotCourier)
	}
	if gotDelivery != builtDelivery {
		t.Fatalf("unexpected delivery: %+v", gotDelivery)
	}
}

func TestDeliveryService_Unassign_EmptyOrderID(t *testing.T) {
	t.Parallel()

	svc := NewDeliveryService(
		&availableCourierFinderMock{},
		&deliveryRepoMock{},
		&deliveryFactoryMock{},
	)

	_, err := svc.Unassign(context.Background(), "")
	if !errors.Is(err, apperr.ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
}

func TestDeliveryService_Unassign_NotFound(t *testing.T) {
	t.Parallel()

	repo := &deliveryRepoMock{
		deleteDeliveryAndMarkAvailable: func(ctx context.Context, orderID string) (int64, error) {
			return 0, apperr.ErrNotFound
		},
	}

	svc := NewDeliveryService(
		&availableCourierFinderMock{},
		repo,
		&deliveryFactoryMock{},
	)

	_, err := svc.Unassign(context.Background(), "order-1")
	if !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestDeliveryService_Unassign_GenericErrorWrapped(t *testing.T) {
	t.Parallel()

	repo := &deliveryRepoMock{
		deleteDeliveryAndMarkAvailable: func(ctx context.Context, orderID string) (int64, error) {
			return 0, errors.New("delete failed")
		},
	}

	svc := NewDeliveryService(
		&availableCourierFinderMock{},
		repo,
		&deliveryFactoryMock{},
	)

	_, err := svc.Unassign(context.Background(), "order-1")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if errors.Is(err, apperr.ErrNotFound) || errors.Is(err, apperr.ErrValidation) {
		t.Fatalf("expected generic error wrap, got typed error %v", err)
	}
}

func TestDeliveryService_Unassign_Success(t *testing.T) {
	t.Parallel()

	repo := &deliveryRepoMock{
		deleteDeliveryAndMarkAvailable: func(ctx context.Context, orderID string) (int64, error) {
			if orderID != "order-1" {
				t.Fatalf("unexpected orderID: %q", orderID)
			}
			return 777, nil
		},
	}

	svc := NewDeliveryService(
		&availableCourierFinderMock{},
		repo,
		&deliveryFactoryMock{},
	)

	courierID, err := svc.Unassign(context.Background(), "order-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if courierID != 777 {
		t.Fatalf("unexpected courierID: %d", courierID)
	}
}

func TestDeliveryService_StartOverdueWatcher_CallsRepo(t *testing.T) {

	callCh := make(chan struct{}, 1)

	repo := &deliveryRepoMock{
		releaseOverdueCouriersFunc: func(ctx context.Context, now time.Time) (int64, error) {
			select {
			case callCh <- struct{}{}:
			default:
			}
			return 0, nil
		},
	}

	svc := NewDeliveryService(
		&availableCourierFinderMock{},
		repo,
		&deliveryFactoryMock{},
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	svc.StartOverdueWatcher(ctx, 5*time.Millisecond)

	select {
	case <-callCh:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("ReleaseOverdueCouriers was not called within timeout")
	}
}

func TestDeliveryService_StartOverdueWatcher_DefaultInterval_NoPanic(t *testing.T) {

	repo := &deliveryRepoMock{
		releaseOverdueCouriersFunc: func(ctx context.Context, now time.Time) (int64, error) {
			return 0, nil
		},
	}

	svc := NewDeliveryService(
		&availableCourierFinderMock{},
		repo,
		&deliveryFactoryMock{},
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	svc.StartOverdueWatcher(ctx, 0)

	time.Sleep(10 * time.Millisecond)
}

func TestDeliveryService_StartOverdueWatcher_LogsErrorOnRepoFailure(t *testing.T) {
	callCh := make(chan struct{}, 1)

	repo := &deliveryRepoMock{
		releaseOverdueCouriersFunc: func(ctx context.Context, now time.Time) (int64, error) {
			select {
			case callCh <- struct{}{}:
			default:
			}
			return 0, errors.New("some repo error")
		},
	}

	svc := NewDeliveryService(
		&availableCourierFinderMock{},
		repo,
		&deliveryFactoryMock{},
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	svc.StartOverdueWatcher(ctx, 5*time.Millisecond)

	select {
	case <-callCh:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("ReleaseOverdueCouriers not called with error within timeout")
	}
}
