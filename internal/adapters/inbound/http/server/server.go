package server

import (
	"context"
	"fmt"
	"net/http"

	"github.com/clodoaldomarques/balances-worker/internal/core/daily/ports"
	"github.com/labstack/echo/v4"
)

type Server struct {
	http   *echo.Echo
	health ports.HealthChecker
}

// New receives the health port from the composition root. There are no domain
// errors to map on this endpoint; the response contract is unchanged.
func New(health ports.HealthChecker) *Server {
	s := &Server{
		http:   echo.New(),
		health: health,
	}
	s.routes()
	return s
}

func (s *Server) Start(port int) error {
	return s.http.Start(fmt.Sprintf(":%d", port))
}

func (s Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.http.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.http.GET("/", s.HealthCheck)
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
