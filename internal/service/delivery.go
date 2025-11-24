package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"service-courier/internal/apperr"
	"service-courier/internal/domain"
)

type deliveryRepository interface {
	CreateDeliveryAndMarkBusy(ctx context.Context, courierID int64, orderID string, deadline time.Time) (domain.Delivery, error)
	DeleteDeliveryAndMarkAvailable(ctx context.Context, orderID string) (int64, error)
	GetByOrderID(ctx context.Context, orderID string) (domain.Delivery, error)
	ReleaseOverdueCouriers(ctx context.Context, now time.Time) (int64, error)
}

type availableCourierFinder interface {
	FindLeastLoadedAvailable(ctx context.Context, now time.Time) (domain.Courier, error)
}

type DeliveryUsecase interface {
	Assign(ctx context.Context, orderID string, now time.Time) (domain.Delivery, domain.Courier, error)
	Unassign(ctx context.Context, orderID string) (int64, error)
	StartOverdueWatcher(ctx context.Context, interval time.Duration)
}

type deliveryService struct {
	couriers availableCourierFinder
	repo     deliveryRepository
	factory  DeliveryFactory
}

func NewDeliveryService(
	couriers availableCourierFinder,
	repo deliveryRepository,
	factory DeliveryFactory,
) DeliveryUsecase {
	return &deliveryService{
		couriers: couriers,
		repo:     repo,
		factory:  factory,
	}
}

func (s *deliveryService) Assign(ctx context.Context, orderID string, now time.Time) (domain.Delivery, domain.Courier, error) {
	if orderID == "" {
		return domain.Delivery{}, domain.Courier{}, apperr.ErrValidation
	}

	c, err := s.couriers.FindLeastLoadedAvailable(ctx, now)
	if err != nil {
		if errors.Is(err, apperr.ErrNotFound) {
			return domain.Delivery{}, domain.Courier{}, apperr.ErrConflict
		}
		return domain.Delivery{}, domain.Courier{}, fmt.Errorf("find available courier: %w", err)
	}

	d, err := s.factory.Create(orderID, c, now)
	if err != nil {
		if errors.Is(err, apperr.ErrValidation) {
			return domain.Delivery{}, domain.Courier{}, err
		}
		return domain.Delivery{}, domain.Courier{}, fmt.Errorf("build delivery: %w", err)
	}

	d, err = s.repo.CreateDeliveryAndMarkBusy(ctx, d.CourierID, d.OrderID, d.Deadline)
	if err != nil {
		if errors.Is(err, apperr.ErrConflict) {
			return domain.Delivery{}, domain.Courier{}, err
		}
		return domain.Delivery{}, domain.Courier{}, fmt.Errorf("assign delivery: %w", err)
	}

	return d, c, nil
}

func (s *deliveryService) Unassign(ctx context.Context, orderID string) (int64, error) {
	if orderID == "" {
		return 0, apperr.ErrValidation
	}

	courierID, err := s.repo.DeleteDeliveryAndMarkAvailable(ctx, orderID)
	if err != nil {
		if errors.Is(err, apperr.ErrNotFound) {
			return 0, err
		}
		return 0, fmt.Errorf("unassign delivery: %w", err)
	}
	return courierID, nil
}

func (s *deliveryService) StartOverdueWatcher(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 10 * time.Second
	}

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				now := time.Now().UTC()
				if _, err := s.repo.ReleaseOverdueCouriers(ctx, now); err != nil {
					log.Printf("delivery watcher: ReleaseOverdueCouriers failed: %v", err)
				}
			}
		}
	}()
}
