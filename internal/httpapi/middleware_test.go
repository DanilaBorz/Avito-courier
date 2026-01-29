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

type testZapAdapter struct {
	sugar *zap.SugaredLogger
}

func (a *testZapAdapter) Info(msg string, args ...any) {
	a.sugar.Infow(msg, args...)
}

func (a *testZapAdapter) Warn(msg string, args ...any) {
	a.sugar.Warnw(msg, args...)
}

func (a *testZapAdapter) Error(msg string, args ...any) {
	a.sugar.Errorw(msg, args...)
}

func (a *testZapAdapter) Debug(msg string, args ...any) {
	a.sugar.Debugw(msg, args...)
}

type MiddlewareSuite struct {
	suite.Suite
	logs    *observer.ObservedLogs
	adapter Logger
}

func (s *MiddlewareSuite) SetupTest() {
	core, logs := observer.New(zap.InfoLevel)
	s.logs = logs
	s.adapter = &testZapAdapter{sugar: zap.New(core).Sugar()}
}

func (s *MiddlewareSuite) runRequest(method, url, routePattern string, handlerStatus int) *httptest.ResponseRecorder {
	mw := ObservabilityMiddleware(s.adapter)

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
	mw := ObservabilityMiddleware(s.adapter)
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

func (s *MiddlewareSuite) TestRateLimitFallbackToUrlPath() {
	limiter := NewRateLimiter(0, 0)
	mw := RateLimitMiddleware(limiter, s.adapter)

	r := mux.NewRouter()
	r.Use(mw)

	r.NewRoute().HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest("GET", "/rate-limit-fallback", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	s.Equal(http.StatusTooManyRequests, rr.Code)

	s.Require().Equal(1, s.logs.Len())
	fields := s.logs.All()[0].ContextMap()
	s.Equal("/rate-limit-fallback", fields["path"])
}
