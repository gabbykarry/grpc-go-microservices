package middleware

import (
	"context"
	"math/rand"
	"time"

	"github.com/labstack/echo/v4"
)

type requestIDContextKeyType struct{}

var requestIDContextKey = requestIDContextKeyType{}

const requestIDKey = "request_id"

func RequestID() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			requestID := generateRequestID()
			c.Set(requestIDKey, requestID)
			ctx := context.WithValue(c.Request().Context(), requestIDContextKey, requestID)
			c.SetRequest(c.Request().WithContext(ctx))
			// // Add to context for gRPC calls
			// ctx := context.WithValue(c.Request().Context(), requestIDKey, requestID)
			// c.SetRequest(c.Request().WithContext(ctx))

			return next(c)
		}
	}
}

func GetRequestID(c echo.Context) string {
	if id, ok := c.Get(requestIDKey).(string); ok {
		return id
	}
	return ""
}

func generateRequestID() string {
	// Simple random request ID generator
	rand.Seed(time.Now().UnixNano())
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 16)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}
