package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	httpadapter "github.com/clodoaldomarques/balances-worker/internal/adapters/inbound/http"
	daily "github.com/clodoaldomarques/balances-worker/internal/adapters/inbound/http/daily"
	"github.com/clodoaldomarques/balances-worker/internal/core/daily/domain"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubHealth struct {
	calls int
	err   error
}

func (s *stubHealth) Check(ctx context.Context) error {
	s.calls++
	return s.err
}

type stubQuery struct {
	balances []domain.Balance
	err      error

	orgID string
}

func (s *stubQuery) RetrieveBalanceByPeriod(ctx context.Context, accountID int64, orgID string, initialDate, finalDate time.Time) ([]domain.Balance, error) {
	s.orgID = orgID
	return s.balances, s.err
}

func TestHealthCheckUsesInjectedPort(t *testing.T) {
	health := &stubHealth{err: errors.New("database unavailable")}
	s := New(health, daily.New(&stubQuery{}))

	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	assert.Equal(t, 1, health.calls)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"data":"Server is up and running"}`, rec.Body.String())
}

func TestDailyBalancesRouteIsRegistered(t *testing.T) {
	query := &stubQuery{balances: []domain.Balance{{
		Date:      time.Date(2024, 12, 1, 0, 0, 0, 0, time.UTC),
		AccountID: 1234,
		OrgID:     "TN-Test",
		Balances: map[string]decimal.Decimal{
			domain.AvailableBalance: decimal.NewFromInt(120),
			domain.AvailableSavings: decimal.NewFromInt(30),
			domain.Holdfunds:        decimal.NewFromInt(5),
		},
		Version: 2,
	}}}
	s := New(&stubHealth{}, daily.New(query))

	req := httptest.NewRequest(
		http.MethodGet,
		"/v1/balances/daily?account_id=1234&from=2024-12-01&to=2024-12-05",
		nil,
	)
	req.Header.Set("x-tenant", "TN-Test")

	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "TN-Test", query.orgID)
	assert.JSONEq(t, `{
		"data": [{
			"date": "2024-12-01",
			"account_id": 1234,
			"org_id": "TN-Test",
			"balances": {
				"available_balance": "120",
				"available_savings": "30",
				"hold_funds": "5"
			},
			"version": 2
		}]
	}`, rec.Body.String())
}

func TestDailyBalancesRouteRequiresTenant(t *testing.T) {
	query := &stubQuery{}
	s := New(&stubHealth{}, daily.New(query))

	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(
		http.MethodGet,
		"/v1/balances/daily?account_id=1234&from=2024-12-01&to=2024-12-05",
		nil,
	))

	require.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.JSONEq(t, `{"code":"ERR0004","error":"missing tenant"}`, rec.Body.String())
	assert.Empty(t, query.orgID)
}

func TestDailyBalancesRouteRejectsNonGET(t *testing.T) {
	s := New(&stubHealth{}, daily.New(&stubQuery{}))

	req := httptest.NewRequest(http.MethodPost, "/v1/balances/daily", nil)
	req.Header.Set("x-tenant", "TN-Test")

	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
	assert.JSONEq(t, `{"code":"ERR0006","error":"Method Not Allowed"}`, rec.Body.String())
}

func TestUnknownRouteUsesErrorEnvelope(t *testing.T) {
	s := New(&stubHealth{}, daily.New(&stubQuery{}))

	req := httptest.NewRequest(http.MethodGet, "/v1/unknown", nil)
	req.Header.Set("x-tenant", "TN-Test")

	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)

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
