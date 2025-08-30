package errors

import (
	"encoding/json"
	"fmt"
	"net/http"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("Code: %d, Message: %s, Details: %s", e.Code, e.Message, e.Details)
}

func NewAPIError(code int, message, details string) *APIError {
	return &APIError{
		Code:    code,
		Message: message,
		Details: details,
	}
}

func GRPCToHTTPError(err error) *APIError {
	st, ok := status.FromError(err)
	if !ok {
		return NewAPIError(http.StatusInternalServerError, "Internal server error", err.Error())
	}

	switch st.Code() {
	case codes.NotFound:
		return NewAPIError(http.StatusNotFound, "Resource not found", st.Message())
	case codes.InvalidArgument:
		return NewAPIError(http.StatusBadRequest, "Invalid request", st.Message())
	case codes.Unauthenticated:
		return NewAPIError(http.StatusUnauthorized, "Authentication required", st.Message())
	case codes.PermissionDenied:
		return NewAPIError(http.StatusForbidden, "Permission denied", st.Message())
	case codes.AlreadyExists:
		return NewAPIError(http.StatusConflict, "Resource already exists", st.Message())
	default:
		return NewAPIError(http.StatusInternalServerError, "Internal server error", st.Message())
	}
}

func WriteError(w http.ResponseWriter, err *APIError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(err.Code)
	json.NewEncoder(w).Encode(err)
}
