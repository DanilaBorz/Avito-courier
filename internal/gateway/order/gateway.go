package order

import (
	"context"
	"time"
)

type OrderInfo struct {
	OrderID   string `json:"order_id"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

// Order использовал для 7 домашки (в мэйне пока отключиил StartOrderAssignmentWorker, мб нужно 2 мэйн??)
type Order struct {
	ID        string
	CreatedAt time.Time
}

//go:generate mockery --name=Gateway --output=./mocks --outpkg=mocks --filename=MockOrdersGateway.go --structname=MockOrdersGateway
type Gateway interface {
	ListNewOrders(ctx context.Context, from time.Time) ([]Order, error)
	GetOrder(ctx context.Context, orderID string) (OrderInfo, error)
}
