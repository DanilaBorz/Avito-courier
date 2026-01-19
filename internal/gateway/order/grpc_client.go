package order

import (
	"context"
	"fmt"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
	orderpb "service-courier/internal/gateway/orderpb"
)

var (
	gatewayRetriesTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "gateway_retries_total",
			Help: "Total number of retries when calling order service",
		},
		[]string{"method", "status"},
	)
)

type Logger interface {
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
}

type GRPCClient struct {
	conn       *grpc.ClientConn
	cli        orderpb.OrdersServiceClient
	closeFn    func() error
	logger     Logger
	maxRetries int
	baseDelay  time.Duration
}

func newGRPCClientWithStub(cli orderpb.OrdersServiceClient, closeFn func() error, logger Logger, maxRetries int, baseDelay time.Duration) *GRPCClient {
	return &GRPCClient{
		conn:       nil,
		cli:        cli,
		closeFn:    closeFn,
		logger:     logger,
		maxRetries: maxRetries,
		baseDelay:  baseDelay,
	}
}

func NewGRPCClient(ctx context.Context, addr string, logger Logger, maxRetries int, baseDelay time.Duration) (*GRPCClient, error) {
	conn, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("grpc dial: %w", err)
	}

	cli := orderpb.NewOrdersServiceClient(conn)

	return newGRPCClientWithStub(cli, conn.Close, logger, maxRetries, baseDelay), nil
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

func (c *GRPCClient) isRetryable(err error) bool {
	st, ok := status.FromError(err)
	if !ok {
		return false
	}
	switch st.Code() {
	case codes.ResourceExhausted,
		codes.Unavailable,
		codes.DeadlineExceeded:
		return true
	default:
		return false
	}
}

func (c *GRPCClient) ListNewOrders(ctx context.Context, from time.Time) ([]Order, error) {
	var resp *orderpb.GetOrdersResponse
	var err error

	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			delay := c.baseDelay * time.Duration(1<<(attempt-1))
			c.logger.Warn("retrying grpc GetOrders", "from", from, "attempt", attempt, "delay", delay)

			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}

		resp, err = c.cli.GetOrders(ctx, &orderpb.GetOrdersRequest{
			From: timestamppb.New(from),
		})

		if err == nil {
			break
		}

		if !c.isRetryable(err) {
			break
		}

		st, _ := status.FromError(err)
		gatewayRetriesTotal.WithLabelValues("GetOrders", st.Code().String()).Inc()
	}

	if err != nil {
		c.logger.Error("grpc GetOrders failed after retries",
			"from", from,
			"attempts", c.maxRetries+1,
			"error", err,
		)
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
	var resp *orderpb.GetOrderByIdResponse
	var err error

	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			delay := c.baseDelay * time.Duration(1<<(attempt-1))
			c.logger.Warn("retrying grpc GetOrderById", "order_id", orderID, "attempt", attempt, "delay", delay)

			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return OrderInfo{}, ctx.Err()
			}
		}

		resp, err = c.cli.GetOrderById(ctx, &orderpb.GetOrderByIdRequest{Id: orderID})
		if err == nil {
			break
		}

		if !c.isRetryable(err) {
			break
		}

		st, _ := status.FromError(err)
		gatewayRetriesTotal.WithLabelValues("GetOrderById", st.Code().String()).Inc()
	}

	if err != nil {
		c.logger.Error("grpc GetOrderById failed after retries",
			"order_id", orderID,
			"attempts", c.maxRetries+1,
			"error", err,
		)
		return OrderInfo{}, fmt.Errorf("grpc GetOrderById: %w", err)
	}

	if resp.Order == nil {
		return OrderInfo{}, fmt.Errorf("grpc GetOrderById: order is nil")
	}

	return OrderInfo{
		OrderID:   resp.Order.Id,
		Status:    resp.Order.Status,
		CreatedAt: resp.Order.CreatedAt.AsTime().Format(time.RFC3339),
	}, nil
}
