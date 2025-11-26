package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"service-courier/internal/apperr"
	"service-courier/internal/domain"
)

type couriersUsecaseMock struct {
	getByIDFunc func(ctx context.Context, id int64) (domain.Courier, error)
	listFunc    func(ctx context.Context) ([]domain.Courier, error)
	createFunc  func(ctx context.Context, name, phone, status, transportType string) (*domain.Courier, error)
	updateFunc  func(ctx context.Context, id int64, name, phone, status, transportType *string) (*domain.Courier, error)
}

func (m *couriersUsecaseMock) GetByID(ctx context.Context, id int64) (domain.Courier, error) {
	if m.getByIDFunc == nil {
		return domain.Courier{}, errors.New("not implemented")
	}
	return m.getByIDFunc(ctx, id)
}

func (m *couriersUsecaseMock) List(ctx context.Context) ([]domain.Courier, error) {
	if m.listFunc == nil {
		return nil, errors.New("not implemented")
	}
	return m.listFunc(ctx)
}

func (m *couriersUsecaseMock) Create(ctx context.Context, name, phone, status, transportType string) (*domain.Courier, error) {
	if m.createFunc == nil {
		return nil, errors.New("not implemented")
	}
	return m.createFunc(ctx, name, phone, status, transportType)
}

func (m *couriersUsecaseMock) Update(ctx context.Context, id int64, name, phone, status, transportType *string) (*domain.Courier, error) {
	if m.updateFunc == nil {
		return nil, errors.New("not implemented")
	}
	return m.updateFunc(ctx, id, name, phone, status, transportType)
}

func TestCouriersHandler_GetByID_WrongMethod(t *testing.T) {
	h := NewCouriersHandler(&couriersUsecaseMock{})

	req := httptest.NewRequest(http.MethodPost, "/courier/1", nil)
	rr := httptest.NewRecorder()

	h.GetByID(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected %d, got %d", http.StatusMethodNotAllowed, rr.Code)
	}
}

func TestCouriersHandler_GetByID_InvalidID(t *testing.T) {
	h := NewCouriersHandler(&couriersUsecaseMock{})

	for _, path := range []string{"/courier/abc", "/courier/0"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rr := httptest.NewRecorder()

		h.GetByID(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Fatalf("path %s: expected %d, got %d", path, http.StatusBadRequest, rr.Code)
		}
	}
}

func TestCouriersHandler_GetByID_Success(t *testing.T) {
	want := domain.Courier{
		ID:            10,
		Name:          "Антон",
		Phone:         "+79990000011",
		Status:        "available",
		TransportType: domain.TransportScooter,
	}

	uc := &couriersUsecaseMock{
		getByIDFunc: func(ctx context.Context, id int64) (domain.Courier, error) {
			if id != 10 {
				t.Fatalf("unexpected id %d", id)
			}
			return want, nil
		},
	}
	h := NewCouriersHandler(uc)

	req := httptest.NewRequest(http.MethodGet, "/courier/10", nil)
	rr := httptest.NewRecorder()

	h.GetByID(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, rr.Code)
	}

	var resp courierResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp.ID != want.ID || resp.Name != want.Name || resp.Phone != want.Phone ||
		resp.Status != want.Status || resp.TransportType != string(want.TransportType) {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestCouriersHandler_GetByID_ErrorMapping(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{"validation", apperr.ErrValidation, http.StatusBadRequest},
		{"not_found", apperr.ErrNotFound, http.StatusNotFound},
		{"generic", errors.New("boom"), http.StatusInternalServerError},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			uc := &couriersUsecaseMock{
				getByIDFunc: func(ctx context.Context, id int64) (domain.Courier, error) {
					return domain.Courier{}, tt.err
				},
			}
			h := NewCouriersHandler(uc)

			req := httptest.NewRequest(http.MethodGet, "/courier/1", nil)
			rr := httptest.NewRecorder()

			h.GetByID(rr, req)

			if rr.Code != tt.wantStatus {
				t.Fatalf("expected %d, got %d", tt.wantStatus, rr.Code)
			}
		})
	}
}

func TestCouriersHandler_List_WrongMethod(t *testing.T) {
	h := NewCouriersHandler(&couriersUsecaseMock{})

	req := httptest.NewRequest(http.MethodPost, "/couriers", nil)
	rr := httptest.NewRecorder()

	h.List(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected %d, got %d", http.StatusMethodNotAllowed, rr.Code)
	}
}

func TestCouriersHandler_List_Success(t *testing.T) {
	want := []domain.Courier{
		{ID: 1, Name: "A"},
		{ID: 2, Name: "B"},
	}

	uc := &couriersUsecaseMock{
		listFunc: func(ctx context.Context) ([]domain.Courier, error) {
			return want, nil
		},
	}
	h := NewCouriersHandler(uc)

	req := httptest.NewRequest(http.MethodGet, "/couriers", nil)
	rr := httptest.NewRecorder()

	h.List(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, rr.Code)
	}

	var resp []courierResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if len(resp) != len(want) {
		t.Fatalf("unexpected len: want %d, got %d", len(want), len(resp))
	}
}

func TestCouriersHandler_List_UsecaseError(t *testing.T) {
	uc := &couriersUsecaseMock{
		listFunc: func(ctx context.Context) ([]domain.Courier, error) {
			return nil, errors.New("db error")
		},
	}
	h := NewCouriersHandler(uc)

	req := httptest.NewRequest(http.MethodGet, "/couriers", nil)
	rr := httptest.NewRecorder()

	h.List(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected %d, got %d", http.StatusInternalServerError, rr.Code)
	}
}

func TestCouriersHandler_Create_WrongMethod(t *testing.T) {
	h := NewCouriersHandler(&couriersUsecaseMock{})

	req := httptest.NewRequest(http.MethodGet, "/courier", nil)
	rr := httptest.NewRecorder()

	h.Create(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected %d, got %d", http.StatusMethodNotAllowed, rr.Code)
	}
}

func TestCouriersHandler_Create_BadJSON(t *testing.T) {
	h := NewCouriersHandler(&couriersUsecaseMock{})

	req := httptest.NewRequest(http.MethodPost, "/courier", strings.NewReader("{bad json"))
	rr := httptest.NewRecorder()

	h.Create(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestCouriersHandler_Create_DTOValidationError(t *testing.T) {
	h := NewCouriersHandler(&couriersUsecaseMock{})

	body := `{"name":"Anton","phone":"123","status":"available","transport_type":"scooter"}`
	req := httptest.NewRequest(http.MethodPost, "/courier", strings.NewReader(body))
	rr := httptest.NewRecorder()

	h.Create(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestCouriersHandler_Create_UsecaseErrorMapping(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{"validation", apperr.ErrValidation, http.StatusBadRequest},
		{"conflict", apperr.ErrConflict, http.StatusConflict},
		{"generic", errors.New("boom"), http.StatusInternalServerError},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			uc := &couriersUsecaseMock{
				createFunc: func(ctx context.Context, name, phone, status, transportType string) (*domain.Courier, error) {
					return nil, tt.err
				},
			}
			h := NewCouriersHandler(uc)

			body := `{"name":"Антон","phone":"+79990000011","status":"available","transport_type":"scooter"}`
			req := httptest.NewRequest(http.MethodPost, "/courier", strings.NewReader(body))
			rr := httptest.NewRecorder()

			h.Create(rr, req)

			if rr.Code != tt.wantStatus {
				t.Fatalf("expected %d, got %d", tt.wantStatus, rr.Code)
			}
		})
	}
}

func TestCouriersHandler_Create_Success(t *testing.T) {
	now := time.Now()
	courier := &domain.Courier{
		ID:            100,
		Name:          "Антон",
		Phone:         "+79990000011",
		Status:        "available",
		TransportType: domain.TransportCar,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	uc := &couriersUsecaseMock{
		createFunc: func(ctx context.Context, name, phone, status, transportType string) (*domain.Courier, error) {
			return courier, nil
		},
	}
	h := NewCouriersHandler(uc)

	body := `{"name":"Антон","phone":"+79990000011","status":"available","transport_type":"car"}`
	req := httptest.NewRequest(http.MethodPost, "/courier", strings.NewReader(body))
	rr := httptest.NewRecorder()

	h.Create(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected %d, got %d", http.StatusCreated, rr.Code)
	}
}

func TestCouriersHandler_Update_WrongMethod(t *testing.T) {
	h := NewCouriersHandler(&couriersUsecaseMock{})

	req := httptest.NewRequest(http.MethodGet, "/courier", nil)
	rr := httptest.NewRecorder()

	h.Update(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected %d, got %d", http.StatusMethodNotAllowed, rr.Code)
	}
}

func TestCouriersHandler_Update_BadJSON(t *testing.T) {
	h := NewCouriersHandler(&couriersUsecaseMock{})

	req := httptest.NewRequest(http.MethodPut, "/courier", strings.NewReader("{bad json"))
	rr := httptest.NewRecorder()

	h.Update(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestCouriersHandler_Update_DTOValidationError(t *testing.T) {
	h := NewCouriersHandler(&couriersUsecaseMock{})

	body := `{"id":0,"name":"Anton"}`
	req := httptest.NewRequest(http.MethodPut, "/courier", strings.NewReader(body))
	rr := httptest.NewRecorder()

	h.Update(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestCouriersHandler_Update_UsecaseErrorMapping(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{"validation", apperr.ErrValidation, http.StatusBadRequest},
		{"not_found", apperr.ErrNotFound, http.StatusNotFound},
		{"conflict", apperr.ErrConflict, http.StatusConflict},
		{"generic", errors.New("boom"), http.StatusInternalServerError},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			uc := &couriersUsecaseMock{
				updateFunc: func(ctx context.Context, id int64, name, phone, status, transportType *string) (*domain.Courier, error) {
					return nil, tt.err
				},
			}
			h := NewCouriersHandler(uc)

			body := `{"id":1,"name":"Антон"}`
			req := httptest.NewRequest(http.MethodPut, "/courier", strings.NewReader(body))
			rr := httptest.NewRecorder()

			h.Update(rr, req)

			if rr.Code != tt.wantStatus {
				t.Fatalf("expected %d, got %d", tt.wantStatus, rr.Code)
			}
		})
	}
}

func TestCouriersHandler_Update_Success(t *testing.T) {
	newName := "Новый"
	courier := &domain.Courier{
		ID:            1,
		Name:          newName,
		Phone:         "+79990000011",
		Status:        "paused",
		TransportType: domain.TransportScooter,
	}

	uc := &couriersUsecaseMock{
		updateFunc: func(ctx context.Context, id int64, name, phone, status, transportType *string) (*domain.Courier, error) {
			return courier, nil
		},
	}
	h := NewCouriersHandler(uc)

	body := `{"id":1,"name":"Новый","status":"paused"}`
	req := httptest.NewRequest(http.MethodPut, "/courier", strings.NewReader(body))
	rr := httptest.NewRecorder()

	h.Update(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, rr.Code)
	}
}
