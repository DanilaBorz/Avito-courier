package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"service-courier/internal/apperr"
	"service-courier/internal/domain"
)

type courierRepository interface {
	GetCourier(ctx context.Context, id int64) (domain.Courier, error)
	ListCouriers(ctx context.Context) ([]domain.Courier, error)
	CreateCourier(ctx context.Context, c *domain.Courier) error
	UpdateCourierPartial(ctx context.Context, id int64, name, phone, status *string) (*domain.Courier, error)
}

type couriersService struct {
	repo    courierRepository
	timeout time.Duration
}

func NewCouriersService(repo courierRepository) *couriersService {
	return &couriersService{
		repo:    repo,
		timeout: 3 * time.Second,
	}
}

func NewCouriersServiceWithTimeout(repo courierRepository, timeout time.Duration) *couriersService {
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	return &couriersService{
		repo:    repo,
		timeout: timeout,
	}
}

func (s *couriersService) GetByID(ctx context.Context, id int64) (domain.Courier, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	c, err := s.repo.GetCourier(ctx, id)
	if err != nil {
		if errors.Is(err, apperr.ErrNotFound) {
			return domain.Courier{}, err
		}
		return domain.Courier{}, fmt.Errorf("get courier id=%d: %w", id, err)
	}
	return c, nil
}

func (s *couriersService) List(ctx context.Context) ([]domain.Courier, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	list, err := s.repo.ListCouriers(ctx)
	if err != nil {
		return nil, fmt.Errorf("list couriers: %w", err)
	}
	return list, nil
}

type createParams struct {
	name   string
	phone  string
	status string
}

type updateParams struct {
	id     int64
	name   *string
	phone  *string
	status *string
}

func (s *couriersService) Create(ctx context.Context, name, phone, status string) (*domain.Courier, error) {
	return s.create(ctx, createParams{
		name:   name,
		phone:  phone,
		status: status,
	})
}

func (s *couriersService) create(ctx context.Context, p createParams) (*domain.Courier, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	c := &domain.Courier{Name: p.name, Phone: p.phone, Status: p.status}

	err := s.repo.CreateCourier(ctx, c)
	if err != nil {
		if errors.Is(err, apperr.ErrConflict) || errors.Is(err, apperr.ErrValidation) {
			return nil, err
		}
		return nil, fmt.Errorf("create courier: %w", err)
	}

	return c, nil
}

func (s *couriersService) Update(ctx context.Context, id int64, name, phone, status *string) (*domain.Courier, error) {
	return s.update(ctx, updateParams{
		id:     id,
		name:   name,
		phone:  phone,
		status: status,
	})
}

func (s *couriersService) update(ctx context.Context, p updateParams) (*domain.Courier, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	c, err := s.repo.UpdateCourierPartial(ctx, p.id, p.name, p.phone, p.status)
	if err != nil {
		if errors.Is(err, apperr.ErrNotFound) ||
			errors.Is(err, apperr.ErrConflict) ||
			errors.Is(err, apperr.ErrValidation) {
			return nil, err
		}
		return nil, fmt.Errorf("update courier id=%d: %w", p.id, err)
	}

	return c, nil
}
