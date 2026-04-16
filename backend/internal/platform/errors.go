package platform

import (
	"fmt"
	"net/http"
)

// AppError represents a structured application error with an HTTP status code.
type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Detail  string `json:"detail,omitempty"`
}

func (e *AppError) Error() string {
	if e.Detail != "" {
		return fmt.Sprintf("%s: %s", e.Message, e.Detail)
	}
	return e.Message
}

// Common application errors
var (
	ErrNotFound          = &AppError{Code: http.StatusNotFound, Message: "resource not found"}
	ErrUnauthorized      = &AppError{Code: http.StatusUnauthorized, Message: "unauthorized"}
	ErrForbidden         = &AppError{Code: http.StatusForbidden, Message: "forbidden"}
	ErrBadRequest        = &AppError{Code: http.StatusBadRequest, Message: "bad request"}
	ErrConflict          = &AppError{Code: http.StatusConflict, Message: "conflict"}
	ErrInternal          = &AppError{Code: http.StatusInternalServerError, Message: "internal server error"}
	ErrValidation        = &AppError{Code: http.StatusUnprocessableEntity, Message: "validation error"}
	ErrRateLimitExceeded = &AppError{Code: http.StatusTooManyRequests, Message: "rate limit exceeded"}
)

// NewNotFoundError creates a not-found error with a specific detail message.
func NewNotFoundError(entity string) *AppError {
	return &AppError{
		Code:    http.StatusNotFound,
		Message: "resource not found",
		Detail:  fmt.Sprintf("%s not found", entity),
	}
}

// NewValidationError creates a validation error with a specific detail.
func NewValidationError(detail string) *AppError {
	return &AppError{
		Code:    http.StatusUnprocessableEntity,
		Message: "validation error",
		Detail:  detail,
	}
}

// NewBadRequestError creates a bad request error with a specific detail.
func NewBadRequestError(detail string) *AppError {
	return &AppError{
		Code:    http.StatusBadRequest,
		Message: "bad request",
		Detail:  detail,
	}
}

// NewConflictError creates a conflict error with a specific detail.
func NewConflictError(detail string) *AppError {
	return &AppError{
		Code:    http.StatusConflict,
		Message: "conflict",
		Detail:  detail,
	}
}

// NewInternalError creates an internal error. Detail should not leak sensitive info.
func NewInternalError(detail string) *AppError {
	return &AppError{
		Code:    http.StatusInternalServerError,
		Message: "internal server error",
		Detail:  detail,
	}
}
