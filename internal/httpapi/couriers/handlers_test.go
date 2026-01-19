package couriers

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestCouriersHandler_GetByID_OK(t *testing.T) {
	mockUC := mocks.NewCouriersUsecase(t)

	expectedCourier := domain.Courier{
		ID:            1,
		Name:          "Антон",
		Phone:         "+79990000011",
		Status:        "available",
		TransportType: domain.TransportType("scooter"),
	}

	mockUC.
		On("GetByID", mock.Anything, int64(1)).
		Return(expectedCourier, nil)

	h := NewCouriersHandler(mockUC, &nopLogger{})

	req := httptest.NewRequest(http.MethodGet, "/courier/1", nil)
	w := httptest.NewRecorder()

	h.GetByID(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Equal(t, "application/json", resp.Header.Get("Content-Type"))

	var body map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))

	require.EqualValues(t, 1, body["id"])
	require.Equal(t, "Антон", body["name"])
	require.Equal(t, "+79990000011", body["phone"])
	require.Equal(t, "available", body["status"])
	require.Equal(t, "scooter", body["transport_type"])

	mockUC.AssertExpectations(t)
}

func TestCouriersHandler_GetByID_BadID(t *testing.T) {
	mockUC := mocks.NewCouriersUsecase(t)
	h := NewCouriersHandler(mockUC, &nopLogger{})

	req := httptest.NewRequest(http.MethodGet, "/courier/abc", nil)
	w := httptest.NewRecorder()

	h.GetByID(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockUC.AssertNotCalled(t, "GetByID")
}

func TestCouriersHandler_GetByID_NotFound(t *testing.T) {
	mockUC := mocks.NewCouriersUsecase(t)
	h := NewCouriersHandler(mockUC, &nopLogger{})

	mockUC.
		On("GetByID", mock.Anything, int64(42)).
		Return(domain.Courier{}, apperr.ErrNotFound)

	req := httptest.NewRequest(http.MethodGet, "/courier/42", nil)
	w := httptest.NewRecorder()

	h.GetByID(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusNotFound, resp.StatusCode)

	mockUC.AssertExpectations(t)
}

func TestCouriersHandler_GetByID_UnexpectedError(t *testing.T) {
	mockUC := mocks.NewCouriersUsecase(t)
	h := NewCouriersHandler(mockUC, &nopLogger{})

	mockUC.
		On("GetByID", mock.Anything, int64(7)).
		Return(domain.Courier{}, errors.New("amogus"))

	req := httptest.NewRequest(http.MethodGet, "/courier/7", nil)
	w := httptest.NewRecorder()

	h.GetByID(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	mockUC.AssertExpectations(t)
}

func TestCouriersHandler_List_OK(t *testing.T) {
	mockUC := mocks.NewCouriersUsecase(t)
	h := NewCouriersHandler(mockUC, &nopLogger{})

	expected := []domain.Courier{
		{
			ID:            1,
			Name:          "Антон",
			Phone:         "+79990000011",
			Status:        "available",
			TransportType: domain.TransportType("scooter"),
		},
		{
			ID:            2,
			Name:          "Борис",
			Phone:         "+79990000012",
			Status:        "paused",
			TransportType: domain.TransportType("car"),
		},
	}

	mockUC.
		On("List", mock.Anything).
		Return(expected, nil)

	req := httptest.NewRequest(http.MethodGet, "/couriers", nil)
	w := httptest.NewRecorder()

	h.List(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Equal(t, "application/json", resp.Header.Get("Content-Type"))

	var body []map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))

	require.Len(t, body, 2)
	require.EqualValues(t, 1, body[0]["id"])
	require.Equal(t, "Антон", body[0]["name"])

	mockUC.AssertExpectations(t)
}

func TestCouriersHandler_List_Error(t *testing.T) {
	mockUC := mocks.NewCouriersUsecase(t)
	h := NewCouriersHandler(mockUC, &nopLogger{})

	mockUC.
		On("List", mock.Anything).
		Return(nil, errors.New("db down"))

	req := httptest.NewRequest(http.MethodGet, "/couriers", nil)
	w := httptest.NewRecorder()

	h.List(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	mockUC.AssertExpectations(t)
}

func TestCouriersHandler_Create_OK(t *testing.T) {
	mockUC := mocks.NewCouriersUsecase(t)
	h := NewCouriersHandler(mockUC, &nopLogger{})

	body := `{
		"name": "Антон",
		"phone": "+79990000011",
		"status": "available",
		"transport_type": "scooter"
	}`

	created := &domain.Courier{
		ID:            10,
		Name:          "Антон",
		Phone:         "+79990000011",
		Status:        "available",
		TransportType: domain.TransportType("scooter"),
	}

	mockUC.
		On("Create",
			mock.Anything,
			"Антон",
			"+79990000011",
			"available",
			"scooter",
		).
		Return(created, nil)

	req := httptest.NewRequest(http.MethodPost, "/courier", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Create(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusCreated, resp.StatusCode)
	require.Equal(t, "application/json", resp.Header.Get("Content-Type"))

	var respBody map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&respBody))
	require.EqualValues(t, 10, respBody["id"])
	require.Equal(t, "Антон", respBody["name"])
	require.Equal(t, "scooter", respBody["transport_type"])

	mockUC.AssertExpectations(t)
}

func TestCouriersHandler_Create_BadJSON(t *testing.T) {
	mockUC := mocks.NewCouriersUsecase(t)
	h := NewCouriersHandler(mockUC, &nopLogger{})

	body := `{"name": "Антон",`

	req := httptest.NewRequest(http.MethodPost, "/courier", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Create(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockUC.AssertNotCalled(t, "Create")
}

func TestCouriersHandler_Create_ValidationError_FromDTO(t *testing.T) {
	mockUC := mocks.NewCouriersUsecase(t)
	h := NewCouriersHandler(mockUC, &nopLogger{})

	body := `{
		"name": "Антон",
		"phone": "123",
		"status": "available",
		"transport_type": "scooter"
	}`

	req := httptest.NewRequest(http.MethodPost, "/courier", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Create(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockUC.AssertNotCalled(t, "Create")
}

func TestCouriersHandler_Create_ValidationError_FromUsecase(t *testing.T) {
	mockUC := mocks.NewCouriersUsecase(t)
	h := NewCouriersHandler(mockUC, &nopLogger{})

	body := `{
		"name": "Антон",
		"phone": "+79990000011",
		"status": "available",
		"transport_type": "scooter"
	}`

	mockUC.
		On("Create",
			mock.Anything,
			"Антон",
			"+79990000011",
			"available",
			"scooter",
		).
		Return((*domain.Courier)(nil), apperr.ErrValidation)

	req := httptest.NewRequest(http.MethodPost, "/courier", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Create(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockUC.AssertExpectations(t)
}

func TestCouriersHandler_Create_Conflict(t *testing.T) {
	mockUC := mocks.NewCouriersUsecase(t)
	h := NewCouriersHandler(mockUC, &nopLogger{})

	body := `{
		"name": "Антон",
		"phone": "+79990000011",
		"status": "available",
		"transport_type": "scooter"
	}`

	mockUC.
		On("Create",
			mock.Anything,
			"Антон",
			"+79990000011",
			"available",
			"scooter",
		).
		Return((*domain.Courier)(nil), apperr.ErrConflict)

	req := httptest.NewRequest(http.MethodPost, "/courier", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Create(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusConflict, resp.StatusCode)

	mockUC.AssertExpectations(t)
}

func TestCouriersHandler_Create_UnexpectedError(t *testing.T) {
	mockUC := mocks.NewCouriersUsecase(t)
	h := NewCouriersHandler(mockUC, &nopLogger{})

	body := `{
		"name": "Антон",
		"phone": "+79990000011",
		"status": "available",
		"transport_type": "scooter"
	}`

	mockUC.
		On("Create",
			mock.Anything,
			"Антон",
			"+79990000011",
			"available",
			"scooter",
		).
		Return((*domain.Courier)(nil), errors.New("db down"))

	req := httptest.NewRequest(http.MethodPost, "/courier", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Create(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	mockUC.AssertExpectations(t)
}

func TestCouriersHandler_Update_OK(t *testing.T) {
	mockUC := mocks.NewCouriersUsecase(t)
	h := NewCouriersHandler(mockUC, &nopLogger{})

	body := `{
		"id": 10,
		"name": "Новый Антон",
		"phone": "+79990000011",
		"status": "paused",
		"transport_type": "car"
	}`

	updated := &domain.Courier{
		ID:            10,
		Name:          "Новый Антон",
		Phone:         "+79990000011",
		Status:        "paused",
		TransportType: domain.TransportType("car"),
	}

	mockUC.
		On("Update",
			mock.Anything,
			int64(10),
			mock.Anything,
			mock.Anything,
			mock.Anything,
			mock.Anything,
		).
		Return(updated, nil)

	req := httptest.NewRequest(http.MethodPut, "/courier", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Update(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Equal(t, "application/json", resp.Header.Get("Content-Type"))

	var respBody map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&respBody))

	require.EqualValues(t, 10, respBody["id"])
	require.Equal(t, "Новый Антон", respBody["name"])
	require.Equal(t, "paused", respBody["status"])
	require.Equal(t, "car", respBody["transport_type"])

	mockUC.AssertExpectations(t)
}

func TestCouriersHandler_Update_BadJSON(t *testing.T) {
	mockUC := mocks.NewCouriersUsecase(t)
	h := NewCouriersHandler(mockUC, &nopLogger{})

	body := `{"id": 10, "name": "Антон"`

	req := httptest.NewRequest(http.MethodPut, "/courier", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Update(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockUC.AssertNotCalled(t, "Update")
}

func TestCouriersHandler_Update_ValidationError_FromDTO(t *testing.T) {
	mockUC := mocks.NewCouriersUsecase(t)
	h := NewCouriersHandler(mockUC, &nopLogger{})

	body := `{
		"id": 0,
		"name": "Антон"
	}`

	req := httptest.NewRequest(http.MethodPut, "/courier", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Update(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockUC.AssertNotCalled(t, "Update")
}

func TestCouriersHandler_Update_ValidationError_FromUsecase(t *testing.T) {
	mockUC := mocks.NewCouriersUsecase(t)
	h := NewCouriersHandler(mockUC, &nopLogger{})

	body := `{
		"id": 10,
		"name": "Антон"
	}`

	mockUC.
		On("Update",
			mock.Anything,
			int64(10),
			mock.Anything,
			mock.Anything,
			mock.Anything,
			mock.Anything,
		).
		Return((*domain.Courier)(nil), apperr.ErrValidation)

	req := httptest.NewRequest(http.MethodPut, "/courier", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Update(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockUC.AssertExpectations(t)
}

func TestCouriersHandler_Update_NotFound(t *testing.T) {
	mockUC := mocks.NewCouriersUsecase(t)
	h := NewCouriersHandler(mockUC, &nopLogger{})

	body := `{
		"id": 999,
		"name": "Кто-то"
	}`

	mockUC.
		On("Update",
			mock.Anything,
			int64(999),
			mock.Anything,
			mock.Anything,
			mock.Anything,
			mock.Anything,
		).
		Return((*domain.Courier)(nil), apperr.ErrNotFound)

	req := httptest.NewRequest(http.MethodPut, "/courier", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Update(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusNotFound, resp.StatusCode)

	mockUC.AssertExpectations(t)
}

func TestCouriersHandler_Update_Conflict(t *testing.T) {
	mockUC := mocks.NewCouriersUsecase(t)
	h := NewCouriersHandler(mockUC, &nopLogger{})

	body := `{
		"id": 10,
		"phone": "+79990000011"
	}`

	mockUC.
		On("Update",
			mock.Anything,
			int64(10),
			mock.Anything,
			mock.Anything,
			mock.Anything,
			mock.Anything,
		).
		Return((*domain.Courier)(nil), apperr.ErrConflict)

	req := httptest.NewRequest(http.MethodPut, "/courier", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Update(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusConflict, resp.StatusCode)

	mockUC.AssertExpectations(t)
}

func TestCouriersHandler_Update_UnexpectedError(t *testing.T) {
	mockUC := mocks.NewCouriersUsecase(t)
	h := NewCouriersHandler(mockUC, &nopLogger{})

	body := `{
		"id": 10,
		"name": "Антон"
	}`

	mockUC.
		On("Update",
			mock.Anything,
			int64(10),
			mock.Anything,
			mock.Anything,
			mock.Anything,
			mock.Anything,
		).
		Return((*domain.Courier)(nil), errors.New("db down"))

	req := httptest.NewRequest(http.MethodPut, "/courier", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Update(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	mockUC.AssertExpectations(t)
}

func TestCouriersHandler_Update_NoFields(t *testing.T) {
	mockUC := mocks.NewCouriersUsecase(t)
	h := NewCouriersHandler(mockUC, &nopLogger{})

	body := `{"id": 10}`

	req := httptest.NewRequest(http.MethodPut, "/courier", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Update(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	mockUC.AssertNotCalled(t, "Update")
}

func TestCouriersHandler_Update_InvalidName(t *testing.T) {
	mockUC := mocks.NewCouriersUsecase(t)
	h := NewCouriersHandler(mockUC, &nopLogger{})

	body := `{
		"id": 10,
		"name": "123!!!"
	}`

	req := httptest.NewRequest(http.MethodPut, "/courier", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Update(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	mockUC.AssertNotCalled(t, "Update")
}

func TestCouriersHandler_Update_InvalidPhone(t *testing.T) {
	mockUC := mocks.NewCouriersUsecase(t)
	h := NewCouriersHandler(mockUC, &nopLogger{})

	body := `{
		"id": 10,
		"phone": "abcd"
	}`

	req := httptest.NewRequest(http.MethodPut, "/courier", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Update(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	mockUC.AssertNotCalled(t, "Update")
}
