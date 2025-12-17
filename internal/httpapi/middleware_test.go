package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/suite"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

type MiddlewareSuite struct {
	suite.Suite
	logs   *observer.ObservedLogs
	logger *zap.Logger
}

func (s *MiddlewareSuite) SetupTest() {
	core, logs := observer.New(zap.InfoLevel)
	s.logs = logs
	s.logger = zap.New(core)
}

func (s *MiddlewareSuite) runRequest(method, url, routePattern string, handlerStatus int) *httptest.ResponseRecorder {
	mw := ObservabilityMiddleware(s.logger)

	r := mux.NewRouter()
	r.Use(mw)

	r.HandleFunc(routePattern, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(handlerStatus)
	})

	req := httptest.NewRequest(method, url, nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)
	return rr
}

func (s *MiddlewareSuite) TestSuccessRequest() {
	rr := s.runRequest("GET", "/couriers", "/couriers", http.StatusOK)

	s.Equal(http.StatusOK, rr.Code)

	s.Require().Equal(1, s.logs.Len(), "Expected exactly 1 log entry")
	entry := s.logs.All()[0]

	s.Equal("request handled", entry.Message)

	fields := entry.ContextMap()
	s.Equal("GET", fields["method"])
	s.Equal("/couriers", fields["path"])
	s.Equal(int64(200), fields["status"])
	s.Contains(fields, "duration", "Duration field should exist")
}

func (s *MiddlewareSuite) TestErrorRequest() {
	rr := s.runRequest("POST", "/courier", "/courier", http.StatusBadRequest)

	s.Equal(http.StatusBadRequest, rr.Code)

	s.Require().Equal(1, s.logs.Len())
	fields := s.logs.All()[0].ContextMap()

	s.Equal("POST", fields["method"])
	s.Equal(int64(400), fields["status"])
}

func (s *MiddlewareSuite) TestPathTemplate() {
	rr := s.runRequest("GET", "/courier/123", "/courier/{id}", http.StatusOK)

	s.Equal(http.StatusOK, rr.Code)

	fields := s.logs.All()[0].ContextMap()
	s.Equal("/courier/123", fields["path"], "Log should contain the real path")
}

func (s *MiddlewareSuite) TestResponseWriterWrapper() {
	recorder := httptest.NewRecorder()
	wrapper := newResponseWriterWrapper(recorder)

	wrapper.WriteHeader(http.StatusTeapot)

	s.Equal(http.StatusTeapot, wrapper.statusCode, "Wrapper should store status code")
	s.Equal(http.StatusTeapot, recorder.Code, "Original ResponseWriter should receive status code")
}

func (s *MiddlewareSuite) TestFallbackToUrlPath() {
	mw := ObservabilityMiddleware(s.logger)
	r := mux.NewRouter()
	r.Use(mw)

	r.NewRoute().HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest("GET", "/unknown-path", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	s.Equal(http.StatusOK, rr.Code)

	s.Require().Equal(1, s.logs.Len())
	fields := s.logs.All()[0].ContextMap()

	s.Equal("/unknown-path", fields["path"])
}

func TestMiddlewareSuite(t *testing.T) {
	suite.Run(t, new(MiddlewareSuite))
}
