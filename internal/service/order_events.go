package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"service-courier/internal/apperr"
	ordergw "service-courier/internal/gateway/order"

	"github.com/jackc/pgx/v5/pgconn"
	"go.uber.org/zap"
)

type OrderEvent struct {
	OrderID   string `json:"order_id"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

type OrderEventsUsecase interface {
	Handle(ctx context.Context, e OrderEvent) error
}

type orderEventHandler func(ctx context.Context, e OrderEvent) error

type orderEventsService struct {
	delivery DeliveryUsecase
	orders   ordergw.Gateway
	handlers map[string]orderEventHandler
	logger   *zap.Logger
}

func NewOrderEventsUsecase(delivery DeliveryUsecase, orders ordergw.Gateway, logger *zap.Logger) OrderEventsUsecase {
	s := &orderEventsService{
		delivery: delivery,
		orders:   orders,
		logger:   logger,
	}
	s.handlers = map[string]orderEventHandler{
		"created":   s.onCreated,
		"cancelled": s.onCancelled,
		"completed": s.onCompleted,
	}
	return s
}

func (s *orderEventsService) Handle(ctx context.Context, e OrderEvent) error {
	e.OrderID = strings.TrimSpace(e.OrderID)
	e.Status = strings.TrimSpace(e.Status)

	if e.OrderID == "" || e.Status == "" {
		s.logger.Warn("incoming event invalid", zap.Any("event", e))
		return fmt.Errorf("invalid event: empty order_id/status")
	}

	h, ok := s.handlers[e.Status]
	if !ok {
		s.logger.Debug("event skipped: unknown status",
			zap.String("order_id", e.OrderID),
			zap.String("status", e.Status),
		)
		return nil
	}

	return h(ctx, e)
}

func (s *orderEventsService) ensureStatus(ctx context.Context, orderID string, expected string) (bool, error) {
	info, err := s.orders.GetOrder(ctx, orderID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			s.logger.Warn("event skipped: order not found in source service", zap.String("order_id", orderID))
			return false, nil
		}
		return false, fmt.Errorf("gateway check status: %w", err)
	}

	if !strings.EqualFold(info.Status, expected) {
		s.logger.Info("event skipped: status mismatch",
			zap.String("order_id", orderID),
			zap.String("event_status", expected),
			zap.String("actual_status", info.Status),
		)
		return false, nil
	}
	return true, nil
}

func parseTime(s string) time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}
	}
	return t
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}

func (s *orderEventsService) onCreated(ctx context.Context, e OrderEvent) error {
	ok, err := s.ensureStatus(ctx, e.OrderID, "created")
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}

	now := parseTime(e.CreatedAt)
	if now.IsZero() {
		now = time.Now().UTC()
	}

	_, _, err = s.delivery.Assign(ctx, e.OrderID, now)
	if err != nil {
		if isUniqueViolation(err) {
			s.logger.Info("event duplicate: order already assigned", zap.String("order_id", e.OrderID))
			return nil
		}
		s.logger.Error("failed to handle created event", zap.String("order_id", e.OrderID), zap.Error(err))
		return err
	}

	s.logger.Info("event handled: order assigned", zap.String("order_id", e.OrderID))
	return nil
}

func (s *orderEventsService) onCancelled(ctx context.Context, e OrderEvent) error {
	ok, err := s.ensureStatus(ctx, e.OrderID, "cancelled")
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}

	_, err = s.delivery.Unassign(ctx, e.OrderID)
	if err != nil {
		if errors.Is(err, apperr.ErrNotFound) {
			s.logger.Info("event duplicate: order already unassigned/not found", zap.String("order_id", e.OrderID))
			return nil
		}
		s.logger.Error("failed to handle cancelled event", zap.String("order_id", e.OrderID), zap.Error(err))
		return err
	}

	s.logger.Info("event handled: order unassigned", zap.String("order_id", e.OrderID))
	return nil
}

func (s *orderEventsService) onCompleted(ctx context.Context, e OrderEvent) error {
	ok, err := s.ensureStatus(ctx, e.OrderID, "completed")
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}

	t := parseTime(e.CreatedAt)
	if t.IsZero() {
		t = time.Now().UTC()
	}

	_, err = s.delivery.Complete(ctx, e.OrderID, t)
	if err != nil {
		if errors.Is(err, apperr.ErrNotFound) {
			s.logger.Info("event skipped: order to complete not found", zap.String("order_id", e.OrderID))
			return nil
		}
		s.logger.Error("failed to handle completed event", zap.String("order_id", e.OrderID), zap.Error(err))
		return err
	}

	s.logger.Info("event handled: order completed", zap.String("order_id", e.OrderID))
	return nil
}
