package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"service-courier/internal/apperr"
	"service-courier/internal/domain"
	ordergw "service-courier/internal/gateway/order"
	gwmocks "service-courier/internal/gateway/order/mocks"
	"service-courier/internal/service/mocks"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func newPgUniqueErr() error {
	return &pgconn.PgError{Code: "23505"}
}

func TestOrderEvents_Handle_InvalidInput(t *testing.T) {
	svc := NewOrderEventsUsecase(nil, nil, zap.NewNop())

	err := svc.Handle(context.Background(), OrderEvent{OrderID: "", Status: "created"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid event")

	err = svc.Handle(context.Background(), OrderEvent{OrderID: "123", Status: ""})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid event")
}

func TestOrderEvents_Handle_UnknownStatus(t *testing.T) {
	svc := NewOrderEventsUsecase(nil, nil, zap.NewNop())
	err := svc.Handle(context.Background(), OrderEvent{OrderID: "1", Status: "unknown_status_xyz"})
	assert.NoError(t, err)
}

func TestOrderEvents_Created_Success(t *testing.T) {
	delivery := mocks.NewDeliveryUsecase(t)
	gateway := gwmocks.NewMockOrdersGateway(t)
	svc := NewOrderEventsUsecase(delivery, gateway, zap.NewNop())

	ctx := context.Background()
	event := OrderEvent{
		OrderID:   "ord-1",
		Status:    "created",
		CreatedAt: "2025-01-01T12:00:00Z",
	}

	gateway.On("GetOrder", ctx, "ord-1").
		Return(ordergw.OrderInfo{Status: "created"}, nil)

	delivery.On("Assign", ctx, "ord-1", mock.AnythingOfType("time.Time")).
		Return(domain.Delivery{}, domain.Courier{}, nil)

	err := svc.Handle(ctx, event)
	require.NoError(t, err)
}

func TestOrderEvents_Created_GatewayError(t *testing.T) {
	gateway := gwmocks.NewMockOrdersGateway(t)
	svc := NewOrderEventsUsecase(nil, gateway, zap.NewNop())

	gateway.On("GetOrder", mock.Anything, "ord-1").
		Return(ordergw.OrderInfo{}, errors.New("network error"))

	err := svc.Handle(context.Background(), OrderEvent{OrderID: "ord-1", Status: "created"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "gateway check status")
}

func TestOrderEvents_Created_OrderNotFound_Skipped(t *testing.T) {
	gateway := gwmocks.NewMockOrdersGateway(t)
	svc := NewOrderEventsUsecase(nil, gateway, zap.NewNop())

	gateway.On("GetOrder", mock.Anything, "ord-1").
		Return(ordergw.OrderInfo{}, errors.New("rpc error: code = Unknown desc = not found"))

	err := svc.Handle(context.Background(), OrderEvent{OrderID: "ord-1", Status: "created"})
	require.NoError(t, err)
}

func TestOrderEvents_Created_StatusMismatch(t *testing.T) {
	gateway := gwmocks.NewMockOrdersGateway(t)
	svc := NewOrderEventsUsecase(nil, gateway, zap.NewNop())

	gateway.On("GetOrder", mock.Anything, "ord-1").
		Return(ordergw.OrderInfo{Status: "cancelled"}, nil)

	err := svc.Handle(context.Background(), OrderEvent{OrderID: "ord-1", Status: "created"})
	require.NoError(t, err)
}

func TestOrderEvents_Created_AssignUniqueViolation(t *testing.T) {
	delivery := mocks.NewDeliveryUsecase(t)
	gateway := gwmocks.NewMockOrdersGateway(t)
	svc := NewOrderEventsUsecase(delivery, gateway, zap.NewNop())

	gateway.On("GetOrder", mock.Anything, "ord-1").
		Return(ordergw.OrderInfo{Status: "created"}, nil)

	delivery.On("Assign", mock.Anything, "ord-1", mock.Anything).
		Return(domain.Delivery{}, domain.Courier{}, newPgUniqueErr())

	err := svc.Handle(context.Background(), OrderEvent{OrderID: "ord-1", Status: "created"})
	require.NoError(t, err)
}

func TestOrderEvents_Created_AssignError(t *testing.T) {
	delivery := mocks.NewDeliveryUsecase(t)
	gateway := gwmocks.NewMockOrdersGateway(t)
	svc := NewOrderEventsUsecase(delivery, gateway, zap.NewNop())

	gateway.On("GetOrder", mock.Anything, "ord-1").
		Return(ordergw.OrderInfo{Status: "created"}, nil)

	delivery.On("Assign", mock.Anything, "ord-1", mock.Anything).
		Return(domain.Delivery{}, domain.Courier{}, errors.New("db fail"))

	err := svc.Handle(context.Background(), OrderEvent{OrderID: "ord-1", Status: "created"})
	require.Error(t, err)
}

func TestOrderEvents_Created_BadTime(t *testing.T) {
	delivery := mocks.NewDeliveryUsecase(t)
	gateway := gwmocks.NewMockOrdersGateway(t)
	svc := NewOrderEventsUsecase(delivery, gateway, zap.NewNop())

	gateway.On("GetOrder", mock.Anything, "ord-1").Return(ordergw.OrderInfo{Status: "created"}, nil)

	delivery.On("Assign", mock.Anything, "ord-1", mock.MatchedBy(func(t time.Time) bool {
		return !t.IsZero()
	})).Return(domain.Delivery{}, domain.Courier{}, nil)

	err := svc.Handle(context.Background(), OrderEvent{OrderID: "ord-1", Status: "created", CreatedAt: "invalid-time"})
	require.NoError(t, err)
}

func TestOrderEvents_Cancelled_Success(t *testing.T) {
	delivery := mocks.NewDeliveryUsecase(t)
	gateway := gwmocks.NewMockOrdersGateway(t)
	svc := NewOrderEventsUsecase(delivery, gateway, zap.NewNop())

	gateway.On("GetOrder", mock.Anything, "ord-1").
		Return(ordergw.OrderInfo{Status: "cancelled"}, nil)

	delivery.On("Unassign", mock.Anything, "ord-1").
		Return(int64(10), nil)

	err := svc.Handle(context.Background(), OrderEvent{OrderID: "ord-1", Status: "cancelled"})
	require.NoError(t, err)
}

func TestOrderEvents_Cancelled_NotFoundInDB(t *testing.T) {
	delivery := mocks.NewDeliveryUsecase(t)
	gateway := gwmocks.NewMockOrdersGateway(t)
	svc := NewOrderEventsUsecase(delivery, gateway, zap.NewNop())

	gateway.On("GetOrder", mock.Anything, "ord-1").
		Return(ordergw.OrderInfo{Status: "cancelled"}, nil)

	delivery.On("Unassign", mock.Anything, "ord-1").
		Return(int64(0), apperr.ErrNotFound)

	err := svc.Handle(context.Background(), OrderEvent{OrderID: "ord-1", Status: "cancelled"})
	require.NoError(t, err)
}

func TestOrderEvents_Cancelled_GatewayCheckFail(t *testing.T) {
	gateway := gwmocks.NewMockOrdersGateway(t)
	svc := NewOrderEventsUsecase(nil, gateway, zap.NewNop())

	gateway.On("GetOrder", mock.Anything, "ord-1").
		Return(ordergw.OrderInfo{}, errors.New("net err"))

	err := svc.Handle(context.Background(), OrderEvent{OrderID: "ord-1", Status: "cancelled"})
	require.Error(t, err)
}

func TestOrderEvents_Completed_Success(t *testing.T) {
	delivery := mocks.NewDeliveryUsecase(t)
	gateway := gwmocks.NewMockOrdersGateway(t)
	svc := NewOrderEventsUsecase(delivery, gateway, zap.NewNop())

	gateway.On("GetOrder", mock.Anything, "ord-1").
		Return(ordergw.OrderInfo{Status: "completed"}, nil)

	delivery.On("Complete", mock.Anything, "ord-1", mock.Anything).
		Return(int64(10), nil)

	err := svc.Handle(context.Background(), OrderEvent{OrderID: "ord-1", Status: "completed"})
	require.NoError(t, err)
}

func TestOrderEvents_Completed_StatusMismatch(t *testing.T) {
	gateway := gwmocks.NewMockOrdersGateway(t)
	svc := NewOrderEventsUsecase(nil, gateway, zap.NewNop())

	gateway.On("GetOrder", mock.Anything, "ord-1").
		Return(ordergw.OrderInfo{Status: "delivering"}, nil)

	err := svc.Handle(context.Background(), OrderEvent{OrderID: "ord-1", Status: "completed"})
	require.NoError(t, err)
}

func TestOrderEvents_Completed_Err(t *testing.T) {
	delivery := mocks.NewDeliveryUsecase(t)
	gateway := gwmocks.NewMockOrdersGateway(t)
	svc := NewOrderEventsUsecase(delivery, gateway, zap.NewNop())

	gateway.On("GetOrder", mock.Anything, "ord-1").
		Return(ordergw.OrderInfo{Status: "completed"}, nil)

	delivery.On("Complete", mock.Anything, "ord-1", mock.Anything).
		Return(int64(0), errors.New("fail"))

	err := svc.Handle(context.Background(), OrderEvent{OrderID: "ord-1", Status: "completed"})
	require.Error(t, err)
}

func TestOrderEvents_Completed_NotFound(t *testing.T) {
	delivery := mocks.NewDeliveryUsecase(t)
	gateway := gwmocks.NewMockOrdersGateway(t)
	svc := NewOrderEventsUsecase(delivery, gateway, zap.NewNop())

	gateway.On("GetOrder", mock.Anything, "ord-1").
		Return(ordergw.OrderInfo{Status: "completed"}, nil)

	delivery.On("Complete", mock.Anything, "ord-1", mock.Anything).
		Return(int64(0), apperr.ErrNotFound)

	err := svc.Handle(context.Background(), OrderEvent{OrderID: "ord-1", Status: "completed"})
	require.NoError(t, err)
}

func TestOrderEvents_Cancelled_StatusMismatch(t *testing.T) {
	gateway := gwmocks.NewMockOrdersGateway(t)
	svc := NewOrderEventsUsecase(nil, gateway, zap.NewNop())

	gateway.On("GetOrder", mock.Anything, "ord-1").
		Return(ordergw.OrderInfo{Status: "created"}, nil)

	err := svc.Handle(context.Background(), OrderEvent{OrderID: "ord-1", Status: "cancelled"})
	require.NoError(t, err)
}

func TestOrderEvents_Cancelled_UnassignGenericError(t *testing.T) {
	delivery := mocks.NewDeliveryUsecase(t)
	gateway := gwmocks.NewMockOrdersGateway(t)
	svc := NewOrderEventsUsecase(delivery, gateway, zap.NewNop())

	gateway.On("GetOrder", mock.Anything, "ord-1").
		Return(ordergw.OrderInfo{Status: "cancelled"}, nil)

	delivery.On("Unassign", mock.Anything, "ord-1").
		Return(int64(0), errors.New("db connection failed"))

	err := svc.Handle(context.Background(), OrderEvent{OrderID: "ord-1", Status: "cancelled"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "db connection failed")
}

func TestOrderEvents_Completed_GatewayError(t *testing.T) {
	gateway := gwmocks.NewMockOrdersGateway(t)
	svc := NewOrderEventsUsecase(nil, gateway, zap.NewNop())

	gateway.On("GetOrder", mock.Anything, "ord-1").
		Return(ordergw.OrderInfo{}, errors.New("rpc failed"))

	err := svc.Handle(context.Background(), OrderEvent{OrderID: "ord-1", Status: "completed"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "gateway check status")
}
