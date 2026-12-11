package httpadapter

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

const (
	// CodeInvalidRequest identifies a malformed transport value.
	CodeInvalidRequest = "ERR0001"
	// CodeValidation identifies a missing or semantically invalid value.
	CodeValidation = "ERR0002"
	// CodeInternal identifies an unexpected server-side failure.
	CodeInternal = "ERR0003"
)

// ErrorResponse preserves the HTTP error envelope used by the balances-api.
type ErrorResponse struct {
	Code  string `json:"code"`
	Error string `json:"error"`
}

// WriteBadRequest maps a handled request error to HTTP 400.
func WriteBadRequest(c echo.Context, code string, err error) error {
	return c.JSON(http.StatusBadRequest, ErrorResponse{Code: code, Error: err.Error()})
}

// WriteInternalError hides implementation details from the client. The cause
// must be logged by the adapter before calling this helper.
func WriteInternalError(c echo.Context, code string) error {
	return c.JSON(http.StatusInternalServerError, ErrorResponse{
		Code:  code,
		Error: "internal server error",
	})
}
