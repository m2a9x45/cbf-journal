package utils

import (
	"errors"
	"fmt"
)

type HTTPError struct {
	Status int
	Err    error
}

func (e *HTTPError) Error() string {
	return e.Err.Error()
}

func NewHTTPError(status int, message string) *HTTPError {
	return &HTTPError{
		Status: status,
		Err:    errors.New(message),
	}
}

func WrapHTTPError(status int, message string, err error) *HTTPError {
	return &HTTPError{
		Status: status,
		Err:    fmt.Errorf("%s: %w", message, err),
	}
}
