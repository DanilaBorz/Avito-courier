package service

import (
	"context"
	"fmt"
	"time"

	ordergw "service-courier/internal/gateway/order"
)

type OrdersGateway interface {
	ListNewOrders(ctx context.Context, from time.Time) ([]ordergw.Order, error)
}

type ordersWorker struct {
	gw         OrdersGateway
	deliveries DeliveryUsecase
	interval   time.Duration
	cursor     time.Time
}

func (w *ordersWorker) runTick(ctx context.Context, now time.Time) {
	from := now.Add(-w.interval)
	if w.cursor.After(from) {
		from = w.cursor
	}
	orders, err := w.gw.ListNewOrders(ctx, from)
	if err != nil {
		fmt.Printf("orders worker: ListNewOrders failed: %v\n", err)
		return
	}
	if len(orders) == 0 {
		fmt.Printf("orders worker: no new orders since %s\n", from.Format(time.RFC3339))
		return
	}

	fmt.Printf("orders worker: got %d new orders since %s\n", len(orders), from.Format(time.RFC3339))

	maxCreated := w.cursor

	for _, o := range orders {
		if o.ID == "" {
			continue
		}

		if o.CreatedAt.After(maxCreated) {
			maxCreated = o.CreatedAt
		}

		_, _, err := w.deliveries.Assign(ctx, o.ID, now)
		if err != nil {
			fmt.Printf("orders worker: assign order %s failed: %v\n", o.ID, err)
			continue
		}
		fmt.Printf("orders worker: assigned order = %s\n", o.ID)
	}

	if maxCreated.After(w.cursor) {
		w.cursor = maxCreated
		fmt.Printf("orders worker: cursor advanced to %s\n", w.cursor.Format(time.RFC3339))
	}
}

func StartOrderAssignmentWorker(
	ctx context.Context,
	gw OrdersGateway,
	deliveries DeliveryUsecase,
	interval time.Duration,
) {
	const defaultInterval = 5 * time.Second

	if interval <= 0 {
		interval = defaultInterval
	}

	w := &ordersWorker{
		gw:         gw,
		deliveries: deliveries,
		interval:   interval,
	}

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				fmt.Println("orders worker: context canceled, stop")
				return

			case now := <-ticker.C:
				w.runTick(ctx, now)
			}
		}
	}()
}
