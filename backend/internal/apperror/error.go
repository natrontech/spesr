// Package apperror defines the application errors every API response carries, with a stable code and a client-safe message
package apperror

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

type Code string

const (
	CodeInternal           Code = "internal_error"
	CodeValidationFailed   Code = "validation_failed"
	CodeInvalidRequestBody Code = "invalid_request_body"
	CodeNotFound           Code = "not_found"
	CodeForbidden          Code = "forbidden"
	CodeInvalidToken       Code = "invalid_token"
	CodeConflict           Code = "conflict"
	CodeUnavailable        Code = "unavailable"
	CodeUnsupportedFile    Code = "unsupported_file"
	CodeTooManyRequests    Code = "too_many_requests"
)

// FieldError describes one safe, client-actionable validation failure
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Error is an application error with a stable code, an HTTP status, and an optional internal cause
type Error struct {
	code    Code
	status  int
	message string
	fields  []FieldError
	cause   error
}

// New creates a client-safe application error
func New(code Code, status int, message string) *Error {
	return &Error{code: code, status: status, message: message}
}

// wrap creates a client-safe application error that retains an internal cause
func wrap(cause error, code Code, status int, message string) *Error {
	return &Error{code: code, status: status, message: message, cause: cause}
}

// Internal creates a generic server error that retains a diagnostic cause without exposing it to clients
func Internal(cause error) *Error {
	return wrap(cause, CodeInternal, http.StatusInternalServerError, "Something went wrong")
}

// Validation creates a structured validation error
func Validation(fields ...FieldError) *Error {
	return &Error{code: CodeValidationFailed, status: http.StatusBadRequest, message: "Request validation failed", fields: fields}
}

func NotFound(resource string) *Error {
	return New(CodeNotFound, http.StatusNotFound, resource+" not found")
}

func InvalidRequestBody(cause error) *Error {
	return wrap(cause, CodeInvalidRequestBody, http.StatusBadRequest, "Request body is invalid")
}

func InvalidToken() *Error {
	return New(CodeInvalidToken, http.StatusUnauthorized, "Token is missing, invalid or expired")
}

func Forbidden(message string) *Error {
	return New(CodeForbidden, http.StatusForbidden, message)
}

func Conflict(message string) *Error {
	return New(CodeConflict, http.StatusConflict, message)
}

func TooManyRequests(message string) *Error {
	return New(CodeTooManyRequests, http.StatusTooManyRequests, message)
}

func Unavailable(cause error, message string) *Error {
	return wrap(cause, CodeUnavailable, http.StatusServiceUnavailable, message)
}

// Error returns diagnostic text including the internal cause when one exists
func (e *Error) Error() string {
	if e.cause == nil {
		return e.message
	}
	return fmt.Sprintf("%s: %v", e.message, e.cause)
}

// Unwrap exposes the internal cause to errors.Is and errors.As
func (e *Error) Unwrap() error { return e.cause }

// GetStatus returns the HTTP status and makes Error satisfy huma.StatusError
func (e *Error) GetStatus() int { return e.status }

// IsCode reports whether an error or one of its wrapped causes has the given application code
func IsCode(err error, code Code) bool {
	appErr, ok := errors.AsType[*Error](err)
	return ok && appErr.code == code
}

// Body is the JSON shape of every error response
type Body struct {
	Code    Code         `json:"code"`
	Message string       `json:"message"`
	Fields  []FieldError `json:"fields,omitempty"`
}

// MarshalJSON renders only the client-safe parts of the error
func (e *Error) MarshalJSON() ([]byte, error) {
	return json.Marshal(Body{Code: e.code, Message: e.message, Fields: e.fields})
}
