package domain

import "errors"

var (
	ErrConflict        = errors.New("resource already exists")
	ErrInvalidInput    = errors.New("invalid input")
	ErrNotFound        = errors.New("resource not found")
	ErrUnauthorized    = errors.New("unauthorized")
	ErrForbidden       = errors.New("forbidden")
	ErrEmailSend       = errors.New("email service unavailable")
	ErrTooManyRequests = errors.New("too many requests")
)
