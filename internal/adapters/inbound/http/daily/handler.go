package daily

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	httpadapter "github.com/clodoaldomarques/balances-worker/internal/adapters/inbound/http"
	"github.com/clodoaldomarques/balances-worker/internal/core/daily/domain"
	"github.com/clodoaldomarques/balances-worker/internal/core/daily/ports"
	"github.com/clodoaldomarques/core-sdk/pkg/auth"
	"github.com/clodoaldomarques/core-sdk/pkg/zap/logger"
	"github.com/labstack/echo/v4"
	"github.com/shopspring/decimal"
)

const dateLayout = "2006-01-02"

// Handler is the read-only HTTP inbound adapter for daily balances. It only
// translates transport data and delegates the period rules to the use case.
type Handler struct {
	uc ports.RetrieveBalanceByPeriodUseCase
}

func New(uc ports.RetrieveBalanceByPeriodUseCase) *Handler {
	return &Handler{uc: uc}
}

// GetDailyBalances handles GET /v1/balances/daily.
func (h Handler) GetDailyBalances(c echo.Context) error {
	ctx := c.Request().Context()

	accountID, code, err := parseAccountID(c.QueryParam("account_id"))
	if err != nil {
		return httpadapter.WriteBadRequest(c, code, err)
	}

	// The tenant is injected by the gateway from the validated JWT. It is the
	// only source of org_id, so a caller cannot query another tenant's data by
	// changing a query parameter.
	orgID := auth.GetTenant(c, auth.DefaultTenantHeader)
	if orgID == "" {
		return httpadapter.WriteError(c, http.StatusUnauthorized, httpadapter.CodeUnauthorized, "missing tenant")
	}

	initialDate, err := parseDate("from", c.QueryParam("from"))
	if err != nil {
		return httpadapter.WriteBadRequest(c, httpadapter.CodeValidation, err)
	}

	finalDate, err := parseDate("to", c.QueryParam("to"))
	if err != nil {
		return httpadapter.WriteBadRequest(c, httpadapter.CodeValidation, err)
	}

	balances, err := h.uc.RetrieveBalanceByPeriod(ctx, accountID, orgID, initialDate, finalDate)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidPeriod) {
			return httpadapter.WriteBadRequest(c, httpadapter.CodeValidation, err)
		}

		logger.Error(ctx, "failed to retrieve daily balances", logger.Fields{
			"account_id": accountID,
			"org_id":     orgID,
			"from":       initialDate.Format(dateLayout),
			"to":         finalDate.Format(dateLayout),
			"error":      err.Error(),
		})
		return httpadapter.WriteInternalError(c, httpadapter.CodeInternal)
	}

	return c.JSON(http.StatusOK, DailyBalancesResponse{Data: toResponse(balances)})
}

func parseAccountID(raw string) (int64, string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, httpadapter.CodeValidation, errors.New("account_id is required")
	}

	accountID, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, httpadapter.CodeInvalidRequest, errors.New("account_id must be an integer")
	}
	if accountID <= 0 {
		return 0, httpadapter.CodeValidation, errors.New("account_id must be greater than zero")
	}

	return accountID, "", nil
}

func parseDate(name, raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, fmt.Errorf("%s is required", name)
	}

	date, err := time.Parse(dateLayout, raw)
	if err != nil {
		return time.Time{}, fmt.Errorf("%s must be in YYYY-MM-DD format", name)
	}

	return date, nil
}

func toResponse(balances []domain.Balance) []DailyBalanceResponse {
	out := make([]DailyBalanceResponse, 0, len(balances))
	for _, b := range balances {
		out = append(out, DailyBalanceResponse{
			Date:      b.Date.Format(dateLayout),
			AccountID: b.AccountID,
			OrgID:     b.OrgID,
			Balances:  balanceMap(b.Balances),
			Version:   b.Version,
		})
	}
	return out
}

// balanceMap keeps the response shape stable by always exposing the three
// canonical keys, even when a legacy row stored only a subset.
func balanceMap(values map[string]decimal.Decimal) map[string]string {
	out := map[string]string{
		domain.AvailableBalance: "0",
		domain.AvailableSavings: "0",
		domain.Holdfunds:        "0",
	}
	for name, value := range values {
		out[name] = value.String()
	}
	return out
}
