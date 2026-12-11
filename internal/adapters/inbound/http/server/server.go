package server

import (
	"context"
	"fmt"
	"net/http"

	dailyhttp "github.com/clodoaldomarques/balances-worker/internal/adapters/inbound/http/daily"
	"github.com/clodoaldomarques/balances-worker/internal/core/daily/ports"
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
	s.http.GET("/", s.HealthCheck)
	if dailyHandler != nil {
		s.http.GET("/v1/balances/daily", dailyHandler.GetDailyBalances)
	}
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
