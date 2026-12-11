package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	httpadapter "github.com/clodoaldomarques/balances-worker/internal/adapters/inbound/http"
	dailyhttp "github.com/clodoaldomarques/balances-worker/internal/adapters/inbound/http/daily"
	"github.com/clodoaldomarques/balances-worker/internal/core/daily/ports"
	"github.com/clodoaldomarques/core-sdk/pkg/auth"
	"github.com/labstack/echo/v4"
)

type Server struct {
	http   *echo.Echo
	health ports.HealthChecker
}

// New receives the health port and the daily-balance query handler from the
// composition root. The query handler is optional so tests can mount the
// server in health-only mode.
func New(health ports.HealthChecker, dailyHandler *dailyhttp.Handler) *Server {
	s := &Server{
		http:   echo.New(),
		health: health,
	}
	s.http.HTTPErrorHandler = s.handleError
	s.routes(dailyHandler)
	return s
}

func (s *Server) Start(port int) error {
	return s.http.Start(fmt.Sprintf(":%d", port))
}

func (s Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.http.ServeHTTP(w, r)
}

func (s *Server) routes(dailyHandler *dailyhttp.Handler) {
	// The gateway validates the JWT and injects x-tenant. The service still
	// requires the header as defense in depth; only the health probe is public.
	s.http.Use(auth.InterceptorWithConfig(auth.InterceptorConfig{
		SkipPaths: []string{"/"},
	}))

	s.http.GET("/", s.HealthCheck)
	if dailyHandler != nil {
		s.http.GET("/v1/balances/daily", dailyHandler.GetDailyBalances)
	}
}

// handleError keeps the API error envelope consistent for failures produced by
// middleware (401/403) and by Echo itself (404/405).
func (s *Server) handleError(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}

	status := http.StatusInternalServerError
	message := "internal server error"

	var httpErr *echo.HTTPError
	if errors.As(err, &httpErr) {
		status = httpErr.Code
		if text, ok := httpErr.Message.(string); ok && text != "" {
			message = text
		} else {
			message = http.StatusText(status)
		}
	}

	_ = httpadapter.WriteError(c, status, httpadapter.CodeForStatus(status), message)
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.http.Shutdown(ctx)
}

func (s Server) HealthCheck(c echo.Context) error {
	if s.health != nil {
		_ = s.health.Check(c.Request().Context())
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": "Server is up and running",
	})
}
