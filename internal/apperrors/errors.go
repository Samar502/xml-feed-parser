package apperrors

import (
	"errors"
	"fmt"
)

type NetworkError struct {
	Cause error
}

func (e *NetworkError) Error() string { return "network error: " + e.Cause.Error() }
func (e *NetworkError) Unwrap() error { return e.Cause }

type HTTPError struct {
	StatusCode int
}

func (e *HTTPError) Error() string   { return fmt.Sprintf("HTTP %d", e.StatusCode) }
func (e *HTTPError) Retryable() bool { return e.StatusCode >= 500 }

type DatabaseError struct {
	Op    string
	Cause error
}

func (e *DatabaseError) Error() string { return fmt.Sprintf("db[%s]: %s", e.Op, e.Cause) }
func (e *DatabaseError) Unwrap() error { return e.Cause }

func IsRetryable(err error) bool {
	var netErr *NetworkError
	if errors.As(err, &netErr) {
		return true
	}
	var httpErr *HTTPError
	if errors.As(err, &httpErr) {
		return httpErr.Retryable()
	}
	return false
}
