package order

import (
	"context"
	"errors"
	"testing"
	"time"

	orderpb "service-courier/internal/gateway/orderpb"
	pbmocks "service-courier/internal/gateway/orderpb/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type nopLogger struct{}

func (n *nopLogger) Debug(msg string, args ...any) {}
func (n *nopLogger) Info(msg string, args ...any)  {}
func (n *nopLogger) Warn(msg string, args ...any)  {}
func (n *nopLogger) Error(msg string, args ...any) {}

func TestClient_ListOK(t *testing.T) {
	cli := pbmocks.NewMockOrdersServiceClient(t)

	from := time.Date(2025, 12, 11, 10, 0, 0, 0, time.UTC)

	resp := &orderpb.GetOrdersResponse{
		Orders: []*orderpb.Order{
			nil,
			{Id: "o1", CreatedAt: timestamppb.New(from.Add(1 * time.Second))},
			{Id: "o2", CreatedAt: timestamppb.New(from.Add(2 * time.Second))},
		},
	}

	cli.On(
		"GetOrders",
		mock.Anything,
		mock.MatchedBy(func(req *orderpb.GetOrdersRequest) bool {
			return req != nil && req.From != nil && req.From.AsTime().Equal(from)
		}),
		mock.Anything,
	).Return(resp, nil).Once()

	c := newGRPCClientWithStub(cli, nil, &nopLogger{})

	got, err := c.ListNewOrders(context.Background(), from)
	require.NoError(t, err)

	require.Len(t, got, 2)
	require.Equal(t, "o1", got[0].ID)
	require.True(t, got[0].CreatedAt.Equal(resp.Orders[1].CreatedAt.AsTime()))
	require.Equal(t, "o2", got[1].ID)
	require.True(t, got[1].CreatedAt.Equal(resp.Orders[2].CreatedAt.AsTime()))
}

func TestClient_ListErr(t *testing.T) {
	cli := pbmocks.NewMockOrdersServiceClient(t)

	cli.On("GetOrders", mock.Anything, mock.Anything, mock.Anything).
		Return((*orderpb.GetOrdersResponse)(nil), errors.New("boom")).
		Once()

	c := newGRPCClientWithStub(cli, nil, &nopLogger{})

	_, err := c.ListNewOrders(context.Background(), time.Now().UTC())
	require.Error(t, err)
	require.Contains(t, err.Error(), "grpc GetOrders")
}

func TestClient_CloseFn(t *testing.T) {
	cli := pbmocks.NewMockOrdersServiceClient(t)

	calls := 0
	c := newGRPCClientWithStub(cli, func() error { calls++; return nil }, &nopLogger{})

	require.NoError(t, c.Close())
	require.Equal(t, 1, calls)
}

func TestClient_CloseNil(t *testing.T) {
	var c *GRPCClient
	require.NoError(t, c.Close())
}

func TestClient_CloseNoFnNoConn(t *testing.T) {
	cli := pbmocks.NewMockOrdersServiceClient(t)
	c := newGRPCClientWithStub(cli, nil, &nopLogger{})
	require.NoError(t, c.Close())
}

func TestClient_CloseConn(t *testing.T) {
	cli := pbmocks.NewMockOrdersServiceClient(t)

	conn, err := grpc.NewClient(
		"127.0.0.1:1",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)
	defer conn.Close()

	c := &GRPCClient{conn: conn, cli: cli, logger: &nopLogger{}}

	require.NoError(t, c.Close())
}

func TestNew_OK(t *testing.T) {
	c, err := NewGRPCClient(context.Background(), "127.0.0.1:1", &nopLogger{})
	require.NoError(t, err)
	require.NoError(t, c.Close())
}

func TestNew_BadAddr(t *testing.T) {
	_, err := NewGRPCClient(context.Background(), "%", &nopLogger{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "grpc dial")
}

func TestClient_GetOrder_OK(t *testing.T) {
	cli := pbmocks.NewMockOrdersServiceClient(t)

	orderID := "test-id-123"
	createdAt := time.Date(2025, 12, 11, 10, 0, 0, 0, time.UTC)

	resp := &orderpb.GetOrderByIdResponse{
		Order: &orderpb.Order{
			Id:        orderID,
			Status:    "created",
			CreatedAt: timestamppb.New(createdAt),
		},
	}

	cli.On("GetOrderById",
		mock.Anything,
		mock.MatchedBy(func(req *orderpb.GetOrderByIdRequest) bool {
			return req.Id == orderID
		}),
		mock.Anything,
	).Return(resp, nil).Once()

	c := newGRPCClientWithStub(cli, nil, &nopLogger{})

	info, err := c.GetOrder(context.Background(), orderID)
	require.NoError(t, err)

	assert.Equal(t, orderID, info.OrderID)
	assert.Equal(t, "created", info.Status)
	assert.Equal(t, createdAt.Format(time.RFC3339), info.CreatedAt)
}

func TestClient_GetOrder_Err(t *testing.T) {
	cli := pbmocks.NewMockOrdersServiceClient(t)

	cli.On("GetOrderById", mock.Anything, mock.Anything, mock.Anything).
		Return((*orderpb.GetOrderByIdResponse)(nil), errors.New("rpc error")).
		Once()

	c := newGRPCClientWithStub(cli, nil, &nopLogger{})

	_, err := c.GetOrder(context.Background(), "any-id")
	require.Error(t, err)
	require.Contains(t, err.Error(), "grpc GetOrderById")
	require.Contains(t, err.Error(), "rpc error")
}

func TestClient_GetOrder_NilOrder(t *testing.T) {
	cli := pbmocks.NewMockOrdersServiceClient(t)

	resp := &orderpb.GetOrderByIdResponse{
		Order: nil,
	}

	cli.On("GetOrderById", mock.Anything, mock.Anything, mock.Anything).
		Return(resp, nil).Once()

	c := newGRPCClientWithStub(cli, nil, &nopLogger{})

	_, err := c.GetOrder(context.Background(), "any-id")
	require.Error(t, err)
	require.Contains(t, err.Error(), "order is nil")
}
