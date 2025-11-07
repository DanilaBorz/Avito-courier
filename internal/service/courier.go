package service

import (
	"context"
	"regexp"
	"strings"
	"time"

	"service-courier/internal/apperr"
	"service-courier/internal/domain"
)

type CourierRepository interface {
	GetCourier(ctx context.Context, id int64) (domain.Courier, error)
	ListCouriers(ctx context.Context) ([]domain.Courier, error)
	CreateCourier(ctx context.Context, c *domain.Courier) error
	UpdateCourierPartial(ctx context.Context, id int64, name, phone, status *string) (*domain.Courier, error)
}

type CouriersUsecase interface {
	GetByID(ctx context.Context, id int64) (domain.Courier, error)
	List(ctx context.Context) ([]domain.Courier, error)
	Create(ctx context.Context, name, phone, status string) (*domain.Courier, error)
	Update(ctx context.Context, id int64, name, phone, status *string) (*domain.Courier, error)
}

type couriersService struct{ repo CourierRepository }

func NewCouriersService(repo CourierRepository) CouriersUsecase { return &couriersService{repo: repo} }

var (
	phoneRx = regexp.MustCompile(`^(?:\+7|8)\d{10}$`)
	nameRx  = regexp.MustCompile(`^[A-Za-zА-Яа-яЁё][A-Za-zА-Яа-яЁё \-]{1,49}$`)
)

func (s *couriersService) GetByID(ctx context.Context, id int64) (domain.Courier, error) {
	if id <= 0 {
		return domain.Courier{}, apperr.ErrValidation
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return s.repo.GetCourier(ctx, id)
}

func (s *couriersService) List(ctx context.Context) ([]domain.Courier, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return s.repo.ListCouriers(ctx)
}

func (s *couriersService) Create(ctx context.Context, name, phone, status string) (*domain.Courier, error) {
	name, phone, status = strings.TrimSpace(name), strings.TrimSpace(phone), strings.TrimSpace(status)
	if name == "" || phone == "" || status == "" ||
		!nameRx.MatchString(name) || !phoneRx.MatchString(phone) || !validStatus(status) {
		return nil, apperr.ErrValidation
	}
	c := &domain.Courier{Name: name, Phone: phone, Status: status}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := s.repo.CreateCourier(ctx, c); err != nil {
		return nil, err // уже apperr.ErrConflict при дубликате
	}
	return c, nil
}

func (s *couriersService) Update(ctx context.Context, id int64, name, phone, status *string) (*domain.Courier, error) {
	if id <= 0 {
		return nil, apperr.ErrValidation
	}
	if name == nil && phone == nil && status == nil {
		return nil, apperr.ErrValidation
	}
	if name != nil {
		v := strings.TrimSpace(*name)
		if !nameRx.MatchString(v) {
			return nil, apperr.ErrValidation
		}
		name = &v
	}
	if phone != nil {
		v := strings.TrimSpace(*phone)
		if !phoneRx.MatchString(v) {
			return nil, apperr.ErrValidation
		}
		phone = &v
	}
	if status != nil {
		v := strings.TrimSpace(*status)
		if !validStatus(v) {
			return nil, apperr.ErrValidation
		}
		status = &v
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return s.repo.UpdateCourierPartial(ctx, id, name, phone, status)
}

func validStatus(s string) bool {
	switch s {
	case "available", "busy", "paused":
		return true
	default:
		return false
	}
}
