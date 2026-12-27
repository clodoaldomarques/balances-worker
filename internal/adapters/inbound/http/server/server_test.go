package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	httpadapter "github.com/clodoaldomarques/balances-worker/internal/adapters/inbound/http"
	"github.com/stretchr/testify/assert"
)

type stubHealth struct {
	calls int
	err   error
}

func (s *stubHealth) Check(ctx context.Context) error {
	s.calls++
	return s.err
}

func TestHealthCheckUsesInjectedPort(t *testing.T) {
	health := &stubHealth{err: errors.New("database unavailable")}
	s := New(health)

	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	assert.Equal(t, 1, health.calls)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"data":"Server is up and running"}`, rec.Body.String())
}

func TestDailyBalancesRouteIsGone(t *testing.T) {
	s := New(&stubHealth{})

	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(
		http.MethodGet,
		"/v1/balances/daily?account_id=00000000-0000-4000-8000-000000000001&from=2024-12-01&to=2024-12-05",
		nil,
	))

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(t, `{"code":"ERR0006","error":"Not Found"}`, rec.Body.String())
}

func TestUnknownRouteUsesErrorEnvelope(t *testing.T) {
	s := New(&stubHealth{})

	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/unknown", nil))

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(t, `{"code":"ERR0006","error":"Not Found"}`, rec.Body.String())
}

func TestErrorEnvelopeContainsExpectedCodes(t *testing.T) {
	assert.Equal(t, httpadapter.CodeValidation, httpadapter.CodeForStatus(http.StatusBadRequest))
	assert.Equal(t, httpadapter.CodeUnauthorized, httpadapter.CodeForStatus(http.StatusUnauthorized))
	assert.Equal(t, httpadapter.CodeForbidden, httpadapter.CodeForStatus(http.StatusForbidden))
	assert.Equal(t, httpadapter.CodeNotFound, httpadapter.CodeForStatus(http.StatusNotFound))
	assert.Equal(t, httpadapter.CodeInternal, httpadapter.CodeForStatus(http.StatusInternalServerError))
}
