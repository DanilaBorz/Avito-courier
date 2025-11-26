package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"service-courier/internal/apperr"
	"service-courier/internal/domain"
)

type courierRepoMock struct {
	getCourierFunc           func(ctx context.Context, id int64) (domain.Courier, error)
	listCouriersFunc         func(ctx context.Context) ([]domain.Courier, error)
	createCourierFunc        func(ctx context.Context, c *domain.Courier) error
	updateCourierPartialFunc func(ctx context.Context, id int64, name, phone, status, transportType *string) (*domain.Courier, error)
}

func (m *courierRepoMock) GetCourier(ctx context.Context, id int64) (domain.Courier, error) {
	if m.getCourierFunc == nil {
		return domain.Courier{}, errors.New("getCourierFunc not set")
	}
	return m.getCourierFunc(ctx, id)
}

func (m *courierRepoMock) ListCouriers(ctx context.Context) ([]domain.Courier, error) {
	if m.listCouriersFunc == nil {
		return nil, errors.New("listCouriersFunc not set")
	}
	return m.listCouriersFunc(ctx)
}

func (m *courierRepoMock) CreateCourier(ctx context.Context, c *domain.Courier) error {
	if m.createCourierFunc == nil {
		return errors.New("createCourierFunc not set")
	}
	return m.createCourierFunc(ctx, c)
}

func (m *courierRepoMock) UpdateCourierPartial(ctx context.Context, id int64, name, phone, status, transportType *string) (*domain.Courier, error) {
	if m.updateCourierPartialFunc == nil {
		return nil, errors.New("updateCourierPartialFunc not set")
	}
	return m.updateCourierPartialFunc(ctx, id, name, phone, status, transportType)
}

func TestCouriersService_GetByID_Success(t *testing.T) {
	t.Parallel()

	want := domain.Courier{
		ID:            10,
		Name:          "Антон",
		Phone:         "+79990000011",
		Status:        "available",
		TransportType: domain.TransportScooter,
	}

	repo := &courierRepoMock{
		getCourierFunc: func(ctx context.Context, id int64) (domain.Courier, error) {
			if id != 10 {
				t.Fatalf("unexpected id: %d", id)
			}
			return want, nil
		},
	}

	svc := NewCouriersService(repo)

	got, err := svc.GetByID(context.Background(), 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != want {
		t.Fatalf("unexpected courier:\nwant: %+v\ngot:  %+v", want, got)
	}
}

func TestCouriersService_GetByID_NotFound(t *testing.T) {
	t.Parallel()

	repo := &courierRepoMock{
		getCourierFunc: func(ctx context.Context, id int64) (domain.Courier, error) {
			return domain.Courier{}, apperr.ErrNotFound
		},
	}
	svc := NewCouriersService(repo)

	_, err := svc.GetByID(context.Background(), 1)
	if !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestCouriersService_GetByID_RepoErrorWrapped(t *testing.T) {
	t.Parallel()

	repo := &courierRepoMock{
		getCourierFunc: func(ctx context.Context, id int64) (domain.Courier, error) {
			return domain.Courier{}, errors.New("db is down")
		},
	}
	svc := NewCouriersService(repo)

	_, err := svc.GetByID(context.Background(), 1)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("expected generic error, but got ErrNotFound")
	}
}

func TestCouriersService_List_Success(t *testing.T) {
	t.Parallel()

	want := []domain.Courier{
		{ID: 1, Name: "A"},
		{ID: 2, Name: "B"},
	}

	repo := &courierRepoMock{
		listCouriersFunc: func(ctx context.Context) ([]domain.Courier, error) {
			return want, nil
		},
	}
	svc := NewCouriersService(repo)

	got, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("unexpected len: want %d, got %d", len(want), len(got))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("unexpected courier at %d: want %+v, got %+v", i, want[i], got[i])
		}
	}
}

func TestCouriersService_List_RepoError(t *testing.T) {
	t.Parallel()

	repo := &courierRepoMock{
		listCouriersFunc: func(ctx context.Context) ([]domain.Courier, error) {
			return nil, errors.New("db error")
		},
	}
	svc := NewCouriersService(repo)

	_, err := svc.List(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestCouriersService_Create_Success(t *testing.T) {
	t.Parallel()

	var created *domain.Courier

	repo := &courierRepoMock{
		createCourierFunc: func(ctx context.Context, c *domain.Courier) error {
			created = c
			c.ID = 42
			c.CreatedAt = time.Now()
			c.UpdatedAt = c.CreatedAt
			return nil
		},
	}
	svc := NewCouriersService(repo)

	c, err := svc.Create(
		context.Background(),
		"Антон",
		"+79990000011",
		"available",
		"scooter",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if c.ID != 42 {
		t.Fatalf("expected ID 42, got %d", c.ID)
	}
	if created == nil {
		t.Fatal("expected CreateCourier to be called")
	}
	if created.Status != "available" {
		t.Fatalf("expected normalized status 'available', got %q", created.Status)
	}
	if created.TransportType != domain.TransportScooter {
		t.Fatalf("expected transport scooter, got %q", created.TransportType)
	}
}

func TestCouriersService_Create_InvalidStatus(t *testing.T) {
	t.Parallel()

	repo := &courierRepoMock{
		createCourierFunc: func(ctx context.Context, c *domain.Courier) error {
			t.Fatal("CreateCourier must not be called on validation error")
			return nil
		},
	}
	svc := NewCouriersService(repo)

	_, err := svc.Create(
		context.Background(),
		"Антон",
		"+79990000011",
		"bad_status",
		"scooter",
	)
	if !errors.Is(err, apperr.ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
}

func TestCouriersService_Create_InvalidTransport(t *testing.T) {
	t.Parallel()

	repo := &courierRepoMock{
		createCourierFunc: func(ctx context.Context, c *domain.Courier) error {
			t.Fatal("CreateCourier must not be called on validation error")
			return nil
		},
	}
	svc := NewCouriersService(repo)

	_, err := svc.Create(
		context.Background(),
		"Антон",
		"+79990000011",
		"available",
		"rocket",
	)
	if !errors.Is(err, apperr.ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
}

func TestCouriersService_Create_RepoErrorWrapped(t *testing.T) {
	t.Parallel()

	repo := &courierRepoMock{
		createCourierFunc: func(ctx context.Context, c *domain.Courier) error {
			return errors.New("insert failed")
		},
	}
	svc := NewCouriersService(repo)

	_, err := svc.Create(
		context.Background(),
		"Антон",
		"+79990000011",
		"available",
		"scooter",
	)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if errors.Is(err, apperr.ErrValidation) {
		t.Fatalf("unexpected ErrValidation, want generic error")
	}
}

func TestCouriersService_Update_Success(t *testing.T) {
	t.Parallel()

	repo := &courierRepoMock{
		updateCourierPartialFunc: func(ctx context.Context, id int64, name, phone, status, transportType *string) (*domain.Courier, error) {
			if id != 1 {
				t.Fatalf("unexpected id: %d", id)
			}
			if name == nil || *name != "Новое имя" {
				t.Fatalf("unexpected name: %#v", name)
			}
			if status == nil || *status != "paused" {
				t.Fatalf("unexpected status: %#v", status)
			}
			c := &domain.Courier{
				ID:            id,
				Name:          *name,
				Phone:         "+79990000011",
				Status:        *status,
				TransportType: domain.TransportOnFoot,
			}
			return c, nil
		},
	}
	svc := NewCouriersService(repo)

	name := " Новое имя "
	status := "paused"

	got, err := svc.Update(
		context.Background(),
		1,
		&name,
		nil,
		&status,
		nil,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.Name != "Новое имя" {
		t.Fatalf("expected trimmed name 'Новое имя', got %q", got.Name)
	}
	if got.Status != "paused" {
		t.Fatalf("unexpected status %q", got.Status)
	}
}

func TestCouriersService_Update_NotFound(t *testing.T) {
	t.Parallel()

	repo := &courierRepoMock{
		updateCourierPartialFunc: func(ctx context.Context, id int64, name, phone, status, transportType *string) (*domain.Courier, error) {
			return nil, apperr.ErrNotFound
		},
	}
	svc := NewCouriersService(repo)

	name := "Имя"
	_, err := svc.Update(context.Background(), 1, &name, nil, nil, nil)
	if !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestCouriersService_Update_Conflict(t *testing.T) {
	t.Parallel()

	repo := &courierRepoMock{
		updateCourierPartialFunc: func(ctx context.Context, id int64, name, phone, status, transportType *string) (*domain.Courier, error) {
			return nil, apperr.ErrConflict
		},
	}
	svc := NewCouriersService(repo)

	name := "Имя"
	_, err := svc.Update(context.Background(), 1, &name, nil, nil, nil)
	if !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}
}

func TestCouriersService_Update_ValidationError(t *testing.T) {
	t.Parallel()

	repo := &courierRepoMock{
		updateCourierPartialFunc: func(ctx context.Context, id int64, name, phone, status, transportType *string) (*domain.Courier, error) {
			return nil, apperr.ErrValidation
		},
	}
	svc := NewCouriersService(repo)

	name := "Имя"
	_, err := svc.Update(context.Background(), 1, &name, nil, nil, nil)
	if !errors.Is(err, apperr.ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
}

func TestCouriersService_Update_RepoErrorWrapped(t *testing.T) {
	t.Parallel()

	repo := &courierRepoMock{
		updateCourierPartialFunc: func(ctx context.Context, id int64, name, phone, status, transportType *string) (*domain.Courier, error) {
			return nil, errors.New("db error")
		},
	}
	svc := NewCouriersService(repo)

	name := "Имя"
	_, err := svc.Update(context.Background(), 1, &name, nil, nil, nil)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if errors.Is(err, apperr.ErrNotFound) || errors.Is(err, apperr.ErrConflict) || errors.Is(err, apperr.ErrValidation) {
		t.Fatalf("expected generic error, got %v", err)
	}
}

func TestCouriersService_Update_TransportTypeSuccess(t *testing.T) {
	t.Parallel()

	repo := &courierRepoMock{
		updateCourierPartialFunc: func(
			ctx context.Context,
			id int64,
			name, phone, status, transportType *string,
		) (*domain.Courier, error) {
			if id != 1 {
				t.Fatalf("unexpected id: %d", id)
			}
			if transportType == nil || *transportType != string(domain.TransportCar) {
				t.Fatalf("unexpected transportType: %#v", transportType)
			}

			return &domain.Courier{
				ID:            id,
				Name:          "Имя",
				Phone:         "+79990000011",
				Status:        "available",
				TransportType: domain.TransportCar,
			}, nil
		},
	}

	svc := NewCouriersService(repo)

	transport := "car"

	got, err := svc.Update(
		context.Background(),
		1,
		nil,
		nil,
		nil,
		&transport,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.TransportType != domain.TransportCar {
		t.Fatalf("expected transport car, got %q", got.TransportType)
	}
}

func TestCouriersService_Update_InvalidTransportType(t *testing.T) {
	t.Parallel()

	repo := &courierRepoMock{
		updateCourierPartialFunc: func(
			ctx context.Context,
			id int64,
			name, phone, status, transportType *string,
		) (*domain.Courier, error) {
			t.Fatal("UpdateCourierPartial must not be called on invalid transport_type")
			return nil, nil
		},
	}

	svc := NewCouriersService(repo)

	transport := "invalid_transport"

	_, err := svc.Update(
		context.Background(),
		1,
		nil,
		nil,
		nil,
		&transport,
	)
	if !errors.Is(err, apperr.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid transport_type, got %v", err)
	}
}

func TestCouriersService_Create_DefaultStatusAndTransport(t *testing.T) {
	t.Parallel()

	var created *domain.Courier

	repo := &courierRepoMock{
		createCourierFunc: func(ctx context.Context, c *domain.Courier) error {
			created = c
			return nil
		},
	}

	svc := NewCouriersService(repo)

	got, err := svc.Create(
		context.Background(),
		"Имя",
		"+79990000011",
		"",
		"",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if created == nil {
		t.Fatal("expected CreateCourier to be called")
	}

	if created.Status != "available" {
		t.Fatalf("expected default status 'available', got %q", created.Status)
	}
	if created.TransportType != domain.TransportOnFoot {
		t.Fatalf("expected default transport 'on_foot', got %q", created.TransportType)
	}

	if got.Status != "available" || got.TransportType != domain.TransportOnFoot {
		t.Fatalf("service returned wrong defaults: %+v", got)
	}
}

func TestCouriersService_Create_ConflictFromRepo(t *testing.T) {
	t.Parallel()

	repo := &courierRepoMock{
		createCourierFunc: func(ctx context.Context, c *domain.Courier) error {
			return apperr.ErrConflict
		},
	}

	svc := NewCouriersService(repo)

	_, err := svc.Create(
		context.Background(),
		"Имя",
		"+79990000011",
		"available",
		"scooter",
	)
	if !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}
}

func TestCouriersService_Update_TrimPhone(t *testing.T) {
	t.Parallel()

	repo := &courierRepoMock{
		updateCourierPartialFunc: func(
			ctx context.Context,
			id int64,
			name, phone, status, transportType *string,
		) (*domain.Courier, error) {
			if phone == nil || *phone != "+79990000011" {
				t.Fatalf("expected trimmed phone '+79990000011', got %#v", phone)
			}
			return &domain.Courier{
				ID:            id,
				Name:          "Имя",
				Phone:         *phone,
				Status:        "available",
				TransportType: domain.TransportOnFoot,
			}, nil
		},
	}

	svc := NewCouriersService(repo)

	phone := "  +79990000011  "

	got, err := svc.Update(
		context.Background(),
		1,
		nil,
		&phone,
		nil,
		nil,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Phone != "+79990000011" {
		t.Fatalf("expected trimmed phone in result, got %q", got.Phone)
	}
}

func TestCouriersService_Update_InvalidStatus_NormalizeError(t *testing.T) {
	t.Parallel()

	repo := &courierRepoMock{
		updateCourierPartialFunc: func(
			ctx context.Context,
			id int64,
			name, phone, status, transportType *string,
		) (*domain.Courier, error) {
			t.Fatal("UpdateCourierPartial must not be called for invalid status")
			return nil, nil
		},
	}

	svc := NewCouriersService(repo)

	badStatus := "bad_status"

	_, err := svc.Update(
		context.Background(),
		1,
		nil,
		nil,
		&badStatus,
		nil,
	)
	if !errors.Is(err, apperr.ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
}
