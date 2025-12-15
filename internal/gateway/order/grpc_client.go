package order

import (
	"context"
	"fmt"
	"time"

	orderpb "service-courier/internal/gateway/orderpb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type GRPCClient struct {
	conn    *grpc.ClientConn
	cli     orderpb.OrdersServiceClient
	closeFn func() error
}

func newGRPCClientWithStub(cli orderpb.OrdersServiceClient, closeFn func() error) *GRPCClient {
	return &GRPCClient{
		conn:    nil,
		cli:     cli,
		closeFn: closeFn,
	}
}

func NewGRPCClient(ctx context.Context, addr string) (*GRPCClient, error) {
	conn, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("grpc dial: %w", err)
	}

	cli := orderpb.NewOrdersServiceClient(conn)

	return newGRPCClientWithStub(cli, conn.Close), nil
}

func (c *GRPCClient) Close() error {
	if c == nil {
		return nil
	}
	if c.closeFn != nil {
		return c.closeFn()
	}
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

func (c *GRPCClient) ListNewOrders(ctx context.Context, from time.Time) ([]Order, error) {
	resp, err := c.cli.GetOrders(ctx, &orderpb.GetOrdersRequest{
		From: timestamppb.New(from),
	})
	if err != nil {
		return nil, fmt.Errorf("grpc GetOrders: %w", err)
	}

	out := make([]Order, 0, len(resp.Orders))
	for _, o := range resp.Orders {
		if o == nil {
			continue
		}
		out = append(out, Order{
			ID:        o.Id,
			CreatedAt: o.CreatedAt.AsTime(),
		})
	}

	return out, nil
}
