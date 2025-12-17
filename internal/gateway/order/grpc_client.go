package order

import (
	"context"
	"fmt"
	"time"

	orderpb "service-courier/internal/gateway/orderpb"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type GRPCClient struct {
	conn    *grpc.ClientConn
	cli     orderpb.OrdersServiceClient
	closeFn func() error
	logger  *zap.Logger
}

func newGRPCClientWithStub(cli orderpb.OrdersServiceClient, closeFn func() error, logger *zap.Logger) *GRPCClient {
	return &GRPCClient{
		conn:    nil,
		cli:     cli,
		closeFn: closeFn,
		logger:  logger,
	}
}

func NewGRPCClient(ctx context.Context, addr string, logger *zap.Logger) (*GRPCClient, error) {
	conn, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("grpc dial: %w", err)
	}

	logger.Info("grpc client connected", zap.String("addr", addr))

	cli := orderpb.NewOrdersServiceClient(conn)

	return newGRPCClientWithStub(cli, conn.Close, logger), nil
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
		c.logger.Error("grpc GetOrders failed", zap.Error(err))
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

func (c *GRPCClient) GetOrder(ctx context.Context, orderID string) (OrderInfo, error) {
	resp, err := c.cli.GetOrderById(ctx, &orderpb.GetOrderByIdRequest{
		Id: orderID,
	})
	if err != nil {
		c.logger.Error("grpc GetOrderById failed",
			zap.String("order_id", orderID),
			zap.Error(err),
		)
		return OrderInfo{}, fmt.Errorf("grpc GetOrderById: %w", err)
	}

	if resp.Order == nil {
		c.logger.Warn("grpc returned empty order", zap.String("order_id", orderID))
		return OrderInfo{}, fmt.Errorf("grpc GetOrderById: order is nil")
	}

	return OrderInfo{
		OrderID:   resp.Order.Id,
		Status:    resp.Order.Status,
		CreatedAt: resp.Order.CreatedAt.AsTime().Format(time.RFC3339),
	}, nil
}
