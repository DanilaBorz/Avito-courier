package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"service-courier/internal/apperr"
	"service-courier/internal/domain"
)

//go:generate mockery --name=CouriersUsecase --output=./mocks --outpkg=mocks
//go:generate mockery --name=courierRepository --output=./mocks --outpkg=mocks --filename=MockCourierRepository.go --structname=MockCourierRepository

type CouriersUsecase interface {
	GetByID(ctx context.Context, id int64) (domain.Courier, error)
	List(ctx context.Context) ([]domain.Courier, error)
	Create(ctx context.Context, name, phone, status, transportType string) (*domain.Courier, error)
	Update(ctx context.Context, id int64, name, phone, status, transportType *string) (*domain.Courier, error)
}

type courierRepository interface {
	GetCourier(ctx context.Context, id int64) (domain.Courier, error)
	ListCouriers(ctx context.Context) ([]domain.Courier, error)
	CreateCourier(ctx context.Context, c *domain.Courier) error
	UpdateCourierPartial(ctx context.Context, id int64, name, phone, status, transportType *string) (*domain.Courier, error)
}

type Logger interface {
    Debug(msg string, args ...any)
    Info(msg string, args ...any)
    Warn(msg string, args ...any)
    Error(msg string, args ...any)
}

type couriersService struct {
	repo   courierRepository
	logger Logger
}

func NewCouriersService(repo courierRepository, logger Logger) CouriersUsecase {
	return &couriersService{
		repo:   repo,
		logger: logger,
	}

}

func (s *couriersService) GetByID(ctx context.Context, id int64) (domain.Courier, error) {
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
	list, err := s.repo.ListCouriers(ctx)
	if err != nil {
		return nil, fmt.Errorf("list couriers: %w", err)
	}
	return list, nil
}

type createParams struct {
	name          string
	phone         string
	status        string
	transportType string
}

type updateParams struct {
	id            int64
	name          *string
	phone         *string
	status        *string
	transportType *string
}

func normalizeStatus(s string) (string, error) {
	if s == "" {
		return "available", nil
	}
	switch s {
	case "available", "busy", "paused":
		return s, nil
	default:
		return "", apperr.ErrValidation
	}
}

func normalizeTransportType(t string) (string, error) {
	if t == "" {
		return "on_foot", nil
	}
	switch t {
	case "on_foot", "scooter", "car":
		return t, nil
	default:
		return "", apperr.ErrValidation
	}
}

func (s *couriersService) Create(ctx context.Context, name, phone, status, transportType string) (*domain.Courier, error) {
	return s.create(ctx, createParams{
		name:          name,
		phone:         phone,
		status:        status,
		transportType: transportType,
	})
}

func (s *couriersService) create(ctx context.Context, p createParams) (*domain.Courier, error) {
	normStatus, err := normalizeStatus(p.status)
	if err != nil {
		return nil, err
	}
	normTransport, err := normalizeTransportType(p.transportType)
	if err != nil {
		return nil, err
	}

	c := &domain.Courier{
		Name:          p.name,
		Phone:         p.phone,
		Status:        normStatus,
		TransportType: domain.TransportType(normTransport),
	}

	if err := s.repo.CreateCourier(ctx, c); err != nil {
		if !errors.Is(err, apperr.ErrConflict) && !errors.Is(err, apperr.ErrValidation) {
			s.logger.Error("repo create courier ", err)
		}
		return nil, fmt.Errorf("create courier: %w", err)
	}

	s.logger.Info("courier created",
		"id", c.ID,
		"phone", c.Phone,
	)

	return c, nil
}

func (s *couriersService) Update(
	ctx context.Context,
	id int64,
	name, phone, status, transportType *string,
) (*domain.Courier, error) {
	return s.update(ctx, updateParams{
		id:            id,
		name:          name,
		phone:         phone,
		status:        status,
		transportType: transportType,
	})
}

func (s *couriersService) update(ctx context.Context, p updateParams) (*domain.Courier, error) {
	if p.name != nil {
		v := strings.TrimSpace(*p.name)
		p.name = &v
	}

	if p.phone != nil {
		v := strings.TrimSpace(*p.phone)
		p.phone = &v
	}
	if p.status != nil {
		v, err := normalizeStatus(*p.status)
		if err != nil {
			return nil, err
		}
		p.status = &v
	}

	if p.transportType != nil {
		v, err := normalizeTransportType(*p.transportType)
		if err != nil {
			return nil, err
		}
		p.transportType = &v
	}

	c, err := s.repo.UpdateCourierPartial(ctx, p.id, p.name, p.phone, p.status, p.transportType)
	if err != nil {
		if !errors.Is(err, apperr.ErrNotFound) &&
			!errors.Is(err, apperr.ErrConflict) &&
			!errors.Is(err, apperr.ErrValidation) {
			s.logger.Error("repo update courier ", "id", p.id, err)
		}
		return nil, fmt.Errorf("update courier id=%d: %w", p.id, err)
	}

	s.logger.Info("courier updated", "id", c.ID)

	return c, nil
}
