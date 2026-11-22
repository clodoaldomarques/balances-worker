package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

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
