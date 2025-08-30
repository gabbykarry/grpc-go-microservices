package errors

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

func ErrorHandler(log *zap.Logger) echo.HTTPErrorHandler {
	return func(err error, c echo.Context) {
		if c.Response().Committed {
			return
		}

		// Check if it's already an APIError
		if apiErr, ok := err.(*APIError); ok {
			WriteError(c.Response(), apiErr)
			return
		}

		// Handle echo HTTP errors
		if echoErr, ok := err.(*echo.HTTPError); ok {
			apiErr := NewAPIError(echoErr.Code, http.StatusText(echoErr.Code), err.Error())
			WriteError(c.Response(), apiErr)
			return
		}

		// Log unexpected errors
		requestID := c.Get("request_id").(string)
		log.Error("Unexpected error",
			zap.String("request_id", requestID),
			zap.String("path", c.Path()),
			zap.Error(err),
		)

		// Return generic error
		apiErr := NewAPIError(http.StatusInternalServerError, "Internal server error", "")
		WriteError(c.Response(), apiErr)
	}
}
