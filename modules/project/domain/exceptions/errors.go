// Package exceptions defines project domain errors; outer layers map them to transport codes.
package exceptions

import "errors"

var (
	ErrNotFound    = errors.New("project not found")
	ErrInvalidName = errors.New("name must be 1-100 characters")
)
