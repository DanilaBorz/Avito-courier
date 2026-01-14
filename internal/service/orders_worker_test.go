package service

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"service-courier/internal/domain"
	ordergw "service-courier/internal/gateway/order"
	ordermocks "service-courier/internal/gateway/order/mocks"
	servicemocks "service-courier/internal/service/mocks"

	"github.com/stretchr/testify/require"
)

func mkWorker(gw OrdersGateway, d DeliveryUsecase, interval time.Duration, cursor time.Time) *ordersWorker {
	return &ordersWorker{
		gw:         gw,
		deliveries: d,
		interval:   interval,
		cursor:     cursor,
	}
}

func calcFrom(now time.Time, interval time.Duration, cursor time.Time) time.Time {
	from := now.Add(-interval)
	if cursor.After(from) {
		from = cursor
	}
	return from
}

func TestRunTick_NoOrders(t *testing.T) {
	ctx := context.Background()

	gw := ordermocks.NewMockOrdersGateway(t)
	d := servicemocks.NewDeliveryUsecase(t)

	now := time.Date(2025, 12, 11, 10, 0, 0, 0, time.UTC)
	cursor := time.Date(2025, 12, 11, 9, 0, 0, 0, time.UTC)
	interval := 5 * time.Second

	w := mkWorker(gw, d, interval, cursor)

	from := calcFrom(now, interval, cursor)

	gw.On("ListNewOrders", ctx, from).
		Return([]ordergw.Order{}, nil).
		Once()

	w.runTick(ctx, now)

	require.Equal(t, cursor, w.cursor)
	d.AssertNotCalled(t, "Assign")
}

func TestRunTick_CursorMovesToMaxCreated(t *testing.T) {
	ctx := context.Background()

	gw := ordermocks.NewMockOrdersGateway(t)
	d := servicemocks.NewDeliveryUsecase(t)

	now := time.Date(2025, 12, 11, 10, 0, 0, 0, time.UTC)
	cursor := time.Date(2025, 12, 11, 9, 0, 0, 0, time.UTC)
	interval := 5 * time.Second

	w := mkWorker(gw, d, interval, cursor)

	from := calcFrom(now, interval, cursor)

	o1 := now.Add(-4 * time.Second)
	o2 := now.Add(-2 * time.Second)

	gw.On("ListNewOrders", ctx, from).
		Return([]ordergw.Order{
			{ID: "o1", CreatedAt: o1},
			{ID: "o2", CreatedAt: o2},
		}, nil).
		Once()

	d.On("Assign", ctx, "o1", now).
		Return(domain.Delivery{}, domain.Courier{}, errors.New("conflict")).
		Once()

	d.On("Assign", ctx, "o2", now).
		Return(domain.Delivery{}, domain.Courier{}, nil).
		Once()

	w.runTick(ctx, now)

	require.Equal(t, o2, w.cursor)
}

func TestRunTick_FromUsesCursor(t *testing.T) {
	ctx := context.Background()

	gw := ordermocks.NewMockOrdersGateway(t)
	d := servicemocks.NewDeliveryUsecase(t)

	now := time.Date(2025, 12, 11, 10, 0, 0, 0, time.UTC)

	interval := 10 * time.Second
	cursor := now.Add(-2 * time.Second)

	w := mkWorker(gw, d, interval, cursor)

	gw.On("ListNewOrders", ctx, cursor).
		Return([]ordergw.Order{}, nil).
		Once()

	w.runTick(ctx, now)

	require.Equal(t, cursor, w.cursor)
	d.AssertNotCalled(t, "Assign")
}

func TestRunTick_GatewayErr(t *testing.T) {
	ctx := context.Background()

	gw := ordermocks.NewMockOrdersGateway(t)
	d := servicemocks.NewDeliveryUsecase(t)

	now := time.Date(2025, 12, 11, 10, 0, 0, 0, time.UTC)
	cursor := now.Add(-1 * time.Hour)
	interval := 5 * time.Second

	w := mkWorker(gw, d, interval, cursor)

	from := calcFrom(now, interval, cursor)

	gw.On("ListNewOrders", ctx, from).
		Return(nil, errors.New("boom")).
		Once()

	w.runTick(ctx, now)

	require.Equal(t, cursor, w.cursor)
	d.AssertNotCalled(t, "Assign")
}

func TestRunTick_SkipEmptyID(t *testing.T) {
	ctx := context.Background()

	gw := ordermocks.NewMockOrdersGateway(t)
	d := servicemocks.NewDeliveryUsecase(t)

	now := time.Date(2025, 12, 11, 10, 0, 0, 0, time.UTC)
	cursor := now.Add(-1 * time.Hour)
	interval := 5 * time.Second

	w := mkWorker(gw, d, interval, cursor)

	from := calcFrom(now, interval, cursor)

	goodCreated := now.Add(-1 * time.Second)

	gw.On("ListNewOrders", ctx, from).
		Return([]ordergw.Order{
			{ID: "", CreatedAt: now.Add(-2 * time.Second)},
			{ID: "good", CreatedAt: goodCreated},
			{ID: "", CreatedAt: now.Add(-500 * time.Millisecond)},
		}, nil).
		Once()

	d.On("Assign", ctx, "good", now).
		Return(domain.Delivery{}, domain.Courier{}, nil).
		Once()

	w.runTick(ctx, now)

	require.Equal(t, goodCreated, w.cursor)
}

type countingGateway struct{ calls atomic.Int64 }

func (g *countingGateway) ListNewOrders(ctx context.Context, from time.Time) ([]ordergw.Order, error) {
	g.calls.Add(1)
	return nil, nil
}

func TestStartWorker_TicksThenCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	gw := &countingGateway{}
	d := servicemocks.NewDeliveryUsecase(t)

	StartOrderAssignmentWorker(ctx, gw, d, 2*time.Millisecond)

	require.Eventually(t, func() bool {
		return gw.calls.Load() > 0
	}, 200*time.Millisecond, 5*time.Millisecond)

	cancel()
	time.Sleep(10 * time.Millisecond)
}

func TestStartWorker_DefaultInterval(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	gw := &countingGateway{}
	d := servicemocks.NewDeliveryUsecase(t)

	StartOrderAssignmentWorker(ctx, gw, d, 0)

	cancel()
	time.Sleep(10 * time.Millisecond)
}
