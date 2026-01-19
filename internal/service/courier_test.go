package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"service-courier/internal/apperr"
	"service-courier/internal/domain"
	"service-courier/internal/service/mocks"
)

type nopLogger struct{}

func (n *nopLogger) Debug(msg string, args ...any) {}
func (n *nopLogger) Info(msg string, args ...any)  {}
func (n *nopLogger) Warn(msg string, args ...any)  {}
func (n *nopLogger) Error(msg string, args ...any) {}

func TestCouriersService_GetByID_OK(t *testing.T) {
	mockRepo := mocks.NewMockCourierRepository(t)
	svc := NewCouriersService(mockRepo, &nopLogger{})

	expected := domain.Courier{
		ID:            10,
		Name:          "Антон",
		Phone:         "+79990000011",
		Status:        "available",
		TransportType: domain.TransportScooter,
	}

	mockRepo.
		On("GetCourier", mock.Anything, int64(10)).
		Return(expected, nil)

	got, err := svc.GetByID(context.Background(), 10)

	require.NoError(t, err)
	require.Equal(t, expected, got)
	mockRepo.AssertExpectations(t)
}

func TestCouriersService_GetByID_NotFound(t *testing.T) {
	mockRepo := mocks.NewMockCourierRepository(t)
	svc := NewCouriersService(mockRepo, &nopLogger{})

	mockRepo.
		On("GetCourier", mock.Anything, int64(99)).
		Return(domain.Courier{}, apperr.ErrNotFound)

	_, err := svc.GetByID(context.Background(), 99)

	require.ErrorIs(t, err, apperr.ErrNotFound)
	mockRepo.AssertExpectations(t)
}

func TestCouriersService_GetByID_UnexpectedError(t *testing.T) {
	mockRepo := mocks.NewMockCourierRepository(t)
	svc := NewCouriersService(mockRepo, &nopLogger{})

	mockRepo.
		On("GetCourier", mock.Anything, int64(5)).
		Return(domain.Courier{}, errors.New("db down"))

	_, err := svc.GetByID(context.Background(), 5)

	require.Error(t, err)
	require.Contains(t, err.Error(), "get courier id=5")
	mockRepo.AssertExpectations(t)
}

func TestCouriersService_List_OK(t *testing.T) {
	mockRepo := mocks.NewMockCourierRepository(t)
	svc := NewCouriersService(mockRepo, &nopLogger{})

	expected := []domain.Courier{
		{ID: 1, Name: "A"},
		{ID: 2, Name: "B"},
	}

	mockRepo.
		On("ListCouriers", mock.Anything).
		Return(expected, nil)

	got, err := svc.List(context.Background())

	require.NoError(t, err)
	require.Equal(t, expected, got)
	mockRepo.AssertExpectations(t)
}

func TestCouriersService_List_RepoError(t *testing.T) {
	mockRepo := mocks.NewMockCourierRepository(t)
	svc := NewCouriersService(mockRepo, &nopLogger{})

	mockRepo.
		On("ListCouriers", mock.Anything).
		Return(nil, errors.New("db down"))

	got, err := svc.List(context.Background())

	require.Error(t, err)
	require.Nil(t, got)
	require.Contains(t, err.Error(), "list couriers")
	mockRepo.AssertExpectations(t)
}

func TestCouriersService_Create_OK(t *testing.T) {
	mockRepo := mocks.NewMockCourierRepository(t)
	svc := NewCouriersService(mockRepo, &nopLogger{})

	var created *domain.Courier

	mockRepo.
		On("CreateCourier", mock.Anything, mock.AnythingOfType("*domain.Courier")).
		Run(func(args mock.Arguments) {
			c := args.Get(1).(*domain.Courier)
			c.ID = 10
			created = c
		}).
		Return(nil)

	got, err := svc.Create(
		context.Background(),
		"Антон",
		"+79990000011",
		"available",
		"scooter",
	)

	require.NoError(t, err)
	require.NotNil(t, got)
	require.EqualValues(t, 10, got.ID)
	require.Equal(t, "Антон", created.Name)
	require.Equal(t, "+79990000011", created.Phone)
	require.Equal(t, "available", created.Status)
	require.Equal(t, domain.TransportScooter, created.TransportType)

	mockRepo.AssertExpectations(t)
}

func TestCouriersService_Create_InvalidStatus(t *testing.T) {
	mockRepo := mocks.NewMockCourierRepository(t)
	svc := NewCouriersService(mockRepo, &nopLogger{})

	_, err := svc.Create(
		context.Background(),
		"Антон",
		"+79990000011",
		"BAD_STATUS",
		"scooter",
	)

	require.ErrorIs(t, err, apperr.ErrValidation)
	mockRepo.AssertNotCalled(t, "CreateCourier")
}

func TestCouriersService_Create_InvalidTransport(t *testing.T) {
	mockRepo := mocks.NewMockCourierRepository(t)
	svc := NewCouriersService(mockRepo, &nopLogger{})

	_, err := svc.Create(
		context.Background(),
		"Антон",
		"+79990000011",
		"available",
		"helicopter",
	)

	require.ErrorIs(t, err, apperr.ErrValidation)
	mockRepo.AssertNotCalled(t, "CreateCourier")
}

func TestCouriersService_Create_Conflict(t *testing.T) {
	mockRepo := mocks.NewMockCourierRepository(t)
	svc := NewCouriersService(mockRepo, &nopLogger{})

	mockRepo.
		On("CreateCourier", mock.Anything, mock.AnythingOfType("*domain.Courier")).
		Return(apperr.ErrConflict)

	_, err := svc.Create(
		context.Background(),
		"Антон",
		"+79990000011",
		"available",
		"scooter",
	)

	require.ErrorIs(t, err, apperr.ErrConflict)
	mockRepo.AssertExpectations(t)
}

func TestCouriersService_Create_UnexpectedError(t *testing.T) {
	mockRepo := mocks.NewMockCourierRepository(t)
	svc := NewCouriersService(mockRepo, &nopLogger{})

	mockRepo.
		On("CreateCourier", mock.Anything, mock.AnythingOfType("*domain.Courier")).
		Return(errors.New("db down"))

	_, err := svc.Create(
		context.Background(),
		"Антон",
		"+79990000011",
		"available",
		"scooter",
	)

	require.Error(t, err)
	require.Contains(t, err.Error(), "create courier")
	mockRepo.AssertExpectations(t)
}

func TestCouriersService_Update_OK(t *testing.T) {
	mockRepo := mocks.NewMockCourierRepository(t)
	svc := NewCouriersService(mockRepo, &nopLogger{})

	name := "Антон"
	phone := "+79990000011"
	status := "available"
	transport := "scooter"

	result := &domain.Courier{
		ID:            10,
		Name:          "Антон",
		Phone:         "+79990000011",
		Status:        "available",
		TransportType: domain.TransportScooter,
	}

	mockRepo.
		On("UpdateCourierPartial",
			mock.Anything,
			int64(10), &name, &phone, &status, &transport,
		).
		Return(result, nil)

	got, err := svc.Update(context.Background(), 10, &name, &phone, &status, &transport)

	require.NoError(t, err)
	require.Equal(t, result, got)
	mockRepo.AssertExpectations(t)
}

func TestCouriersService_Update_Trim(t *testing.T) {
	mockRepo := mocks.NewMockCourierRepository(t)
	svc := NewCouriersService(mockRepo, &nopLogger{})

	nameIn := "   Антон   "
	phoneIn := "   +79990000011   "
	status := "available"
	transport := "scooter"

	nameOut := "Антон"
	phoneOut := "+79990000011"

	expected := &domain.Courier{
		ID:            10,
		Name:          nameOut,
		Phone:         phoneOut,
		Status:        status,
		TransportType: domain.TransportScooter,
	}

	mockRepo.
		On("UpdateCourierPartial",
			mock.Anything,
			int64(10),
			&nameOut, &phoneOut, &status, &transport,
		).
		Return(expected, nil)

	got, err := svc.Update(context.Background(), 10, &nameIn, &phoneIn, &status, &transport)

	require.NoError(t, err)
	require.Equal(t, expected, got)
	mockRepo.AssertExpectations(t)
}

func TestCouriersService_Update_InvalidStatus(t *testing.T) {
	mockRepo := mocks.NewMockCourierRepository(t)
	svc := NewCouriersService(mockRepo, &nopLogger{})

	invalidStatus := "sleeping"

	_, err := svc.Update(
		context.Background(),
		10,
		nil, nil,
		&invalidStatus,
		nil,
	)

	require.ErrorIs(t, err, apperr.ErrValidation)
	mockRepo.AssertNotCalled(t, "UpdateCourierPartial")
}

func TestCouriersService_Update_InvalidTransport(t *testing.T) {
	mockRepo := mocks.NewMockCourierRepository(t)
	svc := NewCouriersService(mockRepo, &nopLogger{})

	transport := "dragon"

	_, err := svc.Update(
		context.Background(),
		10,
		nil, nil, nil,
		&transport,
	)

	require.ErrorIs(t, err, apperr.ErrValidation)
	mockRepo.AssertNotCalled(t, "UpdateCourierPartial")
}

func TestCouriersService_Update_NotFound(t *testing.T) {
	mockRepo := mocks.NewMockCourierRepository(t)
	svc := NewCouriersService(mockRepo, &nopLogger{})

	name := "Антон"

	mockRepo.
		On("UpdateCourierPartial",
			mock.Anything,
			int64(777),
			mock.Anything,
			mock.Anything,
			mock.Anything,
			mock.Anything,
		).
		Return((*domain.Courier)(nil), apperr.ErrNotFound)

	_, err := svc.Update(context.Background(), 777, &name, nil, nil, nil)

	require.ErrorIs(t, err, apperr.ErrNotFound)
	mockRepo.AssertExpectations(t)
}

func TestCouriersService_Update_Conflict(t *testing.T) {
	mockRepo := mocks.NewMockCourierRepository(t)
	svc := NewCouriersService(mockRepo, &nopLogger{})

	phone := "+79990000012"

	mockRepo.
		On("UpdateCourierPartial",
			mock.Anything,
			int64(10),
			mock.Anything,
			mock.Anything,
			mock.Anything,
			mock.Anything,
		).
		Return((*domain.Courier)(nil), apperr.ErrConflict)

	_, err := svc.Update(context.Background(), 10, nil, &phone, nil, nil)

	require.ErrorIs(t, err, apperr.ErrConflict)
	mockRepo.AssertExpectations(t)
}

func TestCouriersService_Update_RepoValidationError(t *testing.T) {
	mockRepo := mocks.NewMockCourierRepository(t)
	svc := NewCouriersService(mockRepo, &nopLogger{})

	name := "Антон"

	mockRepo.
		On("UpdateCourierPartial",
			mock.Anything,
			int64(10),
			mock.Anything,
			mock.Anything,
			mock.Anything,
			mock.Anything,
		).
		Return((*domain.Courier)(nil), apperr.ErrValidation)

	_, err := svc.Update(context.Background(), 10, &name, nil, nil, nil)

	require.ErrorIs(t, err, apperr.ErrValidation)
	mockRepo.AssertExpectations(t)
}

func TestCouriersService_Update_UnexpectedError(t *testing.T) {
	mockRepo := mocks.NewMockCourierRepository(t)
	svc := NewCouriersService(mockRepo, &nopLogger{})

	name := "Антон"

	mockRepo.
		On("UpdateCourierPartial",
			mock.Anything,
			int64(10),
			mock.Anything,
			mock.Anything,
			mock.Anything,
			mock.Anything,
		).
		Return((*domain.Courier)(nil), errors.New("db down"))

	_, err := svc.Update(context.Background(), 10, &name, nil, nil, nil)

	require.Error(t, err)
	require.Contains(t, err.Error(), "update courier id=10")
	mockRepo.AssertExpectations(t)
}

func TestNormalizeStatus_Default(t *testing.T) {
	out, err := normalizeStatus("")
	require.NoError(t, err)
	require.Equal(t, "available", out)
}

func TestNormalizeTransport_Default(t *testing.T) {
	out, err := normalizeTransportType("")
	require.NoError(t, err)
	require.Equal(t, "on_foot", out)
}
