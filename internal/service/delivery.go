package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"service-courier/internal/apperr"
	"service-courier/internal/domain"
)

//go:generate mockery --name=DeliveryUsecase --output=./mocks --outpkg=mocks
//go:generate mockery --name=deliveryRepository --output=./mocks --outpkg=mocks --filename=MockDeliveryRepository.go --structname=MockDeliveryRepository
//go:generate mockery --name=availableCourierFinder --output=./mocks --outpkg=mocks --filename=MockAvailableCourierFinder.go --structname=MockAvailableCourierFinder

type DeliveryUsecase interface {
	Assign(ctx context.Context, orderID string, now time.Time) (domain.Delivery, domain.Courier, error)
	Unassign(ctx context.Context, orderID string) (int64, error)
	Complete(ctx context.Context, orderID string, completedAt time.Time) (int64, error)
	StartOverdueWatcher(ctx context.Context, interval time.Duration)
}

type deliveryRepository interface {
	CreateDeliveryAndMarkBusy(ctx context.Context, courierID int64, orderID string, deadline time.Time) (domain.Delivery, error)
	DeleteDeliveryAndMarkAvailable(ctx context.Context, orderID string) (int64, error)
	GetByOrderID(ctx context.Context, orderID string) (domain.Delivery, error)
	ReleaseOverdueCouriers(ctx context.Context, now time.Time) (int64, error)
	CompleteDeliveryAndMarkAvailable(ctx context.Context, orderID string, completedAt time.Time) (int64, error)
}

type availableCourierFinder interface {
	FindLeastLoadedAvailable(ctx context.Context, now time.Time) (domain.Courier, error)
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

func validateInput(orderID string) error {
	if strings.TrimSpace(orderID) == "" {
		return apperr.ErrValidation
	}
	return nil
}

func (s *deliveryService) Assign(ctx context.Context, orderID string, now time.Time) (domain.Delivery, domain.Courier, error) {
	if err := validateInput(orderID); err != nil {
		return domain.Delivery{}, domain.Courier{}, err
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
	if err := validateInput(orderID); err != nil {
		return 0, err
	}

	courierID, err := s.repo.DeleteDeliveryAndMarkAvailable(ctx, orderID)
	if err != nil {
		return 0, fmt.Errorf("unassign delivery: %w", err)
	}

	return courierID, nil
}

func (s *deliveryService) Complete(ctx context.Context, orderID string, completedAt time.Time) (int64, error) {
	if err := validateInput(orderID); err != nil {
		return 0, err
	}
	if completedAt.IsZero() {
		completedAt = time.Now().UTC()
	}
	courierID, err := s.repo.CompleteDeliveryAndMarkAvailable(ctx, orderID, completedAt)
	if err != nil {
		return 0, fmt.Errorf("complete delivery: %w", err)
	}
	return courierID, nil
}

func (s *deliveryService) StartOverdueWatcher(ctx context.Context, interval time.Duration) {
	const defaultInterval = 10 * time.Second

	if interval <= 0 {
		interval = defaultInterval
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
