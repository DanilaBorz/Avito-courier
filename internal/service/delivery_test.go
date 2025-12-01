package service

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"service-courier/internal/apperr"
	"service-courier/internal/domain"
	"service-courier/internal/service/mocks"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestDeliveryService_Assign_OK(t *testing.T) {
	ctx := context.Background()

	couriersFinder := mocks.NewMockAvailableCourierFinder(t)
	repo := mocks.NewMockDeliveryRepository(t)
	factory := mocks.NewMockDeliveryFactory(t)

	svc := NewDeliveryService(couriersFinder, repo, factory)

	now := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)

	courier := domain.Courier{
		ID:            10,
		TransportType: domain.TransportScooter,
	}

	couriersFinder.
		On("FindLeastLoadedAvailable", mock.Anything, now).
		Return(courier, nil)

	deliveryBefore := domain.Delivery{
		OrderID:   "ord-1",
		CourierID: 10,
		Deadline:  now.Add(30 * time.Minute),
	}

	factory.
		On("Create", "ord-1", courier, now).
		Return(deliveryBefore, nil)

	deliveryAfter := deliveryBefore
	deliveryAfter.ID = 123

	repo.
		On("CreateDeliveryAndMarkBusy",
			mock.Anything,
			int64(10),
			"ord-1",
			deliveryBefore.Deadline,
		).
		Return(deliveryAfter, nil)

	gotDelivery, gotCourier, err := svc.Assign(ctx, "ord-1", now)

	require.NoError(t, err)
	require.Equal(t, deliveryAfter, gotDelivery)
	require.Equal(t, courier, gotCourier)

	couriersFinder.AssertExpectations(t)
	factory.AssertExpectations(t)
	repo.AssertExpectations(t)
}

func TestDeliveryService_Assign_EmptyOrderID(t *testing.T) {
	ctx := context.Background()

	couriersFinder := mocks.NewMockAvailableCourierFinder(t)
	repo := mocks.NewMockDeliveryRepository(t)
	factory := mocks.NewMockDeliveryFactory(t)

	svc := NewDeliveryService(couriersFinder, repo, factory)

	_, _, err := svc.Assign(ctx, "   ", time.Now())

	require.ErrorIs(t, err, apperr.ErrValidation)

	couriersFinder.AssertNotCalled(t, "FindLeastLoadedAvailable", mock.Anything, mock.Anything)
	factory.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
	repo.AssertNotCalled(t, "CreateDeliveryAndMarkBusy", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestDeliveryService_Assign_CourierNotFound(t *testing.T) {
	ctx := context.Background()

	couriersFinder := mocks.NewMockAvailableCourierFinder(t)
	repo := mocks.NewMockDeliveryRepository(t)
	factory := mocks.NewMockDeliveryFactory(t)

	svc := NewDeliveryService(couriersFinder, repo, factory)

	now := time.Now()

	couriersFinder.
		On("FindLeastLoadedAvailable", mock.Anything, now).
		Return(domain.Courier{}, apperr.ErrNotFound)

	_, _, err := svc.Assign(ctx, "ord-1", now)

	require.ErrorIs(t, err, apperr.ErrConflict)

	factory.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
	repo.AssertNotCalled(t, "CreateDeliveryAndMarkBusy", mock.Anything, mock.Anything, mock.Anything, mock.Anything)

	couriersFinder.AssertExpectations(t)
}

func TestDeliveryService_Assign_FinderError(t *testing.T) {
	ctx := context.Background()

	couriersFinder := mocks.NewMockAvailableCourierFinder(t)
	repo := mocks.NewMockDeliveryRepository(t)
	factory := mocks.NewMockDeliveryFactory(t)

	svc := NewDeliveryService(couriersFinder, repo, factory)

	now := time.Now()

	couriersFinder.
		On("FindLeastLoadedAvailable", mock.Anything, now).
		Return(domain.Courier{}, errors.New("db down"))

	_, _, err := svc.Assign(ctx, "ord-1", now)

	require.Error(t, err)
	require.Contains(t, err.Error(), "find available courier")

	factory.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
	repo.AssertNotCalled(t, "CreateDeliveryAndMarkBusy", mock.Anything, mock.Anything, mock.Anything, mock.Anything)

	couriersFinder.AssertExpectations(t)
}

func TestDeliveryService_Assign_FactoryError(t *testing.T) {
	ctx := context.Background()

	couriersFinder := mocks.NewMockAvailableCourierFinder(t)
	repo := mocks.NewMockDeliveryRepository(t)
	factory := mocks.NewMockDeliveryFactory(t)

	svc := NewDeliveryService(couriersFinder, repo, factory)

	now := time.Now()

	courier := domain.Courier{
		ID:            10,
		TransportType: domain.TransportScooter,
	}

	couriersFinder.
		On("FindLeastLoadedAvailable", mock.Anything, now).
		Return(courier, nil)

	factory.
		On("Create", "ord-1", courier, now).
		Return(domain.Delivery{}, errors.New("bad factory"))

	_, _, err := svc.Assign(ctx, "ord-1", now)

	require.Error(t, err)
	require.Contains(t, err.Error(), "build delivery")

	repo.AssertNotCalled(t, "CreateDeliveryAndMarkBusy", mock.Anything, mock.Anything, mock.Anything, mock.Anything)

	couriersFinder.AssertExpectations(t)
	factory.AssertExpectations(t)
}

func TestDeliveryService_Assign_RepoConflict(t *testing.T) {
	ctx := context.Background()

	couriersFinder := mocks.NewMockAvailableCourierFinder(t)
	repo := mocks.NewMockDeliveryRepository(t)
	factory := mocks.NewMockDeliveryFactory(t)

	svc := NewDeliveryService(couriersFinder, repo, factory)

	now := time.Now()

	courier := domain.Courier{
		ID:            10,
		TransportType: domain.TransportScooter,
	}

	couriersFinder.
		On("FindLeastLoadedAvailable", mock.Anything, now).
		Return(courier, nil)

	deliveryBefore := domain.Delivery{
		OrderID:   "ord-1",
		CourierID: courier.ID,
		Deadline:  now.Add(30 * time.Minute),
	}

	factory.
		On("Create", "ord-1", courier, now).
		Return(deliveryBefore, nil)

	repo.
		On("CreateDeliveryAndMarkBusy",
			mock.Anything,
			int64(courier.ID),
			"ord-1",
			deliveryBefore.Deadline,
		).
		Return(domain.Delivery{}, apperr.ErrConflict)

	_, _, err := svc.Assign(ctx, "ord-1", now)

	require.ErrorIs(t, err, apperr.ErrConflict)

	couriersFinder.AssertExpectations(t)
	factory.AssertExpectations(t)
	repo.AssertExpectations(t)
}

func TestDeliveryService_Assign_RepoUnexpectedError(t *testing.T) {
	ctx := context.Background()

	couriersFinder := mocks.NewMockAvailableCourierFinder(t)
	repo := mocks.NewMockDeliveryRepository(t)
	factory := mocks.NewMockDeliveryFactory(t)

	svc := NewDeliveryService(couriersFinder, repo, factory)

	now := time.Now()

	courier := domain.Courier{
		ID:            10,
		TransportType: domain.TransportScooter,
	}

	couriersFinder.
		On("FindLeastLoadedAvailable", mock.Anything, now).
		Return(courier, nil)

	deliveryBefore := domain.Delivery{
		OrderID:   "ord-1",
		CourierID: courier.ID,
		Deadline:  now.Add(30 * time.Minute),
	}

	factory.
		On("Create", "ord-1", courier, now).
		Return(deliveryBefore, nil)

	repo.
		On("CreateDeliveryAndMarkBusy",
			mock.Anything,
			int64(courier.ID),
			"ord-1",
			deliveryBefore.Deadline,
		).
		Return(domain.Delivery{}, errors.New("db down"))

	_, _, err := svc.Assign(ctx, "ord-1", now)

	require.Error(t, err)
	require.Contains(t, err.Error(), "assign delivery")

	couriersFinder.AssertExpectations(t)
	factory.AssertExpectations(t)
	repo.AssertExpectations(t)
}

func TestDeliveryService_Unassign_OK(t *testing.T) {
	ctx := context.Background()

	couriersFinder := mocks.NewMockAvailableCourierFinder(t)
	repo := mocks.NewMockDeliveryRepository(t)
	factory := mocks.NewMockDeliveryFactory(t)

	svc := NewDeliveryService(couriersFinder, repo, factory)

	repo.
		On("DeleteDeliveryAndMarkAvailable",
			mock.Anything,
			"ord-1",
		).
		Return(int64(42), nil)

	courierID, err := svc.Unassign(ctx, "ord-1")

	require.NoError(t, err)
	require.EqualValues(t, 42, courierID)

	repo.AssertExpectations(t)
}

func TestDeliveryService_Unassign_EmptyOrderID(t *testing.T) {
	ctx := context.Background()

	couriersFinder := mocks.NewMockAvailableCourierFinder(t)
	repo := mocks.NewMockDeliveryRepository(t)
	factory := mocks.NewMockDeliveryFactory(t)

	svc := NewDeliveryService(couriersFinder, repo, factory)

	courierID, err := svc.Unassign(ctx, "   ")

	require.ErrorIs(t, err, apperr.ErrValidation)
	require.EqualValues(t, 0, courierID)

	repo.AssertNotCalled(t, "DeleteDeliveryAndMarkAvailable", mock.Anything, mock.Anything)
}

func TestDeliveryService_Unassign_RepoError(t *testing.T) {
	ctx := context.Background()

	couriersFinder := mocks.NewMockAvailableCourierFinder(t)
	repo := mocks.NewMockDeliveryRepository(t)
	factory := mocks.NewMockDeliveryFactory(t)

	svc := NewDeliveryService(couriersFinder, repo, factory)

	repo.
		On("DeleteDeliveryAndMarkAvailable",
			mock.Anything,
			"ord-1",
		).
		Return(int64(0), apperr.ErrNotFound)

	courierID, err := svc.Unassign(ctx, "ord-1")

	require.Error(t, err)
	require.ErrorIs(t, err, apperr.ErrNotFound)
	require.Contains(t, err.Error(), "unassign delivery")
	require.EqualValues(t, 0, courierID)

	repo.AssertExpectations(t)
}

func TestDeliveryService_StartOverdueWatcher_CallsRepo(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	couriersFinder := mocks.NewMockAvailableCourierFinder(t)
	repo := mocks.NewMockDeliveryRepository(t)
	factory := mocks.NewMockDeliveryFactory(t)

	svc := NewDeliveryService(couriersFinder, repo, factory)

	var calls int32

	repo.
		On("ReleaseOverdueCouriers",
			mock.Anything,
			mock.AnythingOfType("time.Time"),
		).
		Run(func(args mock.Arguments) {
			atomic.AddInt32(&calls, 1)
		}).
		Return(int64(1), nil).
		Maybe()

	svc.StartOverdueWatcher(ctx, 2*time.Millisecond)

	ok := make(chan struct{})
	go func() {
		for {
			if atomic.LoadInt32(&calls) > 0 {
				close(ok)
				return
			}
			time.Sleep(1 * time.Millisecond)
		}
	}()

	select {
	case <-ok:
	case <-time.After(200 * time.Millisecond):
		t.Fatalf("ReleaseOverdueCouriers was not called")
	}

	cancel()
	repo.AssertExpectations(t)
}

func TestDeliveryService_StartOverdueWatcher_RepoError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	couriersFinder := mocks.NewMockAvailableCourierFinder(t)
	repo := mocks.NewMockDeliveryRepository(t)
	factory := mocks.NewMockDeliveryFactory(t)

	svc := NewDeliveryService(couriersFinder, repo, factory)

	repo.
		On("ReleaseOverdueCouriers",
			mock.Anything,
			mock.AnythingOfType("time.Time"),
		).
		Return(int64(0), errors.New("db down")).
		Maybe()

	svc.StartOverdueWatcher(ctx, 2*time.Millisecond)

	time.Sleep(15 * time.Millisecond)
	cancel()

}

func TestDeliveryService_StartOverdueWatcher_DefaultInterval(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	couriersFinder := mocks.NewMockAvailableCourierFinder(t)
	repo := mocks.NewMockDeliveryRepository(t)
	factory := mocks.NewMockDeliveryFactory(t)

	svc := NewDeliveryService(couriersFinder, repo, factory)

	svc.StartOverdueWatcher(ctx, 0)

	time.Sleep(5 * time.Millisecond)
	cancel()
}
