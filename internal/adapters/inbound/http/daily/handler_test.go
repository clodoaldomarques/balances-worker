package daily

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	httpadapter "github.com/clodoaldomarques/balances-worker/internal/adapters/inbound/http"
	"github.com/clodoaldomarques/balances-worker/internal/core/daily/domain"
	"github.com/labstack/echo/v4"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testTenant = "TN-Test"

func TestHandler_GetDailyBalances(t *testing.T) {
	t.Run("returns the series with decimal strings", func(t *testing.T) {
		uc := &fakeUseCase{balances: []domain.Balance{
			{
				Date:      time.Date(2024, 12, 1, 0, 0, 0, 0, time.UTC),
				AccountID: 1234,
				OrgID:     testTenant,
				Balances: map[string]decimal.Decimal{
					domain.AvailableBalance: decimal.RequireFromString("120.75"),
					domain.AvailableSavings: decimal.NewFromInt(30),
					domain.Holdfunds:        decimal.NewFromInt(5),
				},
				Version: 2,
			},
			{
				Date:      time.Date(2024, 12, 5, 0, 0, 0, 0, time.UTC),
				AccountID: 1234,
				OrgID:     testTenant,
				Balances: map[string]decimal.Decimal{
					domain.AvailableBalance: decimal.RequireFromString("80.50"),
					domain.AvailableSavings: decimal.NewFromInt(10),
					domain.Holdfunds:        decimal.Zero,
				},
				Version: 3,
			},
		}}

		rec := performRequest(t, uc, "/v1/balances/daily?account_id=1234&from=2024-12-01&to=2024-12-05", testTenant)

		require.Equal(t, http.StatusOK, rec.Code)
		assert.JSONEq(t, `{
			"data": [
				{
					"date": "2024-12-01",
					"account_id": 1234,
					"org_id": "TN-Test",
					"balances": {
						"available_balance": "120.75",
						"available_savings": "30",
						"hold_funds": "5"
					},
					"version": 2
				},
				{
					"date": "2024-12-05",
					"account_id": 1234,
					"org_id": "TN-Test",
					"balances": {
						"available_balance": "80.5",
						"available_savings": "10",
						"hold_funds": "0"
					},
					"version": 3
				}
			]
		}`, rec.Body.String())

		assert.Equal(t, 1, uc.calls)
		assert.Equal(t, int64(1234), uc.accountID)
		assert.Equal(t, testTenant, uc.orgID)
		assert.Equal(t, time.Date(2024, 12, 1, 0, 0, 0, 0, time.UTC), uc.initialDate)
		assert.Equal(t, time.Date(2024, 12, 5, 0, 0, 0, 0, time.UTC), uc.finalDate)
	})

	t.Run("uses the tenant header instead of the query parameter", func(t *testing.T) {
		uc := &fakeUseCase{}

		rec := performRequest(t, uc, "/v1/balances/daily?account_id=1234&org_id=TN-Other&from=2024-12-01&to=2024-12-05", testTenant)

		require.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, testTenant, uc.orgID)
	})

	t.Run("returns an empty non-nil list", func(t *testing.T) {
		uc := &fakeUseCase{}

		rec := performRequest(t, uc, "/v1/balances/daily?account_id=1234&from=2024-12-01&to=2024-12-05", testTenant)

		require.Equal(t, http.StatusOK, rec.Code)
		assert.JSONEq(t, `{"data":[]}`, rec.Body.String())
		assert.Equal(t, 1, uc.calls)
	})

	t.Run("always exposes the canonical balance keys", func(t *testing.T) {
		uc := &fakeUseCase{balances: []domain.Balance{{
			Date:      time.Date(2024, 12, 1, 0, 0, 0, 0, time.UTC),
			AccountID: 1234,
			OrgID:     testTenant,
			Balances: map[string]decimal.Decimal{
				domain.AvailableBalance: decimal.NewFromInt(10),
			},
			Version: 1,
		}}}

		rec := performRequest(t, uc, "/v1/balances/daily?account_id=1234&from=2024-12-01&to=2024-12-01", testTenant)

		require.Equal(t, http.StatusOK, rec.Code)
		assert.JSONEq(t, `{
			"data": [{
				"date": "2024-12-01",
				"account_id": 1234,
				"org_id": "TN-Test",
				"balances": {
					"available_balance": "10",
					"available_savings": "0",
					"hold_funds": "0"
				},
				"version": 1
			}]
		}`, rec.Body.String())
	})

	t.Run("rejects a request without the trusted tenant", func(t *testing.T) {
		uc := &fakeUseCase{}

		rec := performRequest(t, uc, "/v1/balances/daily?account_id=1234&from=2024-12-01&to=2024-12-05", "")

		require.Equal(t, http.StatusUnauthorized, rec.Code)
		var body httpadapter.ErrorResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, httpadapter.CodeUnauthorized, body.Code)
		assert.Zero(t, uc.calls)
	})

	t.Run("rejects invalid query parameters before the use case", func(t *testing.T) {
		tests := []struct {
			name   string
			target string
			code   string
		}{
			{
				name:   "missing account_id",
				target: "/v1/balances/daily?from=2024-12-01&to=2024-12-05",
				code:   httpadapter.CodeValidation,
			},
			{
				name:   "non numeric account_id",
				target: "/v1/balances/daily?account_id=abc&from=2024-12-01&to=2024-12-05",
				code:   httpadapter.CodeInvalidRequest,
			},
			{
				name:   "zero account_id",
				target: "/v1/balances/daily?account_id=0&from=2024-12-01&to=2024-12-05",
				code:   httpadapter.CodeValidation,
			},
			{
				name:   "negative account_id",
				target: "/v1/balances/daily?account_id=-1&from=2024-12-01&to=2024-12-05",
				code:   httpadapter.CodeValidation,
			},
			{
				name:   "missing from",
				target: "/v1/balances/daily?account_id=1234&to=2024-12-05",
				code:   httpadapter.CodeValidation,
			},
			{
				name:   "invalid from",
				target: "/v1/balances/daily?account_id=1234&from=2024-13-01&to=2024-12-05",
				code:   httpadapter.CodeValidation,
			},
			{
				name:   "missing to",
				target: "/v1/balances/daily?account_id=1234&from=2024-12-01",
				code:   httpadapter.CodeValidation,
			},
			{
				name:   "invalid to",
				target: "/v1/balances/daily?account_id=1234&from=2024-12-01&to=05-12-2024",
				code:   httpadapter.CodeValidation,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				uc := &fakeUseCase{}

				rec := performRequest(t, uc, tt.target, testTenant)

				require.Equal(t, http.StatusBadRequest, rec.Code)
				var body httpadapter.ErrorResponse
				require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
				assert.Equal(t, tt.code, body.Code)
				assert.Zero(t, uc.calls)
			})
		}
	})

	t.Run("maps an inverted period to bad request", func(t *testing.T) {
		uc := &fakeUseCase{err: domain.ErrInvalidPeriod}

		rec := performRequest(t, uc, "/v1/balances/daily?account_id=1234&from=2024-12-06&to=2024-12-05", testTenant)

		require.Equal(t, http.StatusBadRequest, rec.Code)
		var body httpadapter.ErrorResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, httpadapter.CodeValidation, body.Code)
		assert.Equal(t, domain.ErrInvalidPeriod.Error(), body.Error)
		assert.Equal(t, 1, uc.calls)
	})

	t.Run("hides unexpected errors and keeps a generic message", func(t *testing.T) {
		uc := &fakeUseCase{err: errors.New("database unavailable")}

		rec := performRequest(t, uc, "/v1/balances/daily?account_id=1234&from=2024-12-01&to=2024-12-05", testTenant)

		require.Equal(t, http.StatusInternalServerError, rec.Code)
		assert.JSONEq(t, `{"code":"ERR0003","error":"internal server error"}`, rec.Body.String())
		assert.Equal(t, 1, uc.calls)
	})
}

func performRequest(t *testing.T, uc *fakeUseCase, target, tenant string) *httptest.ResponseRecorder {
	t.Helper()

	e := echo.New()
	e.GET("/v1/balances/daily", New(uc).GetDailyBalances)

	req := httptest.NewRequest(http.MethodGet, target, nil)
	if tenant != "" {
		req.Header.Set("x-tenant", tenant)
	}

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

type fakeUseCase struct {
	balances []domain.Balance
	err      error

	calls       int
	accountID   int64
	orgID       string
	initialDate time.Time
	finalDate   time.Time
}

func (f *fakeUseCase) RetrieveBalanceByPeriod(ctx context.Context, accountID int64, orgID string, initialDate, finalDate time.Time) ([]domain.Balance, error) {
	f.calls++
	f.accountID = accountID
	f.orgID = orgID
	f.initialDate = initialDate
	f.finalDate = finalDate
	return f.balances, f.err
}
