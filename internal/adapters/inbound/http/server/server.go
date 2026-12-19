package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	httpadapter "github.com/clodoaldomarques/balances-worker/internal/adapters/inbound/http"
	"github.com/clodoaldomarques/balances-worker/internal/core/daily/ports"
	"github.com/labstack/echo/v4"
)

type Server struct {
	http   *echo.Echo
	health ports.HealthChecker
}

// New receives the health port from the composition root. The worker no longer
// exposes a business HTTP API; only the health probe remains.
func New(health ports.HealthChecker) *Server {
	s := &Server{
		http:   echo.New(),
		health: health,
	}
	s.http.HTTPErrorHandler = s.handleError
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

// handleError keeps the API error envelope consistent for failures produced by
// Echo itself (404/405).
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
