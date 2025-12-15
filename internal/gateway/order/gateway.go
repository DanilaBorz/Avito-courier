package order

import (
	"context"
	"time"
)

type Order struct {
	ID        string
	CreatedAt time.Time
}

//go:generate mockery --name=Gateway --output=./mocks --outpkg=mocks --filename=MockOrdersGateway.go --structname=MockOrdersGateway

type Gateway interface {
	ListNewOrders(ctx context.Context, from time.Time) ([]Order, error)
}
